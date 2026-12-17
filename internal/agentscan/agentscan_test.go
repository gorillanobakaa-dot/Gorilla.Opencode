package agentscan

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fakeProbe(home string, onPath ...string) Probe {
	return Probe{
		Home: home, Stat: os.Stat,
		LookPath: func(n string) (string, error) {
			for _, o := range onPath {
				if o == n {
					return "/bin/" + n, nil
				}
			}
			return "", errors.New("no")
		},
	}
}

func TestScanFindsProgramAndFolder(t *testing.T) {
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, ".kiro"), 0o755)
	pr, err := Scan(fakeProbe(home, "codex"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Found{}
	for _, f := range pr.Present {
		got[f.ID] = f
	}
	if got["codex"].Path == "" || got["kiro"].Dir == "" || len(got) != 2 {
		t.Fatalf("unexpected profile: %+v", pr.Present)
	}
}

func TestKnownListIsData(t *testing.T) {
	k, err := Known()
	if err != nil || len(k) < 10 {
		t.Fatalf("known=%d err=%v", len(k), err)
	}
}

func TestLoadSavesOnceThenReuses(t *testing.T) {
	home := t.TempDir()
	file := filepath.Join(t.TempDir(), "p.json")
	a, _ := Load(file, false, fakeProbe(home, "claude"), time.Now())
	b, _ := Load(file, false, fakeProbe(home), time.Now())
	if len(a.Present) != 1 || len(b.Present) != 1 {
		t.Fatalf("second load must reuse the saved profile: %d %d", len(a.Present), len(b.Present))
	}
	c, _ := Load(file, true, fakeProbe(home), time.Now())
	if len(c.Present) != 0 {
		t.Fatal("refresh must rescan")
	}
}

func TestAgentListIsYAMLAndComplete(t *testing.T) {
	a, err := Known()
	if err != nil || len(a) < 10 {
		t.Fatalf("known: %v %d", err, len(a))
	}
	for _, x := range a {
		if x.ID == "" || x.Name == "" || (len(x.Exes) == 0 && len(x.Dirs) == 0) || x.Login == "" {
			t.Errorf("agent incomplete: %+v", x)
		}
	}
}
