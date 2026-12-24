// Package signin builds the free-account sign-in screen (G14.67): it lists
// the coding agents found by agentscan (G14.68) and, for each, the two
// commands that move it to a free account. English by default; other
// languages are chosen by number and live in locales/N.yaml, so adding one
// is data, not code.
package signin

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/opencode-ai/opencode/internal/agentscan"
	"github.com/opencode-ai/opencode/internal/words"
)

//go:embed locales/*.yaml
var localeFS embed.FS

// Words is one language's text.
type Words struct {
	Name, Title, None, Step, Out, In, NoLogout, Pick string
}

// Languages returns the languages by number; "1" is English. Each file
// locales/N.yaml holds numbered entries: 1 name, 2 title, 3 none, 4 step,
// 5 out, 6 in, 7 nologout, 8 pick.
func Languages() (map[string]Words, error) {
	files, err := fs.Glob(localeFS, "locales/*.yaml")
	if err != nil {
		return nil, err
	}
	out := map[string]Words{}
	for _, f := range files {
		b, err := localeFS.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var e map[int]string
		if err := yaml.Unmarshal(b, &e); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		n := strings.TrimSuffix(path.Base(f), ".yaml")
		out[n] = Words{e[1], e[2], e[3], e[4], e[5], e[6], e[7], e[8]}
	}
	return out, nil
}

// menu is the five languages Fieldkit writes, by file number. 4 (French) and
// 5 (German) stay on disk but are not offered.
var menu = []string{"1", "2", "3", "6", "7"}

// Default is the number of the language the person chose in Fieldkit, else "1".
func Default() string {
	return map[string]string{"en": "1", "ro": "2", "es": "3", "it": "6", "pt": "7"}[words.Lang()]
}

// Menu lists the languages as "1 English, 2 Română, ...".
func Menu() string {
	l, _ := Languages()
	var parts []string
	for _, n := range menu {
		parts = append(parts, fmt.Sprintf("%s %s", n, l[n].Name))
	}
	return strings.Join(parts, ", ")
}

// Render builds the screen text. An unknown number falls back to English.
func Render(pr agentscan.Profile, lang string) string {
	all, _ := Languages()
	w, ok := all[lang]
	if !ok {
		w = all["1"]
	}
	var b strings.Builder
	b.WriteString(w.Title + "\n\n")
	if len(pr.Present) == 0 {
		b.WriteString(w.None + "\n")
		return b.String()
	}
	for i, f := range pr.Present {
		fmt.Fprintf(&b, "%d) %s\n", i+1, f.Name)
		b.WriteString("   " + w.Step + "\n")
		if f.Logout != "" {
			fmt.Fprintf(&b, "   %s: %s\n", w.Out, f.Logout)
		} else {
			fmt.Fprintf(&b, "   %s\n", w.NoLogout)
		}
		fmt.Fprintf(&b, "   %s: %s\n", w.In, f.Login)
	}
	return b.String()
}

// Pick returns the agent for a 1-based number, or false.
func Pick(pr agentscan.Profile, n int) (agentscan.Found, bool) {
	if n < 1 || n > len(pr.Present) {
		return agentscan.Found{}, false
	}
	return pr.Present[n-1], true
}
