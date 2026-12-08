package page

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/opencode-ai/opencode/internal/app"
	"github.com/opencode-ai/opencode/internal/commands"
	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/agent"
	"github.com/opencode-ai/opencode/internal/tui/components/chat"
	"github.com/opencode-ai/opencode/internal/tui/components/dialog"
)

type stubIdleAgent struct {
	agent.Service
}

func (stubIdleAgent) IsSessionBusy(string) bool { return false }
func (stubIdleAgent) IsBusy() bool              { return false }

func newTestChatPage(t *testing.T) *chatPage {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	if _, err := config.Load(dir, false); err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	a := &app.App{CoderAgent: stubIdleAgent{}}
	m := NewChatPage(a)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	return m.(*chatPage)
}

// sendKeyAndPump sends one key to chatPage and drains any immediate synchronous
// completion/command messages back into chatPage, skipping timer cmds such as
// cursor.BlinkCmd that sleep for 530ms.
func sendKeyAndPump(p *chatPage, km tea.KeyMsg) []tea.Msg {
	var emitted []tea.Msg
	runFast := func(cmd tea.Cmd) (tea.Msg, bool) {
		if cmd == nil {
			return nil, false
		}
		ch := make(chan tea.Msg, 1)
		go func() { ch <- cmd() }()
		select {
		case m := <-ch:
			return m, m != nil
		case <-time.After(25 * time.Millisecond):
			return nil, false
		}
	}
	var drain func(cmd tea.Cmd, depth int)
	drain = func(cmd tea.Cmd, depth int) {
		if cmd == nil || depth > 4 {
			return
		}
		msg, ok := runFast(cmd)
		if !ok {
			return
		}
		if batch, ok := msg.(tea.BatchMsg); ok {
			for _, sub := range batch {
				drain(sub, depth+1)
			}
			return
		}
		emitted = append(emitted, msg)
		switch msg.(type) {
		case dialog.CompletionSelectedMsg, dialog.CompletionDialogCloseMsg, chat.EditorHeightMsg:
			u, next := p.Update(msg)
			*p = *(u.(*chatPage))
			drain(next, depth+1)
		}
	}
	u, cmd := p.Update(km)
	*p = *(u.(*chatPage))
	drain(cmd, 0)
	return emitted
}

func typeString(p *chatPage, s string) []tea.Msg {
	var all []tea.Msg
	for _, r := range s {
		all = append(all, sendKeyAndPump(p, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})...)
	}
	return all
}

// TestOrder16_Part4_7_EveryCommandInRegistryReachableViaSlashCompletion types
// "/" + command name into the real chatPage, verifies it appears in View(),
// and presses Enter to either start it or fill it and wait for arguments.
func TestOrder16_Part4_7_EveryCommandInRegistryReachableViaSlashCompletion(t *testing.T) {
	for _, c := range commands.All {
		c := c
		t.Run(c.Name, func(t *testing.T) {
			p := newTestChatPage(t)
			typeString(p, "/"+c.Name)
			if !p.showCompletionDialog {
				t.Fatalf("/%s: completion popup did not open", c.Name)
			}
			view := ansi.Strip(p.completionDialog.View())
			if !strings.Contains(view, "/"+c.Name) {
				t.Fatalf("/%s: completion view missing command:\n%s", c.Name, view)
			}
			emitted := sendKeyAndPump(p, tea.KeyMsg{Type: tea.KeyEnter})
			if c.RequiresArgs() {
				for _, m := range emitted {
					if sc, ok := m.(chat.SlashCommandMsg); ok {
						t.Errorf("/%s requires args but Enter executed SlashCommandMsg%+v immediately", c.Name, sc)
					}
				}
				if got := p.editorValue(); !strings.HasPrefix(got, "/"+c.Name+" ") {
					t.Errorf("/%s requires args: editor value = %q, want prefix %q", c.Name, got, "/"+c.Name+" ")
				}
			} else {
				found := false
				for _, m := range emitted {
					if sc, ok := m.(chat.SlashCommandMsg); ok && sc.Name == c.Name {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("/%s (no required args): Enter did not emit SlashCommandMsg{Name:%q}; emitted=%#v, editor=%q",
						c.Name, c.Name, emitted, p.editorValue())
				}
			}
		})
	}
}

// TestOrder16_Part4_2_To_4_6_FilterKeysArgsDisabledAndNonInterference tests:
//  - 4.2: /quota finds /usage (summary search) and /modl finds /model (typo)
//  - 4.3: Tab fills without running; Esc closes and leaves text; Backspace over / closes
//  - 4.4: /context and /fullview offer fixed arguments (usage|loadout, on|off)
//  - 4.5: disabled command (/research with helpers=0) stays visible with reason
//  - 4.6: mid-sentence /, pasted /usr/bin, typed /usr/bin never get in the way; @ still works
func TestOrder16_Part4_2_To_4_6_FilterKeysArgsDisabledAndNonInterference(t *testing.T) {
	// 4.2 Summary search: /quota -> /usage.
	p := newTestChatPage(t)
	typeString(p, "/quota")
	if v := ansi.Strip(p.completionDialog.View()); !strings.Contains(v, "/usage") {
		t.Errorf("4.2: /quota did not find /usage in summary search:\n%s", v)
	}

	// 4.2 Typo suggestion: /modl -> /model.
	p = newTestChatPage(t)
	typeString(p, "/modl")
	if v := ansi.Strip(p.completionDialog.View()); !strings.Contains(v, "/model") {
		t.Errorf("4.2: /modl did not suggest /model:\n%s", v)
	}

	// 4.3 Tab fills without running.
	p = newTestChatPage(t)
	typeString(p, "/hel")
	emitted := sendKeyAndPump(p, tea.KeyMsg{Type: tea.KeyTab})
	for _, m := range emitted {
		if _, ok := m.(chat.SlashCommandMsg); ok {
			t.Errorf("4.3: Tab should fill without running, but emitted SlashCommandMsg")
		}
	}
	if !strings.HasPrefix(p.editorValue(), "/help") {
		t.Errorf("4.3: Tab did not fill /help, editor=%q", p.editorValue())
	}

	// 4.3 Esc closes and leaves text; Backspace over / closes.
	p = newTestChatPage(t)
	typeString(p, "/mod")
	sendKeyAndPump(p, tea.KeyMsg{Type: tea.KeyEsc})
	if p.showCompletionDialog {
		t.Errorf("4.3: Esc did not close completion list")
	}
	if p.editorValue() != "/mod" {
		t.Errorf("4.3: Esc altered typed text: got %q, want %q", p.editorValue(), "/mod")
	}

	p = newTestChatPage(t)
	typeString(p, "/")
	if !p.showCompletionDialog {
		t.Fatal("4.1: / did not open completion list")
	}
	sendKeyAndPump(p, tea.KeyMsg{Type: tea.KeyBackspace})
	if p.showCompletionDialog {
		t.Errorf("4.3: Backspace over / did not close completion list")
	}

	// 4.4 Fixed arguments: /context usage|loadout and /fullview on|off.
	p = newTestChatPage(t)
	typeString(p, "/context ")
	if !p.showCompletionDialog {
		t.Fatal("4.4: /context <space> closed completion instead of offering fixed args")
	}
	vCtx := ansi.Strip(p.completionDialog.View())
	if !strings.Contains(vCtx, "/context usage") || !strings.Contains(vCtx, "/context loadout") {
		t.Errorf("4.4: /context <space> missing usage/loadout choices:\n%s", vCtx)
	}

	p = newTestChatPage(t)
	typeString(p, "/fullview ")
	vFv := ansi.Strip(p.completionDialog.View())
	if !strings.Contains(vFv, "/fullview on") || !strings.Contains(vFv, "/fullview off") {
		t.Errorf("4.4: /fullview <space> missing on/off choices:\n%s", vFv)
	}

	// 4.5 Disabled command (/research when helpers=0) is shown muted with reason, not hidden.
	p = newTestChatPage(t)
	typeString(p, "/research")
	vRes := ansi.Strip(p.completionDialog.View())
	if !strings.Contains(vRes, "/research") || !strings.Contains(vRes, "off:") {
		t.Errorf("4.5: disabled /research should stay visible with reason:\n%s", vRes)
	}

	// 4.6 Mid-sentence "/" opens nothing.
	p = newTestChatPage(t)
	typeString(p, "check /usr/bin")
	if p.showCompletionDialog {
		t.Errorf("4.6: mid-sentence / should not open completion dialog")
	}

	// 4.6 Pasted "/usr/bin" opens nothing.
	p = newTestChatPage(t)
	sendKeyAndPump(p, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/usr/bin"), Paste: true})
	if p.showCompletionDialog {
		t.Errorf("4.6: pasted /usr/bin should not open completion dialog")
	}

	// 4.6 Typed "/usr/bin" auto-closes once the second "/" is typed.
	p = newTestChatPage(t)
	typeString(p, "/usr/bin")
	if p.showCompletionDialog {
		t.Errorf("4.6: typing path /usr/bin should close completion dialog")
	}

	// 4.6 "@" still opens file completion.
	p = newTestChatPage(t)
	typeString(p, "@")
	if !p.showCompletionDialog {
		t.Errorf("4.6: @ should still open file completion")
	}
}
