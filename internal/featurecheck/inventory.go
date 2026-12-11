package featurecheck

// Stage B1.4 (P53 action plan): the checklist finds the features by itself.
// Every kind of feature (commands, keys, AI tools, built-in programs,
// settings, hook events) is read out of the code with the patterns in
// rules.yaml, and each one must appear on the screen it belongs to. A feature
// kept off a screen on purpose needs a written reason in rules.yaml.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type invSource struct {
	Glob    string `yaml:"glob"`
	Pattern string `yaml:"pattern"`
}

type invScreen struct {
	Surface string `yaml:"surface"`
	Glob    string `yaml:"glob"`
	Pattern string `yaml:"pattern"`
}

type invLeftOut struct {
	Name   string `yaml:"name"`
	Reason string `yaml:"reason"`
}

type invKind struct {
	Kind    string       `yaml:"kind"`
	Find    []invSource  `yaml:"find"`
	ShownOn []invScreen  `yaml:"shown_on"`
	LeftOut []invLeftOut `yaml:"left_out"`
}

// Seen says whether one screen shows an item.
type Seen struct {
	Surface string
	OK      bool
}

// Item is one feature found in the code, with every screen it must be on.
type Item struct {
	Kind    string
	Name    string
	Source  string // the file it was found in
	Seen    []Seen
	LeftOut string // the written reason, when it is kept off on purpose
}

// Line is the item as one line of the B1.3 list: a result, the kind, the
// name and each screen.
func (it Item) Line() string {
	result := "OK"
	var on []string
	for _, s := range it.Seen {
		mark := "yes"
		if !s.OK {
			mark = "MISSING"
			if it.LeftOut == "" {
				result = "MISSING"
			}
		}
		on = append(on, s.Surface+": "+mark)
	}
	if it.LeftOut != "" {
		result = "LEFT OUT"
		on = append(on, "reason: "+it.LeftOut)
	}
	return fmt.Sprintf("%-8s %-16s %-24s %s", result, it.Kind, it.Name, strings.Join(on, "; "))
}

// Inventory reads every kind of feature in the source tree at root and checks
// each against its screens, with the rules compiled into the program.
func Inventory(root string) ([]Item, []Finding, error) {
	return inventoryWith(root, rulesYAML)
}

func inventoryWith(root string, rulesText []byte) ([]Item, []Finding, error) {
	var r struct {
		Inventory []invKind `yaml:"inventory"`
	}
	if err := yaml.Unmarshal(rulesText, &r); err != nil {
		return nil, nil, err
	}
	if len(r.Inventory) == 0 {
		return nil, nil, fmt.Errorf("rules.yaml has no inventory")
	}
	var items []Item
	var out []Finding
	for _, k := range r.Inventory {
		ki, kf, err := inventoryKind(root, k)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", k.Kind, err)
		}
		items = append(items, ki...)
		out = append(out, kf...)
	}
	return items, out, nil
}

func inventoryKind(root string, k invKind) ([]Item, []Finding, error) {
	var out []Finding
	where := map[string]string{}
	for _, src := range k.Find {
		re, err := regexp.Compile(src.Pattern)
		if err != nil {
			return nil, nil, err
		}
		if re.NumSubexp() < 1 {
			return nil, nil, fmt.Errorf("find pattern %q has no group for the name", src.Pattern)
		}
		for _, f := range globFiles(root, src.Glob) {
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			for _, m := range re.FindAllStringSubmatch(string(b), -1) {
				if name := strings.TrimSpace(m[1]); name != "" {
					if _, ok := where[name]; !ok {
						where[name] = rel(root, f)
					}
				}
			}
		}
	}
	if len(where) == 0 {
		out = append(out, Finding{k.Kind, findGlobs(k), "nothing-found",
			"no " + k.Kind + " found: the code moved or the find pattern in rules.yaml is old"})
	}
	screens := make([]string, len(k.ShownOn))
	for i, s := range k.ShownOn {
		var text []string
		for _, f := range globFiles(root, s.Glob) {
			if b, err := os.ReadFile(f); err == nil {
				text = append(text, string(b))
			}
		}
		if len(text) == 0 {
			out = append(out, Finding{s.Surface, s.Glob, "no-screen", "the file this screen is drawn from is not there"})
		}
		screens[i] = strings.Join(text, "\n")
	}
	reasons := map[string]string{}
	for _, lo := range k.LeftOut {
		if strings.TrimSpace(lo.Reason) == "" {
			out = append(out, Finding{k.Kind, "rules.yaml", "no-reason", lo.Name + " is left out without a written reason"})
		}
		reasons[lo.Name] = strings.TrimSpace(lo.Reason)
		if _, ok := where[lo.Name]; !ok {
			out = append(out, Finding{k.Kind, "rules.yaml", "stale-left-out",
				lo.Name + " is left out on purpose but the code no longer has it: remove the line"})
		}
	}
	names := make([]string, 0, len(where))
	for n := range where {
		names = append(names, n)
	}
	sort.Strings(names)
	items := make([]Item, 0, len(names))
	for _, n := range names {
		it := Item{Kind: k.Kind, Name: n, Source: where[n], LeftOut: reasons[n]}
		for i, s := range k.ShownOn {
			pattern := strings.ReplaceAll(s.Pattern, "{name}", regexp.QuoteMeta(n))
			re, err := regexp.Compile(pattern)
			if err != nil {
				return nil, nil, err
			}
			ok := re.MatchString(screens[i])
			it.Seen = append(it.Seen, Seen{s.Surface, ok})
			if !ok && it.LeftOut == "" && screens[i] != "" {
				out = append(out, Finding{s.Surface, it.Source, "not-shown",
					k.Kind + " " + n + " is not on " + s.Surface + " (or give a reason under left_out in rules.yaml)"})
			}
		}
		items = append(items, it)
	}
	return items, out, nil
}

// globFiles is filepath.Glob without test files: a test may name a feature
// that the program does not have.
func globFiles(root, glob string) []string {
	files, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(glob)))
	var out []string
	for _, f := range files {
		if !strings.HasSuffix(f, "_test.go") {
			out = append(out, f)
		}
	}
	return out
}

func findGlobs(k invKind) string {
	var g []string
	for _, s := range k.Find {
		g = append(g, s.Glob)
	}
	return strings.Join(g, ", ")
}
