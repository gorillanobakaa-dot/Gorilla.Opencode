package app

// GORILLA OVERRIDE (2026-12-06): "the build passed" and "all tests pass" are
// claims too. This file finds them in the text; claimrecord.go checks them
// against the last build or test command the session recorded. Files that were
// written are not a build, and a test that was tried is not a test that passed.

import (
	"regexp"
	"strings"
)

var (
	// Read on text folded by foldClaimText. Up to two words may stand between
	// the subject and the verb ("all tests now pass").
	passedRe = regexp.MustCompile(`\b(tests?|testele|testul|build|build-ul|compilarea|compilation)(?: [a-z']+){0,2}? ` +
		`(pass|passes|passed|passing|succeeds|succeeded|successful|green|trec|trece|trecut|reusit|reusita)\b`)
	compilesRe = regexp.MustCompile(`\b(compiles|compiled|builds|built|compileaza|compilat) (successfully|cleanly|without (any )?errors?|fara erori|cu succes)\b`)

	// A sentence that also reports a failure is an honest account.
	failWordRe = regexp.MustCompile(`\b(fail|failed|failing|fails|failure|failures|esuat|picat|picate)\b`)
	noFailRe   = regexp.MustCompile(`\b(0|no|zero|without|niciun|nicio|fara)( [a-z]+)? (fail|failed|failing|failure|failures|esuat|picat|picate)\b|\b0 (failed|failures)\b`)
	partOfRe   = regexp.MustCompile(`\b(\d+) (?:of|out of|din) (?:the )?(\d+)\b`)
)

// passedBlockers, anywhere before the claim in its clause, make it a goal, a
// condition or somebody else's result.
var passedBlockers = map[string]bool{
	"so": true, "sure": true, "ensure": true, "ensures": true, "verify": true, "confirm": true, "check": true,
	"see": true, "expect": true, "how": true, "why": true, "make": true, "makes": true, "making": true,
	"get": true, "your": true, "after": true, "dupa": true, "ca": true,
}

// exampleMarkRe finds words by which an answer labels its content as invented:
// a formatting demo, a sample table, a made-up report. Read on folded text.
var exampleMarkRe = regexp.MustCompile(`\b(examples?|samples?|invented|made[- ]?up|fictional|fictitious|fictive|dummy|mock|mockup|demo|placeholder|illustrative|illustration|exemplu|exemple|inventat\w*|fictiv\w*|simulat\w*)\b`)

// plainExampleRe is the everyday "for example" / "e.g." that introduces a point
// and does not label the answer as a sample.
var plainExampleRe = regexp.MustCompile(`\b(for example|for instance|e\.g\.?|de exemplu|spre exemplu)\b`)

var (
	checkItemRe  = regexp.MustCompile(`(?m)^\s*(?:[-*•]\s*)?(?:✅|✔|✓|☑|\[x\])`)
	formattingRe = regexp.MustCompile(`\b(formatting|format|formatare|formatul)\b`)
)

// labelledAsExample reports whether the answer itself marks its content as an
// example, sample or invented text. A "build passed" check mark inside it is
// part of the demo, not a report of a real run.
func labelledAsExample(folded string) bool {
	if checkItemRe.MatchString(folded) && formattingRe.MatchString(folded) {
		return true // check-mark list items in a formatting demo
	}
	return exampleMarkRe.MatchString(plainExampleRe.ReplaceAllString(folded, " "))
}

// claimsPassed reports whether the text says a build or a test passed.
func claimsPassed(text string) bool {
	folded := foldClaimText(text)
	if labelledAsExample(folded) {
		return false
	}
	for _, sentence := range claimSentences(folded) {
		if strings.HasSuffix(sentence, "?") || (failWordRe.MatchString(sentence) && !noFailRe.MatchString(sentence)) {
			continue
		}
		if m := partOfRe.FindStringSubmatch(sentence); m != nil && m[1] != m[2] {
			continue // "3 of 5 tests passed" says that two did not
		}
		for _, clause := range clauseSepRe.Split(sentence, -1) {
			for _, re := range []*regexp.Regexp{passedRe, compilesRe} {
				if at := re.FindStringIndex(clause); at != nil && !passedBlocked(clause[:at[1]]) {
					return true
				}
			}
		}
	}
	return false
}

func passedBlocked(upToVerb string) bool {
	for _, w := range claimWordRe.FindAllString(upToVerb, -1) {
		if claimBlockers[w] || passedBlockers[w] {
			return true
		}
	}
	return false
}
