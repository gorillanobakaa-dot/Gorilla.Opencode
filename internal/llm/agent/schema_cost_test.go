package agent

// GORILLA OVERRIDE (2026-08-23): count the tool-schema cost, do not infer it.
//
// docs/WHAT-A-CURIOUS-USER-COSTS.md attributed ~4,994 tokens per turn to tool
// schemas, honestly labelled "[inference] ... by subtraction, not by direct
// count". It was arrived at by measuring a 10K baseline, subtracting the system
// prompt and the injected CLAUDE.md, and calling the remainder schemas.
//
// Counted directly on 2026-08-23, with default settings: the default-ON tool
// schemas are 8,462 tokens, not ~4,994. The inference was 41% low, and the
// figure was about to be used to decide which tools ship switched off.
//
// The subtraction was not careless. It is that a baseline measured on ONE
// machine carries that machine's loadout, and the owner's has bash, edit,
// review, diagnostics and the sub-agent tool switched off. Subtracting from
// somebody's configured total tells you about their configuration, not about
// the default a new user actually pays.
//
// Every per-tool number was already being measured (calibrate.go marshals the
// real schema and divides by 4), so the direct count needed no new machinery,
// only the decision to add the rows up. That is the lesson worth keeping: the
// measurement existed and an inference was published beside it.
//
// The /4 is a byte-count approximation, not a tokeniser, and the loadout screen
// says so. The BYTES are exact; only the conversion is approximate, and it is
// applied to every row equally, so comparisons between rows are sound.

import (
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
)

// Measured 2026-09-02 with default settings, `go test` on a clean config.
// (Was 8462 on 2026-08-23. +734 of the rise is tool.patch_port, added that
// day; the remaining ~440 is descriptions that grew since without anyone
// re-measuring -- tool.review alone drifted from a recorded 475 to 759.
// Which is the whole point of this test.)
// BASE PROMPT 1791 -> 2037 on 2026-09-03, deliberately, +246 tokens (+13.7%).
// Two separate additions, and both cost more than the estimate written before
// measuring, which is why the estimate is not what gets recorded here:
//
//	+161  four memory/conduct lines (read before denying, tag the source,
//	      calibrate to the evidence, pressure does not change facts). The
//	      written proposal estimated ~120. Out by 34%.
//	+ 84  two always-on verification lines: a pipeline's exit status is the
//	      LAST command's, and never stub past a missing file. Both name a bug
//	      this codebase has shipped, so they are not gated.
//
// A third block, five scope-restraint lines, is gated behind prompt.restraint
// and ships OFF, so it is NOT in this figure. It measures 212 tokens against a
// hand-typed 150 -- out by 41%, caught by this test on the first run.
//
// BASE PROMPT 2037 -> 2250 on 2026-09-03, +213 tokens. prompt.restraint was
// switched from default OFF to default ON, so its five scope-restraint lines
// now ride every turn. The row records 212 as its measured cost and the base
// prompt moved by 213; the one-token difference is rounding in two independent
// len/4 divisions, not a discrepancy worth chasing.
//
// This is the number to watch if the change is reverted: it must come back to
// 2037 exactly, and if it does not, something else moved at the same time.
//
// These are here to make a silent drift loud, not because the exact values are
// sacred: a new tool or a reworded description SHOULD move them, and then this
// test tells you by how much instead of letting it pass unremarked.
const (
	// Re-measured 2026-10-06 (v0.1.143): the find, research, review, bash and
	// web_search descriptions all grew with the audit fixes.
	// Re-measured 2026-10-21: 10,204. The usage tool is 96 of the +257; the
	// rest is description growth between v0.1.143 and v0.1.149 that stayed
	// inside the band. The usage tool earns its 96: without it one question
	// about cost took a model 30 tool calls.
	// Re-measured 2026-10-21 (forensics toolkit, phase 1): 10,562. +358 is
	// binary_inspect (180) and archive (178), default ON; see
	// docs/FORENSICS-TOOLKIT.dual-track.md for why ON. A machine whose own
	// loadout.json switches tool_search on reads 287 more here (10,849): that
	// row is default OFF, and the band absorbs it.
	// 2026-10-22: 10,610. +48 is the full=true switch on both forensics tools (24 each): a person or
	// a large model can lift the caps that keep a small local model's results short.
	// 2026-10-22 (night run, job 2): 10,621. +11 is binary_inspect naming part=exports and saying the
	// summary now carries PE version info and signer names, unverified (204 -> 215).
	// 2026-10-27 (windows-capabilities job 02): 10,671, measured on Windows (10,713 there before).
	// bash 1,594 -> 1,552: console and input (Windows-only parameters, ConPTY) were paid for by
	// cutting the generic execution/output/return steps of its description to one line.
	// 2026-10-27 (windows-capabilities job 05): 11,141. +470 is the files tool (copy/mirror/move with
	// robocopy, attributes, bulk rename, info, list, delete to the Recycle Bin), default ON and never
	// deferred; trimmed from 516. One schema for eight actions.
	// 2026-10-27 (windows-capabilities job 06): 11,143. +2: files gained action=howto (the on-demand
	// how-to cards) and bash names its PowerShell edition. The prompt grew instead (the tool table and
	// the startup probe, ~+518 a turn on prompt.env); see docs/WHAT-A-CURIOUS-USER-COSTS.md.
	// 2026-10-27 (windows-capabilities job 09): 11,454, measured on Windows. +291 is the read-only
	// windows tool (registry, services, event log, tasks, CIM), default ON and registered ONLY on
	// Windows (0 elsewhere, so Linux and macOS read ~11,163 here); the other ~20 is job 07's files and
	// find wording. One call replaces several PowerShell round trips, each with a permission prompt.
	// 2026-10-27 (v0.1.156): 11,614 on Windows. +160 is the files tool (tool.files now reads 657):
	// action=archive (zip/7z/tar.xz, level, password, dest outside the folder) and list details=true, and
	// a description that says info/details cover owner, created, ACL, streams and Mark of the Web. GPT-6-Luna
	// answered "list all your files and their attributes" with flags only and hand-wrote a .NET zip.
	// 2026-12-14 (G2.5 plain text): 11,083 on Windows, 10,295 on Linux (CI run on c814d374).
	measuredDefaultToolSchemaTokens = 11083
	// Linux CI run 40535301006 on 07e7e88: 10,947 without the windows tool (not ~11,163 as guessed above).
	measuredDefaultToolSchemaTokensElsewhere = 10295 // +~160 expected from v0.1.156 files; inside the band, re-read from CI
	// Order 16 Part 2.2: basePromptTokens is ONLY what no /context switch can
	// remove. Every section of BaseCoderPrompt is now a switchable
	// prompt.section.* row (previously counted twice: once in base=933 and once
	// across the prompt.section.* rows), so the unswitchable base is 0.
	measuredBasePromptTokens = 0
	// The band is generous on purpose. It is a tripwire for "somebody added a
	// tool with a 900-token description and nobody noticed", not a lock.
	schemaDriftAllowance = 500
)

// schemaCosts sums the calibrated per-component costs by category.
func schemaCosts(t *testing.T) (toolsOn, toolsAll, promptOn int, rows []struct {
	ID   string
	Tok  int
	On   bool
	Name string
}) {
	t.Helper()
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("Load: %v", err)
	}
	// nil deps: every tool's schema is static, so it can be measured without a
	// database, an LSP client or a permission service. calibrate_test.go relies
	// on the same property.
	CalibrateLoadout(nil, nil, nil, nil, nil)

	for _, c := range config.LoadoutComponents {
		// Per-server LSP rows come from the user's config and have no schema.
		if strings.HasPrefix(c.ID, "lsp.") {
			continue
		}
		tk := config.ComponentTokens(c)
		on := config.LoadoutEnabled(c.ID)
		rows = append(rows, struct {
			ID   string
			Tok  int
			On   bool
			Name string
		}{c.ID, tk, on, c.Name})

		switch {
		case strings.HasPrefix(c.ID, "tool."):
			toolsAll += tk
			if on {
				toolsOn += tk
			}
		case strings.HasPrefix(c.ID, "prompt.") && on:
			promptOn += tk
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Tok > rows[j].Tok })
	return toolsOn, toolsAll, promptOn, rows
}

// TestDefaultToolSchemaCostIsCounted is the measurement, kept runnable. It
// prints the full breakdown so the number in the docs can always be regenerated
// rather than trusted:
//
//	go test ./internal/llm/agent/ -run TestDefaultToolSchemaCost -v
func TestDefaultToolSchemaCostIsCounted(t *testing.T) {
	toolsOn, toolsAll, promptOn, rows := schemaCosts(t)
	base := config.LoadoutBaseTokens()

	t.Logf("%-24s %-4s %7s  %s", "ID", "ON", "TOKENS", "NAME")
	for _, r := range rows {
		flag := "off"
		if r.On {
			flag = "ON"
		}
		t.Logf("%-24s %-4s %7d  %s", r.ID, flag, r.Tok, r.Name)
	}
	t.Logf("")
	t.Logf("base system prompt          %7d", base)
	t.Logf("tool schemas, default ON    %7d", toolsOn)
	t.Logf("tool schemas, every row     %7d", toolsAll)
	t.Logf("prompt blocks, default ON   %7d", promptOn)
	// NOT LoadoutActiveTokens()+base. That function ALREADY opens with
	// `total := basePromptTokens`, so adding the base again double-counts it.
	// Documented at loadout.go:938 since 2026-08-14, and walked into anyway.
	t.Logf("per-turn total (no CLAUDE.md) %5d", config.LoadoutActiveTokens())

	recorded := measuredDefaultToolSchemaTokens
	if runtime.GOOS != "windows" {
		recorded = measuredDefaultToolSchemaTokensElsewhere
	}
	if d := toolsOn - recorded; d > schemaDriftAllowance || d < -schemaDriftAllowance {
		t.Errorf("default tool schemas are %d tokens, recorded as %d (drift %+d).\n"+
			"  Every turn pays this, so a jump here is a recurring bill on someone\n"+
			"  else's metered connection. If the change is intended, update the\n"+
			"  constant AND docs/WHAT-A-CURIOUS-USER-COSTS.md, which quotes it.",
			toolsOn, recorded, d)
	}
	if d := base - measuredBasePromptTokens; d > 200 || d < -200 {
		t.Errorf("base prompt is %d tokens, recorded as %d (drift %+d)", base, measuredBasePromptTokens, d)
	}
}

// The headline finding, pinned as a relationship rather than a number: tool
// schemas dominate the per-turn cost. If this ever stops being true the
// progressive-disclosure work is aimed at the wrong thing and should be
// re-argued, not quietly continued.
func TestToolSchemasAreTheLargestPerTurnLineItem(t *testing.T) {
	toolsOn, _, promptOn, _ := schemaCosts(t)
	base := config.LoadoutBaseTokens()

	if toolsOn <= base {
		t.Errorf("tool schemas (%d) no longer exceed the base prompt (%d); the case for "+
			"progressive disclosure rests on them being the dominant line item", toolsOn, base)
	}
	total := toolsOn + base + promptOn
	if share := float64(toolsOn) / float64(total); share < 0.5 {
		t.Errorf("tool schemas are %.0f%% of the per-turn load (%d of %d); "+
			"recorded as the majority", share*100, toolsOn, total)
	}
}

// No single tool may quietly become enormous. tool.find is the largest at 1,322
// and it earns it: it replaced glob, grep and ls, which together cost ~1,485.
// Anything materially past that is a regression worth arguing about rather than
// absorbing.
func TestNoSingleToolSchemaRunsAway(t *testing.T) {
	_, _, _, rows := schemaCosts(t)
	const cap = 1600
	for _, r := range rows {
		if !strings.HasPrefix(r.ID, "tool.") || !r.On {
			continue
		}
		if r.Tok > cap {
			t.Errorf("%s costs %d tokens on EVERY turn, over the %d cap.\n"+
				"  find is the largest at 1,322 and justifies it by replacing three tools\n"+
				"  that cost ~1,485 between them. A new row above this needs the same\n"+
				"  argument, in a comment, or a shorter description.", r.ID, r.Tok, cap)
		}
	}
}

// TestLowBandwidthPresetSavingIsMeasured reports what the preset really saves,
// with calibration applied. internal/config cannot do this itself: calibration
// lives here, and config cannot import agent.
//
// Recorded 2026-08-23, after tool.review was added to the preset (it had been
// missing since the tool landed on 2026-08-18):
//
//	default   10,383 tokens per turn
//	low-bw     5,918 tokens per turn   saves 4,465, 43%
//
// 759 of that saving is tool.review alone, which was riding every turn on a
// satellite link until this was counted.
func TestLowBandwidthPresetSavingIsMeasured(t *testing.T) {
	if _, err := config.Load(t.TempDir(), false); err != nil {
		t.Fatalf("Load: %v", err)
	}
	CalibrateLoadout(nil, nil, nil, nil, nil)

	// LoadoutActiveTokens() ALREADY includes the base prompt (loadout.go:395).
	// Adding LoadoutBaseTokens() on top is the double-count fixed on 2026-08-14
	// and repeated here on 2026-08-23. See the warning at loadout.go:938.
	//
	// GORILLA FIX (2026-09-02): measure the CEILING, and reset first.
	//
	// This used to read LoadoutActiveTokens, which now means "what is sent up
	// front" rather than "everything enabled". With deferred loading on, that
	// already excludes review, fetch, websearch and the rest -- the very
	// components the preset then switches off -- so their saving was counted
	// zero and the preset appeared to have collapsed from 43% to 19%.
	//
	// The two mechanisms are orthogonal: the preset removes COMPONENTS, and
	// deferral withholds SCHEMAS of components that are still enabled. Measure
	// the preset against the full enabled set and it is not confounded by
	// whichever way deferral happens to be switched. The reset also stops this
	// depending on what another test in this package left behind.
	config.ResetLoadout()
	_, before := config.LoadoutTokenRange()
	config.ApplyLowBandwidthLoadout()
	_, after := config.LoadoutTokenRange()

	saved := before - after
	pct := float64(saved) / float64(before) * 100
	t.Logf("per-turn, calibrated: default %d -> low-bw %d (saves %d, %.0f%%)", before, after, saved, pct)

	if saved <= 0 {
		t.Fatalf("the low-bandwidth preset saved nothing: %d -> %d", before, after)
	}
	// A preset that saves a rounding error is not worth a keystroke. This is a
	// floor, not a target: it should be easy to clear and loud if it collapses.
	if pct < 25 {
		t.Errorf("the low-bandwidth preset saves only %.0f%% (%d of %d tokens). "+
			"It exists for metered and satellite links; if it has drifted this low, "+
			"something default-ON is missing from lowBandwidthOff.", pct, saved, before)
	}
}
