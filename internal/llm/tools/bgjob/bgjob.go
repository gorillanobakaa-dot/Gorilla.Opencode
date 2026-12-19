// Package bgjob keeps the commands that run in the background (P148).
//
// A long command (a build, a guarded commit, a CI wait) may need hours or days.
// Nothing here ever stops a command because of the clock: a time limit only
// lets the person or model who WAITS give up. A command stops only when it
// ends by itself or when someone asks (Stop).
//
// Each job has a small state file next to its log, so the list survives the
// app's restart. A command that was running when the app closed keeps running
// where the OS allows; after the restart Recover finds it again, or says
// plainly that its end was not seen.
package bgjob

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Job is one background command.
type Job struct {
	ID        int       `json:"id"`
	SessionID string    `json:"session_id"`
	Command   string    `json:"command"`
	Log       string    `json:"log"`   // the file that holds the output
	ExtraLogs []string  `json:"extra"` // more files that are part of the output while it runs
	ExitFile  string    `json:"exit"`  // the file the wrapper writes the exit code to (may be empty)
	PID       int       `json:"pid"`   // 0 when unknown
	Started   time.Time `json:"started"`
	Ended     time.Time `json:"ended"`
	Running   bool      `json:"running"`
	ExitCode  int       `json:"exit_code"`
	Lost      bool      `json:"lost"` // the end was not seen (the app closed); ExitCode is unknown
	Note      string    `json:"note"`

	mu   sync.Mutex
	stop func() // asks the process tree to end; nil when unknown
}

// Event is what OnEnd receives when a job ends.
type Event struct {
	Job  Job
	Tail string
}

var (
	mu    sync.Mutex
	jobs  = map[int]*Job{}
	dir   string
	nowFn = time.Now

	// OnEnd is called (in its own goroutine) once for every job that ends. The
	// app sets it to put a notice into the conversation.
	OnEnd func(Event)
)

// SetDir sets where state and logs live and loads the jobs found there.
func SetDir(d string) {
	mu.Lock()
	dir = d
	jobs = map[int]*Job{}
	mu.Unlock()
	_ = os.MkdirAll(d, 0o755)
	load()
}

// Dir is where state and logs live.
func Dir() string {
	mu.Lock()
	defer mu.Unlock()
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "gorilla-opencode-background")
		_ = os.MkdirAll(dir, 0o755)
	}
	return dir
}

func statePath(id int) string { return filepath.Join(Dir(), fmt.Sprintf("job-%d.json", id)) }

// LogPath is the log file name a new job with this id should write to.
func LogPath(id int) string { return filepath.Join(Dir(), fmt.Sprintf("job-%d.log", id)) }

// ExitPath is the file a wrapper writes the exit code to.
func ExitPath(id int) string { return filepath.Join(Dir(), fmt.Sprintf("job-%d.exit", id)) }

// NextID reserves the next id.
func NextID() int {
	d := Dir()
	mu.Lock()
	defer mu.Unlock()
	max := 0
	for id := range jobs {
		if id > max {
			max = id
		}
	}
	if ents, err := os.ReadDir(d); err == nil {
		for _, e := range ents {
			n := strings.TrimSuffix(strings.TrimPrefix(e.Name(), "job-"), filepath.Ext(e.Name()))
			if v, err := strconv.Atoi(n); err == nil && v > max && strings.HasPrefix(e.Name(), "job-") {
				max = v
			}
		}
	}
	// Reserve it so two callers never share an id.
	jobs[max+1] = &Job{ID: max + 1}
	return max + 1
}

// Register records a running job. stop may be nil.
func Register(j *Job, stop func()) *Job {
	mu.Lock()
	j.Running = true
	if j.Started.IsZero() {
		j.Started = nowFn()
	}
	j.stop = stop
	jobs[j.ID] = j
	mu.Unlock()
	save(j)
	return j
}

// Finish records the end of a job and fires OnEnd once. Calling it again for a
// job that already ended does nothing.
func Finish(id, exitCode int, lost bool, note string) {
	mu.Lock()
	j := jobs[id]
	mu.Unlock()
	if j == nil {
		return
	}
	j.mu.Lock()
	if !j.Running {
		j.mu.Unlock()
		return
	}
	j.Running = false
	j.Ended = nowFn()
	j.ExitCode = exitCode
	j.Lost = lost
	if note != "" {
		j.Note = note
	}
	snap := j.snapshot()
	j.mu.Unlock()
	save(j)
	if cb := OnEnd; cb != nil {
		go cb(Event{Job: snap, Tail: Tail(id, 20)})
	}
}

func (j *Job) snapshot() Job {
	return Job{ID: j.ID, SessionID: j.SessionID, Command: j.Command, Log: j.Log, ExtraLogs: j.ExtraLogs,
		ExitFile: j.ExitFile, PID: j.PID, Started: j.Started, Ended: j.Ended, Running: j.Running,
		ExitCode: j.ExitCode, Lost: j.Lost, Note: j.Note}
}

// Get returns a copy of the job.
func Get(id int) (Job, bool) {
	mu.Lock()
	j := jobs[id]
	mu.Unlock()
	if j == nil || j.Command == "" {
		return Job{}, false
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.snapshot(), true
}

// List returns every job, oldest first.
func List() []Job {
	mu.Lock()
	all := make([]*Job, 0, len(jobs))
	for _, j := range jobs {
		all = append(all, j)
	}
	mu.Unlock()
	out := make([]Job, 0, len(all))
	for _, j := range all {
		j.mu.Lock()
		if j.Command != "" {
			out = append(out, j.snapshot())
		}
		j.mu.Unlock()
	}
	sort.Slice(out, func(a, b int) bool { return out[a].ID < out[b].ID })
	return out
}

// Running says how many jobs are still running.
func Running() int {
	n := 0
	for _, j := range List() {
		if j.Running {
			n++
		}
	}
	return n
}

// Stop ends a job. Only a person's or a model's explicit request calls this.
func Stop(id int) error {
	mu.Lock()
	j := jobs[id]
	mu.Unlock()
	if j == nil || j.Command == "" {
		return fmt.Errorf("no background command with id %d", id)
	}
	j.mu.Lock()
	running, stop := j.Running, j.stop
	pid := j.PID
	j.mu.Unlock()
	if !running {
		return fmt.Errorf("background command %d already ended", id)
	}
	if stop != nil {
		stop()
		return nil
	}
	if pid > 0 {
		return KillTree(pid)
	}
	return fmt.Errorf("background command %d cannot be stopped from here: its process is unknown", id)
}

// Tail returns the last n lines of a job's output.
func Tail(id, n int) string {
	j, ok := Get(id)
	if !ok {
		return ""
	}
	return tailOf(readAll(j), n)
}

// Output returns the whole output so far.
func Output(id int) string {
	j, ok := Get(id)
	if !ok {
		return ""
	}
	return readAll(j)
}

func readAll(j Job) string {
	var sb strings.Builder
	for _, p := range append([]string{j.Log}, j.ExtraLogs...) {
		if p == "" {
			continue
		}
		if b, err := os.ReadFile(p); err == nil {
			sb.Write(b)
		}
	}
	return sb.String()
}

func tailOf(s string, n int) string {
	s = strings.TrimRight(s, "\r\n ")
	lines := strings.Split(s, "\n")
	if n > 0 && len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// Elapsed is how long the job has run (or ran).
func (j Job) Elapsed() time.Duration {
	if j.Running {
		return nowFn().Sub(j.Started)
	}
	return j.Ended.Sub(j.Started)
}

// Short is one plain line: "running: go test ./... 2m14s" or "done: ... exit 0, 3m02s".
func (j Job) Short() string {
	cmd := oneLine(j.Command, 48)
	d := j.Elapsed().Round(time.Second)
	switch {
	case j.Running:
		return fmt.Sprintf("running: %s %s", cmd, d)
	case j.Lost:
		return fmt.Sprintf("lost: %s (the app was closed; the end was not seen)", cmd)
	case j.ExitCode == 0:
		return fmt.Sprintf("done: %s exit 0, %s", cmd, d)
	default:
		return fmt.Sprintf("failed: %s exit %d, %s", cmd, j.ExitCode, d)
	}
}

func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		return string(r[:max-1]) + "…"
	}
	return s
}

// Notice is the plain-words message the conversation receives when a job ends.
func (e Event) Notice() string {
	j := e.Job
	var sb strings.Builder
	switch {
	case j.Lost:
		fmt.Fprintf(&sb, "Background command %d ENDED, but its exit code is unknown: %s\n", j.ID, j.Note)
	case j.ExitCode == 0:
		fmt.Fprintf(&sb, "Background command %d finished: exit code 0 (success), after %s.\n", j.ID, j.Elapsed().Round(time.Second))
	default:
		fmt.Fprintf(&sb, "Background command %d FAILED: exit code %d, after %s.\n", j.ID, j.ExitCode, j.Elapsed().Round(time.Second))
	}
	fmt.Fprintf(&sb, "Command: %s\n", oneLine(j.Command, 200))
	if e.Tail != "" {
		fmt.Fprintf(&sb, "Last lines of its output:\n%s\n", e.Tail)
	}
	fmt.Fprintf(&sb, "All of it: bash_output with id %d.", j.ID)
	return sb.String()
}

func save(j *Job) {
	j.mu.Lock()
	snap := j.snapshot()
	j.mu.Unlock()
	if b, err := json.Marshal(snap); err == nil {
		tmp := statePath(j.ID) + ".tmp"
		if os.WriteFile(tmp, b, 0o644) == nil {
			_ = os.Rename(tmp, statePath(j.ID))
		}
	}
}

func load() {
	d := Dir()
	ents, _ := os.ReadDir(d)
	for _, e := range ents {
		if !strings.HasPrefix(e.Name(), "job-") || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(d, e.Name()))
		if err != nil {
			continue
		}
		var j Job
		if json.Unmarshal(b, &j) != nil || j.ID == 0 {
			continue
		}
		mu.Lock()
		jobs[j.ID] = &j
		mu.Unlock()
	}
}

// Recover looks again at every job the state files call running. A job whose
// exit file exists ended while the app was closed: its code is read. A job
// whose process is still alive is watched until it ends. Any other job is
// marked lost, and the log says so plainly. Nothing is killed.
func Recover() {
	for _, j := range List() {
		if !j.Running {
			continue
		}
		id := j.ID
		mu.Lock()
		live := jobs[id]
		mu.Unlock()
		if code, ok := readExit(j.ExitFile); ok {
			Finish(id, code, false, "")
			continue
		}
		if j.PID > 0 && ProcessAlive(j.PID) {
			live.mu.Lock()
			live.stop = func() { _ = KillTree(j.PID) }
			live.mu.Unlock()
			go watchPID(id, j.PID, j.ExitFile)
			continue
		}
		appendLog(j.Log, "\n[Gorilla OpenCode: this command's process is gone and its exit code was not recorded; it ended while the app was closed, or it was stopped by the system.]\n")
		Finish(id, -1, true, "the app was closed or restarted and the command's end was not seen; its log may be incomplete")
	}
}

func watchPID(id, pid int, exitFile string) {
	for ProcessAlive(pid) {
		time.Sleep(2 * time.Second)
	}
	time.Sleep(300 * time.Millisecond)
	if code, ok := readExit(exitFile); ok {
		Finish(id, code, false, "")
		return
	}
	j, _ := Get(id)
	appendLog(j.Log, "\n[Gorilla OpenCode: the process ended while the app was closed; its exit code was not recorded.]\n")
	Finish(id, -1, true, "the command ended while the app was closed and its exit code was not recorded")
}

func readExit(path string) (int, bool) {
	if path == "" {
		return 0, false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	s := strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff"))
	s = strings.Trim(s, "\x00 \r\n")
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return n, true
}

// ReadExit reads an exit-code file written by a wrapper.
func ReadExit(path string) (int, bool) { return readExit(path) }

func appendLog(path, text string) {
	if path == "" {
		return
	}
	if f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644); err == nil {
		_, _ = f.WriteString(text)
		_ = f.Close()
	}
}

// AppendLog adds a line to a job's log.
func AppendLog(path, text string) { appendLog(path, text) }

// Reset forgets every job (tests).
func Reset() {
	mu.Lock()
	jobs = map[int]*Job{}
	mu.Unlock()
}

// SetLog points a job at its final log file.
func SetLog(id int, path string) {
	mu.Lock()
	j := jobs[id]
	mu.Unlock()
	if j == nil {
		return
	}
	j.mu.Lock()
	j.Log = path
	j.ExtraLogs = nil
	j.mu.Unlock()
	save(j)
}
