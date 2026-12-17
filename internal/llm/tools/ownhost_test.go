package tools

import "testing"

// Plan G1.4 (qwen.4 trial): the model stopped its own host process.
func TestOwnHostKillIsRefused(t *testing.T) {
	const pid = 44812
	refused := []string{
		"Stop-Process -Id 44812 -Force",
		"Get-Process | Where-Object { $_.Path -like '*Gorilla OpenCode*' } | Stop-Process -Force",
		"taskkill /F /IM gorilla-opencode.exe",
		"taskkill /PID 44812 /F",
		"kill -9 44812",
		"pkill gorilla-opencode",
		"killall gorilla_opencode",
		"wmic process where name='gorilla-opencode.exe' delete",
	}
	for _, c := range refused {
		if OwnHostKillIn(c, pid) == "" {
			t.Errorf("not refused: %s", c)
		}
	}
	allowed := []string{
		"Stop-Process -Id 1234 -Force",
		"taskkill /IM node.exe /F",
		"kill -9 448120",
		"Get-Process | Where-Object { $_.Path -like '*Gorilla OpenCode*' } | Select-Object Id",
		"go build ./... && echo 44812",
		"pkill lmstudio",
	}
	for _, c := range allowed {
		if msg := OwnHostKillIn(c, pid); msg != "" {
			t.Errorf("wrongly refused: %s (%s)", c, msg)
		}
	}
}
