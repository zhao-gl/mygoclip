package views

import "github.com/egoist/mygo/ui"

// palette holds the design tokens the UI was drawn with. MyGo has no style
// sheets: every element is styled from these values in the view, so the two
// windows cannot drift apart.
type palette struct {
	bg, surface, surfaceHover, surfacePressed ui.Color
	border, hairline, group                   ui.Color
	text, muted, faint                        ui.Color
	accent, accentSoft, accentLine            ui.Color
	danger, dangerSoft                        ui.Color
	rowHover, kbdBg                           ui.Color
	inverse, inverseText                      ui.Color
}

var darkPalette = palette{
	bg:             ui.Hex("#18181b"),
	surface:        ui.Hex("#27272a"),
	surfaceHover:   ui.Hex("#323236"),
	surfacePressed: ui.Hex("#3c3c41"),
	border:         ui.Hex("#3f3f46"),
	hairline:       ui.Hex("#2b2b30"),
	group:          ui.Hex("#1d1d20"),
	text:           ui.Hex("#f4f4f5"),
	muted:          ui.Hex("#a1a1aa"),
	faint:          ui.Hex("#6f6f78"),
	accent:         ui.Hex("#3b82f6"),
	accentSoft:     ui.RGBA(59, 130, 246, 0.14),
	accentLine:     ui.RGBA(59, 130, 246, 0.42),
	danger:         ui.Hex("#ef4444"),
	dangerSoft:     ui.RGBA(239, 68, 68, 0.12),
	rowHover:       ui.RGBA(255, 255, 255, 0.045),
	kbdBg:          ui.Hex("#232327"),
	inverse:        ui.Hex("#f4f4f5"),
	inverseText:    ui.Hex("#18181b"),
}

var lightPalette = palette{
	bg:             ui.Hex("#ffffff"),
	surface:        ui.Hex("#f4f4f5"),
	surfaceHover:   ui.Hex("#e9e9ec"),
	surfacePressed: ui.Hex("#dddde1"),
	border:         ui.Hex("#d9d9de"),
	hairline:       ui.Hex("#ededf0"),
	group:          ui.Hex("#fbfbfc"),
	text:           ui.Hex("#18181b"),
	muted:          ui.Hex("#71717a"),
	faint:          ui.Hex("#9b9ba3"),
	accent:         ui.Hex("#2563eb"),
	accentSoft:     ui.RGBA(37, 99, 235, 0.09),
	accentLine:     ui.RGBA(37, 99, 235, 0.34),
	danger:         ui.Hex("#dc2626"),
	dangerSoft:     ui.RGBA(220, 38, 38, 0.08),
	rowHover:       ui.RGBA(0, 0, 0, 0.035),
	kbdBg:          ui.Hex("#f4f4f5"),
	inverse:        ui.Hex("#18181b"),
	inverseText:    ui.Hex("#fafafa"),
}

// themeFor copies the built-in theme and repaints it with the tokens above.
func themeFor(dark bool) *ui.Theme {
	base := ui.DarkTheme()
	if !dark {
		base = ui.LightTheme()
	}
	t := *base
	p := darkPalette
	if !dark {
		p = lightPalette
	}
	t.Dark = dark
	t.Background = p.bg
	t.Surface = p.surface
	t.SurfaceHover = p.surfaceHover
	t.SurfacePressed = p.surfacePressed
	t.Border = p.border
	t.Text = p.text
	t.TextMuted = p.muted
	t.Accent = p.accent
	t.AccentHover = p.accent
	t.AccentPressed = p.accent
	t.AccentText = ui.Hex("#ffffff")
	t.InactiveAccent = p.accent
	t.Danger = p.danger
	t.Selection = ui.RGBA(59, 130, 246, 0.28)
	t.Scrollbar = p.border
	t.ScrollbarWidth = 6
	t.Radius = 4
	t.Spacing = 4
	t.FontSize = 13
	t.Inverse = p.inverse
	t.InverseText = p.inverseText
	return &t
}

// geometry shared by both windows.
const (
	rowRadius   = float32(4)
	windowPadX  = float32(10)
	titlebarH   = float32(36)
	settingsPad = float32(12)
)
