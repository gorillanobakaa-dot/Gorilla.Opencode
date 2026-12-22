// Package checkpoint keeps the old content of every file the agent writes or
// edits, per session step, so /rewind can put the files back. P149.
//
// A "step" is one assistant message (one model turn): everything its tool
// calls changed. Steps are numbered 1, 2, 3 ... in the order they first saved
// a file. The data lives in the session database (table agent_checkpoints,
// created here if missing), is size-capped per session, and the oldest rows
// are dropped first with a log line. Nothing is tied to one provider.
package checkpoint

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/opencode-ai/opencode/internal/logging"
)

const (
	// MaxFileBytes: a bigger file is not kept (and the log says so).
	MaxFileBytes = 8 << 20
	// MaxSessionBytes: the cap per session; oldest rows go first.
	MaxSessionBytes = 64 << 20
)

const schema = `
CREATE TABLE IF NOT EXISTS agent_checkpoints (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	session_id TEXT NOT NULL,
	message_id TEXT NOT NULL,
	path TEXT NOT NULL,
	existed INTEGER NOT NULL,
	content BLOB,
	size INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_agent_checkpoints_session ON agent_checkpoints(session_id, id);`

var (
	mu  sync.RWMutex
	cur *Store
)

// Store works on one database.
type Store struct {
	db *sql.DB
	// maxSession can be lowered by tests.
	maxSession int64
}

// New creates the table when missing.
func New(db *sql.DB) (*Store, error) {
	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("checkpoint table: %w", err)
	}
	return &Store{db: db, maxSession: MaxSessionBytes}, nil
}

// SetDefault makes s the store the tools save to.
func SetDefault(s *Store) { mu.Lock(); cur = s; mu.Unlock() }

// Default is the store the tools save to (nil before the app starts).
func Default() *Store { mu.RLock(); defer mu.RUnlock(); return cur }

// Save is what a tool calls just before it changes path. It never fails the
// tool: a problem is logged and the edit goes on.
func Save(sessionID, messageID, path string) {
	if s := Default(); s != nil {
		if err := s.Save(context.Background(), sessionID, messageID, path); err != nil {
			logging.Warn("checkpoint not saved", "path", path, "error", err)
		}
	}
}

// Save keeps the current content of path (or the fact that it does not exist).
// Only the first save of a path within one step is kept.
func (s *Store) Save(ctx context.Context, sessionID, messageID, path string) error {
	if sessionID == "" || messageID == "" {
		return nil
	}
	path = filepath.Clean(path)
	var n int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM agent_checkpoints WHERE session_id=? AND message_id=? AND path=?`,
		sessionID, messageID, path).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	var content []byte
	existed := 1
	fi, err := os.Stat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		existed = 0
	case err != nil:
		return err
	case fi.IsDir():
		return nil
	case fi.Size() > MaxFileBytes:
		logging.Warn("checkpoint skipped: file too big to keep", "path", path, "bytes", fi.Size())
		return nil
	default:
		if content, err = os.ReadFile(path); err != nil {
			return err
		}
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO agent_checkpoints(session_id,message_id,path,existed,content,size) VALUES(?,?,?,?,?,?)`,
		sessionID, messageID, path, existed, content, len(content)); err != nil {
		return err
	}
	return s.trim(ctx, sessionID)
}

func (s *Store) trim(ctx context.Context, sessionID string) error {
	for {
		var total sql.NullInt64
		if err := s.db.QueryRowContext(ctx,
			`SELECT SUM(size) FROM agent_checkpoints WHERE session_id=?`, sessionID).Scan(&total); err != nil {
			return err
		}
		if total.Int64 <= s.maxSession {
			return nil
		}
		var id int64
		var path string
		if err := s.db.QueryRowContext(ctx,
			`SELECT id, path FROM agent_checkpoints WHERE session_id=? ORDER BY id LIMIT 1`, sessionID).Scan(&id, &path); err != nil {
			return err
		}
		logging.Warn("checkpoints over the size cap: dropping the oldest", "session", sessionID, "path", path, "cap_bytes", s.maxSession)
		if _, err := s.db.ExecContext(ctx, `DELETE FROM agent_checkpoints WHERE id=?`, id); err != nil {
			return err
		}
	}
}

// Step is one model turn that changed files.
type Step struct {
	N     int
	Files []string
}

// Steps lists the steps of a session, oldest first, numbered from 1.
func (s *Store) Steps(ctx context.Context, sessionID string) ([]Step, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT message_id, path FROM agent_checkpoints WHERE session_id=? ORDER BY id`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var steps []Step
	idx := map[string]int{}
	for rows.Next() {
		var mid, p string
		if err := rows.Scan(&mid, &p); err != nil {
			return nil, err
		}
		i, ok := idx[mid]
		if !ok {
			i = len(steps)
			idx[mid] = i
			steps = append(steps, Step{N: i + 1})
		}
		steps[i].Files = append(steps[i].Files, p)
	}
	return steps, rows.Err()
}

// Change says what a rewind did to one file.
type Change struct {
	Path    string
	Removed bool // the agent had created it, so it is gone now
}

// Rewind puts every file touched in step n or later back as it was before
// step n, and drops those checkpoints. It reports each file it changed.
func (s *Store) Rewind(ctx context.Context, sessionID string, n int) ([]Change, error) {
	steps, err := s.Steps(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if n < 1 || n > len(steps) {
		return nil, fmt.Errorf("there is no step %d (steps 1 to %d)", n, len(steps))
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, message_id, path, existed, content FROM agent_checkpoints WHERE session_id=? ORDER BY id`, sessionID)
	if err != nil {
		return nil, err
	}
	type rec struct {
		id      int64
		path    string
		existed bool
		content []byte
	}
	var recs []rec
	idx := map[string]int{}
	order := 0
	stepOf := map[string]int{}
	for rows.Next() {
		var r rec
		var mid string
		var ex int
		if err := rows.Scan(&r.id, &mid, &r.path, &ex, &r.content); err != nil {
			rows.Close()
			return nil, err
		}
		r.existed = ex == 1
		if _, ok := idx[mid]; !ok {
			order++
			idx[mid] = order
		}
		stepOf[fmt.Sprint(r.id)] = idx[mid]
		recs = append(recs, r)
	}
	rows.Close()

	seen := map[string]bool{}
	var changes []Change
	var drop []int64
	for _, r := range recs { // oldest first: the first record of a path is its state before step n
		if stepOf[fmt.Sprint(r.id)] < n {
			continue
		}
		drop = append(drop, r.id)
		if seen[r.path] {
			continue
		}
		seen[r.path] = true
		if r.existed {
			if err := os.MkdirAll(filepath.Dir(r.path), 0o755); err != nil {
				return changes, err
			}
			if err := os.WriteFile(r.path, r.content, 0o644); err != nil {
				return changes, err
			}
			changes = append(changes, Change{Path: r.path})
		} else {
			if err := os.Remove(r.path); err != nil && !errors.Is(err, os.ErrNotExist) {
				return changes, err
			}
			changes = append(changes, Change{Path: r.path, Removed: true})
		}
	}
	for _, id := range drop {
		if _, err := s.db.ExecContext(ctx, `DELETE FROM agent_checkpoints WHERE id=?`, id); err != nil {
			return changes, err
		}
	}
	return changes, nil
}

// PlainList is the /rewind text for a person.
func PlainList(steps []Step) string {
	if len(steps) == 0 {
		return "Nothing to put back: the agent has not changed any file in this session."
	}
	out := "Steps where the agent changed files (oldest first):\n"
	for _, st := range steps {
		out += fmt.Sprintf("  %d: %d file(s): %s\n", st.N, len(st.Files), joinShort(st.Files))
	}
	out += "Type /rewind N to put the files back as they were before step N."
	return out
}

func joinShort(f []string) string {
	s := ""
	for i, p := range f {
		if i == 3 {
			return s + fmt.Sprintf(", and %d more", len(f)-3)
		}
		if i > 0 {
			s += ", "
		}
		s += filepath.Base(p)
	}
	return s
}

// PlainResult is the sentence said after a rewind.
func PlainResult(n int, ch []Change) string {
	if len(ch) == 0 {
		return fmt.Sprintf("Nothing changed: no file was touched from step %d on.", n)
	}
	out := fmt.Sprintf("Put back %d file(s) as they were before step %d:\n", len(ch), n)
	for _, c := range ch {
		if c.Removed {
			out += "  removed (the agent had created it): " + c.Path + "\n"
		} else {
			out += "  restored: " + c.Path + "\n"
		}
	}
	return out
}

// Rewind runs /rewind for a session and returns what to show.
func Rewind(ctx context.Context, sessionID, args string) string {
	s := Default()
	if s == nil {
		return "Rewind is not available: the session database has no checkpoint table."
	}
	args = strings.TrimSpace(args)
	if args == "" {
		steps, err := s.Steps(ctx, sessionID)
		if err != nil {
			return "Could not read the steps: " + err.Error()
		}
		return PlainList(steps)
	}
	n, err := strconv.Atoi(args)
	if err != nil {
		return "Type /rewind alone to see the steps, or /rewind and a step number, for example /rewind 4."
	}
	ch, err := s.Rewind(ctx, sessionID, n)
	if err != nil {
		return "Nothing was put back: " + err.Error()
	}
	return PlainResult(n, ch)
}
