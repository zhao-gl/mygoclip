package views

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"mygoclip/assets"
	"mygoclip/internal/paste"
	"mygoclip/internal/store"
)

// App is the state both windows read: the history filter, the row selection
// and the preferences. It lives for the whole run, never per frame.
type App struct {
	st  *store.Store
	pal palette

	panel       *mygo.Window
	settingsWin *mygo.Window

	prefs store.Settings

	query    string
	filter   int
	rows     []store.Item
	selected int
	list     ui.ListState
	search   ui.Handle

	limitChoice int
	limitLabel  string
	themeChoice int

	// prevTarget is the window the user was in before the panel opened: what
	// a copy pastes back into, when it still exists.
	prevTarget uintptr

	// What the rows asked for while they built, applied once the list is done:
	// changing the collection mid-build reorders the rows under the builder.
	// 0 is nothing chosen.
	menuCopy   uint64
	menuDelete uint64
	pinToggle  uint64

	panelCombo  combo
	searchCombo combo
	scOpen      bool
	recording   string // "", "panel" or "search"
	scHint      string
	scHintErr   bool

	// ignore tells the poller that a clipboard write came from this app, so
	// pasting an old row does not push it back to the top.
	ignore func(hash string)

	// registerShortcut installs the global shortcut; main supplies it, so the
	// views stay testable without a running app.
	registerShortcut func(accel string) error

	// autoRunSet/autoRunGet reach the system's login item; main supplies them,
	// for the same reason.
	autoRunGet func() bool
	autoRunSet func(bool) error
}

var limitOptions = []int{100, 500, 1000, 5000}

var limitLabels = []string{"100 条", "500 条", "1000 条", "5000 条"}

var themeLabels = []string{"跟随系统", "浅色", "深色"}

var themeValues = []string{"system", "light", "dark"}

// NewApp builds the state from what the store has on disk.
func NewApp(st *store.Store) *App {
	a := &App{st: st, prefs: st.Settings(), selected: 0}
	a.panelCombo = parseCombo(a.prefs.PanelKey, defaultPanelCombo)
	a.searchCombo = parseCombo(a.prefs.SearchKey, defaultSearchCombo)
	a.syncChoices()
	a.refresh()
	return a
}

func (a *App) syncChoices() {
	a.limitChoice = 1
	for i, n := range limitOptions {
		if n == a.prefs.MaxItems {
			a.limitChoice = i
		}
	}
	a.limitLabel = limitLabels[a.limitChoice]
	a.themeChoice = 0
	for i, v := range themeValues {
		if v == a.prefs.Theme {
			a.themeChoice = i
		}
	}
}

// SetIgnore wires the poller's suppression hook.
func (a *App) SetIgnore(fn func(hash string)) { a.ignore = fn }

// BindPanels gives the views the windows they show and hide.
func (a *App) BindPanels(panel, settings *mygo.Window) {
	a.panel, a.settingsWin = panel, settings
}

func (a *App) isDark() bool {
	switch a.prefs.Theme {
	case "light":
		return false
	case "dark":
		return true
	}
	return mygo.Theme.IsDark()
}

func (a *App) applyTheme(c *ui.Context) {
	dark := a.isDark()
	if dark {
		a.pal = darkPalette
	} else {
		a.pal = lightPalette
	}
	c.SetTheme(themeFor(dark))
}

func (a *App) windowBackground() string {
	if a.isDark() {
		return "#18181b"
	}
	return "#ffffff"
}

func (a *App) syncWindowChrome() {
	bg := a.windowBackground()
	if a.panel != nil {
		a.panel.SetBackgroundColor(bg)
	}
	if a.settingsWin != nil {
		a.settingsWin.SetBackgroundColor(bg)
	}
}

// refresh recomputes the rows the list shows. It runs on every frame that
// can change them, and is O(n) over the in-memory metadata only — payloads
// are never touched here.
func (a *App) refresh() {
	items := a.st.Items()
	q := strings.ToLower(strings.TrimSpace(a.query))

	rows := make([]store.Item, 0, len(items))
	for _, it := range items {
		if !a.matchFilter(it) {
			continue
		}
		if q != "" && !strings.Contains(it.Haystack, q) {
			continue
		}
		rows = append(rows, it)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Pinned != rows[j].Pinned {
			return rows[i].Pinned
		}
		return rows[i].Created > rows[j].Created
	})

	selID := uint64(0)
	if a.selected >= 0 && a.selected < len(a.rows) {
		selID = a.rows[a.selected].ID
	}
	a.rows = rows
	a.selected = -1
	for i := range rows {
		if rows[i].ID == selID {
			a.selected = i
			break
		}
	}
	if a.selected < 0 && len(rows) > 0 {
		a.selected = 0
	}
}

func (a *App) matchFilter(it store.Item) bool {
	switch a.filter {
	case 1:
		return it.Kind == store.KindText || it.Kind == store.KindCode
	case 2:
		return it.Kind == store.KindLink
	case 3:
		return it.Kind == store.KindImage
	case 4:
		return it.Kind == store.KindFile
	default:
		return true
	}
}

// OnCaptured runs after the poller stored something new.
func (a *App) OnCaptured() {
	a.refresh()
	if a.panel != nil {
		a.panel.Invalidate()
	}
}

// ShowPanel brings the list up, focused, with the whole history shown.
func (a *App) ShowPanel() {
	if a.panel == nil {
		return
	}
	a.refresh()
	// Remember where the user came from before the panel takes the focus, so
	// choosing a row can paste back into it.
	if !a.panel.IsVisible() {
		a.prevTarget = paste.Foreground()
	}
	// With the settings window open the panel stays a step below it, so the
	// page the user is working in is never covered.
	a.panel.SetAlwaysOnTop(a.settingsWin == nil)
	a.panel.Show()
	a.panel.Focus()
}

// HidePanel sends the list away; the app keeps running in the background.
func (a *App) HidePanel() {
	if a.panel != nil {
		a.panel.Hide()
	}
}

// Toggle is what the global shortcut runs.
func (a *App) Toggle() {
	if a.panel == nil {
		return
	}
	if a.panel.IsVisible() && a.panel.IsFocused() {
		a.panel.Hide()
		return
	}
	a.ShowPanel()
}

// ToggleSettings is what the gear does: the second click closes the page it
// opened.
func (a *App) ToggleSettings() {
	if a.settingsWin != nil {
		a.settingsWin.Close()
		return
	}
	a.OpenSettings()
}

// OpenSettings shows the settings window, creating it the first time.
func (a *App) OpenSettings() {
	if a.settingsWin != nil {
		a.settingsWin.Show()
		a.settingsWin.Focus()
		return
	}
	opts := mygo.WindowOptions{
		Title:             "mygoclip 设置",
		Width:             396,
		Height:            514,
		DisableResize:     true,
		DisableMaximize:   true,
		TitleBarStyle:     mygo.TitleBarHidden,
		HideWindowButtons: true,
		BackgroundColor:   a.windowBackground(),
		Content:           ui.View(a.SettingsView),
	}
	if x, y, ok := a.settingsPosition(); ok {
		opts.X, opts.Y = x, y
	}
	a.settingsWin = mygo.NewWindow(opts)
	_ = a.settingsWin.SetIcon(assets.Icon)

	// The panel floats over every window by design. While the settings page
	// is open it steps back, or the panel would sit on top of that page.
	if a.panel != nil {
		a.panel.SetAlwaysOnTop(false)
	}

	win := a.settingsWin
	win.OnClosed(func() {
		a.settingsWin = nil
		if a.panel != nil {
			a.panel.SetAlwaysOnTop(true)
		}
	})
}

// settingsPosition puts the settings window beside the panel, so the two
// never overlap: to its right where the screen has room, else to its left.
func (a *App) settingsPosition() (int, int, bool) {
	if a.panel == nil {
		return 0, 0, false
	}
	b := a.panel.Bounds()
	if b.Width <= 0 || b.Height <= 0 {
		return 0, 0, false
	}
	area := mygo.Screen.PrimaryDisplay().WorkArea
	const gap, width, height = 12, 396, 514

	x := b.X + b.Width + gap
	if x+width > area.X+area.Width {
		x = b.X - width - gap
	}
	if x < area.X {
		return 0, 0, false
	}
	y := b.Y
	if y+height > area.Y+area.Height {
		y = area.Y + area.Height - height
	}
	if y < area.Y {
		y = area.Y
	}
	return x, y, true
}

// PanelShortcut is the panel's combination as text, for the tray tooltip.
func (a *App) PanelShortcut() string { return a.panelCombo.String() }

// SetAutoRunHooks lets main wire the system's login item. Without them the
// settings page hides the switch, as it does in tests.
func (a *App) SetAutoRunHooks(get func() bool, set func(bool) error) {
	a.autoRunGet, a.autoRunSet = get, set
	if get != nil {
		a.prefs.AutoRun = get()
	}
}

// SetShortcutRegistrar tells the views how to install the global shortcut.
func (a *App) SetShortcutRegistrar(fn func(accel string) error) {
	a.registerShortcut = fn
}

// RegisterCurrentShortcut installs the combination the user chose.
func (a *App) RegisterCurrentShortcut() error {
	if a.registerShortcut == nil || !a.panelCombo.usable() {
		return nil
	}
	return a.registerShortcut(a.panelCombo.accelerator())
}

func (a *App) openShortcutDialog() {
	a.scOpen = true
	a.recording = ""
	a.scHint = "点击某一项后按下新的组合键，Esc 取消"
	a.scHintErr = false
}

func (a *App) closeShortcutDialog() {
	a.scOpen = false
	a.recording = ""
	a.scHint = ""
	a.scHintErr = false
}

func (a *App) cancelRecording() {
	a.recording = ""
	a.scHint = "点击某一项后按下新的组合键，Esc 取消"
	a.scHintErr = false
}

// recordTick reads what is held while a shortcut is being recorded. There is
// no key event to hook: the view reads the keys held, and MyGo draws a frame
// as they change.
func (a *App) recordTick(c *ui.Context) {
	if a.recording == "" {
		return
	}
	held := c.KeysDown()
	for _, k := range held {
		if k == ui.KeyTab {
			a.cancelRecording()
			return
		}
	}
	mods := c.Modifiers()
	for _, k := range held {
		name, ok := nameOf(k)
		if !ok {
			continue
		}
		next := combo{
			Ctrl:  mods&(ui.Ctrl|ui.Super) != 0,
			Alt:   mods&ui.Alt != 0,
			Shift: mods&ui.Shift != 0,
			Key:   name,
		}
		if !next.Ctrl && !next.Alt && !next.Shift {
			a.scHint = "需要同时按住 Ctrl、Alt 或 Shift"
			a.scHintErr = true
			return
		}
		other, label := a.searchCombo, "聚焦搜索"
		if a.recording == "search" {
			other, label = a.panelCombo, "唤出面板"
		}
		if next.equal(other) {
			a.scHint = "与「" + label + "」冲突"
			a.scHintErr = true
			return
		}
		a.commitCombo(next)
		return
	}
}

func (a *App) commitCombo(next combo) {
	which := a.recording
	prevPanel, prevSearch := a.panelCombo, a.searchCombo
	if which == "panel" {
		a.panelCombo = next
		a.prefs.PanelKey = next.stored()
	} else {
		a.searchCombo = next
		a.prefs.SearchKey = next.stored()
	}
	if err := a.RegisterCurrentShortcut(); err != nil {
		a.panelCombo, a.searchCombo = prevPanel, prevSearch
		a.prefs.PanelKey, a.prefs.SearchKey = prevPanel.stored(), prevSearch.stored()
		_ = a.RegisterCurrentShortcut()
		a.scHint = "这个组合键被其他应用占用了"
		a.scHintErr = true
		return
	}
	_ = a.st.SaveSettings(a.prefs)
	a.recording = ""
	a.scHint = "已保存，Esc 关闭"
	a.scHintErr = false
}

// copyRow puts a row back on the system clipboard and hides the panel, which
// is what "paste" means for a panel app without a keystroke injector.
func (a *App) copyRow(it store.Item) error {
	data, err := a.st.Content(it.ID)
	if err != nil {
		return err
	}
	switch it.Kind {
	case store.KindImage:
		if err := mygo.Clipboard.WriteImage(data); err != nil {
			return err
		}
	case store.KindFile:
		paths := strings.Split(strings.TrimSpace(string(data)), "\n")
		if err := mygo.Clipboard.WriteFiles(paths...); err != nil {
			mygo.Clipboard.WriteText(string(data))
		}
	default:
		mygo.Clipboard.WriteText(string(data))
	}
	if a.ignore != nil {
		a.ignore(it.Hash)
	}
	// Using an entry makes it the newest one: its time restarts and it moves
	// to the top of the list, as if it had been copied again.
	if _, err := a.st.Touch(it.ID); err == nil {
		a.refresh()
		if a.panel != nil {
			a.panel.Invalidate()
		}
	}
	return nil
}

// useRow copies a row and, when the window the user came from can still take
// the focus, pastes it there; otherwise the text waits on the clipboard and the
// panel says so.
func (a *App) useRow(c *ui.Context, index int) {
	if index < 0 || index >= len(a.rows) {
		return
	}
	it := a.rows[index]
	if err := a.copyRow(it); err != nil {
		c.Toast("读取这一条失败")
		return
	}
	target := a.prevTarget
	if target == 0 || !paste.Alive(target) {
		c.Toast("已复制到剪贴板")
		return
	}
	a.HidePanel()
	// The keys go out once the panel is gone and the other window has the
	// focus back; PasteInto checks that before typing anything.
	go paste.PasteInto(target)
}

// copyRowOnly leaves the text on the clipboard, with a word about it.
func (a *App) copyRowOnly(c *ui.Context, it store.Item) {
	if err := a.copyRow(it); err != nil {
		c.Toast("读取这一条失败")
		return
	}
	c.Toast("已复制到剪贴板")
}

func (a *App) move(delta int) {
	if len(a.rows) == 0 {
		return
	}
	next := a.selected + delta
	if a.selected < 0 {
		next = 0
	}
	if next < 0 {
		next = 0
	}
	if next > len(a.rows)-1 {
		next = len(a.rows) - 1
	}
	a.selected = next
	a.list.ScrollIntoView(next)
	if a.panel != nil {
		a.panel.Invalidate()
	}
}

func (a *App) deleteSelected() {
	if a.selected < 0 || a.selected >= len(a.rows) {
		return
	}
	id := a.rows[a.selected].ID
	if err := a.st.Delete(id); err != nil {
		return
	}
	a.refresh()
	if a.panel != nil {
		a.panel.Invalidate()
	}
}

func (a *App) togglePin(id uint64) {
	it, ok := a.st.Get(id)
	if !ok {
		return
	}
	if err := a.st.Pin(id, !it.Pinned); err != nil {
		return
	}
	a.refresh()
	if a.panel != nil {
		a.panel.Invalidate()
	}
}

func (a *App) savePrefs() error {
	if err := a.st.SaveSettings(a.prefs); err != nil {
		return err
	}
	mygo.Theme.SetSource(themeSource(a.prefs.Theme))
	a.syncWindowChrome()
	a.refresh()
	if a.panel != nil {
		a.panel.Invalidate()
	}
	if a.settingsWin != nil {
		a.settingsWin.Invalidate()
	}
	return nil
}

func themeSource(mode string) mygo.ThemeSource {
	switch mode {
	case "light":
		return mygo.ThemeLight
	case "dark":
		return mygo.ThemeDark
	default:
		return mygo.ThemeSystem
	}
}

// ThemeSource maps a stored preference to the appearance the whole app uses,
// window chrome included.
func ThemeSource(mode string) mygo.ThemeSource { return themeSource(mode) }

// segmented draws the segmented control from SegmentedBase, so that the
// segments share the width equally and follow the panel's tokens. It
// returns true when the user chose another segment.
func (a *App) segmented(c *ui.Context, sel *int, labels []string, width float32) bool {
	p := a.pal
	seg := ui.SegmentedBase(c, sel, len(labels))
	track := seg.Track.Padding(2).Radius(7).
		Border(1, p.border).Background(p.surface)
	if width > 0 {
		track.Width(width)
	} else {
		track.FillWidth()
	}
	track.Children(func() {
		for i, label := range labels {
			s := seg.Segment(i).Grow(1).Height(22).Radius(3).Label(label).
				Justify(ui.Center).AlignItems(ui.Center)
			active := i == *sel
			if active {
				if a.isDark() {
					s.Background(p.surfacePressed)
				} else {
					s.Background(p.bg)
					s.Shadow(0, 1, 2, 0, ui.RGBA(16, 24, 40, 0.10))
				}
			}
			s.Children(func() {
				col := p.muted
				if active {
					col = p.text
				}
				ui.Text(c, label).FontSize(11.5).TextColor(col).SingleLine()
			})
		}
	})
	return track.Changed()
}

// applyRowActions applies what the rows reported while building them: a menu
// choice or a pin click. Doing it here, after the list, keeps the collection
// from changing under the loop that is walking it.
func (a *App) applyRowActions(c *ui.Context) {
	if id := a.pinToggle; id != 0 {
		a.pinToggle = 0
		a.togglePin(id)
	}
	if id := a.menuCopy; id != 0 {
		a.menuCopy = 0
		if it, ok := a.st.Get(id); ok {
			a.copyRowOnly(c, it)
		}
	}
	if id := a.menuDelete; id != 0 {
		a.menuDelete = 0
		_ = a.st.Delete(id)
		a.refresh()
		if a.panel != nil {
			a.panel.Invalidate()
		}
	}
}

// ---- small formatting helpers ----

func relTime(ms int64) string {
	t := time.UnixMilli(ms)
	now := time.Now()
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return fmt.Sprintf("%d 分钟前", int(d.Minutes()))
	}
	y, m, day := now.Date()
	yy, mm, dd := t.Date()
	yesterday := now.AddDate(0, 0, -1)
	yy2, mm2, dd2 := yesterday.Date()
	if yy == y && mm == m && dd == day {
		return fmt.Sprintf("%d 小时前", int(d.Hours()))
	}
	if yy == yy2 && mm == mm2 && dd == dd2 {
		return "昨天"
	}
	if d < 7*24*time.Hour {
		return fmt.Sprintf("%d 天前", int(d.Hours()/24))
	}
	return t.Format("01-02")
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGT"[exp])
}

func sourceLabel(s string) string {
	if s == "" {
		return "剪贴板"
	}
	return s
}
