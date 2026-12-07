package auth

import (
	"errors"
	"net/http"
)

// ErrSignInRefused: the saved sign-in is over (expired, revoked, or nothing left
// to renew it with), and only signing in again helps. A network that is down or
// a provider that is busy is not this.
var ErrSignInRefused = errors.New("the saved sign-in is no longer accepted")

// signInRefused reads a token endpoint's status: 400 is invalid_grant, and
// ChatGPT answers 401 for a refresh token that expired or was used already.
func signInRefused(status int) bool {
	return status == http.StatusBadRequest || status == http.StatusUnauthorized
}
