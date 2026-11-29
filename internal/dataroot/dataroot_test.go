package dataroot

import (
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// testHome gives the test its own home folder, with no XDG redirect. Every
// value in these files is made up: no real sign-in file is ever read.
func testHome(t *testing.T) string {
	t.Helper()
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	for _, k := range []kind{configKind, dataKind, cacheKind, stateKind} {
		t.Setenv(k.env, "")
	}
	if home() != h {
		t.Fatalf("home isolation failed: %s", home())
	}
	return h
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// openWithSessions leaves the database open in WAL mode, so the rows are still
// only in the log.
func openWithSessions(t *testing.T, path string, ids ...string) *sql.DB {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	for _, q := range []string{
		"PRAGMA journal_mode = WAL",
		"PRAGMA wal_autocheckpoint = 0",
		"CREATE TABLE IF NOT EXISTS sessions (id TEXT PRIMARY KEY)",
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range ids {
		if _, err := db.Exec("INSERT INTO sessions VALUES (?)", id); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func idsIn(t *testing.T, path string) map[string]bool {
	t.Helper()
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ids, err := sessionIDs(db)
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

var oldFiles = map[string]string{
	"config.json":        `{"theme":"x"}`,
	"env":                "KEY=made-up",
	"gemini-oauth.json":  "made-up-token-1",
	"chatgpt-oauth.json": "made-up-token-2",
	"commands/hello.md":  "hello",
}

func oldInstall(t *testing.T) {
	t.Helper()
	for name, content := range oldFiles {
		write(t, filepath.Join(legacy(configKind), name), content)
	}
	openWithSessions(t, filepath.Join(legacy(dataKind), appDir+".db"), "one", "two")
}

func checkMoved(t *testing.T) {
	t.Helper()
	if !Migrated() {
		t.Fatal("no marker")
	}
	for name, content := range oldFiles {
		if got := read(t, filepath.Join(Config(), name)); got != content {
			t.Errorf("%s = %q, want %q", name, got, content)
		}
		if got := read(t, filepath.Join(legacy(configKind), name)); got != content {
			t.Errorf("original %s changed", name)
		}
	}
	ids := idsIn(t, filepath.Join(Data(), appDir+".db"))
	if !ids["one"] || !ids["two"] {
		t.Errorf("conversations missing: %v", ids)
	}
}

func TestOldInstallIsUsedUntilMigratedThenCopied(t *testing.T) {
	testHome(t)
	oldInstall(t)
	if Config() != legacy(configKind) || Data() != legacy(dataKind) {
		t.Fatal("an old installation must stay in use before migration")
	}
	write(t, filepath.Join(legacy(cacheKind), "runs.json"), "{}")
	if got, err := Migrate(); err != nil || got != Moved {
		t.Fatal(got, err)
	}
	if Config() != Root() || Data() != Root() ||
		Cache() != filepath.Join(Root(), "cache") || State() != filepath.Join(Root(), "state") {
		t.Fatal("not on the single root", Config(), Data(), Cache(), State())
	}
	checkMoved(t)
	if read(t, filepath.Join(Cache(), "runs.json")) != "{}" {
		t.Error("cache record not copied")
	}
	if got, err := Migrate(); err != nil || got != Nothing {
		t.Fatal("second run", got, err)
	}
}

func TestFreshInstall(t *testing.T) {
	testHome(t)
	if Config() != Root() {
		t.Fatal(Config())
	}
	if got, err := Migrate(); err != nil || got != Fresh || !Migrated() {
		t.Fatal(got, err)
	}
}

func TestResolvingWritesNothing(t *testing.T) {
	testHome(t)
	Config()
	Data()
	Cache()
	State()
	if _, err := os.Stat(Root()); !os.IsNotExist(err) {
		t.Fatal("resolving created the root")
	}
}

func TestXDGRedirect(t *testing.T) {
	h := testHome(t)
	oldInstall(t)
	// Spelling out the default is not a redirect.
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(h, ".config"))
	if _, ok := redirected(configKind); ok {
		t.Fatal("the default location counted as a redirect")
	}
	elsewhere := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", elsewhere)
	if Config() != filepath.Join(elsewhere, appDir) {
		t.Fatal(Config())
	}
	if got, err := Migrate(); err != nil || got != Nothing || Migrated() {
		t.Fatal(got, err)
	}
}

func TestConcurrentStarts(t *testing.T) {
	testHome(t)
	oldInstall(t)
	var wg sync.WaitGroup
	results := make(chan Outcome, 6)
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := Migrate()
			if err != nil {
				t.Error(err)
			}
			results <- got
		}()
	}
	wg.Wait()
	close(results)
	moved := 0
	for r := range results {
		if r == Moved {
			moved++
		}
	}
	if moved != 1 {
		t.Fatalf("%d starts migrated, want 1", moved)
	}
	checkMoved(t)
	if left, _ := filepath.Glob(filepath.Join(Root(), "*.before-migration-*")); len(left) != 0 {
		t.Error("migrated twice:", left)
	}
}

func TestDiskFullSwitchesNothing(t *testing.T) {
	testHome(t)
	oldInstall(t)
	full := errors.New("no space left on device")
	copyContent = func(w io.Writer, _ io.Reader) (int64, error) {
		_, _ = w.Write([]byte("half"))
		return 4, full
	}
	t.Cleanup(func() { copyContent = io.Copy })
	if _, err := Migrate(); !errors.Is(err, full) {
		t.Fatal(err)
	}
	if Migrated() || Config() != legacy(configKind) {
		t.Fatal("switched after a failed copy")
	}
	for name := range oldFiles {
		if _, err := os.Stat(filepath.Join(Root(), name)); !os.IsNotExist(err) {
			t.Error("a partial copy was published:", name)
		}
	}
	copyContent = io.Copy
	if _, err := Migrate(); err != nil {
		t.Fatal(err)
	}
	checkMoved(t)
}

func TestInterrupted(t *testing.T) {
	for _, at := range []string{
		"database", "staged", "published " + appDir + ".db", "published gemini-oauth.json", "marker",
	} {
		t.Run(at, func(t *testing.T) {
			testHome(t)
			oldInstall(t)
			killed := errors.New("killed")
			checkpoint = func(s string) error {
				if s == at {
					return killed
				}
				return nil
			}
			t.Cleanup(func() { checkpoint = func(string) error { return nil } })
			if _, err := Migrate(); !errors.Is(err, killed) {
				t.Fatal(err)
			}
			if Migrated() || Config() != legacy(configKind) {
				t.Fatal("switched after an interruption")
			}
			checkpoint = func(string) error { return nil }
			if got, err := Migrate(); err != nil || got != Moved {
				t.Fatal(got, err)
			}
			checkMoved(t)
		})
	}
}

func TestTwoDifferentDatabasesAreBothKept(t *testing.T) {
	testHome(t)
	oldInstall(t)
	openWithSessions(t, filepath.Join(Root(), appDir+".db"), "other").Close()
	if _, err := Migrate(); err != nil {
		t.Fatal(err)
	}
	checkMoved(t)
	kept, _ := filepath.Glob(filepath.Join(Root(), appDir+".db.before-migration-*"))
	for _, path := range kept {
		if !strings.HasSuffix(path, "-wal") && !strings.HasSuffix(path, "-shm") && idsIn(t, path)["other"] {
			return
		}
	}
	t.Fatal("the other database was lost:", kept)
}

func TestDamagedDatabaseSwitchesNothing(t *testing.T) {
	testHome(t)
	write(t, filepath.Join(legacy(dataKind), appDir+".db"), sqliteMagic+strings.Repeat("junk", 2000))
	if _, err := Migrate(); err == nil {
		t.Fatal("a damaged database was accepted")
	}
	if Migrated() || Data() != legacy(dataKind) {
		t.Fatal("switched")
	}
}
