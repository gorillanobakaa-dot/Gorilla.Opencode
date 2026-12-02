package dataroot

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

// Outcome says what Migrate did.
type Outcome int

const (
	// Nothing: already on the single root, or redirected by XDG variables.
	Nothing Outcome = iota
	// Fresh: no older installation; the single root was marked as in use.
	Fresh
	// Moved: an older installation was copied into the single root.
	Moved
)

const (
	lockName    = ".migrate.lock"
	stagingName = ".staging"
	sqliteMagic = "SQLite format 3\x00"
	otherSuffix = ".from-other"
)

// Replaced by tests to stand in for a full disk and a killed process.
var (
	copyContent = io.Copy
	checkpoint  = func(string) error { return nil }
)

// Migrate copies an older installation into ~/.gorilla-opencode and switches to
// it. The old folders are only read: nothing in them is moved or deleted.
//
// Safe to call on every start and from several processes at once. On any error
// the marker is not written, so the old folders stay in use and the next start
// tries again.
func Migrate() (Outcome, error) {
	// A redirected configuration or database means these are not the user's
	// ordinary folders. Marking the root now would later hide whichever kind
	// was never copied.
	if _, ok := redirected(configKind); ok {
		return Nothing, nil
	}
	if _, ok := redirected(dataKind); ok {
		return Nothing, nil
	}
	if !filepath.IsAbs(home()) {
		return Nothing, fmt.Errorf("the home folder %q is not an absolute path", home())
	}
	if Migrated() {
		return Nothing, nil
	}
	root := Root()
	if err := os.MkdirAll(root, 0o700); err != nil {
		return Nothing, err
	}
	unlock, err := lockFile(filepath.Join(root, lockName))
	if err != nil {
		return Nothing, fmt.Errorf("could not lock %s: %w", root, err)
	}
	defer unlock()
	if Migrated() { // another process finished while this one waited
		return Nothing, nil
	}
	if !hasLegacy() {
		return Fresh, writeMarker(root, "new installation")
	}

	// The staging folder only ever holds copies made by an unfinished run.
	staging := filepath.Join(root, stagingName)
	if err := os.RemoveAll(staging); err != nil {
		return Nothing, err
	}
	if err := os.Mkdir(staging, 0o700); err != nil {
		return Nothing, err
	}
	defer os.RemoveAll(staging)

	var staged []string
	seen := map[string]bool{}
	add := func(src, prefix string, keep func(rel string) bool) error {
		names, err := stageTree(src, staging, prefix, seen, keep)
		staged = append(staged, names...)
		return err
	}
	all := func(string) bool { return true }
	database := func(rel string) bool { return rel == appDir+".db" }
	// The data folder's database first, so it keeps the plain name. Then the
	// settings, which win every other name they share with the data folder.
	data, config := legacy(dataKind), legacy(configKind)
	if err := add(data, "", database); err != nil {
		return Nothing, err
	}
	if err := add(config, "", all); err != nil {
		return Nothing, err
	}
	if err := add(data, "", all); err != nil {
		return Nothing, err
	}
	// Of the cache only the small records at the top (research runs, helper
	// timing) cannot simply be fetched again. Logs and state stay behind.
	if _, ok := redirected(cacheKind); !ok {
		if err := add(legacy(cacheKind), "cache", func(rel string) bool {
			return !strings.ContainsRune(rel, filepath.Separator) && strings.HasSuffix(rel, ".json")
		}); err != nil {
			return Nothing, err
		}
	}

	if err := checkpoint("staged"); err != nil {
		return Nothing, err
	}
	stamp := time.Now().Format("20060102-150405.000000000")
	for _, rel := range staged {
		if err := publish(filepath.Join(staging, rel), filepath.Join(root, rel), stamp); err != nil {
			return Nothing, err
		}
		if err := checkpoint("published " + filepath.ToSlash(rel)); err != nil {
			return Nothing, err
		}
	}
	return Moved, writeMarker(root, "copied from "+config+" and "+data)
}

func writeMarker(root, note string) error {
	if err := checkpoint("marker"); err != nil {
		return err
	}
	tmp := filepath.Join(root, MarkerName+".tmp")
	if err := os.WriteFile(tmp, []byte(note+"\n"), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(root, MarkerName))
}

// stageTree copies the wanted files of one old folder into staging and returns
// their names relative to it. A file already copied is skipped; a different
// file that wants a taken name is kept beside it with the suffix ".from-other".
func stageTree(src, staging, prefix string, seen map[string]bool, keep func(string) bool) ([]string, error) {
	top, err := filepath.EvalSymlinks(src)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	err = filepath.WalkDir(top, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if path == top || d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(top, path)
		if err != nil {
			return err
		}
		if !keep(rel) || seen[path] || isSidecar(path) || rel == MarkerName || rel == lockName {
			return nil
		}
		if d.Type()&(fs.ModeSocket|fs.ModeNamedPipe|fs.ModeDevice) != 0 {
			return nil
		}
		seen[path] = true
		name := filepath.Join(prefix, rel)
		if _, err := os.Lstat(filepath.Join(staging, name)); err == nil {
			name += otherSuffix
		}
		target := filepath.Join(staging, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		if err := stageFile(path, target, d.Type()); err != nil {
			if _, gone := os.Lstat(path); errors.Is(gone, fs.ErrNotExist) {
				return nil // a temporary file that went away during the walk
			}
			return fmt.Errorf("copying %s: %w", path, err)
		}
		names = append(names, name)
		return nil
	})
	return names, err
}

// isSidecar reports a database's journal files. The snapshot already contains
// what they hold, and a stray one beside the copy would corrupt it.
func isSidecar(path string) bool {
	for _, s := range []string{"-wal", "-shm", "-journal"} {
		if db, ok := strings.CutSuffix(path, s); ok && strings.HasSuffix(db, ".db") && isSQLite(db) {
			return true
		}
	}
	return false
}

func isSQLite(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	head := make([]byte, len(sqliteMagic))
	_, err = io.ReadFull(f, head)
	return err == nil && string(head) == sqliteMagic
}

func stageFile(src, dst string, mode fs.FileMode) error {
	if mode&fs.ModeSymlink != 0 {
		link, err := os.Readlink(src)
		if err != nil {
			return err
		}
		if !filepath.IsAbs(link) {
			link = filepath.Join(filepath.Dir(src), link)
		}
		if os.Symlink(link, dst) == nil {
			return nil
		}
		// No right to make links (Windows): copy what the link leads to.
	}
	if strings.HasSuffix(src, ".db") && isSQLite(src) {
		return snapshotDatabase(src, dst)
	}
	return copyFile(src, dst)
}

// copyFile copies one file, keeps its permissions and reads the copy back.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file")
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm()|0o200)
	if err != nil {
		return err
	}
	want := sha256.New()
	_, err = copyContent(out, io.TeeReader(in, want))
	if err == nil {
		err = out.Sync()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	got, err := hashFile(dst)
	if err != nil {
		return err
	}
	if !bytes.Equal(got, want.Sum(nil)) {
		return fmt.Errorf("the copy does not match the original")
	}
	return nil
}

func hashFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil, err
	}
	return h.Sum(nil), nil
}

// snapshotDatabase takes a consistent copy through SQLite itself, so what is
// still only in the write-ahead log comes along, then checks the copy is sound
// and holds every conversation the original had.
func snapshotDatabase(src, dst string) error {
	if err := checkpoint("database"); err != nil {
		return err
	}
	from, err := sql.Open("sqlite3", src)
	if err != nil {
		return err
	}
	defer from.Close()
	from.SetMaxOpenConns(1)
	if _, err := from.Exec("PRAGMA busy_timeout = 10000"); err != nil {
		return err
	}
	ids, err := sessionIDs(from)
	if err != nil {
		return err
	}
	if _, err := from.Exec("VACUUM INTO ?", dst); err != nil {
		return err
	}
	if err := os.Chmod(dst, 0o600); err != nil {
		return err
	}
	to, err := sql.Open("sqlite3", dst)
	if err != nil {
		return err
	}
	defer to.Close()
	var verdict string
	if err := to.QueryRow("PRAGMA integrity_check").Scan(&verdict); err != nil {
		return err
	}
	if verdict != "ok" {
		return fmt.Errorf("the copied database failed its integrity check: %s", verdict)
	}
	copied, err := sessionIDs(to)
	if err != nil {
		return err
	}
	for id := range ids {
		if !copied[id] {
			return fmt.Errorf("a conversation is missing from the copied database")
		}
	}
	return nil
}

func sessionIDs(db *sql.DB) (map[string]bool, error) {
	ids := map[string]bool{}
	var tables int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'sessions'").Scan(&tables); err != nil {
		return nil, err
	}
	if tables == 0 {
		return ids, nil
	}
	rows, err := db.Query("SELECT id FROM sessions")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids[id] = true
	}
	return ids, rows.Err()
}

// publish moves a verified copy into place. A different file already there is
// renamed, never overwritten: two databases with different conversations are
// both kept for the user to reconcile.
func publish(from, to, stamp string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return err
	}
	aside := to + ".before-migration-" + stamp
	if _, err := os.Lstat(to); err == nil {
		a, aerr := hashFile(from)
		b, berr := hashFile(to)
		if aerr == nil && berr == nil && bytes.Equal(a, b) {
			return nil
		}
		if err := os.Rename(to, aside); err != nil {
			return err
		}
	}
	if strings.HasSuffix(to, ".db") {
		// A database's journal goes with the database it belongs to.
		for _, s := range []string{"-wal", "-shm", "-journal"} {
			if err := os.Rename(to+s, aside+s); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
	}
	return os.Rename(from, to)
}
