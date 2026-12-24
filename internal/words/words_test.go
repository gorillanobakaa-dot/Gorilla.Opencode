package words

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

var blank = regexp.MustCompile(`\{[a-z_]+\}`)

func blanks(s string) []string {
	b := blank.FindAllString(s, -1)
	sort.Strings(b)
	return b
}

func load(t *testing.T, lang string) map[string]string {
	t.Helper()
	b, err := tables.ReadFile(lang + ".yaml")
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	if err := yaml.Unmarshal(b, &m); err != nil {
		t.Fatalf("%s: %v", lang, err)
	}
	return m
}

func TestExactlyFiveLanguages(t *testing.T) {
	files, _ := fs.Glob(tables, "*.yaml")
	if len(files) != 4 {
		t.Fatalf("want es it pt ro, got %v", files)
	}
	dir, _ := os.ReadDir(".")
	for _, e := range dir {
		if strings.HasSuffix(e.Name(), ".yaml") && !strings.Contains("es.yaml it.yaml pt.yaml ro.yaml", e.Name()) {
			t.Errorf("a sixth language on disk: %s", e.Name())
		}
	}
}

func TestSameKeysAndBlanksInEveryLanguage(t *testing.T) {
	ref := load(t, "ro")
	for _, lang := range []string{"es", "it", "pt"} {
		m := load(t, lang)
		for k, v := range ref {
			w, ok := m[k]
			if !ok {
				t.Errorf("%s lacks %s", lang, k)
			} else if !reflect.DeepEqual(blanks(v), blanks(w)) {
				t.Errorf("%s %s: blanks %v differ from ro %v", lang, k, blanks(w), blanks(v))
			}
		}
		for k := range m {
			if _, ok := ref[k]; !ok {
				t.Errorf("%s has %s, ro does not", lang, k)
			}
		}
	}
}

// Every words.T("key", "english"...) in the code has its key in the tables,
// with the blanks of the English sentence.
func TestEveryKeyInCodeIsInTheTables(t *testing.T) {
	call := regexp.MustCompile(`words\.T\("([a-z_.0-9]+)", "((?:[^"\\]|\\.)*)"`)
	ro := load(t, "ro")
	seen := 0
	filepath.WalkDir("..", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		b, _ := os.ReadFile(p)
		for _, m := range call.FindAllStringSubmatch(string(b), -1) {
			seen++
			w, ok := ro[m[1]]
			if !ok {
				t.Errorf("%s: key %s is in no table", p, m[1])
			} else if !reflect.DeepEqual(blanks(m[2]), blanks(w)) {
				t.Errorf("%s: key %s: blanks of the English %v, of the table %v", p, m[1], blanks(m[2]), blanks(w))
			}
		}
		return nil
	})
	if seen == 0 {
		t.Fatal("found no words.T call: the scan is broken")
	}
}

func TestLangFollowsTheChoiceOnly(t *testing.T) {
	home := t.TempDir()
	t.Setenv("LC_ALL", "ro_RO.UTF-8")
	t.Setenv("LANG", "ro_RO.UTF-8")
	t.Setenv("LOCALAPPDATA", home)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("FIELDKIT_LANG", "")
	if Lang() != "en" {
		t.Fatalf("the computer's language decided: %s", Lang())
	}
	t.Setenv("FIELDKIT_LANG", "pt_BR")
	if Lang() != "pt" {
		t.Fatalf("pt_BR should be pt, got %s", Lang())
	}
	t.Setenv("FIELDKIT_LANG", "fr")
	if Lang() != "en" {
		t.Fatalf("a sixth language was accepted: %s", Lang())
	}
	t.Setenv("FIELDKIT_LANG", "")
	dir := fieldkitHome()
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "language"), []byte("it\n"), 0o644)
	if Lang() != "it" {
		t.Fatalf("the saved choice was not read: %s", Lang())
	}
}

func TestSayFallsBackToEnglish(t *testing.T) {
	if got := say("en", "prov.title", "Hello {n}", []string{"n", "1"}); got != "Hello 1" {
		t.Fatal(got)
	}
	if got := say("ro", "no.such.key", "Hello", nil); got != "Hello" {
		t.Fatal(got)
	}
	if got := say("xx", "prov.title", "Hello", nil); got != "Hello" {
		t.Fatal(got)
	}
	if got := say("ro", "ws.title", "Hello", nil); got == "Hello" {
		t.Fatal("ro table not read")
	}
	if got := say("ro", "ws.answer", "x", []string{"dir", "/a"}); got != "folder: /a" {
		t.Fatal(got)
	}
}
