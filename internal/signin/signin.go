// Package signin builds the free-account sign-in screen (G14.67): it lists
// the coding agents found by agentscan (G14.68) and, for each, the two
// commands that move it to a free account. English by default; other
// languages are chosen by number and live in languages.json, so adding one
// is data, not code.
package signin

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/opencode-ai/opencode/internal/agentscan"
)

//go:embed languages.json
var languagesJSON []byte

// Words is one language's text.
type Words struct {
	Name, Title, None, Step, Out, In, NoLogout, Pick string
}

type rawWords struct {
	Name     string `json:"name"`
	Title    string `json:"title"`
	None     string `json:"none"`
	Step     string `json:"step"`
	Out      string `json:"out"`
	In       string `json:"in"`
	NoLogout string `json:"nologout"`
	Pick     string `json:"pick"`
}

// Languages returns the languages by number; "1" is English.
func Languages() (map[string]Words, error) {
	var raw map[string]rawWords
	if err := json.Unmarshal(languagesJSON, &raw); err != nil {
		return nil, err
	}
	out := map[string]Words{}
	for k, r := range raw {
		out[k] = Words(r)
	}
	return out, nil
}

// Menu lists the languages as "1 English, 2 Română, ...".
func Menu() string {
	l, _ := Languages()
	var parts []string
	for i := 1; i <= len(l); i++ {
		parts = append(parts, fmt.Sprintf("%d %s", i, l[fmt.Sprint(i)].Name))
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
