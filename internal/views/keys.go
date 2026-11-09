package views

import (
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"
)

// combo is one keyboard shortcut, stored the way the settings dialog shows
// and records it: the three modifiers the design offers plus a key name.
type combo struct {
	Ctrl  bool // Ctrl, or Command on macOS
	Alt   bool
	Shift bool
	Key   string // "V", "F5", "Space"
}

type keyEntry struct {
	key  ui.Key
	name string
}

var keyTable = buildKeyTable()

func buildKeyTable() []keyEntry {
	entries := []keyEntry{
		{ui.KeyA, "A"}, {ui.KeyB, "B"}, {ui.KeyC, "C"}, {ui.KeyD, "D"}, {ui.KeyE, "E"},
		{ui.KeyF, "F"}, {ui.KeyG, "G"}, {ui.KeyH, "H"}, {ui.KeyI, "I"}, {ui.KeyJ, "J"},
		{ui.KeyK, "K"}, {ui.KeyL, "L"}, {ui.KeyM, "M"}, {ui.KeyN, "N"}, {ui.KeyO, "O"},
		{ui.KeyP, "P"}, {ui.KeyQ, "Q"}, {ui.KeyR, "R"}, {ui.KeyS, "S"}, {ui.KeyT, "T"},
		{ui.KeyU, "U"}, {ui.KeyV, "V"}, {ui.KeyW, "W"}, {ui.KeyX, "X"}, {ui.KeyY, "Y"},
		{ui.KeyZ, "Z"},
		{ui.Key0, "0"}, {ui.Key1, "1"}, {ui.Key2, "2"}, {ui.Key3, "3"}, {ui.Key4, "4"},
		{ui.Key5, "5"}, {ui.Key6, "6"}, {ui.Key7, "7"}, {ui.Key8, "8"}, {ui.Key9, "9"},
		{ui.KeyF1, "F1"}, {ui.KeyF2, "F2"}, {ui.KeyF3, "F3"}, {ui.KeyF4, "F4"},
		{ui.KeyF5, "F5"}, {ui.KeyF6, "F6"}, {ui.KeyF7, "F7"}, {ui.KeyF8, "F8"},
		{ui.KeyF9, "F9"}, {ui.KeyF10, "F10"}, {ui.KeyF11, "F11"}, {ui.KeyF12, "F12"},
		{ui.KeySpace, "Space"},
		{ui.KeyEnter, "Enter"},
		{ui.KeyBackspace, "Backspace"},
		{ui.KeyDelete, "Delete"},
		{ui.KeyUp, "Up"}, {ui.KeyDown, "Down"},
		{ui.KeyLeft, "Left"}, {ui.KeyRight, "Right"},
		{ui.KeyHome, "Home"}, {ui.KeyEnd, "End"},
	}
	return entries
}

func nameOf(k ui.Key) (string, bool) {
	for _, e := range keyTable {
		if e.key == k {
			return e.name, true
		}
	}
	return "", false
}

func keyOf(name string) (ui.Key, bool) {
	for _, e := range keyTable {
		if strings.EqualFold(e.name, name) {
			return e.key, true
		}
	}
	return 0, false
}

// String is what the settings row shows: "Ctrl + Shift + V".
func (c combo) String() string {
	parts := c.labels()
	return strings.Join(parts, " + ")
}

// Short is what the panel's field badge shows: "Ctrl F".
func (c combo) Short() string {
	return strings.Join(c.labels(), " ")
}

func (c combo) labels() []string {
	var out []string
	if c.Ctrl {
		if runtime.GOOS == "darwin" {
			out = append(out, "Cmd")
		} else {
			out = append(out, "Ctrl")
		}
	}
	if c.Alt {
		out = append(out, "Alt")
	}
	if c.Shift {
		out = append(out, "Shift")
	}
	if c.Key != "" {
		out = append(out, c.Key)
	}
	return out
}

// mods is the in-app modifier mask; on macOS the command key counts as Ctrl.
func (c combo) mods() ui.Modifiers {
	var m ui.Modifiers
	if c.Ctrl {
		m |= ui.Cmd
	}
	if c.Alt {
		m |= ui.Alt
	}
	if c.Shift {
		m |= ui.Shift
	}
	return m
}

func (c combo) key() (ui.Key, bool) { return keyOf(c.Key) }

// accelerator is the form mygo.GlobalShortcut registers.
func (c combo) accelerator() string {
	var parts []string
	if c.Ctrl {
		parts = append(parts, "CmdOrCtrl")
	}
	if c.Alt {
		parts = append(parts, "Alt")
	}
	if c.Shift {
		parts = append(parts, "Shift")
	}
	key := c.Key
	if key == "Delete" {
		key = "Delete"
	}
	parts = append(parts, key)
	return strings.Join(parts, "+")
}

// stored is what settings keeps: "Ctrl+Shift+V".
func (c combo) stored() string {
	var parts []string
	if c.Ctrl {
		parts = append(parts, "Ctrl")
	}
	if c.Alt {
		parts = append(parts, "Alt")
	}
	if c.Shift {
		parts = append(parts, "Shift")
	}
	parts = append(parts, c.Key)
	return strings.Join(parts, "+")
}

func (c combo) equal(o combo) bool {
	return c.Ctrl == o.Ctrl && c.Alt == o.Alt && c.Shift == o.Shift &&
		strings.EqualFold(c.Key, o.Key)
}

func (c combo) usable() bool {
	if c.Key == "" {
		return false
	}
	if _, ok := c.key(); !ok {
		return false
	}
	return c.Ctrl || c.Alt || c.Shift
}

// parseCombo reads what was stored in settings, falling back when the text
// does not name a shortcut this app can handle.
func parseCombo(s string, fallback combo) combo {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	var out combo
	for _, raw := range strings.Split(s, "+") {
		token := strings.TrimSpace(raw)
		switch strings.ToLower(token) {
		case "ctrlorcmd", "cmdorctrl", "ctrl", "cmd", "command", "control":
			out.Ctrl = true
		case "alt", "option", "opt":
			out.Alt = true
		case "shift":
			out.Shift = true
		default:
			if k, ok := keyOf(token); ok {
				if name, ok := nameOf(k); ok {
					out.Key = name
				}
			}
		}
	}
	if !out.usable() {
		return fallback
	}
	return out
}

var (
	defaultPanelCombo  = combo{Ctrl: true, Shift: true, Key: "V"}
	defaultSearchCombo = combo{Ctrl: true, Key: "F"}
)
