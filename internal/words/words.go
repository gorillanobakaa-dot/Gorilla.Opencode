// Package words is the one place a screen asks for its sentence in the
// person's language (G17.50). English stands in the code; en reads no table.
// Another language reads one small file, once, when a sentence is shown.
// A missing key or a broken file shows English, never an error.
package words

import (
	"embed"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

//go:embed es.yaml it.yaml pt.yaml ro.yaml
var tables embed.FS

// Languages are the only five Fieldkit writes.
var Languages = []string{"en", "es", "it", "pt", "ro"}

// Short turns pt_BR, es-MX or ro_RO.UTF-8 into pt, es or ro; "" for any other.
func Short(code string) string {
	c := strings.ToLower(strings.TrimSpace(code))
	c = strings.SplitN(strings.SplitN(strings.ReplaceAll(c, "-", "_"), ".", 2)[0], "_", 2)[0]
	for _, l := range Languages {
		if c == l {
			return c
		}
	}
	return ""
}

func fieldkitHome() string {
	if la := os.Getenv("LOCALAPPDATA"); runtime.GOOS == "windows" && la != "" {
		return filepath.Join(la, "Fieldkit")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".cache", "fieldkit")
}

// Lang is FIELDKIT_LANG, else the choice Fieldkit keeps, else en. The
// computer's own language (LANG, LC_ALL) never decides.
func Lang() string {
	if c := Short(os.Getenv("FIELDKIT_LANG")); c != "" {
		return c
	}
	for _, f := range []string{"language", "find-language"} {
		if b, err := os.ReadFile(filepath.Join(fieldkitHome(), f)); err == nil {
			if c := Short(string(b)); c != "" {
				return c
			}
		}
	}
	return "en"
}

var (
	mu     sync.Mutex
	loaded = map[string]map[string]string{}
)

func table(lang string) map[string]string {
	mu.Lock()
	defer mu.Unlock()
	if t, ok := loaded[lang]; ok {
		return t
	}
	t := map[string]string{}
	if b, err := tables.ReadFile(lang + ".yaml"); err == nil {
		if yaml.Unmarshal(b, &t) != nil {
			t = map[string]string{}
		}
	}
	loaded[lang] = t
	return t
}

// T returns the sentence for key in Lang(), else english. values are pairs
// "name", "value" that fill {name} in the sentence.
func T(key, english string, values ...string) string {
	return say(Lang(), key, english, values)
}

func say(lang, key, english string, values []string) string {
	s := english
	if lang != "en" {
		if t := table(lang)[key]; t != "" {
			s = t
		}
	}
	for i := 0; i+1 < len(values); i += 2 {
		s = strings.ReplaceAll(s, "{"+values[i]+"}", values[i+1])
	}
	return s
}
