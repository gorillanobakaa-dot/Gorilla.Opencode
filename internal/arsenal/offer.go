package arsenal

// GORILLA (G6.2): a missing helper is offered to the person once, on screen:
// "install now? y / n / never". Nothing is installed without that y; a model
// can only ask for the question to be shown, never answer it.

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/opencode-ai/opencode/internal/pubsub"
)

// Offer is one question for the person.
type Offer struct {
	ID       string
	Title    string
	Gives    string
	Commands []string
}

var offers = pubsub.NewBroker[Offer]()

// SubscribeOffers is how the screen learns of an offer. A run with no screen has
// no subscriber, so nothing is asked and nothing is installed.
func SubscribeOffers(ctx context.Context) <-chan pubsub.Event[Offer] { return offers.Subscribe(ctx) }

func neverPath() string { return filepath.Join(TagfileDir(), "never-offer.list") }

// Never reports that the person answered "never" for this helper.
func Never(id string) bool {
	b, _ := os.ReadFile(neverPath())
	for _, line := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(line) == id {
			return true
		}
	}
	return false
}

// SetNever remembers "never" for this helper.
func SetNever(id string) error {
	if Never(id) {
		return nil
	}
	if err := os.MkdirAll(TagfileDir(), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(neverPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(id + "\n")
	return err
}

// NewOffer builds the question for a missing entry. False when there is nothing
// to ask: no command on this system, or the person said never.
func NewOffer(e Entry, pm PackageManager) (Offer, bool) {
	cmds := InstallCommands(PackagesFor(e, pm), pm)
	if len(cmds) == 0 || !Available(e, pm) || Never(e.ID) {
		return Offer{}, false
	}
	return Offer{ID: e.ID, Title: e.Title, Gives: strings.Join(e.Unlocks, "; "), Commands: cmds}, true
}

// Ask shows the question on screen.
func Ask(o Offer) { offers.Publish(pubsub.CreatedEvent, o) }

// FirstRunOffer is asked once per computer: the first missing helper of the
// first series. It returns false on every later call.
func FirstRunOffer(probe func(Manifest) (PackageManager, map[string]Status)) (Offer, bool) {
	marker := filepath.Join(TagfileDir(), "first-offer.done")
	if _, err := os.Stat(marker); err == nil {
		return Offer{}, false
	}
	if os.MkdirAll(TagfileDir(), 0o755) != nil || os.WriteFile(marker, []byte("1\n"), 0o600) != nil {
		return Offer{}, false
	}
	m, err := Load()
	if err != nil {
		return Offer{}, false
	}
	m = ForPlatform(m)
	if len(m.Series) == 0 {
		return Offer{}, false
	}
	pm, status := probe(m)
	for _, e := range m.Series[0].Entries {
		if status[e.ID].Present {
			continue
		}
		if o, ok := NewOffer(e, pm); ok {
			return o, true
		}
	}
	return Offer{}, false
}
