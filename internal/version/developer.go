package version

import "strings"

// GORILLA (2026-12-12): a build made from uncommitted code ("+dirty") or from a
// bare `go build` (a pseudo-version, "unknown") is a developer build. It carries
// no built-in helpers and it is not what the owner's install should run. The
// owner's window showed v0.1.173-0.2026...-e03b56a0d61b+dirty.

// IsDeveloperBuild reports whether v is such a build.
func IsDeveloperBuild(v string) bool {
	return v == "" || v == "unknown" || v == "source" || strings.Contains(v, "+dirty")
}

// IsDeveloper reports whether this program is a developer build.
func IsDeveloper() bool { return IsDeveloperBuild(Version) }

// InstallRefusal is what the installer says instead of installing a developer
// build over the real one.
const InstallRefusal = "this is a developer build (" + "uncommitted or unstamped code), not a release build. " +
	"It would replace your working install and it carries no built-in helpers. " +
	"Build the supported one with: fieldkit emerge run gorilla-opencode --mode install. " +
	"To install this build anyway, set GORILLA_ALLOW_DEV_INSTALL=1."
