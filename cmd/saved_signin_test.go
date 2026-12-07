package cmd

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/opencode-ai/opencode/internal/auth"
)

type savedSignIn struct{ err error }

func (s savedSignIn) Ensure(context.Context) (string, error) { return "", s.err }

func TestEnterAsksAgainOnlyWhenTheSavedSignInIsRefused(t *testing.T) {
	for _, c := range []struct {
		name        string
		load, renew error
		want        bool
	}{
		{"valid", nil, nil, false},
		{"no network", nil, errors.New("dial tcp: no route"), false},
		{"expired or revoked", nil, fmt.Errorf("%w: HTTP 400", auth.ErrSignInRefused), true},
		{"file unreadable", errors.New("damaged"), nil, true},
	} {
		got := savedSignInRefused(context.Background(), func() (savedSignIn, error) { return savedSignIn{c.renew}, c.load })
		if got != c.want {
			t.Errorf("%s: asks again = %v", c.name, got)
		}
	}
}
