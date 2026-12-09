package tools

import (
	"regexp"
	"strconv"
	"strings"
)

// OwnHostKillIn refuses a command that would stop Gorilla OpenCode itself.
//
// GORILLA OVERRIDE (2026-12-09, qwen.4 trial, plan G1.4): asked to replace the
// installed program, the model ran `Stop-Process -Id 44812 -Force` on the very
// gorilla-opencode.exe it was running inside. The call "never returned", the
// session went silent for 33 minutes, and the owner saw an unexplained
// disconnect. Approving the command could not help: the approver was killed too.
//
// The rule: a process-stopping program (Stop-Process, taskkill, tskill, kill,
// pkill, killall, wmic ... delete/terminate) on the same line as this process's
// PID or the program's name is refused, with what to do instead.
func OwnHostKillIn(command string, pid int) string {
	low := strings.ToLower(command)
	if !killVerb.MatchString(low) {
		return ""
	}
	names := hostNames.MatchString(low)
	ownPID := pid > 0 && regexp.MustCompile(`(^|[^0-9])`+strconv.Itoa(pid)+`([^0-9]|$)`).MatchString(low)
	if !names && !ownPID {
		return ""
	}
	return "Refused: this command would stop Gorilla OpenCode itself (process " + strconv.Itoa(pid) +
		"), and this conversation runs inside it. To replace the program, build it with `fieldkit emerge` " +
		"and let the installer swap it after the user closes Gorilla OpenCode; or tell the user which " +
		"command to run once they have closed it."
}

var (
	killVerb  = regexp.MustCompile(`\b(stop-process|spps|taskkill|tskill|pkill|killall|kill)\b|\bwmic\b.*\b(delete|terminate)\b|\.kill\(\)`)
	hostNames = regexp.MustCompile(`gorilla[-_ .]?opencode`)
)
