package tools

import (
	"regexp"
	"strings"
)

// lsLong is `ls` with only the flags that mean "long listing" and "show hidden":
// PowerShell's ls alias rejects them.
var lsLong = regexp.MustCompile(`^ls\s+-(?:la|al|a|l|lah|alh)(\s+[^-\s][^\s]*|\s+"[^"]*"|\s+'[^']*')?(\s*\|.*)?$`)

// translateForPowerShell rewrites `a && b`, `a || b` and `ls -la [path]` for
// Windows PowerShell 5.1. ok is false when nothing needs it or the command is
// not plain enough to rewrite without changing its meaning: it then runs as
// typed.
func translateForPowerShell(command string) (string, bool) {
	cmd := strings.TrimSpace(command)
	if strings.ContainsAny(cmd, "\r\n`(){}#") {
		return "", false
	}
	var parts, ops []string
	var quote byte
	start, semicolon := 0, false
	for i := 0; i < len(cmd); i++ {
		c := cmd[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == ';':
			semicolon = true
		case (c == '&' || c == '|') && i+1 < len(cmd) && cmd[i+1] == c:
			parts = append(parts, strings.TrimSpace(cmd[start:i]))
			ops = append(ops, cmd[i:i+2])
			i++
			start = i + 1
		}
	}
	if quote != 0 {
		return "", false
	}
	parts = append(parts, strings.TrimSpace(cmd[start:]))
	changed := len(ops) > 0
	for _, op := range ops {
		// Mixed operators, or a `;` that would move under a condition.
		if op != ops[0] || semicolon {
			return "", false
		}
	}
	for i, part := range parts {
		if part == "" {
			return "", false
		}
		if m := lsLong.FindStringSubmatch(part); m != nil {
			parts[i], changed = "Get-ChildItem -Force"+m[1]+m[2], true
		}
	}
	if !changed {
		return "", false
	}
	out := parts[len(parts)-1]
	for i := len(ops) - 1; i >= 0; i-- {
		if ops[i] == "&&" {
			// The else keeps a skipped step from reading as success.
			out = parts[i] + "; if ($?) { " + out + " } else { Write-Error 'stopped: an earlier command failed' }"
		} else {
			out = parts[i] + "; if (-not $?) { " + out + " }"
		}
	}
	return out, true
}
