package tui

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWTFragmentCarriesFont(t *testing.T) {
	dir := t.TempDir()
	wrote, err := writeWTFragment(dir, `C:\x\gorilla.exe`, "Cascadia Mono", 22)
	if err != nil || !wrote {
		t.Fatalf("wrote=%v err=%v", wrote, err)
	}
	if wrote, _ := writeWTFragment(dir, `C:\x\gorilla.exe`, "Cascadia Mono", 22); wrote {
		t.Error("rewrote an unchanged fragment")
	}
	if wrote, _ := writeWTFragment(dir, `C:\x\gorilla.exe`, "Cascadia Mono", 24); !wrote {
		t.Error("did not update on a new size")
	}
	var f struct {
		Profiles []struct {
			Name    string
			AA      string `json:"antialiasingMode"`
			Intense string `json:"intenseTextStyle"`
			Font    struct {
				Face   string
				Size   int
				Weight string
			}
		}
	}
	if err := json.Unmarshal(wtFragmentJSON("g", "Cascadia Mono", 22), &f); err != nil {
		t.Fatal(err)
	}
	p := f.Profiles[0]
	if p.AA != "cleartype" || p.Intense != "bright" {
		t.Errorf("text not crisp: %+v", p)
	}
	if !strings.Contains(p.Name, "Gorilla") || p.Font.Face != "Cascadia Mono" || p.Font.Size != 22 || p.Font.Weight != "normal" {
		t.Errorf("bad profile %+v", p)
	}
}
