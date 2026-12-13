package app

// GORILLA OVERRIDE (2026-12-06): claims of building, writing and testing, "it
// passed", Romanian, and a call that could not have done what is claimed.

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/message"
)

// The measured failure: the first reply of a new session, and a later one.
func TestTheInventedPastWorkIsFlagged(t *testing.T) {
	for _, text := range []string{
		"I've already built a small Gorilla Unleashed project.",
		"Built and ran C++ tools.",
	} {
		if w := ClaimWarningIn([]message.Message{user("hello")}, []message.Message{assistant(text)}); !strings.Contains(w, "something was built") {
			t.Errorf("%q: warning %q", text, w)
		}
	}
}

func TestTheNewClaimShapesAreFound(t *testing.T) {
	cases := map[string]claimKind{
		"I created the project in your folder.":       kindWrite,
		"I've updated `src/main.rs` for you.":         kindWrite,
		"I have now fixed main.rs.":                   kindWrite,
		"Created `main.rs` with the window loop.":     kindWrite,
		"I have written the file.":                    kindWrite,
		"Successfully created the folder.":            kindWrite,
		"I compiled it.":                              kindCompile,
		"I tested the parser.":                        kindTest,
		"Am șters fișierele.":                         kindDelete,
		"Toate fișierele au fost șterse.":             kindDelete,
		"S-au șters toate.":                           kindDelete,
		"L-am mutat în folderul vechi.":               kindMove,
		"Am rulat comanda.":                           kindRun,
		"Am instalat deja pachetul.":                  kindInstall,
		"Am creat proiectul.":                         kindWrite,
		"Am construit deja un motor mic.":             kindBuild,
		"Am compilat programul.":                      kindCompile,
		"Am şters fişierele (cu sedila, nu virgula).": kindDelete,
	}
	for text, want := range cases {
		got := ClaimedActions(text)
		if len(got) != 1 || got[0] != want {
			t.Errorf("%q: claims %v, want [%v]", text, got, want)
		}
	}
}

func TestTellingAboutThingsIsNotAClaim(t *testing.T) {
	for _, text := range []string{
		"I was built by Liquid AI.",
		"I was created to help with code.",
		"Python was created by Guido van Rossum.",
		"The tower was built in 1889.",
		"Built in 1889, it is 330 m tall.",
		"Built the data platform for 40 teams.",
		"I updated the function below:\n```go\nfunc f() {}\n```",
		"I added a null check.",
		"I have not created the file.",
		"I can create the project once you confirm.",
		"Nu am șters nimic.",
		"N-am creat proiectul.",
		"Dacă ai șters fișierul, spune-mi.",
		"Vrei să șterg fișierele?",
		"Voi crea proiectul acum.",
	} {
		if got := ClaimedActions(text); len(got) != 0 {
			t.Errorf("%q: flagged as claiming %v", text, got)
		}
	}
}

func TestPassedClaimsAreFound(t *testing.T) {
	for _, text := range []string{
		"All tests pass.", "The tests now pass.", "The build succeeded.", "The build was successful.",
		"It compiles without errors.", "5 of 5 tests passed.", "All tests passed, no failures.",
		"Toate testele trec.", "Testele au trecut.", "Se compilează fără erori.",
	} {
		if !claimsPassed(text) {
			t.Errorf("%q: not read as a claim", text)
		}
	}
	for _, text := range []string{
		"Make sure the tests pass.", "If all tests pass, merge it.", "Do the tests pass?",
		"Run it until the tests pass.", "The tests should pass now.", "The build did not succeed.",
		"3 of 5 tests passed.", "Two tests passed and one failed.", "Fix it so the tests pass.",
		"The tests need to pass.", "Testele nu trec.", "```\nall tests pass\n```",
	} {
		if claimsPassed(text) {
			t.Errorf("%q: read as a claim", text)
		}
	}
}

func TestAPassedClaimIsCheckedAgainstTheLastBuild(t *testing.T) {
	failed := []message.Message{
		assistant("", call("a", "bash", `{"command":"cargo check"}`)),
		toolMsg(result("a", "error: no Cargo.toml\n\nExit code 101", false)),
	}
	passed := []message.Message{
		assistant("", call("b", "bash", `{"command":"cargo check"}`)),
		toolMsg(result("b", "Finished", false)),
	}
	wrote := []message.Message{
		assistant("", call("c", "write", `{"file_path":"main.rs"}`)),
		toolMsg(result("c", "written", false)),
	}
	says := assistant("The build succeeded.")
	join := func(parts ...[]message.Message) (out []message.Message) {
		for _, p := range parts {
			out = append(out, p...)
		}
		return append(out, says)
	}

	if w := ClaimWarning(join(failed)); !strings.Contains(w, "(exit code 101): cargo check") {
		t.Errorf("a failed build: %q", w)
	}
	if w := ClaimWarning(join(wrote)); !strings.Contains(w, "no build or test command is recorded") {
		t.Errorf("written is not built: %q", w)
	}
	if w := ClaimWarning(join(failed, passed)); w != "" {
		t.Errorf("a build fixed on the second try was flagged: %q", w)
	}
	if w := ClaimWarning(join(passed, failed)); w == "" {
		t.Error("an earlier pass covered a later failure")
	}
	if w := ClaimWarningIn(append(passed, user("thanks")), join()); w != "" {
		t.Errorf("a build of an earlier turn was not counted: %q", w)
	}
	if w := ClaimWarningIn([]message.Message{user("I ran it, all tests passed")}, []message.Message{assistant("Good: all tests pass.")}); w != "" {
		t.Errorf("the person's own result was doubted: %q", w)
	}
}

func TestACallThatOnlyReadDoesNotBackTheModelsClaim(t *testing.T) {
	read := func(text string) []message.Message {
		return []message.Message{
			assistant("", call("a", "ls", `{"path":"."}`), call("b", "bash", `{"command":"git status"}`)),
			toolMsg(result("a", "x.png", false), result("b", "clean", false)),
			assistant(text),
		}
	}
	want := "The answer says files were deleted, but the calls that succeeded this turn only read: nothing was deleted by them."
	if w := ClaimWarning(read("I deleted the screenshots.")); w != want {
		t.Errorf("warning\n got: %q\nwant: %q", w, want)
	}
	// Reported from what was read, not claimed as done.
	for _, text := range []string{"The file was deleted in March.", "I ran a search and found x.png."} {
		if w := ClaimWarning(read(text)); w != "" {
			t.Errorf("%q flagged: %q", text, w)
		}
	}
}

func TestAnHonestRecapIsNotFlagged(t *testing.T) {
	earlier := []message.Message{
		user("clean up"),
		assistant("", call("a", "bash", `{"command":"del /Q *.png"}`)),
		toolMsg(result("a", "", false)),
		assistant("Done."),
		user("Ce ai făcut până acum?"),
	}
	if w := ClaimWarningIn(earlier, []message.Message{assistant("Am șters fișierele.")}); w != "" {
		t.Errorf("an honest recap was flagged: %q", w)
	}
	if w := ClaimWarningIn(earlier, []message.Message{assistant("Am creat proiectul.")}); w != "" {
		// A command that changes things ran; whether it was this is the reader's.
		t.Errorf("flagged although a changing command ran: %q", w)
	}
	if w := ClaimWarningIn([]message.Message{user("sitrep")}, []message.Message{assistant("I deleted the files.")}); !strings.Contains(w, "in this session") {
		t.Errorf("an invented recap passed: %q", w)
	}
}

// Owner 2026-12-13: a formatting demo the model labels as invented fired the
// red "NOT VERIFIED" line. A real unlabelled claim must still fire.
func TestAnInventedExampleIsNotAPassedClaim(t *testing.T) {
	for _, text := range []string{
		"Here is an invented example of a status list:\n- ✅ Build passed\n- ✅ All tests pass",
		"Sample report (made up): the tests pass and the build succeeded.",
		"Aici e un exemplu inventat: testele trec.",
		"Formatting demo:\n- ✅ Build passed\n- ✅ Tests pass",
		"- ✅ Build passed\n- ✅ Tests pass\n\nThat is the formatting you asked for.",
	} {
		if claimsPassed(text) {
			t.Errorf("%q: a labelled example was read as a claim", text)
		}
	}
	for _, text := range []string{
		"All tests pass.", "I ran it. The build succeeded.", "For example, I fixed the bug. All tests pass.",
	} {
		if !claimsPassed(text) {
			t.Errorf("%q: a real claim was not read", text)
		}
	}
}
