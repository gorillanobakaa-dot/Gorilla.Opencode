package agent

// GORILLA OVERRIDE (2026-10-04): a loop is told once, then stopped — and a
// model doing its job is never called stuck.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/message"
)

func record(s *stuckTracker, tool, input, result string, isErr bool) StuckVerdict {
	return s.Record("sess", tool, input, result, isErr)
}

// The failure recorded in toolinput.go: the same call, the same error, again.
func TestTheSameFailingCallIsWarnedThenStopped(t *testing.T) {
	s := newStuckTracker()
	in := `{"url":"https://example.org/","timeout":"30"}`
	var notes, stops []int
	for i := 1; i <= stuckStopError; i++ {
		// A different error text each time: the comparison must not depend on it.
		v := record(s, "web_fetch", in, fmt.Sprintf("invalid parameters (attempt %d)", i), true)
		if v.Note != "" {
			notes = append(notes, i)
		}
		if v.Stop != "" {
			stops = append(stops, i)
		}
	}
	if fmt.Sprint(notes) != fmt.Sprint([]int{stuckWarnError, stuckStopError}) {
		t.Errorf("the model was told at attempts %v; want exactly at %d (warning) and %d (stop)", notes, stuckWarnError, stuckStopError)
	}
	if fmt.Sprint(stops) != fmt.Sprint([]int{stuckStopError}) {
		t.Errorf("the turn was stopped at attempts %v; want only at %d", stops, stuckStopError)
	}
}

func TestTheSameCallWithTheSameResultIsWarnedThenStopped(t *testing.T) {
	s := newStuckTracker()
	var warned, stopped int
	for i := 1; i <= stuckStopRepeat; i++ {
		v := record(s, "view", `{"file_path":"main.go"}`, "package main\n", false)
		if v.Note != "" && v.Stop == "" {
			warned = i
			if !strings.Contains(v.Note, "REPEATING") || !strings.Contains(v.Note, "view") {
				t.Errorf("the warning does not say what is being repeated: %q", v.Note)
			}
		}
		if v.Stop != "" {
			stopped = i
			if !strings.Contains(v.Stop, "continue") {
				t.Errorf("the stop message does not tell the person how to carry on: %q", v.Stop)
			}
		}
	}
	if warned != stuckWarnRepeat || stopped != stuckStopRepeat {
		t.Errorf("warned at %d and stopped at %d; want %d and %d", warned, stopped, stuckWarnRepeat, stuckStopRepeat)
	}
}

// Key order and spacing are not part of what a call means.
func TestTheSameArgumentsSpelledDifferentlyAreTheSameCall(t *testing.T) {
	s := newStuckTracker()
	record(s, "find", `{"pattern":"x","path":"."}`, "none", false)
	record(s, "find", `{ "path": ".", "pattern": "x" }`, "none", false)
	if v := record(s, "find", `{"path":".","pattern":"x"}`, "none", false); v.Note == "" {
		t.Errorf("three identical calls with reordered keys were not recognised as a repeat")
	}
}

func TestTwoCallsAlternatingAreWarnedThenStopped(t *testing.T) {
	s := newStuckTracker()
	var warned, stopped int
	for i := 1; i <= stuckStopPingPong; i++ {
		var v StuckVerdict
		if i%2 == 1 {
			v = record(s, "view", `{"file_path":"a.go"}`, "A", false)
		} else {
			v = record(s, "find", `{"pattern":"foo"}`, "B", false)
		}
		if v.Note != "" && v.Stop == "" && warned == 0 {
			warned = i
		}
		if v.Stop != "" && stopped == 0 {
			stopped = i
		}
	}
	if warned != stuckWarnPingPong || stopped != stuckStopPingPong {
		t.Errorf("warned at %d and stopped at %d; want %d and %d", warned, stopped, stuckWarnPingPong, stuckStopPingPong)
	}
}

// CAPABILITY GUARD. Each of these is a model working, not a model stuck.
func TestOrdinaryWorkIsNeverCalledStuck(t *testing.T) {
	cases := map[string]func(s *stuckTracker) StuckVerdict{
		"reading a file in pages": func(s *stuckTracker) (v StuckVerdict) {
			for i := 0; i < 12; i++ {
				v = record(s, "view", fmt.Sprintf(`{"file_path":"big.c","offset":%d}`, i*200), fmt.Sprintf("page %d", i), false)
				if v.Note != "" {
					return v
				}
			}
			return v
		},
		"build, edit, build again": func(s *stuckTracker) (v StuckVerdict) {
			for i := 0; i < 8; i++ {
				// The same build command, a DIFFERENT result each time.
				v = record(s, "bash", `{"command":"go build ./..."}`, fmt.Sprintf("%d errors", 8-i), i < 7)
				if v.Stop != "" {
					return v
				}
				if v2 := record(s, "edit", fmt.Sprintf(`{"file_path":"f%d.go"}`, i), "ok", false); v2.Note != "" {
					return v2
				}
			}
			return StuckVerdict{}
		},
		"polling until something changes": func(s *stuckTracker) (v StuckVerdict) {
			for i := 0; i < 4; i++ {
				v = record(s, "bash", `{"command":"git status --short"}`, fmt.Sprintf("%d files", i), false)
				if v.Note != "" {
					return v
				}
			}
			return v
		},
		"the same call twice": func(s *stuckTracker) (v StuckVerdict) {
			record(s, "view", `{"file_path":"a.go"}`, "A", false)
			return record(s, "view", `{"file_path":"a.go"}`, "A", false)
		},
		"two different failures": func(s *stuckTracker) (v StuckVerdict) {
			record(s, "bash", `{"command":"make"}`, "err", true)
			record(s, "bash", `{"command":"make -j2"}`, "err", true)
			return record(s, "bash", `{"command":"make V=1"}`, "err", true)
		},
	}
	for name, run := range cases {
		if v := run(newStuckTracker()); v.Note != "" || v.Stop != "" {
			t.Errorf("REGRESSION: %s was called stuck: %q", name, v.Note+v.Stop)
		}
	}
}

// The person speaking is the boundary: what was repeated before is forgotten.
func TestANewMessageFromThePersonClearsTheCount(t *testing.T) {
	s := newStuckTracker()
	for i := 0; i < stuckStopRepeat-1; i++ {
		record(s, "view", `{"file_path":"a.go"}`, "A", false)
	}
	s.Reset("sess")
	if v := record(s, "view", `{"file_path":"a.go"}`, "A", false); v.Note != "" || v.Stop != "" {
		t.Errorf("the count survived a new message from the person: %q", v.Note+v.Stop)
	}
}

// One session's loop must not stop another's work.
func TestSessionsAreCountedSeparately(t *testing.T) {
	s := newStuckTracker()
	for i := 0; i < stuckStopRepeat; i++ {
		s.Record("looping", "view", `{"file_path":"a.go"}`, "A", false)
	}
	if v := s.Record("working", "view", `{"file_path":"a.go"}`, "A", false); v.Note != "" {
		t.Errorf("a different session inherited the count")
	}
}

// The choke point: a cancelled or refused call is not the model repeating
// itself, and the note must not change what is compared next time.
func TestFinishToolResultsRecordsOnlyCallsThatRan(t *testing.T) {
	stuck.Reset("choke")
	t.Cleanup(func() { stuck.Reset("choke") })

	call := message.ToolCall{Name: "view", Input: `{"file_path":"a.go"}`}
	stop := ""
	var last string
	for i := 0; i < stuckStopRepeat; i++ {
		results := []message.ToolResult{{Content: "package main\n"}}
		stop = finishToolResults("choke", []message.ToolCall{call}, results, []bool{true})
		last = results[0].Content
	}
	if stop == "" || !strings.Contains(last, "STOPPED") {
		t.Fatalf("%d identical calls through the choke point did not stop the turn (a note appended to the result must not make it look different)", stuckStopRepeat)
	}

	stuck.Reset("choke")
	for i := 0; i < stuckStopRepeat+2; i++ {
		results := []message.ToolResult{{Content: "Tool execution canceled by user", IsError: true}}
		if got := finishToolResults("choke", []message.ToolCall{call}, results, []bool{false}); got != "" {
			t.Fatalf("cancelled calls were counted as the model repeating itself")
		}
		if results[0].Content != "Tool execution canceled by user" {
			t.Fatalf("a result for a call that never ran was altered")
		}
	}
}

// F9: different calls that fail the same way are a loop too. A small model
// that writes `a && b`, then `c && d`, never repeats a call.
func TestDifferentCallsFailingTheSameWayAreWarnedThenStopped(t *testing.T) {
	s := newStuckTracker()
	fail := "The token '&&' is not a valid statement separator in this version.\nExit code 1"
	var notes, stops []int
	for i := 1; i <= stuckStopClass; i++ {
		v := record(s, "bash", fmt.Sprintf(`{"command":"cd x%d && cargo check"}`, i), fail, false)
		if v.Note != "" {
			notes = append(notes, i)
		}
		if v.Stop != "" {
			stops = append(stops, i)
		}
	}
	if fmt.Sprint(notes) != fmt.Sprint([]int{stuckWarnClass, stuckStopClass}) {
		t.Errorf("the model was told at attempts %v; want %d (warning) and %d (stop)", notes, stuckWarnClass, stuckStopClass)
	}
	if fmt.Sprint(stops) != fmt.Sprint([]int{stuckStopClass}) {
		t.Errorf("the turn was stopped at attempts %v; want only at %d", stops, stuckStopClass)
	}
}

func TestAnEditBetweenFailuresEndsTheClassRun(t *testing.T) {
	s := newStuckTracker()
	fail := "error: cannot find value `x` in this scope\nExit code 101"
	for i := 0; i < 6; i++ {
		v := record(s, "bash", fmt.Sprintf(`{"command":"cargo check %d"}`, i), fail, false)
		if v.Stop != "" {
			t.Fatalf("stopped at %d although a success came between the failures", i)
		}
		if v := record(s, "edit", fmt.Sprintf(`{"n":%d}`, i), "edited", false); v.Note != "" || v.Stop != "" {
			t.Fatalf("an edit was told it is looping: %+v", v)
		}
	}
}

func TestAnExitWithNoTextIsNotAFailureClass(t *testing.T) {
	s := newStuckTracker()
	for i := 0; i < 6; i++ {
		v := record(s, "bash", fmt.Sprintf(`{"command":"findstr q%d f"}`, i), "Exit code 1", false)
		if v.Note != "" || v.Stop != "" {
			t.Fatalf("a bare no-match exit at %d was called a loop: %+v", i, v)
		}
	}
}

func TestDigitsDoNotSplitAFailureClass(t *testing.T) {
	a := failureClass("bash", "error at line 3\nExit code 1", false)
	b := failureClass("bash", "error at line 97\nExit code 1", false)
	if a == "" || a != b {
		t.Errorf("classes differ or empty: %q vs %q", a, b)
	}
}

// Seen live on 2026-12-07: nine view calls, nine files, one refusal.
func TestHookRefusalsForOneReasonWarnAndThenStop(t *testing.T) {
	defer stuck.Reset("hook-loop")
	refuse := func(n int, why string) (string, string) {
		call := []message.ToolCall{{Name: "view", Input: fmt.Sprintf(`{"file_path":"missing%d.txt"}`, n)}}
		res := []message.ToolResult{{IsError: true, Content: HookRefusedPrefix + " (Fieldkit hard lines): " + why +
			fmt.Sprintf("\n  missing%d.txt does not exist. The view tool was NOT run.", n)}}
		stop := finishToolResults("hook-loop", call, res, []bool{false})
		return stop, res[0].Content
	}
	for n := 1; n <= 4; n++ {
		stop, text := refuse(n, "TOOL ROUTER: that file does not exist (static-file-read).")
		if warned := strings.Contains(text, "YOU ARE REPEATING YOURSELF"); warned != (n == stuckWarnClass) {
			t.Errorf("refusal %d: warned = %v", n, warned)
		}
		if (stop != "") != (n >= stuckStopClass) {
			t.Errorf("refusal %d: stop = %q", n, stop)
		}
	}
	stuck.Reset("hook-loop")
	for n, why := range []string{"that file does not exist", "hand-made hash refused", "raw file read refused", "by-hand audit refused"} {
		if stop, text := refuse(n, "TOOL ROUTER: "+why); stop != "" || strings.Contains(text, "REPEATING") {
			t.Errorf("four different reasons are not one loop: %q", text)
		}
	}
}

func TestACallThePersonRefusedIsStillNotALoop(t *testing.T) {
	defer stuck.Reset("denied")
	for n := 0; n < 6; n++ {
		res := []message.ToolResult{{IsError: true, Content: "Permission denied"}}
		if stop := finishToolResults("denied", []message.ToolCall{{Name: "bash", Input: "{}"}}, res, []bool{false}); stop != "" {
			t.Fatalf("stopped on the person's own refusal: %q", stop)
		}
	}
}
