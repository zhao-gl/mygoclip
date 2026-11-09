//go:build !windows

package single

import (
	"os"
	"path/filepath"
	"syscall"
)

// Acquire reports whether this process is the only one: the second launch
// takes the flock, fails, and leaves. There is no way to signal the running
// copy from here, so a second launch simply brings nothing forward.
func Acquire(id string) bool {
	path := filepath.Join(os.TempDir(), id+".lock")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return true
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return false
	}
	// Holding the descriptor holds the lock; it is released when the process
	// exits, so it is kept on purpose and never closed.
	return true
}

// OnActivate does nothing on platforms without a named event.
func OnActivate(func()) {}
