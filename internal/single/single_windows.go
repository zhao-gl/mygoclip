//go:build windows

// Package single keeps one copy of the app running. The history lives in one
// bbolt file and bbolt takes an exclusive lock on it, so a second copy would
// spend its start-up waiting for a lock it can never get and then fail with a
// bare "timeout". A named mutex settles who runs before the file is touched,
// and a named event lets the newcomer ask the running copy to come forward.
package single

import (
	"sync"
	"syscall"
	"unsafe"
)

var (
	kernel32          = syscall.NewLazyDLL("kernel32.dll")
	procCreateMutexW  = kernel32.NewProc("CreateMutexW")
	procCreateEventW  = kernel32.NewProc("CreateEventW")
	procOpenEventW    = kernel32.NewProc("OpenEventW")
	procSetEvent      = kernel32.NewProc("SetEvent")
	procWaitForSingle = kernel32.NewProc("WaitForSingleObject")
)

const (
	errorAlreadyExists = 183
	synchronize        = 0x00100000
	eventModify        = 0x0002
	waitInfinite       = 0xFFFFFFFF
)

var (
	// The mutex has to outlive Acquire: closing the handle would release the
	// single-instance claim.
	instance uintptr

	mu       sync.Mutex
	showEvt  uintptr
	activate func()
)

// Acquire reports whether this process is the only one. A later process asks
// the running copy to show itself and gets false, which means "leave now".
func Acquire(id string) bool {
	name := "Local\\" + id + "-instance"
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return true
	}
	h, _, callErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(p)))
	if h == 0 {
		// Without a mutex there is nothing to decide with; starting is better
		// than refusing to run.
		return true
	}
	if errno, ok := callErr.(syscall.Errno); ok && errno == errorAlreadyExists {
		notify(id)
		return false
	}
	instance = h

	// The event belongs to the first process, created here so a launch that
	// arrives during start-up already has something to signal.
	if evName, err := syscall.UTF16PtrFromString("Local\\" + id + "-show"); err == nil {
		if ev, _, _ := procCreateEventW.Call(0, 0, 0, uintptr(unsafe.Pointer(evName))); ev != 0 {
			mu.Lock()
			showEvt = ev
			mu.Unlock()
		}
	}
	return true
}

// OnActivate runs fn whenever another launch asks this process to show itself.
// fn is called on a goroutine of its own: window methods marshal themselves to
// the UI thread, so that is safe.
func OnActivate(fn func()) {
	mu.Lock()
	ev := showEvt
	activate = fn
	mu.Unlock()
	if ev == 0 {
		return
	}
	go func() {
		for {
			// Auto-reset event: the wait clears it for the next launch.
			if r, _, _ := procWaitForSingle.Call(ev, waitInfinite); r != 0 {
				return
			}
			mu.Lock()
			fn := activate
			mu.Unlock()
			if fn != nil {
				fn()
			}
		}
	}()
}

// notify wakes the running copy, if it is far enough along to be listening.
func notify(id string) {
	p, err := syscall.UTF16PtrFromString("Local\\" + id + "-show")
	if err != nil {
		return
	}
	h, _, _ := procOpenEventW.Call(eventModify|synchronize, 0, uintptr(unsafe.Pointer(p)))
	if h == 0 {
		return
	}
	procSetEvent.Call(h)
	syscall.CloseHandle(syscall.Handle(h))
}
