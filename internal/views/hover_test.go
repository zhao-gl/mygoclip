package views

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestHoverDoesNotReflow guards the row layout: pointing at a row reveals its
// pin button, which must not make the row taller or move the rows below it.
func TestHoverDoesNotReflow(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.PanelView, 372, 552)
	app.selected = 0
	tt.Frame()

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

	before := boxes()
	target := before[1]
	tt.Move(target.X+target.W/2, target.Y+target.H/2)
	tt.Frame()
	after := boxes()

	for i := range before {
		if before[i].Y != after[i].Y || before[i].H != after[i].H {
			t.Fatalf("row %d moved or changed height on hover: %v -> %v", i, before[i], after[i])
		}
	}
}
