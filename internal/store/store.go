// Package store keeps the clipboard history on disk.
//
// Design: one bbolt file (a single B+tree file, pure Go, mmap reads, ACID
// writes, no cgo and no server process). Metadata and payload live in
// separate buckets so that the panel can load a full page of rows without
// touching a single byte of the text or image blobs: the list only reads
// Item, and Content is read lazily when a row is pasted.
//
// A SHA-256 prefix of every payload is kept in a hash bucket, which makes
// de-duplication an O(1) index lookup instead of a table scan, and the same
// index is held in memory so the poller never opens a read transaction to
// ask "have I seen this before?".
package store

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	bolt "go.etcd.io/bbolt"
)

// Kind is what a history entry holds.
type Kind uint8

const (
	KindText Kind = iota
	KindCode
	KindLink
	KindImage
	KindFile
)

// Label is the name the panel shows for the kind.
func (k Kind) Label() string {
	switch k {
	case KindCode:
		return "代码"
	case KindLink:
		return "链接"
	case KindImage:
		return "图片"
	case KindFile:
		return "文件"
	default:
		return "文本"
	}
}

// Item is one clipboard entry without its payload.
type Item struct {
	ID      uint64 `json:"id"`
	Kind    Kind   `json:"kind"`
	Preview string `json:"preview"`
	Source  string `json:"source"`
	Size    int64  `json:"size"`
	Hash    string `json:"hash"`
	Pinned  bool   `json:"pinned"`
	Created int64  `json:"created"` // unix milliseconds

	// Haystack is the lower-cased text search runs on. It is rebuilt when
	// the store loads, so it never takes room in the file.
	Haystack string `json:"-"`
}

// Settings are the preferences the settings page edits.
type Settings struct {
	MaxItems  int    `json:"max_items"`
	Dedupe    bool   `json:"dedupe"`
	Pause     bool   `json:"pause"`
	Compact   bool   `json:"compact"`
	Theme     string `json:"theme"`      // system, light or dark
	AutoRun   bool   `json:"-"`          // mirrors the system's login item
	PanelKey  string `json:"panel_key"`  // global shortcut
	SearchKey string `json:"search_key"` // in-app search shortcut
}

// DefaultSettings is what a fresh install starts with.
func DefaultSettings() Settings {
	return Settings{
		MaxItems:  500,
		Dedupe:    true,
		Compact:   false,
		Theme:     "system",
		PanelKey:  "Ctrl+Shift+V",
		SearchKey: "Ctrl+F",
	}
}

var (
	bItems  = []byte("items")
	bBlobs  = []byte("blobs")
	bHashes = []byte("hashes")
	bMeta   = []byte("meta")

	keySeq      = []byte("seq")
	keySettings = []byte("settings")
)

// Store is the history, held in one file.
type Store struct {
	path string
	db   *bolt.DB

	mu       sync.RWMutex
	items    []Item // newest first
	index    map[string]uint64
	seq      uint64
	settings Settings
}

// Open opens (and creates) the history file.
// openTimeout is how long Open waits for the file lock. A second instance is
// refused by the single-instance guard long before this, so the wait only
// covers a stale handle.
var openTimeout = 2 * time.Second

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := bolt.Open(path, 0o600, &bolt.Options{Timeout: openTimeout})
	if err != nil {
		// bbolt only says "timeout", which reads like a bug. It means the
		// file is locked by another process.
		if errors.Is(err, bolt.ErrTimeout) {
			return nil, fmt.Errorf("数据库被占用（%s），可能已有一个 mygoclip 在运行", path)
		}
		return nil, err
	}
	s := &Store{path: path, db: db, index: make(map[string]uint64), settings: DefaultSettings()}
	if err := db.Update(func(tx *bolt.Tx) error {
		for _, name := range [][]byte{bItems, bBlobs, bHashes, bMeta} {
			if _, err := tx.CreateBucketIfNotExists(name); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		db.Close()
		return nil, err
	}
	if err := s.load(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Path is where the history file lives.
func (s *Store) Path() string { return s.path }

func (s *Store) load() error {
	return s.db.View(func(tx *bolt.Tx) error {
		meta := tx.Bucket(bMeta)
		if raw := meta.Get(keySettings); raw != nil {
			if err := json.Unmarshal(raw, &s.settings); err != nil {
				s.settings = DefaultSettings()
			}
		}
		if raw := meta.Get(keySeq); len(raw) == 8 {
			s.seq = binary.BigEndian.Uint64(raw)
		}
		return tx.Bucket(bItems).ForEach(func(k, v []byte) error {
			var it Item
			if err := json.Unmarshal(v, &it); err != nil {
				return nil // a torn record is skipped, not fatal
			}
			it.Haystack = haystack(it.Preview, it.Source)
			s.items = append(s.items, it)
			s.index[it.Hash] = it.ID
			if it.ID > s.seq {
				s.seq = it.ID
			}
			return nil
		})
	})
}

// Close flushes and closes the file.
func (s *Store) Close() error { return s.db.Close() }

// Items returns the history, newest first. The slice is shared: callers
// read it, they never append to or reorder it.
func (s *Store) Items() []Item {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.items
}

// Settings returns a copy of the current preferences.
func (s *Store) Settings() Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings
}

// SaveSettings writes the preferences and enforces the new history limit.
func (s *Store) SaveSettings(in Settings) error {
	s.mu.Lock()
	s.settings = in
	raw, err := json.Marshal(in)
	if err != nil {
		s.mu.Unlock()
		return err
	}
	err = s.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(bMeta).Put(keySettings, raw)
	})
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.Prune(in.MaxItems)
}

// Get returns one item by ID.
func (s *Store) Get(id uint64) (Item, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, it := range s.items {
		if it.ID == id {
			return it, true
		}
	}
	return Item{}, false
}

// Has reports whether the payload is already in the history.
func (s *Store) Has(hash string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.index[hash]
	return ok
}

// Put stores a payload. When the same bytes are already in the history and
// de-duplication is on, the existing entry moves to the top instead of a new
// one being written, which is what makes repeated copies cheap.
func (s *Store) Put(kind Kind, preview, source string, payload []byte) (Item, bool, error) {
	hash := Hash(payload)
	now := time.Now().UnixMilli()

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.settings.Dedupe {
		if id, ok := s.index[hash]; ok {
			it, err := s.touchLocked(id, source, now)
			if err != nil {
				return Item{}, false, err
			}
			return it, false, nil
		}
	}

	s.seq++
	it := Item{
		ID:       s.seq,
		Kind:     kind,
		Preview:  preview,
		Source:   source,
		Size:     int64(len(payload)),
		Hash:     hash,
		Created:  now,
		Haystack: haystack(preview, source),
	}
	metaRaw, err := json.Marshal(it)
	if err != nil {
		return Item{}, false, err
	}
	id := make([]byte, 8)
	binary.BigEndian.PutUint64(id, it.ID)
	sum := make([]byte, 8)
	copy(sum, []byte(it.Hash))

	err = s.db.Update(func(tx *bolt.Tx) error {
		if err := tx.Bucket(bItems).Put(id, metaRaw); err != nil {
			return err
		}
		if err := tx.Bucket(bBlobs).Put(id, payload); err != nil {
			return err
		}
		if err := tx.Bucket(bHashes).Put(sum, id); err != nil {
			return err
		}
		seq := make([]byte, 8)
		binary.BigEndian.PutUint64(seq, s.seq)
		return tx.Bucket(bMeta).Put(keySeq, seq)
	})
	if err != nil {
		s.seq--
		return Item{}, false, err
	}

	s.items = append([]Item{it}, s.items...)
	s.index[hash] = it.ID

	max := s.settings.MaxItems
	if max > 0 && len(s.items) > max {
		s.mu.Unlock()
		err := s.Prune(max)
		s.mu.Lock()
		return it, true, err
	}
	return it, true, nil
}

// touchLocked moves an existing entry to the top and refreshes its time.
func (s *Store) touchLocked(id uint64, source string, now int64) (Item, error) {
	pos := -1
	for i := range s.items {
		if s.items[i].ID == id {
			pos = i
			break
		}
	}
	if pos < 0 {
		return Item{}, errors.New("store: entry vanished")
	}
	it := s.items[pos]
	it.Created = now
	if source != "" {
		it.Source = source
		it.Haystack = haystack(it.Preview, it.Source)
	}
	metaRaw, err := json.Marshal(it)
	if err != nil {
		return Item{}, err
	}
	key := make([]byte, 8)
	binary.BigEndian.PutUint64(key, it.ID)
	if err := s.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(bItems).Put(key, metaRaw)
	}); err != nil {
		return Item{}, err
	}
	copy(s.items[1:pos+1], s.items[:pos])
	s.items[0] = it
	return it, nil
}

// Content reads a payload. Only pasting pays for this.
func (s *Store) Content(id uint64) ([]byte, error) {
	key := make([]byte, 8)
	binary.BigEndian.PutUint64(key, id)
	var out []byte
	err := s.db.View(func(tx *bolt.Tx) error {
		v := tx.Bucket(bBlobs).Get(key)
		if v == nil {
			return errors.New("store: missing payload")
		}
		out = append([]byte(nil), v...)
		return nil
	})
	return out, err
}

// Pin marks an entry pinned, so pruning and clearing keep it.
func (s *Store) Pin(id uint64, pinned bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	pos := -1
	for i := range s.items {
		if s.items[i].ID == id {
			pos = i
			break
		}
	}
	if pos < 0 {
		return errors.New("store: unknown entry")
	}
	it := s.items[pos]
	it.Pinned = pinned
	raw, err := json.Marshal(it)
	if err != nil {
		return err
	}
	key := make([]byte, 8)
	binary.BigEndian.PutUint64(key, it.ID)
	if err := s.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(bItems).Put(key, raw)
	}); err != nil {
		return err
	}
	s.items[pos] = it
	return nil
}

// Delete drops one entry and its payload.
func (s *Store) Delete(id uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.deleteLocked(id)
}

func (s *Store) deleteLocked(id uint64) error {
	pos := -1
	for i := range s.items {
		if s.items[i].ID == id {
			pos = i
			break
		}
	}
	if pos < 0 {
		return nil
	}
	it := s.items[pos]
	key := make([]byte, 8)
	binary.BigEndian.PutUint64(key, it.ID)
	sum := []byte(it.Hash)
	err := s.db.Update(func(tx *bolt.Tx) error {
		if err := tx.Bucket(bItems).Delete(key); err != nil {
			return err
		}
		if err := tx.Bucket(bBlobs).Delete(key); err != nil {
			return err
		}
		return tx.Bucket(bHashes).Delete(sum)
	})
	if err != nil {
		return err
	}
	s.items = append(s.items[:pos], s.items[pos+1:]...)
	delete(s.index, it.Hash)
	return nil
}

// Touch marks an entry as used just now and moves it to the top of the
// history, which is what copying it again means.
func (s *Store) Touch(id uint64) (Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pos := -1
	for i := range s.items {
		if s.items[i].ID == id {
			pos = i
			break
		}
	}
	if pos < 0 {
		return Item{}, errors.New("store: unknown entry")
	}
	it := s.items[pos]
	it.Created = time.Now().UnixMilli()
	raw, err := json.Marshal(it)
	if err != nil {
		return Item{}, err
	}
	key := make([]byte, 8)
	binary.BigEndian.PutUint64(key, it.ID)
	if err := s.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(bItems).Put(key, raw)
	}); err != nil {
		return Item{}, err
	}
	copy(s.items[1:pos+1], s.items[:pos])
	s.items[0] = it
	return it, nil
}

// Clear empties the history, keeping the pinned entries.
func (s *Store) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := make([]Item, 0, len(s.items))
	for _, it := range s.items {
		if it.Pinned {
			kept = append(kept, it)
		}
	}
	err := s.db.Update(func(tx *bolt.Tx) error {
		items := tx.Bucket(bItems)
		blobs := tx.Bucket(bBlobs)
		hashes := tx.Bucket(bHashes)
		for _, it := range s.items {
			if it.Pinned {
				continue
			}
			key := make([]byte, 8)
			binary.BigEndian.PutUint64(key, it.ID)
			if err := items.Delete(key); err != nil {
				return err
			}
			if err := blobs.Delete(key); err != nil {
				return err
			}
			if err := hashes.Delete([]byte(it.Hash)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.items = kept
	s.index = make(map[string]uint64, len(kept))
	for _, it := range kept {
		s.index[it.Hash] = it.ID
	}
	return nil
}

// Prune keeps at most max entries, dropping the oldest unpinned ones first.
func (s *Store) Prune(max int) error {
	if max <= 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.items) <= max {
		return nil
	}
	// Newest first: walk from the end, which is the oldest.
	victims := make([]uint64, 0, len(s.items)-max)
	budget := len(s.items) - max
	for i := len(s.items) - 1; i >= 0 && budget > 0; i-- {
		if s.items[i].Pinned {
			continue
		}
		victims = append(victims, s.items[i].ID)
		budget--
	}
	var firstErr error
	for _, id := range victims {
		if err := s.deleteLocked(id); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// SortPinned orders items pinned first, then newest first.
func SortPinned(items []Item) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Pinned != items[j].Pinned {
			return items[i].Pinned
		}
		return items[i].Created > items[j].Created
	})
}

// Stats reports how many entries are kept and how large the file is.
func (s *Store) Stats() (count int, bytes int64) {
	s.mu.RLock()
	count = len(s.items)
	s.mu.RUnlock()
	if fi, err := os.Stat(s.path); err == nil {
		bytes = fi.Size()
	}
	return count, bytes
}

// Hash identifies a payload by its first 12 SHA-256 bytes.
func Hash(payload []byte) string {
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:12])
}

// KindOf guesses what a text payload is, so the panel can filter and icon it.
func KindOf(text string) Kind {
	switch {
	case isLink(text):
		return KindLink
	case looksLikeCode(text):
		return KindCode
	default:
		return KindText
	}
}

// Preview turns a payload into the one line a row shows.
func Preview(text string, limit int) string {
	line := text
	if i := strings.IndexAny(line, "\r\n"); i >= 0 {
		line = line[:i]
	}
	line = strings.Join(strings.Fields(line), " ")
	if line == "" {
		line = strings.Join(strings.Fields(text), " ")
	}
	return Truncate(line, limit)
}

// Truncate cuts a string to n runes, ending it with an ellipsis.
func Truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n]) + "…"
}

func haystack(parts ...string) string {
	return strings.ToLower(strings.Join(parts, " "))
}

func isLink(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) == 0 || strings.ContainsAny(s, " \r\n") {
		return false
	}
	for _, p := range []string{"http://", "https://", "www."} {
		if strings.HasPrefix(strings.ToLower(s), p) {
			return true
		}
	}
	return false
}

func looksLikeCode(s string) bool {
	if !strings.Contains(s, "\n") {
		return false
	}
	markers := []string{
		"func ", "package ", "import ", "return ", "const ", "var ",
		"class ", "def ", "public ", "private ", "=>", "};", ");",
		"#include", "</", "SELECT ", "CREATE TABLE",
	}
	for _, m := range markers {
		if strings.Contains(s, m) {
			return true
		}
	}
	return false
}
