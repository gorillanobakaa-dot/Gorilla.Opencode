package dataroot

import (
	"os"

	"golang.org/x/sys/windows"
)

// lockFile waits for an exclusive lock. The system drops it if the process
// dies, so an interrupted run never leaves the next one stuck.
func lockFile(path string) (func(), error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	h := windows.Handle(f.Fd())
	var at windows.Overlapped
	if err := windows.LockFileEx(h, windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, &at); err != nil {
		f.Close()
		return nil, err
	}
	return func() {
		_ = windows.UnlockFileEx(h, 0, 1, 0, &at)
		f.Close()
	}, nil
}
