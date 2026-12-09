package agent

import (
	"context"
	"testing"
)

// Plan G1.5 (qwen.4 trial): a steer stops the answer being written, once, and
// is reported to the loop exactly once; with no answer being written it waits.
func TestSteerNowStopsTheRunningAnswerOnce(t *testing.T) {
	const sid = "steer-now-test"
	if SteerNow(sid) {
		t.Fatal("no answer is being written: SteerNow must return false")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	setRunningStream(sid, cancel)
	if !SteerNow(sid) {
		t.Fatal("an answer is being written: SteerNow must stop it")
	}
	if ctx.Err() == nil {
		t.Fatal("the answer's context was not cancelled")
	}
	if !SteerNow(sid) {
		t.Fatal("a second steer before the loop reads the first must still report it as sent")
	}
	finishRunningStream(sid) // the stream ends after the cancel; the steer mark must survive
	if !tookSteer(sid) {
		t.Fatal("the loop must learn that a steer stopped the answer")
	}
	if tookSteer(sid) {
		t.Fatal("tookSteer must report the steer once")
	}

	setRunningStream(sid, func() {})
	finishRunningStream(sid)
	if SteerNow(sid) {
		t.Fatal("after the answer completed (tools run), SteerNow must return false")
	}
}
