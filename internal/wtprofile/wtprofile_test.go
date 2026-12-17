package wtprofile

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWTFragmentCarriesFont(t *testing.T) {
	dir := t.TempDir()
	wrote, err := Write(dir, `C:\x\gorilla.exe`, "Cascadia Mono", 22)
	if err != nil || !wrote {
		t.Fatalf("wrote=%v err=%v", wrote, err)
	}
	if wrote, _ := Write(dir, `C:\x\gorilla.exe`, "Cascadia Mono", 22); wrote {
		t.Error("rewrote an unchanged fragment")
	}
	if wrote, _ := Write(dir, `C:\x\gorilla.exe`, "Cascadia Mono", 24); !wrote {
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
	if err := json.Unmarshal(FragmentJSON("g", "Cascadia Mono", 22), &f); err != nil {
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

func TestOldFontSizeFragmentIsRewritten(t *testing.T) {
	dir := t.TempDir()
	if _, err := Write(dir, `C:\x\gorilla.exe`, "Cascadia Mono", 22); err != nil {
		t.Fatal(err)
	}
	wrote, err := Write(dir, `C:\x\gorilla.exe`, "Cascadia Mono", DefaultSize)
	if err != nil || !wrote {
		t.Fatalf("a fragment with size 22 must be rewritten: wrote=%v err=%v", wrote, err)
	}
	if DefaultSize != 20 {
		t.Fatalf("DefaultSize = %d, want 20", DefaultSize)
	}
}

func TestWrongProfileHint(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	if h := WrongProfileHint(env(map[string]string{"WT_SESSION": "x", "WT_PROFILE_ID": "{61c54bbd-c2c6-5271-96e7-009a87ff44bf}"})); !strings.Contains(h, "another font profile") || !strings.Contains(h, "21-point") {
		t.Errorf("no hint for a foreign profile: %q", h)
	}
	for name, m := range map[string]map[string]string{
		"our profile": {"WT_SESSION": "x", "WT_PROFILE_ID": "{6F1A9C52-3D7E-4B0A-9A55-6F0C6A7E4D21}"},
		"not in WT":   {"WT_PROFILE_ID": "{other}"},
		"id not set":  {"WT_SESSION": "x"},
	} {
		if h := WrongProfileHint(env(m)); h != "" {
			t.Errorf("%s: unexpected hint %q", name, h)
		}
	}
}

// The Windows Terminal tab and taskbar button show the program's own icon:
// the profile's icon is the exe, whose resource carries the icon.
func TestWTProfileIconIsTheExe(t *testing.T) {
	exe := `C:\x\gorilla.exe`
	var f struct {
		Profiles []struct {
			Icon        string `json:"icon"`
			Commandline string `json:"commandline"`
		}
	}
	if err := json.Unmarshal(FragmentJSON(exe, "Cascadia Mono", 21), &f); err != nil || len(f.Profiles) != 1 {
		t.Fatalf("fragment: %v", err)
	}
	if f.Profiles[0].Icon != exe || !strings.Contains(f.Profiles[0].Commandline, exe) {
		t.Fatalf("icon %q, commandline %q", f.Profiles[0].Icon, f.Profiles[0].Commandline)
	}
}

// P54: the installer's Windows Terminal profile uses 20 points (one less than 21).
func TestProfileJSONFontSizeIsTwenty(t *testing.T) {
	var f struct {
		Profiles []struct {
			Font struct {
				Size int `json:"size"`
			} `json:"font"`
		} `json:"profiles"`
	}
	if err := json.Unmarshal(FragmentJSON(`C:\x\gorilla.exe`, "Cascadia Mono", DefaultSize), &f); err != nil || len(f.Profiles) != 1 {
		t.Fatalf("bad profile json: %v", err)
	}
	if got := f.Profiles[0].Font.Size; got != 20 {
		t.Fatalf("profile font size = %d, want 20", got)
	}
}
