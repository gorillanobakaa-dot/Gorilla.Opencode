package tools

import (
	"regexp"
	"strings"
)

// lsLong is `ls` with only the flags that mean "long listing" and "show hidden":
// PowerShell's ls alias rejects them.
var lsLong = regexp.MustCompile(`^ls\s+-(?:la|al|a|l|lah|alh)(\s+[^-\s][^\s]*|\s+"[^"]*"|\s+'[^']*')?(\s*\|.*)?$`)

var (
	whichOne  = regexp.MustCompile(`^which\s+([\w.-]+)$`)
	mkdirP    = regexp.MustCompile(`^mkdir\s+-p\s+("[^"]+"|'[^']+'|[^\s"'|;&-][^\s"'|;&]*)$`)
	headFile  = regexp.MustCompile(`^head\s+(?:-n\s*)?-?(\d+)\s+("[^"]+"|'[^']+'|[^\s"'|;&-][^\s"'|;&]*)$`)
	headPipe  = regexp.MustCompile(`^(.*\S)\s*\|\s*head(?:\s+(?:-n\s*)?-?(\d+))?\s*$`)
	nativeCmd = map[string]bool{
		"cargo": true, "git": true, "go": true, "npm": true, "npx": true, "node": true,
		"python": true, "python3": true, "pip": true, "pip3": true, "make": true, "cmake": true,
		"dotnet": true, "rustc": true, "gcc": true, "clang": true, "fieldkit": true,
		"pytest": true, "docker": true, "yarn": true, "pnpm": true, "mvn": true, "gradle": true,
		"java": true, "javac": true, "tsc": true,
	}
)

// translatePart rewrites one simple command: `which X`, `mkdir -p P`,
// `head -N F` and a trailing `| head -N`. ok is false when it is none of them.
func translatePart(part string) (string, bool) {
	if m := headPipe.FindStringSubmatch(part); m != nil {
		n := m[2]
		if n == "" {
			n = "10"
		}
		base := m[1]
		if t, ok := translateSimple(base); ok {
			base = t
		}
		return base + " | Select-Object -First " + n, true
	}
	return translateSimple(part)
}

func translateSimple(part string) (string, bool) {
	if m := lsLong.FindStringSubmatch(part); m != nil {
		return "Get-ChildItem -Force" + m[1] + m[2], true
	}
	if m := whichOne.FindStringSubmatch(part); m != nil {
		return "Get-Command " + m[1], true
	}
	if m := mkdirP.FindStringSubmatch(part); m != nil {
		return "New-Item -ItemType Directory -Force -Path " + m[1] + " | Out-Null", true
	}
	if m := headFile.FindStringSubmatch(part); m != nil {
		return "Get-Content -TotalCount " + m[1] + " " + m[2], true
	}
	return "", false
}

// succeeded is the PowerShell test for "the command before this one worked".
// $? is wrong after a native program that wrote to stderr but exited 0 (cargo
// does), so a known native program is judged by its exit code instead.
func succeeded(part string, want bool) string {
	first := strings.ToLower(strings.TrimSuffix(strings.Fields(part + " x")[0], ".exe"))
	switch {
	case nativeCmd[first] && want:
		return "$LASTEXITCODE -eq 0"
	case nativeCmd[first]:
		return "$LASTEXITCODE -ne 0"
	case want:
		return "$?"
	}
	return "-not $?"
}

// translateForPowerShell rewrites `a && b`, `a || b`, `ls -la [path]`,
// `which X`, `mkdir -p P` and `head` for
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
	orig := append([]string(nil), parts...)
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
		if t, ok := translatePart(part); ok {
			parts[i], changed = t, true
		}
	}
	if !changed {
		return "", false
	}
	out := parts[len(parts)-1]
	for i := len(ops) - 1; i >= 0; i-- {
		if ops[i] == "&&" {
			// The else keeps a skipped step from reading as success.
			out = parts[i] + "; if (" + succeeded(orig[i], true) + ") { " + out + " } else { Write-Error 'stopped: an earlier command failed' }"
		} else {
			out = parts[i] + "; if (" + succeeded(orig[i], false) + ") { " + out + " }"
		}
	}
	return out, true
}
