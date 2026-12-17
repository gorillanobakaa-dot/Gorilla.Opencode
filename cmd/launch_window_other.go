//go:build !linux

package cmd

// openOwnWindow is Linux-only: Windows starts the program from a shortcut that
// already names its terminal (install_windows.go), macOS from its .app bundle.
func openOwnWindow(self string, args []string) bool { return false }
