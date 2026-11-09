package views

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestPinTogglesFromTheRow pins a row and then clicks its pin again: the row
// must go back to unpinned.
func TestPinTogglesFromTheRow(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.PanelView, 372, 552)

	id := app.rows[1].ID
	if err := app.st.Pin(id, true); err != nil {
		t.Fatal(err)
	}
	app.refresh()
	tt.Frame()

	box, ok := tt.Find("固定")
	if !ok {
		t.Fatal("no pin button on screen")
	}
	tt.ClickAt(box.X+box.W/2, box.Y+box.H/2)
	tt.Frame()

	it, _ := app.st.Get(id)
	if it.Pinned {
		t.Fatalf("row %d is still pinned after clicking its pin", id)
	}
}
