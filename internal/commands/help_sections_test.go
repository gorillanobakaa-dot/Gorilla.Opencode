package commands

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestEveryKeyBindingHasHelpText enforces Stage B1.1:
//  1. Every key.NewBinding in the core TUI files (tui.go, page/chat.go,
//     components/chat/editor.go, components/chat/list.go) must declare
//     key.WithHelp(key, desc) so no shortcut is undocumented.
//  2. Every binding's help key must appear in commands.Keys so /help's "Keys"
//     group stays in sync with the real bindings.
func TestEveryKeyBindingHasHelpText(t *testing.T) {
	files := []string{
		filepath.Join("..", "tui", "tui.go"),
		filepath.Join("..", "tui", "page", "chat.go"),
		filepath.Join("..", "tui", "components", "chat", "editor.go"),
		filepath.Join("..", "tui", "components", "chat", "list.go"),
	}

	documented := map[string]bool{}
	for _, k := range Keys {
		if strings.TrimSpace(k.Label) == "" || strings.TrimSpace(k.Summary) == "" || strings.TrimSpace(k.Detail) == "" {
			t.Errorf("Keys entry %q must have non-empty Label, Summary and Detail", k.Label)
		}
		for _, bk := range k.BindingKeys {
			documented[strings.ToLower(strings.TrimSpace(bk))] = true
		}
	}

	fset := token.NewFileSet()
	found := 0
	declared := map[string]bool{}
	for _, rel := range files {
		af, err := parser.ParseFile(fset, rel, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", rel, err)
		}
		ast.Inspect(af, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "NewBinding" {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok || pkg.Name != "key" {
				return true
			}
			found++
			pos := fset.Position(call.Pos())
			var helpKey, helpDesc string
			hasHelp := false
			for _, arg := range call.Args {
				sub, ok := arg.(*ast.CallExpr)
				if !ok {
					continue
				}
				ssel, ok := sub.Fun.(*ast.SelectorExpr)
				if !ok || ssel.Sel.Name != "WithHelp" || len(sub.Args) < 2 {
					continue
				}
				hasHelp = true
				if lit, ok := sub.Args[0].(*ast.BasicLit); ok {
					helpKey, _ = strconv.Unquote(lit.Value)
				}
				if lit, ok := sub.Args[1].(*ast.BasicLit); ok {
					helpDesc, _ = strconv.Unquote(lit.Value)
				}
			}
			if !hasHelp {
				t.Errorf("%s:%d: key.NewBinding has no key.WithHelp(key, desc)", rel, pos.Line)
				return true
			}
			hk := strings.ToLower(strings.TrimSpace(helpKey))
			hd := strings.TrimSpace(helpDesc)
			if hk == "" || hd == "" {
				t.Errorf("%s:%d: key.WithHelp has empty key or description: %q / %q", rel, pos.Line, helpKey, helpDesc)
				return true
			}
			declared[hk] = true
			if !documented[hk] {
				t.Errorf("%s:%d: key binding %q (%s) is not listed in commands.Keys (/help Keys group)", rel, pos.Line, helpKey, helpDesc)
			}
			return true
		})
	}
	if found < 15 {
		t.Fatalf("expected at least 15 core key bindings, parsed only %d", found)
	}

	// Reverse direction (Order 16b): /help must NEVER promise a key that no
	// real key.NewBinding in the core TUI files actually declares.
	for _, k := range Keys {
		if len(k.BindingKeys) == 0 {
			t.Errorf("commands.Keys entry %q has no BindingKeys", k.Label)
			continue
		}
		matched := false
		for _, bk := range k.BindingKeys {
			if declared[strings.ToLower(strings.TrimSpace(bk))] {
				matched = true
				break
			}
		}
		if !matched {
			t.Errorf("commands.Keys entry %q (%v) is advertised in /help but no real key.NewBinding in core TUI files handles it", k.Label, k.BindingKeys)
		}
	}
}

// TestEveryAutomaticBehaviorHasHelpLineAndSetting enforces Stage B1.2:
//  1. Every entry in AutomaticBehaviors has non-empty Label, Setting, Summary
//     and Detail.
//  2. Core automatic settings in config.go / extras.go are each named in
//     AutomaticBehaviors so adding an automatic behavior without a /help line
//     fails the test.
func TestEveryAutomaticBehaviorHasHelpLineAndSetting(t *testing.T) {
	if len(AutomaticBehaviors) == 0 {
		t.Fatal("AutomaticBehaviors is empty")
	}
	var allSettings strings.Builder
	for _, b := range AutomaticBehaviors {
		if strings.TrimSpace(b.Label) == "" || strings.TrimSpace(b.Setting) == "" ||
			strings.TrimSpace(b.Summary) == "" || strings.TrimSpace(b.Detail) == "" {
			t.Errorf("AutomaticBehaviors entry %q must have non-empty Label, Setting, Summary and Detail", b.Label)
		}
		allSettings.WriteString(b.Setting)
		allSettings.WriteByte('\n')
	}
	hay := allSettings.String()

	requiredSettings := []string{
		"autoCompact",
		"fullView",
		"alternateScreen",
		"contextPaths",
		"costWarnUSD",
		"extras-reasoning-show",
		"extras-toolcalls-show",
		"extras-timestamps-show",
		"preferredLocalModels",
	}
	for _, s := range requiredSettings {
		if !strings.Contains(hay, s) {
			t.Errorf("automatic behavior setting %q is missing from commands.AutomaticBehaviors (/help 'Happens by itself')", s)
		}
	}
}
