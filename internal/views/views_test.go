package views

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"mygoclip/internal/store"
)

func newTestApp(t *testing.T) *App {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if _, _, err := st.Put(store.KindLink, "https://mygo.egoist.dev/docs/ui/list", "Chrome", []byte("https://mygo.egoist.dev/docs/ui/list")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.Put(store.KindCode, "ui.List(c, &app.list, len(app.items))", "GoLand", []byte("ui.List(c, &app.list, len(app.items))\nx := 1")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.Put(store.KindText, "明天上午十点在三楼会议室过一下交互稿", "飞书", []byte("明天上午十点在三楼会议室过一下交互稿")); err != nil {
		t.Fatal(err)
	}
	app := NewApp(st)
	app.prefs.Theme = "dark" // keeps the tests off the desktop's appearance
	return app
}

func TestPanelRendersHistory(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.PanelView, 372, 552)

	for _, want := range []string{"mygoclip", "全部", "文本", "链接", "图片", "文件", "3 项"} {
		if !tt.HasText(want) {
			t.Errorf("panel does not show %q; texts: %v", want, tt.Texts())
		}
	}
	if got := len(app.rows); got != 3 {
		t.Fatalf("rows = %d", got)
	}
	if app.selected != 0 {
		t.Fatalf("selected = %d, want the first row", app.selected)
	}
}

func TestClickChoosesRow(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.PanelView, 372, 552)

	second := app.rows[1].Preview
	if err := tt.Click(second); err != nil {
		t.Fatal(err)
	}
	if app.selected != 1 {
		t.Fatalf("selected = %d, want 1 after clicking row 2", app.selected)
	}
}

func TestSearchFiltersRows(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.PanelView, 372, 552)

	app.query = "会议室"
	tt.Frame()
	if len(app.rows) != 1 {
		t.Fatalf("rows = %d after searching, want 1", len(app.rows))
	}
	if !tt.HasText("1 项") {
		t.Errorf("count line not updated: %v", tt.Texts())
	}
}

func TestFilterSegmentChoosesLink(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.PanelView, 372, 552)

	if err := tt.Click("链接"); err != nil {
		t.Fatal(err)
	}
	if app.filter != 2 {
		t.Fatalf("filter = %d, want 2", app.filter)
	}
	if len(app.rows) != 1 || app.rows[0].Kind != store.KindLink {
		t.Fatalf("rows = %+v", app.rows)
	}
}

func TestDeleteKeyRemovesEntry(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.PanelView, 372, 552)

	if err := tt.Click(app.rows[0].Preview); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDelete)
	if len(app.st.Items()) != 2 {
		t.Fatalf("items = %d after Delete, want 2", len(app.st.Items()))
	}
}

func TestPinKeepsEntryOnTop(t *testing.T) {
	app := newTestApp(t)
	id := app.rows[2].ID
	app.togglePin(id)
	if got := app.rows[0].ID; got != id {
		t.Fatalf("pinned row is %d, want %d on top", got, id)
	}
}

func TestShortcutDialogRecords(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.SettingsView, 396, 514)

	if err := tt.Click("编辑快捷键"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"唤出面板", "聚焦搜索", "完成"} {
		if !tt.HasText(want) {
			t.Fatalf("dialog does not show %q: %v", want, tt.Texts())
		}
	}
	if err := tt.Click("唤出面板"); err != nil {
		t.Fatal(err)
	}
	if app.recording != "panel" {
		t.Fatalf("recording = %q", app.recording)
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyK)
	if app.panelCombo.Key != "K" || !app.panelCombo.Ctrl || !app.panelCombo.Shift {
		t.Fatalf("recorded %+v, want Ctrl+Shift+K", app.panelCombo)
	}
	if app.recording != "" {
		t.Fatalf("still recording: %q", app.recording)
	}
}

func TestRecordingWithoutModifierIsRejected(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.SettingsView, 396, 514)

	if err := tt.Click("编辑快捷键"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("聚焦搜索"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyK)
	if app.searchCombo.Key != "F" {
		t.Fatalf("search combo changed to %+v", app.searchCombo)
	}
	if !app.scHintErr {
		t.Fatalf("hint = %q err=%v", app.scHint, app.scHintErr)
	}
}

func TestComboParsing(t *testing.T) {
	got := parseCombo("Ctrl+Shift+V", defaultPanelCombo)
	if !got.equal(defaultPanelCombo) {
		t.Fatalf("parsed %+v", got)
	}
	if got.String() != "Ctrl + Shift + V" {
		t.Fatalf("displayed %q", got.String())
	}
	if got.accelerator() != "CmdOrCtrl+Shift+V" {
		t.Fatalf("accelerator %q", got.accelerator())
	}
	if fallback := parseCombo("nonsense", defaultSearchCombo); !fallback.equal(defaultSearchCombo) {
		t.Fatalf("fallback %+v", fallback)
	}
}

func TestSettingsWindowRenders(t *testing.T) {
	app := newTestApp(t)
	app.SetAutoRunHooks(func() bool { return false }, func(bool) error { return nil })
	tt := ui.NewTester(app.SettingsView, 396, 514)

	for _, want := range []string{"设置", "通用", "开机时自动启动", "外观", "隐私", "最大历史记录", "暂停记录", "3 条记录"} {
		if !tt.HasText(want) && !containsText(tt.Texts(), want) {
			t.Errorf("settings does not show %q; texts: %v", want, tt.Texts())
		}
	}
}

func containsText(texts []string, sub string) bool {
	for _, s := range texts {
		if len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0) {
			return true
		}
	}
	return false
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func TestContextMenuDeletesRow(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.PanelView, 372, 552)

	if err := tt.RightClick(app.rows[1].Preview); err != nil {
		t.Fatal(err)
	}
	menu := tt.Menu()
	if len(menu) != 2 || menu[0] != "复制" || menu[1] != "删除" {
		t.Fatalf("menu = %v, want [复制 删除]", menu)
	}
	if err := tt.ChooseMenuItem("删除"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := len(app.st.Items()); got != 2 {
		t.Fatalf("items = %d after deleting from the menu, want 2", got)
	}
}

// TestEnterDoesNotCopy pins the decision that Enter is not a copy key: if it
// ever copies again, this test reaches the real clipboard and panics.
func TestEnterDoesNotCopy(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.PanelView, 372, 552)

	if err := tt.Click(app.rows[0].Preview); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if got := len(app.rows); got != 3 {
		t.Fatalf("rows = %d after Enter, want 3", got)
	}
}
