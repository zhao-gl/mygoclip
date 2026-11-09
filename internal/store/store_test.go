package store

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestPutKeepsPayloadLazy(t *testing.T) {
	s := open(t)
	it, inserted, err := s.Put(KindText, "hello", "Chrome", []byte("hello"))
	if err != nil || !inserted {
		t.Fatalf("put: %v inserted=%v", err, inserted)
	}
	if got := s.Items(); len(got) != 1 || got[0].ID != it.ID {
		t.Fatalf("items = %+v", got)
	}
	if got := s.Items()[0].Preview; got != "hello" {
		t.Fatalf("preview = %q", got)
	}
	data, err := s.Content(it.ID)
	if err != nil || string(data) != "hello" {
		t.Fatalf("content = %q, %v", data, err)
	}
}

func TestDedupeMovesToTop(t *testing.T) {
	s := open(t)
	first, _, _ := s.Put(KindText, "a", "Chrome", []byte("a"))
	second, _, _ := s.Put(KindText, "b", "Chrome", []byte("b"))
	again, inserted, err := s.Put(KindText, "a", "VS Code", []byte("a"))
	if err != nil || inserted {
		t.Fatalf("expected a de-duplicated write, inserted=%v err=%v", inserted, err)
	}
	if again.ID != first.ID {
		t.Fatalf("ids: %d vs %d", again.ID, first.ID)
	}
	items := s.Items()
	if len(items) != 2 || items[0].ID != first.ID || items[1].ID != second.ID {
		t.Fatalf("order = %+v", items)
	}
	if items[0].Source != "VS Code" {
		t.Fatalf("source = %q", items[0].Source)
	}
}

func TestPruneKeepsPinned(t *testing.T) {
	s := open(t)
	prefs := s.Settings()
	prefs.MaxItems = 3
	if err := s.SaveSettings(prefs); err != nil {
		t.Fatal(err)
	}
	pinned, _, _ := s.Put(KindText, "keep me", "", []byte("keep me"))
	if err := s.Pin(pinned.ID, true); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 6; i++ {
		if _, _, err := s.Put(KindText, fmt.Sprint(i), "", []byte(fmt.Sprint(i))); err != nil {
			t.Fatal(err)
		}
	}
	items := s.Items()
	if len(items) > 3 {
		t.Fatalf("pruned to %d, want at most 3", len(items))
	}
	found := false
	for _, it := range items {
		if it.ID == pinned.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("pinned entry was pruned")
	}
}

func TestClearKeepsPinned(t *testing.T) {
	s := open(t)
	keep, _, _ := s.Put(KindText, "keep", "", []byte("keep"))
	_, _, _ = s.Put(KindText, "drop", "", []byte("drop"))
	if err := s.Pin(keep.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := s.Clear(); err != nil {
		t.Fatal(err)
	}
	items := s.Items()
	if len(items) != 1 || items[0].ID != keep.ID {
		t.Fatalf("after clear = %+v", items)
	}
	if data, err := s.Content(keep.ID); err != nil || len(data) == 0 {
		t.Fatalf("pinned payload lost: %v", err)
	}
}

func TestKindOf(t *testing.T) {
	cases := map[string]Kind{
		"https://mygo.egoist.dev/docs/ui/list": KindLink,
		"func main() {\n\treturn\n}":           KindCode,
		"明天上午十点在三楼会议室":                         KindText,
	}
	for in, want := range cases {
		if got := KindOf(in); got != want {
			t.Errorf("KindOf(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestPreviewIsOneLine(t *testing.T) {
	if got := Preview("first line\nsecond line", 40); got != "first line" {
		t.Fatalf("preview = %q", got)
	}
	long := ""
	for i := 0; i < 30; i++ {
		long += "字"
	}
	if got := Preview(long, 10); len([]rune(got)) != 11 {
		t.Fatalf("truncated preview = %q", got)
	}
	if rel := time.Now().UnixMilli(); rel == 0 {
		t.Fatal("clock")
	}
}

func TestTouchMovesToTop(t *testing.T) {
	s := open(t)
	first, _, _ := s.Put(KindText, "a", "", []byte("a"))
	_, _, _ = s.Put(KindText, "b", "", []byte("b"))
	_, _, _ = s.Put(KindText, "c", "", []byte("c"))

	before, _ := s.Get(first.ID)
	touched, err := s.Touch(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if touched.Created <= before.Created {
		t.Fatalf("time did not move on: %d -> %d", before.Created, touched.Created)
	}
	items := s.Items()
	if items[0].ID != first.ID {
		t.Fatalf("items[0] = %d, want the touched %d", items[0].ID, first.ID)
	}
	if again, _ := s.Get(first.ID); again.Created != touched.Created {
		t.Fatalf("stored time %d, want %d", again.Created, touched.Created)
	}
}

// TestOpenTwiceSaysWhoHoldsTheLock: bbolt only reports "timeout"; the message
// has to name the real cause, or a second launch looks like a crash.
func TestOpenTwiceSaysWhoHoldsTheLock(t *testing.T) {
	old := openTimeout
	openTimeout = 150 * time.Millisecond
	t.Cleanup(func() { openTimeout = old })

	path := filepath.Join(t.TempDir(), "history.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { first.Close() })

	if _, err := Open(path); err == nil {
		t.Fatal("the second Open took the lock of a running store")
	} else if !strings.Contains(err.Error(), "已有一个 mygoclip") {
		t.Fatalf("err = %v, want a message about another instance", err)
	}
}
