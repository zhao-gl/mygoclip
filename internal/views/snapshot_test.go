package views

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"mygoclip/internal/store"
)

// TestSnapshots renders both windows to PNG when MYGOCLIP_SNAPSHOT is set, a
// manual check of the layout that needs no display.
func TestSnapshots(t *testing.T) {
	dir := os.Getenv("MYGOCLIP_SNAPSHOT")
	if dir == "" {
		t.Skip("set MYGOCLIP_SNAPSHOT to render previews")
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	seed := []struct {
		kind    store.Kind
		preview string
		source  string
		body    string
	}{
		{store.KindLink, "https://mygo.egoist.dev/docs/ui/list", "Chrome", "https://mygo.egoist.dev/docs/ui/list"},
		{store.KindCode, "ui.List(c, &app.list, len(app.items)).Grow(1).Rows(app.row)", "GoLand", "ui.List(c, &app.list, len(app.items)).Grow(1).Rows(app.row)"},
		{store.KindText, "明天上午十点在三楼会议室过一下这版交互稿，记得带上打印件。", "飞书", "明天上午十点在三楼会议室过一下这版交互稿，记得带上打印件。"},
		{store.KindImage, "截图 2026-11-09 15.21.04.png", "系统截图", "png"},
		{store.KindFile, "Q3 产品评审.pdf", "资源管理器", "/tmp/Q3 产品评审.pdf"},
		{store.KindText, "Radius 6 / Spacing 4 / accent #3b82f6 —— 面板按这套 token 走。", "VS Code", "Radius 6"},
		{store.KindText, "您好，您反馈的问题我们已经收到，会在 24 小时内处理并回复。", "企业微信", "您好"},
	}
	for _, s := range seed {
		if _, _, err := st.Put(s.kind, s.preview, s.source, []byte(s.body)); err != nil {
			t.Fatal(err)
		}
	}

	app := NewApp(st)
	app.prefs.Theme = "dark"
	// The real app wires the system login item; the snapshot shows the row.
	app.SetAutoRunHooks(func() bool { return false }, func(bool) error { return nil })

	shots := []struct {
		name string
		view func(*ui.Context)
		w, h int
	}{
		{"panel-dark", app.PanelView, 372, 552},
		{"settings-dark", app.SettingsView, 396, 514},
	}
	for _, shot := range shots {
		tt := ui.NewTester(shot.view, shot.w, shot.h)
		img := tt.Image()
		f, err := os.Create(filepath.Join(dir, shot.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}

	// A ListState serves one list at a time, so the light shot builds its own
	// App instead of reusing the tester above.
	light := NewApp(st)
	light.prefs.Theme = "light"
	tt := ui.NewTester(light.PanelView, 372, 552)
	f, err := os.Create(filepath.Join(dir, "panel-light.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
	f.Close()

	// The shortcut dialog, on its own tester.
	app.openShortcutDialog()
	app.recording = "panel"
	dlg := ui.NewTester(app.SettingsView, 396, 514)
	f, err = os.Create(filepath.Join(dir, "shortcut-dark.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, dlg.Image()); err != nil {
		t.Fatal(err)
	}
	f.Close()
}
