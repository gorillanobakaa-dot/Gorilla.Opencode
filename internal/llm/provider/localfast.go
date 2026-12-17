package provider

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/openai/openai-go/option"

	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/logging"
	"github.com/opencode-ai/opencode/internal/osutil"
)

// GORILLA (2026-11-09, plan P22, owner idea I-24): a model on this machine
// should reach its first word fast. Two things are done here, both only for a
// model served on a loopback address (models.IsOnMachine), never for a remote
// endpoint: a prompt-cache request, and one call to Fieldkit's tuner.

// localPromptCache asks llama.cpp / LM Studio to keep the KV cache of the prompt
// it just read and reuse the longest common prefix on the next request. The
// system prompt and the tool schemas come first and are byte-stable turn to
// turn (tools.VisibleTools appends discoveries, never inserts), so the next turn
// re-reads only what is new. `cache_prompt` is llama.cpp's field; a server that
// does not know it ignores an unknown JSON field, which is why it is limited to
// on-machine endpoints we can rely on and not sent to NIM (which answers 400 to
// unknown parameters, see cacheOptions).
func localPromptCache(id models.ModelID) []option.RequestOption {
	if !models.IsOnMachine(id) {
		return nil
	}
	// return_progress (P54): llama.cpp then streams how much of the prompt it has
	// read (prompt_progress), which the status bar shows. Ignored where unknown.
	return []option.RequestOption{
		option.WithJSONSet("cache_prompt", true),
		option.WithJSONSet("return_progress", true),
	}
}

// tunedOnce holds, per model name, the state of its tuning. Only an applied
// tune is final: a failed one is tried again on a later request, up to
// tuneAttempts, so one failed start does not leave the model untuned for the
// whole session.
var tunedOnce sync.Map // model name -> *tuneState

type tuneState struct {
	mu       sync.Mutex
	running  bool
	applied  bool
	failures int
}

const tuneAttempts = 3

// begin claims a tuning attempt; false when one is running, one has applied, or
// the attempts are used up.
func (s *tuneState) begin() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running || s.applied || s.failures >= tuneAttempts {
		return false
	}
	s.running = true
	return true
}

func (s *tuneState) end(applied bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.running = false
	if applied {
		s.applied = true
		return
	}
	s.failures++
}

// tuneContext is the context asked of the tuner. Its own default (32k) is below
// what an agent session reaches (46k to 50k measured on the L15), so the model
// would overflow. The tuner still shrinks it to what this host's free RAM and the
// model allow. GORILLA_LOCAL_CONTEXT asks for another size.
const tuneContext = 65536

func tuneArgs(apiModel string) []string {
	size := tuneContext
	if n, err := strconv.Atoi(os.Getenv("GORILLA_LOCAL_CONTEXT")); err == nil && n > 0 {
		size = n
	}
	return []string{"models", "tune", apiModel, "--context", strconv.Itoa(size), "--apply"}
}

// tuneTimeout bounds the one call: loading a large model is slow, hanging is not allowed.
const tuneTimeout = 15 * time.Minute

// ensureTuned runs `fieldkit models tune MODEL --context N --apply` before a request until it
// has applied once for this model, when fieldkit is installed. The tuner reads
// the host and the GGUF, picks the load settings, and loads the model through
// LM Studio's lms only if it is not loaded already (it never loads a second
// copy). Nothing is sent anywhere: both programs are local. Any failure is
// logged and ignored; the request goes on with whatever LM Studio has loaded.
// GORILLA_LOCAL_TUNE=0 switches it off.
func ensureTuned(ctx context.Context, id models.ModelID, apiModel string) {
	if apiModel == "" || !models.IsOnMachine(id) || os.Getenv("GORILLA_LOCAL_TUNE") == "0" {
		return
	}
	v, _ := tunedOnce.LoadOrStore(apiModel, &tuneState{})
	state := v.(*tuneState)
	if !state.begin() {
		return
	}
	applied := false
	defer func() { state.end(applied) }()
	bin, err := exec.LookPath("fieldkit")
	if err != nil {
		logging.Debug("local tune skipped: fieldkit is not installed")
		return
	}
	ctx, cancel := context.WithTimeout(ctx, tuneTimeout)
	defer cancel()
	out, err := osutil.HideWindow(exec.CommandContext(ctx, bin, tuneArgs(apiModel)...)).CombinedOutput()
	line := lastLines(string(out), 3)
	if err != nil {
		logging.Debug("local tune did not apply", "model", apiModel, "err", err.Error(), "output", line)
		return
	}
	applied = true
	logging.Debug("local tune applied", "model", apiModel, "output", line)
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, " | ")
}
