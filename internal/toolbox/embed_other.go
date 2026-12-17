//go:build toolbox && !windows && !linux && !darwin

package toolbox

import "embed"

// No helper is pinned for this system.
//
//go:embed bin/README.md
var embedded embed.FS
