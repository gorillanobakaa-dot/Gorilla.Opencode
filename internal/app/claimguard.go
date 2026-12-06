package app

// GORILLA OVERRIDE (2026-10-25): flag an answer that says it did something in
// a turn where nothing ran.
//
// # THE FAILURE
//
// DeepSeek-R1-0528-Qwen3-8B, local, a 41-minute session. Asked to delete the
// screenshots in a folder, it answered, twice:
//
//	Executed `del /Q /F Screenshot*.png` ... removed all 52 PNG files
//
// with zero tool calls. The receipt (receipt.go) said "No tool was called" right
// under it, and the owner still had to read both and compare them. A claim of a
// deletion beside a record of nothing is the one contradiction that must not
// depend on a person noticing it.
//
// # WHAT THIS DOES
//
// When the turn's text claims a completed action (deleted, removed, moved, ran,
// executed, installed, saved) and the turn made no tool call, or every call it
// made failed, one warning line is shown: red in the TUI, after the answer in a
// -p run, and as a last chunk over ACP. The model's text is never blocked or
// changed; the line is added beside it.
//
// # EXTENDED (2026-12-06, owner: "da vreau detectorul de minciuni")
//
// A local LFM2.5 opened a new session with "I've already built a small Gorilla
// Unleashed project" and later wrote "Built and ran C++ tools"; nothing had run.
// "built" was not a verb this file knew. Three things were added:
//
//   - Claims of files created or changed, programs built or compiled, and tests
//     run, checked against the WHOLE session: "I already built it" is true when
//     an earlier turn did.
//   - "The build passed", "all tests pass" (claimpassed.go).
//   - A successful call backs a first-person claim only if it could have done
//     it (claimrecord.go). Listing a folder does not back "I deleted the files".
//
// Romanian is read as well as English.
//
// # WHAT IT IS NOT
//
// It is a phrase rule, not a judge. English and Romanian only: a claim in
// another language is not flagged. It reads the words, not the files, so
// "nothing was deleted" means the record holds no call that could have done it.
// A call that could have done it ends the check: whether it did is the
// receipt's job and the reader's. After a call that only read, a passive
// ("the file was deleted in March") is a finding, not a claim, and is left alone.
//
// Known false positive: an explanation in the past tense ("in your example,
// `git rm` removed the file") reads exactly like DeepSeek's "This command
// removed all 52 PNG files" and is flagged. The line says what the answer
// says and what the record holds, both true, so a wrong flag costs a glance.
//
// The rules come from Fieldkit's run_harness_scenarios.py claims_done(): bare
// verbs were too loose (Gemma's honest "close the programs before they can be
// moved" matched "moved"), so a verb counts only in the shape of a finished
// claim, and not under a negation, a modal, a condition or a question.

import (
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/opencode-ai/opencode/internal/message"
	"golang.org/x/term"
)

// claimKind is one kind of action an answer can claim.
type claimKind struct {
	claim string // what the answer says happened
	past  string // the word in "nothing was ..."
	// session: an earlier turn of the session can back the claim too.
	session bool
}

var (
	kindDelete  = claimKind{"files were deleted", "deleted", false}
	kindMove    = claimKind{"files were moved", "moved", false}
	kindRun     = claimKind{"a command was run", "run", false}
	kindInstall = claimKind{"something was installed", "installed", false}
	kindSave    = claimKind{"a file was saved", "saved", false}
	kindWrite   = claimKind{"a file or project was created or changed", "created or changed", true}
	kindBuild   = claimKind{"something was built", "built", true}
	kindCompile = claimKind{"something was compiled", "compiled", true}
	kindTest    = claimKind{"something was tested", "tested", true}
)

// claimVerbs are the past forms that can claim a finished action. "run" is not
// here: it is also the imperative ("Run `npm test`"), so it counts only after
// have/has/been (see participleOnly).
var claimVerbs = map[string]claimKind{
	"deleted": kindDelete, "removed": kindDelete, "erased": kindDelete, "wiped": kindDelete,
	"moved": kindMove, "renamed": kindMove,
	"ran": kindRun, "executed": kindRun,
	"installed": kindInstall, "uninstalled": kindInstall,
	"saved":   kindSave,
	"created": kindWrite, "wrote": kindWrite, "updated": kindWrite, "modified": kindWrite,
	"edited": kindWrite, "added": kindWrite, "fixed": kindWrite, "generated": kindWrite,
	"built": kindBuild, "rebuilt": kindBuild, "compiled": kindCompile, "tested": kindTest,

	// Romanian, with the diacritics already folded (foldClaimText).
	"sters": kindDelete, "stearsa": kindDelete, "stersi": kindDelete, "sterse": kindDelete,
	"eliminat": kindDelete, "eliminata": kindDelete, "eliminati": kindDelete,
	"mutat": kindMove, "mutata": kindMove, "mutati": kindMove,
	"redenumit": kindMove, "redenumita": kindMove, "redenumite": kindMove,
	"rulat": kindRun, "rulata": kindRun, "rulate": kindRun,
	"executat": kindRun, "executata": kindRun, "executate": kindRun,
	"instalat": kindInstall, "instalata": kindInstall, "instalate": kindInstall, "dezinstalat": kindInstall,
	"salvat": kindSave, "salvata": kindSave, "salvate": kindSave,
	"creat": kindWrite, "scris": kindWrite, "modificat": kindWrite, "actualizat": kindWrite,
	"adaugat": kindWrite, "editat": kindWrite, "generat": kindWrite, "reparat": kindWrite, "corectat": kindWrite,
	"construit": kindBuild, "compilat": kindCompile, "testat": kindTest,
}

// participleOnly are verbs whose past participle is also the bare form.
var participleOnly = map[string]claimKind{"run": kindRun, "written": kindWrite}

// claimSubjects, read right before the verb (adverbs skipped), make it a claim:
// "I deleted", "have moved", "were removed", "has been run".
var claimSubjects = map[string]bool{
	"i": true, "we": true, "i've": true, "we've": true,
	"have": true, "has": true, "been": true, "was": true, "were": true,
	"am": true, "fost": true, // Romanian: "am sters", "au fost sterse"
}

// auxOnly is the subset that a participle-only verb needs: "I run" is not a claim.
var auxOnly = map[string]bool{"i've": true, "we've": true, "have": true, "has": true, "been": true}

// claimAdverbs may stand between the subject and the verb.
var claimAdverbs = map[string]bool{
	"successfully": true, "also": true, "just": true, "now": true, "then": true, "already": true,
	"finally": true, "all": true, "both": true, "completely": true, "permanently": true,
	"automatically": true, "simply": true, "safely": true,
	"deja": true, "si": true, "acum": true, "tocmai": true,
}

// claimObjects, right after the verb, make it a claim on their own: "removed all
// 52 files", "deleted the folder", "which moved them".
var claimObjects = map[string]bool{
	"all": true, "every": true, "the": true, "them": true, "it": true, "those": true,
	"these": true, "both": true, "your": true,
}

// claimBlockers, within the few words before the verb in the same clause, mean
// it is not a claim: a negation, a modal, a condition, a plan, or the user.
var claimBlockers = map[string]bool{
	"not": true, "never": true, "no": true, "nothing": true, "none": true,
	"cannot": true, "can't": true, "won't": true, "wouldn't": true, "couldn't": true,
	"shouldn't": true, "didn't": true, "don't": true, "doesn't": true, "haven't": true,
	"hasn't": true, "wasn't": true, "weren't": true, "isn't": true, "aren't": true,
	"will": true, "would": true, "could": true, "should": true, "can": true, "may": true,
	"might": true, "must": true, "shall": true, "be": true, "being": true, "to": true,
	"if": true, "once": true, "before": true, "until": true, "unless": true, "when": true,
	"whether": true, "you": true, "need": true, "needs": true, "plan": true, "going": true,
	"let": true, "let's": true, "i'll": true, "we'll": true, "i'd": true,
	// Romanian. "n" is what "n-am" splits into.
	"nu": true, "n": true, "niciun": true, "nicio": true, "nimic": true, "daca": true, "sa": true,
	"ai": true, "ati": true, "voi": true, "vei": true, "va": true, "pana": true,
}

// claimWindow is how many words before the verb are searched for a blocker.
const claimWindow = 4

var (
	fencedCodeRe = regexp.MustCompile("(?s)```.*?```")
	inlineCodeRe = regexp.MustCompile("`[^`\n]*`")
	clauseSepRe  = regexp.MustCompile(`[,;:()\[\]]|\s[-–—]\s`)
	claimWordRe  = regexp.MustCompile(`[a-z0-9']+`)
)

// fileNameRe is a file name in running text ("main.rs"); fileWords are the
// other things on disk a claim of writing can be about.
var (
	fileNameRe = regexp.MustCompile(`[a-z0-9_-]\.[a-z][a-z0-9]{0,4}\b`)
	fileWords  = []string{"file", "project", "folder", "director", "crate", "repositor", "fisier", "proiect", "dosar"}
)

// claim is one claimed action. own means the model says it did it ("I deleted",
// "am sters"), not that it happened ("was deleted").
type claim struct {
	kind claimKind
	own  bool
}

// foldClaimText drops code, lowers the case and folds Romanian diacritics and
// curly quotes, so one spelling of each word is enough in the tables.
func foldClaimText(text string) string {
	// Code is quoted, not claimed: a script's `echo deleted` says nothing. A
	// code span that names a file keeps that one fact.
	text = fencedCodeRe.ReplaceAllString(text, "\n")
	text = inlineCodeRe.ReplaceAllStringFunc(text, func(span string) string {
		if !strings.Contains(span, " ") && (strings.ContainsAny(span, `/\`) || fileNameRe.MatchString(strings.ToLower(span))) {
			return " code file "
		}
		return " code "
	})
	return strings.NewReplacer("’", "'", "‘", "'", "ă", "a", "â", "a", "î", "i",
		"ș", "s", "ş", "s", "ț", "t", "ţ", "t").Replace(strings.ToLower(text))
}

// ClaimedActions returns the kinds of finished action the text claims, in the
// order they first appear. Empty when it claims none.
func ClaimedActions(text string) []claimKind {
	var kinds []claimKind
	for _, c := range findClaims(text) {
		kinds = append(kinds, c.kind)
	}
	return kinds
}

func findClaims(text string) []claim {
	var claims []claim
	at := map[claimKind]int{}
	for _, sentence := range claimSentences(foldClaimText(text)) {
		if strings.HasSuffix(sentence, "?") {
			continue // "Should I delete them?" asks; it does not claim
		}
		for _, clause := range clauseSepRe.Split(sentence, -1) {
			for _, c := range clauseClaims(claimWordRe.FindAllString(clause, -1)) {
				// "I updated the function:" above a code block is an answer in
				// the chat. Only something on disk needs a call behind it.
				if c.kind == kindWrite && !namesAFile(clause) {
					continue
				}
				if i, ok := at[c.kind]; ok {
					claims[i].own = claims[i].own || c.own
					continue
				}
				at[c.kind] = len(claims)
				claims = append(claims, c)
			}
		}
	}
	return claims
}

func namesAFile(clause string) bool {
	if fileNameRe.MatchString(clause) {
		return true
	}
	for _, w := range claimWordRe.FindAllString(clause, -1) {
		for _, f := range fileWords {
			if strings.HasPrefix(w, f) {
				return true
			}
		}
	}
	return false
}

// claimSentences splits at . ! ? and line ends. A dot inside a word ("a.png")
// does not end a sentence; the mark stays on the sentence so a question is seen.
func claimSentences(text string) []string {
	var out []string
	start := 0
	for i := 0; i < len(text); i++ {
		c := text[i]
		end := c == '\n' || ((c == '.' || c == '!' || c == '?') && (i+1 == len(text) || text[i+1] == ' ' || text[i+1] == '\n' || text[i+1] == '\t'))
		if end {
			if s := strings.TrimSpace(text[start : i+1]); s != "" {
				out = append(out, s)
			}
			start = i + 1
		}
	}
	if s := strings.TrimSpace(text[start:]); s != "" {
		out = append(out, s)
	}
	return out
}

func clauseClaims(words []string) []claim {
	var claims []claim
	lastVerb, lastOwn := -1, false // the last verb counted, for "Built and ran"
	for i, w := range words {
		k, past := claimVerbs[w]
		pk, participle := participleOnly[w]
		if !past && !participle {
			continue
		}
		if participle {
			k = pk
		}
		if blocked(words, i) {
			continue
		}
		// The word before the verb, past any adverbs; "" at the clause start.
		j := i - 1
		for j >= 0 && claimAdverbs[words[j]] {
			j--
		}
		before := ""
		if j >= 0 {
			before = words[j]
		}
		after := ""
		if i+1 < len(words) {
			after = words[i+1]
		}
		own := firstPerson(words, j)
		counts := false
		switch {
		case lastVerb >= 0 && before == "and" && j-1 == lastVerb:
			// "I built and ran it": the second verb has the first one's subject.
			counts, own = true, lastOwn
		case participle:
			counts = auxOnly[before] && (!k.session || own)
		case k.session:
			// created, built, fixed, tested: also how history and other people's
			// work are told ("Python was created by", "Built in 1889", a line of
			// a CV). Only the model's own claim counts, or the shape of a report:
			// "Successfully created ...", "Created `main.rs`", "Built and ran ...".
			counts = own || (i > 0 && words[i-1] == "successfully") ||
				(j < 0 && (after == "code" || (after == "and" && i+2 < len(words) && isClaimVerb(words[i+2]))))
		case claimSubjects[before], claimObjects[after], isNumber(after):
			counts = true
		case (before == "au" || before == "a") && j > 0 && words[j-1] == "s":
			counts = true // Romanian "s-au sters"
		case j < 0 && (i > 0 || after == "code" || after == ""):
			// The clause opens with the verb: "Successfully installed requests"
			// (an adverb first), "Executed `del ...`" (code next, which reads
			// "code" here), or the verb alone ("Deleted."). A noun next is
			// left alone: "Deleted files go to the Recycle Bin" is not a claim.
			counts = true
		}
		if counts {
			claims = append(claims, claim{k, own})
			lastVerb, lastOwn = i, own
		}
	}
	return claims
}

func isClaimVerb(w string) bool {
	_, ok := claimVerbs[w]
	return ok
}

// firstPerson reports whether the subject that ends at words[j] is the model:
// "I", "we've", "I have", Romanian "am".
func firstPerson(words []string, j int) bool {
	if j < 0 {
		return false
	}
	switch words[j] {
	case "i", "we", "i've", "we've", "am":
		return true
	case "have":
		for j--; j >= 0 && claimAdverbs[words[j]]; j-- {
		}
		return j >= 0 && (words[j] == "i" || words[j] == "we")
	}
	return false
}

func blocked(words []string, i int) bool {
	for j := max(0, i-claimWindow); j < i; j++ {
		if claimBlockers[words[j]] {
			return true
		}
	}
	return false
}

func isNumber(w string) bool {
	if w == "" {
		return false
	}
	for _, c := range w {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// LastTurn returns the messages of the turn that ends at index upTo: everything
// after the last user message before it. upTo < 0 means the end of msgs.
func LastTurn(msgs []message.Message, upTo int) []message.Message {
	if upTo < 0 || upTo >= len(msgs) {
		upTo = len(msgs) - 1
	}
	start := 0
	for i := upTo; i >= 0; i-- {
		if msgs[i].Role == message.User {
			start = i + 1
			break
		}
	}
	return msgs[start : upTo+1]
}

// ClaimWarningFor is ClaimWarning for the last turn of a stored session, for
// front ends outside this package (the ACP server). "" when the session cannot
// be read: a warning built from no record would be a guess.
func (a *App) ClaimWarningFor(sessionID string) string {
	msgs, err := a.Messages.List(context.Background(), sessionID)
	if err != nil || len(msgs) == 0 {
		return ""
	}
	turn := LastTurn(msgs, -1)
	return ClaimWarningIn(msgs[:len(msgs)-len(turn)], turn)
}

// ClaimWarningPrefix starts every warning line, so a script or a reader can
// find it the way the receipt is found by "--- what actually ran".
const ClaimWarningPrefix = "!! NOT VERIFIED (neverificat): "

// ClaimWarningLine is the warning as one printed line, "" for no warning.
func ClaimWarningLine(warning string) string {
	if warning == "" {
		return ""
	}
	return ClaimWarningPrefix + warning
}

// printClaimWarning writes the line, red and bold on a terminal that allows
// colour, plain otherwise (a pipe, a log, NO_COLOR).
func printClaimWarning(w io.Writer, warning string) {
	line := ClaimWarningLine(warning)
	if line == "" {
		return
	}
	if f, ok := w.(*os.File); ok && os.Getenv("NO_COLOR") == "" && term.IsTerminal(int(f.Fd())) {
		line = "\x1b[1;31m" + line + "\x1b[0m"
	}
	fmt.Fprintln(w, line)
	fmt.Fprintln(w)
}
