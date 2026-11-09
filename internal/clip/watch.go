// Package clip watches the system clipboard and turns every change into a
// history entry.
//
// It polls instead of using a platform hook: MyGo exposes the clipboard but
// no change notification, and a 500 ms poll of a clipboard is cheaper than
// the native hooks it replaces (which need a message-only window and a
// cgo/C API on two platforms). Reads are marshalled to the UI thread by MyGo
// itself, so the loop stays a plain goroutine.
package clip

import (
	"fmt"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"mygoclip/internal/clipboard"
	"mygoclip/internal/source"
	"mygoclip/internal/store"
)

// Watcher polls the clipboard and writes what changed.
type Watcher struct {
	st   *store.Store
	tick time.Duration

	mu       sync.Mutex
	lastSeq  uint32
	lastText string
	lastFile string
	lastImg  string
	ignore   map[string]bool

	imageAt time.Time
	freedAt time.Time
	stop    chan struct{}
	once    sync.Once
}

// New returns a watcher for a store.
func New(st *store.Store) *Watcher {
	return &Watcher{st: st, tick: 500 * time.Millisecond, ignore: make(map[string]bool)}
}

// Ignore keeps the next read of hash from being recorded, so pasting an old
// entry does not push it to the top of the list.
func (w *Watcher) Ignore(hash string) {
	w.mu.Lock()
	w.ignore[hash] = true
	w.mu.Unlock()
}

// Start begins polling. notify runs after each stored entry, on the polling
// goroutine: the caller marshals it to the UI thread.
func (w *Watcher) Start(notify func()) {
	w.stop = make(chan struct{})
	go func() {
		t := time.NewTicker(w.tick)
		defer t.Stop()
		for {
			select {
			case <-w.stop:
				return
			case <-t.C:
				w.poll(notify)
			}
		}
	}()
}

// Stop ends polling.
func (w *Watcher) Stop() {
	w.once.Do(func() {
		if w.stop != nil {
			close(w.stop)
		}
	})
}

func (w *Watcher) poll(notify func()) {
	prefs := w.st.Settings()
	if prefs.Pause {
		return
	}
	// Windows counts clipboard changes: when the count has not moved, nothing
	// was copied, and neither text nor an image is read this tick. Without the
	// counter the hashes below do the same job.
	if seq := clipboard.Sequence(); seq != 0 {
		if seq == w.lastSequence() {
			return
		}
		w.setSequence(seq)
	}
	src := source.Active()
	if src == "mygoclip" {
		// The user is copying something out of this app's own window.
		return
	}

	if text := mygo.Clipboard.ReadText(); strings.TrimSpace(text) != "" {
		if w.changed(&w.lastText, store.Hash([]byte(text))) {
			if !w.consumeIgnore(store.Hash([]byte(text))) {
				_, _, err := w.st.Put(store.KindOf(text), store.Preview(text, 140), src, []byte(text))
				if err != nil {
					return
				}
				notify()
			}
		}
		return
	}

	if files, err := mygo.Clipboard.ReadFiles(); err == nil && len(files) > 0 {
		payload := strings.Join(files, "\n")
		if w.changed(&w.lastFile, store.Hash([]byte(payload))) {
			_, _, err := w.st.Put(store.KindFile, filePreview(files), src, []byte(payload))
			if err == nil {
				notify()
			}
		}
		return
	}

	// Reading an image is the expensive branch: the clipboard hands over a
	// decoded PNG, so it is tried at most every two seconds while an image
	// sits on the clipboard, and not at all for text, files or empties.
	if time.Since(w.imageAt) < 2*time.Second {
		return
	}
	w.imageAt = time.Now()
	png := mygo.Clipboard.ReadImage()
	if len(png) == 0 {
		return
	}
	if !w.changed(&w.lastImg, store.Hash(png)) {
		return
	}
	preview := "截图 " + time.Now().Format("2006-01-02 15.04.05") + ".png"
	_, _, err := w.st.Put(store.KindImage, preview, src, png)
	if err == nil {
		notify()
		if len(png) > 256<<10 {
			w.freeMemory()
		}
	}
}

// freeMemory hands the pages of a big image back to the system once the store
// has it, at most every twenty seconds: a screenshot can be tens of megabytes
// while it is decoded, and a tray app should not keep them.
func (w *Watcher) freeMemory() {
	w.mu.Lock()
	if time.Since(w.freedAt) < 20*time.Second {
		w.mu.Unlock()
		return
	}
	w.freedAt = time.Now()
	w.mu.Unlock()
	debug.FreeOSMemory()
}

func (w *Watcher) lastSequence() uint32 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.lastSeq
}

func (w *Watcher) setSequence(seq uint32) {
	w.mu.Lock()
	w.lastSeq = seq
	w.mu.Unlock()
}

func (w *Watcher) changed(last *string, hash string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if *last == hash {
		return false
	}
	*last = hash
	return true
}

func (w *Watcher) consumeIgnore(hash string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.ignore[hash] {
		delete(w.ignore, hash)
		return true
	}
	return false
}

func filePreview(files []string) string {
	first := filepath.Base(files[0])
	if len(files) == 1 {
		return first
	}
	return fmt.Sprintf("%s 等 %d 个文件", first, len(files))
}
