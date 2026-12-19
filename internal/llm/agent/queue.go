package agent

// GORILLA OVERRIDE (2026-11-13): a message typed while the agent is working
// used to be refused (ErrSessionBusy) and the text was lost or had to be
// retyped. It is now queued and handed to the model at the next tool
// boundary (after the tool results of the running step), or right after the
// turn if no tool step is left. Esc never loses it either: whatever is still
// queued when a turn is cancelled or fails is returned by TakeQueued.

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/opencode-ai/opencode/internal/logging"
)

var (
	queueMu       sync.Mutex
	queued        = map[string][]string{}
	lastDelivered = map[string][]string{}
	queueVersion  atomic.Int64
)

// QueueVersion returns a monotonically increasing counter bumped whenever any
// session's queued or delivered list changes.
func QueueVersion() int64 {
	return queueVersion.Load()
}

// QueueUserMessage queues text for a session that is mid-turn. It returns
// false when the session is idle: the caller then sends the text normally.
func QueueUserMessage(a Service, sessionID, text string) bool {
	if text == "" || !a.IsSessionBusy(sessionID) {
		return false
	}
	// GORILLA OVERRIDE (2026-11-14): "stop" typed while the agent works stops
	// the run at once; it is not queued behind the run it is meant to end.
	if IsStopWord(text) {
		a.Cancel(sessionID)
		return true
	}
	queueMu.Lock()
	defer queueMu.Unlock()
	pending := queued[sessionID]
	if len(pending) == 0 || pending[len(pending)-1] != text {
		queued[sessionID] = append(pending, text)
		queueVersion.Add(1)
	}
	return true
}

// TakeQueued removes and returns what is queued for the session.
func TakeQueued(sessionID string) []string {
	queueMu.Lock()
	defer queueMu.Unlock()
	q := queued[sessionID]
	delete(queued, sessionID)
	if len(q) > 0 {
		lastDelivered[sessionID] = append([]string(nil), q...)
		queueVersion.Add(1)
	}
	return q
}

// PeekQueued returns a copy of messages currently waiting to be delivered for
// the session without removing them.
func PeekQueued(sessionID string) []string {
	queueMu.Lock()
	defer queueMu.Unlock()
	q := queued[sessionID]
	if len(q) == 0 {
		return nil
	}
	return append([]string(nil), q...)
}

// LastDelivered returns a copy of the most recently delivered queued messages
// for the session.
func LastDelivered(sessionID string) []string {
	queueMu.Lock()
	defer queueMu.Unlock()
	d := lastDelivered[sessionID]
	if len(d) == 0 {
		return nil
	}
	return append([]string(nil), d...)
}

// ClearDelivered forgets the delivered banner for a session (e.g. on /clear).
func ClearDelivered(sessionID string) {
	queueMu.Lock()
	delete(lastDelivered, sessionID)
	queueMu.Unlock()
	queueVersion.Add(1)
}

// QueuedCount says how many messages wait for the session.
func QueuedCount(sessionID string) int {
	queueMu.Lock()
	defer queueMu.Unlock()
	return len(queued[sessionID])
}

// IsStopWord: the whole message is a request to stop.
func IsStopWord(text string) bool {
	switch strings.ToLower(strings.Trim(strings.TrimSpace(text), ".!? ")) {
	// Plan G7.2: the everyday "stop" of more languages. Only a message that is
	// nothing but the word counts; Esc stops whatever the language.
	case "stop", "halt", "abort", "cancel", "stop it", "stop now",
		"oprește", "opreste", "stai", // ro
		"para", "detente", "alto", // es
		"arrête", "arrete", "arrêtez", // fr
		"stopp", "anhalten", "abbrechen", // de
		"ferma", "fermati", "basta", // it
		"pare", "parar", // pt
		"przestań", "przestan", // pl
		"dur",            // tr
		"стоп", "хватит", // ru
		"停", "停止", // zh
		"止めて", "ストップ", // ja
		"그만", "멈춰", // ko
		"توقف", "रुको": // ar, hi
		return true
	}
	return false
}

// SteerPrefix marks a message typed while the agent worked. The model reads it
// at the next tool boundary and must answer it before going on.
const SteerPrefix = "[OWNER STEER] The user sent this while you worked. Do what it says now. " +
	"It changes your current steps only; do not delete or rewrite any file because of it.\n"

// toolSlot is the tool call a session is running right now, so Esc can stop
// that one call and leave the run alive.
type toolSlot struct {
	cancel      context.CancelFunc
	interrupted bool
}

var (
	toolMu    sync.Mutex
	toolSlots = map[string]*toolSlot{}
)

func setRunningTool(sessionID string, cancel context.CancelFunc) {
	toolMu.Lock()
	toolSlots[sessionID] = &toolSlot{cancel: cancel}
	toolMu.Unlock()
}

// finishRunningTool clears the slot and says whether Esc stopped the tool.
func finishRunningTool(sessionID string) bool {
	toolMu.Lock()
	defer toolMu.Unlock()
	s := toolSlots[sessionID]
	delete(toolSlots, sessionID)
	return s != nil && s.interrupted
}

// InterruptTool stops the tool call running for the session (Esc). It returns
// false when no tool is running (the model is writing): the caller then cancels
// the whole run as before. The run continues: the model is told the owner
// stopped the tool and asks whether to continue or change.
func InterruptTool(sessionID string) bool {
	toolMu.Lock()
	defer toolMu.Unlock()
	s := toolSlots[sessionID]
	if s == nil || s.cancel == nil {
		return false
	}
	s.interrupted = true
	s.cancel()
	return true
}

// InterruptedToolResult is what the model reads after Esc stopped its tool.
const InterruptedToolResult = "The owner pressed Esc: this tool call was STOPPED before it finished (its output, if any, is partial). " +
	"Do not run anything else yet. Ask the owner one short question: continue with the previous plan, or change it? " +
	"Then wait for the answer."

// DropQueued throws away what was queued for a conversation that is being
// abandoned (/clear), so it can never be sent into the next one. TakeQueued
// returns the same text for a caller that wants it; this is for one that does not.
func DropQueued(sessionID string) int {
	n := len(TakeQueued(sessionID))
	ClearDelivered(sessionID)
	return n
}

// NoteFolderAdded tells a model that is mid-turn about a folder the user just
// added with /add-dir. The folder is already usable by the tools; the system
// prompt, which also lists it, is rebuilt after the turn. It is delivered at
// the next tool call like any steer, and it does not cancel or start a turn.
// It returns false when the session is idle (nothing to tell: the next turn's
// system prompt lists the folder).
func NoteFolderAdded(a Service, sessionID, dir string) bool {
	return QueueUserMessage(a, sessionID, "The folder "+dir+" was added to the workspace. You can read and write there from now on. Carry on with your current steps.")
}

// streamSlot is the answer a session's model is writing right now, so a steer
// can stop it (plan G1.5).
type streamSlot struct {
	cancel  context.CancelFunc
	steered bool
}

var (
	streamMu    sync.Mutex
	streamSlots = map[string]*streamSlot{}
)

func setRunningStream(sessionID string, cancel context.CancelFunc) {
	streamMu.Lock()
	streamSlots[sessionID] = &streamSlot{cancel: cancel}
	streamMu.Unlock()
}

// finishRunningStream clears the slot when the answer is complete; a steer
// sent after that waits for the tool boundary. A slot that a steer already
// stopped is kept until tookSteer reads it.
func finishRunningStream(sessionID string) {
	streamMu.Lock()
	if s := streamSlots[sessionID]; s != nil && !s.steered {
		delete(streamSlots, sessionID)
	}
	streamMu.Unlock()
}

// SteerNow delivers queued words straight away (owner, 2026-12-09, qwen.4
// trial: a steer waited 33 minutes for a tool boundary that a slow local model
// did not reach). If the model is writing an answer, that answer is stopped and
// kept, and the next request carries the steer. It returns false when no answer
// is being written (a tool runs): the steer is then read at the tool boundary.
func SteerNow(sessionID string) bool {
	streamMu.Lock()
	defer streamMu.Unlock()
	s := streamSlots[sessionID]
	if s == nil || s.cancel == nil || s.steered {
		return s != nil && s.steered
	}
	s.steered = true
	s.cancel()
	return true
}

// tookSteer says, once, whether a steer stopped the session's answer.
func tookSteer(sessionID string) bool {
	streamMu.Lock()
	defer streamMu.Unlock()
	s := streamSlots[sessionID]
	if s == nil || !s.steered {
		return false
	}
	delete(streamSlots, sessionID)
	return true
}

// DeliverNotice puts a system notice (a background command ended, P148) into
// the conversation: queued for the running turn, or, if the session is idle,
// a new turn so the model sees it and can go on. It never drops the text.
func DeliverNotice(ctx context.Context, a Service, sessionID, text string) {
	if text == "" || sessionID == "" {
		return
	}
	if QueueUserMessage(a, sessionID, text) {
		return
	}
	done, err := a.Run(ctx, sessionID, text)
	if err != nil {
		// Busy between the two checks: queue it after all.
		if QueueUserMessage(a, sessionID, text) {
			return
		}
		return
	}
	go func() {
		defer logging.RecoverPanic("agent.DeliverNotice", nil)
		<-done
	}()
}
