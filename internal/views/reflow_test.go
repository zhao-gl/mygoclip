package views

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestSelectionDoesNotReflow guards the row layout: choosing a row may only
// paint it, never change its height or push the rows below it around.
func TestSelectionDoesNotReflow(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.PanelView, 372, 552)

	boxes := func() []ui.Rect {
		out := make([]ui.Rect, len(app.rows))
		for i := range app.rows {
			box, ok := tt.Find(app.rows[i].Preview)
			if !ok {
				t.Fatalf("row %d is not on screen", i)
			}
			out[i] = box
		}
		return out
	}

	app.selected = 0
	tt.Frame()
	before := boxes()

	app.selected = 1
	tt.Frame()
	after := boxes()

	for i := range before {
		if before[i].Y != after[i].Y || before[i].H != after[i].H {
			t.Fatalf("row %d moved or changed height with the choice: %v -> %v", i, before[i], after[i])
		}
	}
}
