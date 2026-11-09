package views

import (
	"github.com/egoist/mygo/ui"

	"mygoclip/internal/store"
)

// PanelView is the list window: search, kind filter, rows and the status
// bar. It is a pure function of App's state.
func (a *App) PanelView(c *ui.Context) {
	a.applyTheme(c)
	a.refresh()
	p := a.pal

	if key, ok := a.searchCombo.key(); ok {
		c.OnWindowShortcut(a.searchCombo.mods(), key, func() { a.search.Focus() })
	}
	c.OnWindowShortcut(0, ui.KeyEscape, func() { a.HidePanel() })

	ui.Column(c).Fill().Background(p.bg).Children(func() {
		// Title bar: the window is frameless, so this row is what drags it.
		ui.Row(c).Height(titlebarH).Padding(0, 6, 0, 9).Gap(6).
			BorderWidth(0, 0, 1, 0).BorderColor(p.hairline).DragWindow().
			Children(func() {
				ui.Image(c, appLogo).Size(20, 20).Radius(4)
				ui.Text(c, "mygoclip").FontSize(12.5).TextColor(p.text)
				ui.Spacer(c)
				// Both buttons put the app in the notification area: the panel
				// is what comes back, not a taskbar window.
				if a.iconBtn(c, iconMin, "最小化到托盘").Clicked() {
					a.HidePanel()
				}
				if a.iconBtn(c, iconClose, "隐藏面板").Clicked() {
					a.HidePanel()
				}
			})

		// Search.
		ui.Column(c).Padding(10, 10, 7, 10).Children(func() {
			field := ui.Row(c).Height(30).Radius(rowRadius).Border(1, p.border).
				Background(p.surface).Padding(0, 8).Gap(7)
			field.Children(func() {
				ui.Icon(c, iconSearch).Size(13, 13).TextColor(p.muted)
				in := ui.TextInputBase(c, &a.query).Placeholder("搜索剪贴板").Grow(1).FontSize(13)
				in.Bind(&a.search)
				in.OnChange(func() {
					a.refresh()
					a.selected = 0
					if a.panel != nil {
						a.panel.Invalidate()
					}
				})
				a.kbd(c, a.searchCombo.Short())
			})
		})

		// Kind filter.
		ui.Column(c).Padding(0, 10, 8, 10).Children(func() {
			if a.segmented(c, &a.filter, []string{"全部", "文本", "链接", "图片", "文件"}, 0) {
				a.refresh()
				a.selected = 0
				if a.panel != nil {
					a.panel.Invalidate()
				}
			}
		})

		if len(a.rows) == 0 {
			ui.Column(c).Grow(1).Justify(ui.Center).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Icon(c, iconSearch).Size(20, 20).TextColor(p.faint)
				ui.Text(c, "没有匹配的剪贴项").FontSize(12).TextColor(p.muted)
			})
		} else {
			a.list.Key = func(i int) any { return a.rows[i].ID }

			l := ui.List(c, &a.list, len(a.rows)).Grow(1).Padding(2, 8, 8, 8).Gap(2)
			l.Rows(a.row)
			a.applyRowActions(c)

			// The rows are buttons of their own, so the keys are caught at the
			// window: they work whether the focus sits on a row or nowhere.
			c.OnWindowShortcut(0, ui.KeyDown, func() { a.move(1) })
			c.OnWindowShortcut(0, ui.KeyUp, func() { a.move(-1) })
			c.OnWindowShortcut(0, ui.KeyDelete, a.deleteSelected)
			c.OnWindowShortcut(ui.Cmd, ui.KeyC, func() {
				if a.selected >= 0 && a.selected < len(a.rows) {
					a.copyRowOnly(c, a.rows[a.selected])
				}
			})
		}

		// Status bar.
		ui.Row(c).Height(34).Padding(0, 9, 0, 10).Justify(ui.SpaceBetween).
			BorderWidth(1, 0, 0, 0).BorderColor(p.hairline).Children(func() {
			ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
				a.hint(c, []string{"↑", "↓"}, "选择")
				a.hint(c, []string{"Del"}, "删除")
			})
			ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
				ui.Textf(c, "%d 项", len(a.rows)).FontSize(10.5).TextColor(p.muted)
				gear := "打开设置"
				if a.settingsWin != nil {
					gear = "关闭设置"
				}
				if a.iconBtn(c, iconGear, gear).Clicked() {
					a.ToggleSettings()
				}
			})
		})
	})
}

// row builds one history entry. It only reads metadata: the payload stays on
// disk until the row is used. The row is a button without a look, so it takes
// clicks and the keyboard focus while it still draws the panel's own hover and
// choice instead of the list's built-in accent fill.
func (a *App) row(r ui.ListRow) {
	c := r.Context
	p := a.pal
	i := r.Index
	it := a.rows[i]

	padY := float32(6)
	if a.prefs.Compact {
		padY = 3
	}
	el := ui.ButtonBase(c).Radius(rowRadius).Padding(padY, 8, padY, 10).Gap(9).
		FocusRing(false).Label(it.Preview)
	hovered := el.Hovered()
	selected := a.selected == i
	// No border at all: a border that comes and goes with the choice would
	// change the row's height and re-flow the list.
	switch {
	case selected:
		el.Background(p.accentSoft)
	case hovered:
		el.Background(p.rowHover)
	}

	// Right-click: copy it back, or drop it, without hunting for the row.
	el.ContextMenu(func(m *ui.Menu) {
		if m.Item("复制").Shortcut(ui.Cmd, ui.KeyC).Chosen() {
			a.menuCopy = it.ID
		}
		if m.Item("删除").Shortcut(0, ui.KeyDelete).Chosen() {
			a.menuDelete = it.ID
		}
	})

	el.Children(func() {
		a.chip(c, it)

		ui.Column(c).Grow(1).Gap(1).Justify(ui.Center).Children(func() {
			txt := ui.Text(c, it.Preview).FontSize(12.5).SingleLine().TextColor(p.text)
			if it.Kind == store.KindCode {
				txt.Font("monospace").FontSize(11.5)
			}
			ui.Textf(c, "%s · %s", it.Kind.Label(), sourceLabel(it.Source)).
				FontSize(10.5).SingleLine().TextColor(p.muted)
		})

		side := ui.Column(c).AlignItems(ui.End).Justify(ui.SpaceBetween).AlignSelf(ui.Stretch)
		side.Children(func() {
			ui.Text(c, relTime(it.Created)).FontSize(10.5).TextColor(p.faint)
			// The pin keeps its room in every state: hiding it with
			// Invisible instead of not building it keeps the row's height, so
			// the pointer over a row never re-flows the list.
			b := ui.ButtonBase(c).Size(18, 18).Radius(4).Label("固定").FocusRing(false)
			if !it.Pinned && !hovered {
				b.Invisible()
			}
			if b.Hovered() {
				b.Background(p.surfaceHover)
			}
			b.Children(func() {
				col := p.faint
				if it.Pinned {
					col = p.accent
				}
				ui.Icon(c, iconPin).Size(13, 13).TextColor(col)
			})
			if b.Clicked() {
				a.pinToggle = it.ID
			}
		})
	})

	if el.DoubleClicked() {
		a.selected = i
		a.useRow(c, i)
		return
	}
	if el.Clicked() {
		a.selected = i
		if a.panel != nil {
			a.panel.Invalidate()
		}
	}
}

func (a *App) chip(c *ui.Context, it store.Item) {
	p := a.pal
	box := ui.Box(c).Size(26, 26).Radius(5).Border(1, p.hairline).
		Background(p.surface).Justify(ui.Center).AlignItems(ui.Center).Clip()
	box.Children(func() {
		if it.Kind == store.KindImage {
			ui.Box(c).Fill().Gradient(ui.Hex("#3b82f6"), ui.Hex("#a855f7"), 150)
			return
		}
		ui.Icon(c, iconFor(int(it.Kind))).Size(14, 14).TextColor(p.muted)
	})
}

func (a *App) iconBtn(c *ui.Context, ic *ui.SVG, label string) ui.Element {
	p := a.pal
	b := ui.ButtonBase(c).Size(24, 24).Radius(5).Label(label).FocusRing(false)
	if b.Hovered() {
		b.Background(p.surfaceHover)
	}
	b.Children(func() {
		ui.Icon(c, ic).Size(13, 13).TextColor(p.muted)
	})
	return b
}

func (a *App) kbd(c *ui.Context, s string) {
	p := a.pal
	ui.Box(c).Height(15).Radius(4).Border(1, p.border).Background(p.kbdBg).
		Padding(0, 4).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
		ui.Text(c, s).FontSize(9.5).TextColor(p.muted)
	})
}

func (a *App) hint(c *ui.Context, keys []string, label string) {
	p := a.pal
	ui.Row(c).Gap(3).AlignItems(ui.Center).Children(func() {
		for _, k := range keys {
			a.kbd(c, k)
		}
		ui.Text(c, label).FontSize(10.5).TextColor(p.muted)
	})
}
