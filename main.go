// Command mygoclip is a clipboard manager for the desktop: a 372×552 panel
// that lists what you copied, searchable and filterable, plus a settings
// window. It is built with MyGo's native UI — no HTML, no webview — and keeps
// its history in one bbolt file.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"mygoclip/assets"
	"mygoclip/internal/clip"
	"mygoclip/internal/single"
	"mygoclip/internal/store"
	"mygoclip/internal/views"
)

// appID names the single-instance mutex, the tray icon and the log's subject.
const appID = "mygoclip"

func main() {
	log.SetFlags(0)
	// A background app should sit small: collecting sooner costs a little CPU
	// on a machine that is idle anyway, and keeps the heap from doubling.
	debug.SetGCPercent(50)

	dir, err := dataDir()
	if err != nil {
		fatal(err)
	}
	// The app is built as a GUI program, so there is no console to read: keep
	// what would have gone there in a file beside the history.
	if f, err := os.OpenFile(filepath.Join(dir, "mygoclip.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
		defer f.Close()
		log.SetOutput(f)
	}

	// One copy only, decided before the history file is opened: bbolt locks
	// that file, so a second copy would sit out a two-second timeout and then
	// fail. The newcomer instead asks the running copy to come forward.
	if !single.Acquire(appID) {
		return
	}

	st, err := store.Open(filepath.Join(dir, "history.db"))
	if err != nil {
		fatal(fmt.Errorf("打开历史数据库失败: %w", err))
	}
	defer st.Close()

	app := views.NewApp(st)

	// The saved appearance applies from the first frame.
	mygo.Theme.SetSource(views.ThemeSource(st.Settings().Theme))

	mygo.App.WhenReady(func() {
		bg := "#18181b"
		if !mygo.Theme.IsDark() {
			bg = "#ffffff"
		}
		panel := mygo.NewWindow(mygo.WindowOptions{
			Title:           "mygoclip",
			Width:           372,
			Height:          552,
			Frameless:       true,
			DisableResize:   true,
			AlwaysOnTop:     true,
			CornerRadius:    8,
			BackgroundColor: bg,
			Hidden:          true,
			Content:         ui.View(app.PanelView),
		})
		_ = panel.SetIcon(assets.Icon)
		app.BindPanels(panel, nil)
		app.SetAutoRunHooks(mygo.App.OpenAtLogin, mygo.App.SetOpenAtLogin)

		// A second launch opens this panel instead of a second copy. Update
		// hands the call to the UI thread, so the waiter goroutine is safe.
		single.OnActivate(func() { panel.Update(app.ShowPanel) })

		// The tray is where the app lives while the panel is hidden; start
		// hidden when the system launched the app at login.
		if tray, err := newTray(app); err != nil {
			log.Printf("托盘图标未创建: %v", err)
		} else {
			mygo.App.OnWillQuit(func(*mygo.QuitEvent) { tray.Destroy() })
		}
		if !mygo.App.WasOpenedAtLogin() {
			app.ShowPanel()
		}

		// The saved shortcut, from any application.
		app.SetShortcutRegistrar(func(accel string) error {
			mygo.GlobalShortcut.UnregisterAll()
			return mygo.GlobalShortcut.Register(accel, app.Toggle)
		})
		if err := app.RegisterCurrentShortcut(); err != nil {
			log.Printf("全局快捷键未注册: %v", err)
		}

		// Capture what is copied. The store never touches the UI, so the
		// poller hands its result over with Window.Update.
		watcher := clip.New(st)
		app.SetIgnore(watcher.Ignore)
		watcher.Start(func() { panel.Update(app.OnCaptured) })
		mygo.App.OnQuit(func() { watcher.Stop() })
	})

	if err := mygo.App.Run(); err != nil {
		fatal(err)
	}
}

// fatal reports a startup failure the user can see: a GUI build has nowhere to
// print it.
func fatal(err error) {
	log.Println(err)
	reportFatal(err.Error())
	os.Exit(1)
}

// newTray puts the clipboard icon in the notification area, with the three
// actions the window controls would otherwise carry.
func newTray(app *views.App) (*mygo.Tray, error) {
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "mygoclip",
		Icon:    assets.Tray,
		ToolTip: "mygoclip · " + app.PanelShortcut(),
	})
	if err != nil {
		return nil, err
	}
	// Three short rows, no separator: native menus add their own padding, so
	// keeping the list to the three actions is what makes it compact.
	tray.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: "显示面板", Click: func(*mygo.MenuItem, *mygo.Window) { app.ShowPanel() }},
		{Label: "设置", Click: func(*mygo.MenuItem, *mygo.Window) { app.OpenSettings() }},
		{Label: "退出", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	}))
	// A left click brings the panel up; the menu stays on the right button.
	tray.OnClick(app.ShowPanel)
	return tray, nil
}

func dataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "mygoclip")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}
