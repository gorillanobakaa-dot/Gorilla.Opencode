package helppages

// GORILLA (G6.3): the pages behind /fieldkit. Built from what the caller
// measured, so plain mode and tests can use them without a screen.

import (
	"strconv"
	"strings"
)

// FieldkitInstall is where Fieldkit comes from.
const FieldkitInstall = "https://github.com/gorillanobakaa-dot/Gorilla.Fieldkit/releases"

// FieldkitHome is the first page: what it is, whether it is here, its areas.
func FieldkitHome(installed bool, areas []string, tools int) Page {
	b := &builder{}
	b.p("Fieldkit is a set of ready-made, checked commands for files, the computer, networks, " +
		"builds and GitHub. It runs on this computer and needs no model.")
	b.blank()
	if installed {
		b.p("Installed: yes.")
	} else {
		b.p("Installed: no. Get it from:")
		b.code(FieldkitInstall)
	}
	b.blank()
	b.h("Search")
	b.code("/fieldkit slow computer", "/fieldkit help size", "/fieldkit run TOOL")
	b.n("run only runs tools that change nothing.")
	if len(areas) > 0 {
		b.blank()
		b.h("Areas")
		for _, a := range areas {
			b.p("- " + a)
		}
	}
	if tools > 0 {
		b.blank()
		b.p(strconv.Itoa(tools) + " tools have a card here.")
	}
	return Page{Name: "fieldkit", Title: "Fieldkit", Lines: b.lines}
}

// FieldkitText shows the output of a search, a manual page or a run.
func FieldkitText(title, text string) Page {
	b := &builder{}
	for _, l := range strings.Split(strings.ReplaceAll(strings.TrimRight(text, "\r\n"), "\r\n", "\n"), "\n") {
		b.p(l)
	}
	return Page{Name: "fieldkit", Title: title, Lines: b.lines}
}
