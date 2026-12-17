package fieldkit

// GORILLA (G14.41): a manual page per command, in the FreeBSD man(1) shape
// (NAME, SYNOPSIS, WHERE TO RUN, DESCRIPTION, SAFETY, ERRORS), made from the
// embedded catalogue alone: offline, no model, no fieldkit on the machine. A
// small model or a person gets the same short page; nothing is written by hand
// per command.

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ErrNoManPage means the catalogue names nothing by that name.
var ErrNoManPage = errors.New("no manual entry")

type commandEntry struct {
	Command string `json:"command"`
	Title   string `json:"title"`
}

func manKey(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimPrefix(s, "fk ")
	s = strings.TrimPrefix(s, "fieldkit ")
	return strings.Join(strings.Fields(s), " ")
}

// Man returns the manual page for a tool id ("academic-accessed") or a command
// ("fieldkit accept list", "fk accept list"): the folder to run in, the exact
// command, what it changes and what to do when it fails.
func Man(name string) (string, error) {
	key := manKey(name)
	if key == "" {
		return "", ErrNoManPage
	}
	var c struct {
		catalogueFile
		Commands []commandEntry `json:"commands"`
	}
	if err := json.Unmarshal(catalogueJSON, &c); err != nil {
		return "", fmt.Errorf("catalogue.json: %w", err)
	}
	for i := range c.Tools {
		t := &c.Tools[i]
		if strings.ToLower(t.ID) == key {
			return toolPage(t), nil
		}
	}
	for _, cm := range c.Commands {
		if manKey(cm.Command) == key {
			return commandPage(cm), nil
		}
	}
	return "", fmt.Errorf("%w for %q: try /fieldkit WORDS to search", ErrNoManPage, name)
}

func toolPage(t *Tool) string {
	var b strings.Builder
	syn := "fieldkit run " + t.ID
	var inputs []string
	for _, in := range t.Inputs {
		n := strings.ToUpper(in.Name)
		if in.Required {
			syn += " " + n
			inputs = append(inputs, "  "+n+"  required")
		} else {
			syn += " [" + n + "]"
			inputs = append(inputs, "  "+n+"  optional")
		}
	}
	fmt.Fprintf(&b, "NAME\n  %s - %s\n\nSYNOPSIS\n  %s\n\n", t.ID, t.Title, syn)
	b.WriteString("WHERE TO RUN\n  Any folder. Give full paths for files and folders.\n\n")
	if len(inputs) > 0 {
		b.WriteString("INPUTS\n" + strings.Join(inputs, "\n") + "\n\n")
	}
	cost := t.Cost
	if cost == "" {
		cost = "quick"
	}
	fmt.Fprintf(&b, "DESCRIPTION\n  Group: %s. Trust: %s. Cost: %s.\n\n", t.Harness, t.Trust, cost)
	fmt.Fprintf(&b, "SAFETY\n  %s.", t.Safety)
	if t.Online {
		b.WriteString(" This tool goes off the machine (network).")
	} else {
		b.WriteString(" It stays on this machine.")
	}
	b.WriteString("\n\nERRORS\n  If it fails, read the last line it printed, fix that one thing and run the same command again.\n  Still stuck: fieldkit man " + t.ID + "\n")
	return b.String()
}

func commandPage(cm commandEntry) string {
	cmd := strings.TrimSpace(cm.Command)
	return fmt.Sprintf("NAME\n  %s - %s\n\nSYNOPSIS\n  %s [--help]\n\nWHERE TO RUN\n  Any folder.\n\nERRORS\n  If it fails, read the last line it printed, fix that one thing and run it again.\n  Full page on a machine with Fieldkit: fieldkit man %s\n",
		cmd, cm.Title, cmd, strings.TrimPrefix(cmd, "fieldkit "))
}
