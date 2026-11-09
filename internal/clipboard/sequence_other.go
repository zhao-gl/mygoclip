//go:build !windows

package clipboard

// Sequence is 0 where the desktop keeps no clipboard counter; the watcher then
// compares content hashes instead.
func Sequence() uint32 { return 0 }
