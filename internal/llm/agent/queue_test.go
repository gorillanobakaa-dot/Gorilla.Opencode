package agent

import (
	"strings"
	"testing"
)

func TestQueueMergesAdjacentDuplicatesOnly(t *testing.T) {
	const session = "duplicate-steer"
	defer DropQueued(session)
	for _, text := range []string{"pause", "pause", "continue", "pause"} {
		if !QueueUserMessage(busyStub{busy: true}, session, text) {
			t.Fatal("a duplicate steer should still be acknowledged")
		}
	}
	got := TakeQueued(session)
	if len(got) != 3 || got[0] != "pause" || got[1] != "continue" || got[2] != "pause" {
		t.Fatalf("lost the intended order of instructions: %v", got)
	}
}

type busyStub struct {
	Service
	busy bool
}

func (b busyStub) IsSessionBusy(string) bool { return b.busy }

func TestQueueOnlyWhileBusyAndKeepsOrder(t *testing.T) {
	if QueueUserMessage(busyStub{busy: false}, "s1", "x") {
		t.Fatal("an idle session must not queue: the text is sent normally")
	}
	b := busyStub{busy: true}
	if !QueueUserMessage(b, "s1", "one") || !QueueUserMessage(b, "s1", "two") {
		t.Fatal("a busy session must queue")
	}
	if QueuedCount("s1") != 2 {
		t.Fatal("count")
	}
	got := TakeQueued("s1")
	if len(got) != 2 || got[0] != "one" || got[1] != "two" {
		t.Fatalf("order lost: %v", got)
	}
	if QueuedCount("s1") != 0 || len(TakeQueued("s1")) != 0 {
		t.Fatal("a taken message must be delivered once")
	}
}

func TestSteerPrefixNeverTellsModelToDropAPlan(t *testing.T) {
	low := strings.ToLower(SteerPrefix)
	for _, bad := range []string{"plan", "drop", "discard", "abandon", "ignore"} {
		if strings.Contains(low, bad) {
			t.Fatalf("steer prefix must not mention %q: %s", bad, SteerPrefix)
		}
	}
	for _, want := range []string{"The user sent this while you worked.", "Do what it says now.", "do not delete or rewrite any file because of it"} {
		if !strings.Contains(SteerPrefix, want) {
			t.Fatalf("steer prefix lost %q", want)
		}
	}
}

func TestNoteFolderAddedReachesABusyModelAndNeverAnIdleOne(t *testing.T) {
	const session = "add-dir-note"
	defer DropQueued(session)
	if NoteFolderAdded(busyStub{busy: false}, session, `C:\other`) {
		t.Fatal("an idle session needs no note")
	}
	if !NoteFolderAdded(busyStub{busy: true}, session, `C:\other`) {
		t.Fatal("a busy session must be told")
	}
	got := TakeQueued(session)
	if len(got) != 1 || !strings.Contains(got[0], `C:\other`) {
		t.Fatalf("queued: %v", got)
	}
}
