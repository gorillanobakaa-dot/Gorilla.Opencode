package completions

import (
	"fmt"
	"strings"

	"github.com/opencode-ai/opencode/internal/commands"
	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/tui/components/dialog"
)

// SlashCommandCompletionProvider supplies completions for `/` slash commands
// directly from commands.All (and user custom commands if any), with fixed
// argument completion, typo fallback via commands.Suggest, and muted display
// for switched-off commands (Order 16 Part 4).
type SlashCommandCompletionProvider struct {
	customCommands func() []dialog.Command
}

func NewSlashCommandCompletionProvider() dialog.CompletionProvider {
	return &SlashCommandCompletionProvider{
		customCommands: func() []dialog.Command {
			cmds, _ := dialog.LoadCustomCommands()
			return cmds
		},
	}
}

func (p *SlashCommandCompletionProvider) GetId() string {
	return "slash-commands"
}

func (p *SlashCommandCompletionProvider) GetEntry() dialog.CompletionItemI {
	return dialog.NewCompletionItem(dialog.CompletionItem{
		Title: "Commands",
		Value: "/",
	})
}

func (p *SlashCommandCompletionProvider) GetChildEntries(query string) ([]dialog.CompletionItemI, error) {
	// If query contains a space, offer fixed arguments for the named command (4.4).
	if idx := strings.IndexByte(query, ' '); idx >= 0 {
		cmdWord := strings.ToLower(strings.TrimSpace(query[:idx]))
		argPrefix := strings.ToLower(strings.TrimSpace(query[idx+1:]))
		// Only offer fixed argument choices when typing the first argument token.
		if strings.Contains(argPrefix, " ") {
			return nil, nil
		}
		cmd := commands.ByName(cmdWord)
		if cmd == nil || len(cmd.ArgChoices) == 0 {
			return nil, nil
		}
		var out []dialog.CompletionItemI
		for _, ch := range cmd.ArgChoices {
			if argPrefix == "" || strings.HasPrefix(strings.ToLower(ch), argPrefix) {
				fullVal := "/" + cmd.Name + " " + ch
				out = append(out, dialog.NewCompletionItem(dialog.CompletionItem{
					Title:          fmt.Sprintf("%-24s  %s", fullVal, cmd.Summary),
					Value:          fullVal,
					ExecuteOnEnter: true,
				}))
			}
		}
		return out, nil
	}

	// If query contains another slash (e.g. a path like "/usr/bin"), do not
	// interfere with normal path input (4.6).
	if strings.Contains(query, "/") {
		return nil, nil
	}

	q := strings.ToLower(strings.TrimSpace(query))

	// Build candidate list from commands.All + any user custom commands.
	type entry struct {
		cmd          commands.Command
		custom       bool
		disabled     bool
		disableWhy   string
	}
	var all []entry
	for _, c := range commands.All {
		dis, why := commandDisabledReason(c.Name)
		all = append(all, entry{cmd: c, disabled: dis, disableWhy: why})
	}
	if p.customCommands != nil {
		for _, cc := range p.customCommands() {
			name := strings.TrimPrefix(strings.TrimSpace(cc.ID), "/")
			if name == "" {
				continue
			}
			all = append(all, entry{
				cmd: commands.Command{
					Name:    name,
					Summary: cc.Description,
				},
				custom: true,
			})
		}
	}

	var ordered []entry
	seen := map[string]bool{}
	add := func(e entry) {
		k := strings.ToLower(e.cmd.Name)
		if seen[k] {
			return
		}
		seen[k] = true
		ordered = append(ordered, e)
	}

	if q == "" {
		for _, e := range all {
			add(e)
		}
	} else {
		// Tier 0: Exact command name match first (so /help picks /help before /helpers, /mode before /model).
		for _, e := range all {
			if strings.ToLower(e.cmd.Name) == q {
				add(e)
			}
		}
		// Tier 1: Name starts with q.
		for _, e := range all {
			if strings.HasPrefix(strings.ToLower(e.cmd.Name), q) {
				add(e)
			}
		}
		// Tier 2: Any alias starts with q.
		for _, e := range all {
			for _, a := range e.cmd.Aliases {
				if strings.HasPrefix(strings.ToLower(a), q) {
					add(e)
					break
				}
			}
		}
		// Tier 3: Name or alias contains q.
		for _, e := range all {
			if strings.Contains(strings.ToLower(e.cmd.Name), q) {
				add(e)
				continue
			}
			for _, a := range e.cmd.Aliases {
				if strings.Contains(strings.ToLower(a), q) {
					add(e)
					break
				}
			}
		}
		// Tier 4: Words of Summary or Detail contain q (e.g. /quota -> /usage).
		for _, e := range all {
			if containsWordSubstring(e.cmd.Summary, q) || containsWordSubstring(e.cmd.Detail, q) {
				add(e)
			}
		}
		// Tier 5: Typo fallback via commands.Suggest (edit distance).
		if len(ordered) == 0 {
			for _, sug := range commands.Suggest(q, 8) {
				if c := commands.ByName(sug); c != nil {
					dis, why := commandDisabledReason(c.Name)
					add(entry{cmd: *c, disabled: dis, disableWhy: why})
				}
			}
		}
	}

	items := make([]dialog.CompletionItemI, 0, len(ordered))
	for _, e := range ordered {
		label := "/" + e.cmd.Name
		if e.cmd.Args != "" {
			label += " " + e.cmd.Args
		}
		summary := e.cmd.Summary
		if e.disabled && e.disableWhy != "" {
			summary = fmt.Sprintf("(off: %s) %s", e.disableWhy, summary)
		}
		needsArgs := e.cmd.RequiresArgs()
		val := "/" + e.cmd.Name
		if needsArgs {
			val += " "
		}
		items = append(items, dialog.NewCompletionItem(dialog.CompletionItem{
			Title:          fmt.Sprintf("%-26s %s", label, summary),
			Value:          val,
			Muted:          e.disabled,
			NeedsArgs:      needsArgs,
			ExecuteOnEnter: !needsArgs,
		}))
	}
	return items, nil
}

func containsWordSubstring(text, q string) bool {
	if text == "" || q == "" {
		return false
	}
	return strings.Contains(strings.ToLower(text), q)
}

func commandDisabledReason(name string) (bool, string) {
	switch name {
	case "research":
		if config.MaxSubAgents() == config.SubAgentsNuclear {
			return true, "helpers set to 0 in /context"
		}
		if !config.LoadoutEnabled("tool.research") {
			return true, "switched off in /context"
		}
	case "osint":
		if config.MaxSubAgents() == config.SubAgentsNuclear {
			return true, "helpers set to 0 in /context"
		}
		if !config.LoadoutEnabled(config.DossierComponentID) {
			return true, "switched off in /context"
		}
	case "review":
		if !config.LoadoutEnabled("tool.review") {
			return true, "switched off in /context"
		}
	case "peers", "message":
		if !config.LoadoutEnabled(config.PeersComponentID) {
			return true, "switched off in /context"
		}
	}
	return false, ""
}
