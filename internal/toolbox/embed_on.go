//go:build toolbox

package toolbox

import (
	"io/fs"
)

// bin/<goos>-<goarch>/ is filled before `go build -tags toolbox`. The variable
// embedded is in embed_<goos>.go, so a program carries only the helpers of its
// own system, also when the folders of the others are there. Only bin/README.md
// is committed: with nothing built this embeds no helper and every lookup is
// ErrNotEmbedded.

const tagged = true

func embeddedFS() fs.FS {
	sub, err := fs.Sub(embedded, "bin")
	if err != nil {
		return nil
	}
	return sub
}
