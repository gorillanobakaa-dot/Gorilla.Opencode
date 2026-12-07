//go:build toolbox

package toolbox

import "embed"

// README.md and linux-*. One pattern for both, because a pattern that matches
// nothing stops the build, and the folder is not in a fresh checkout.
//
//go:embed bin/[Rl]*
var embedded embed.FS
