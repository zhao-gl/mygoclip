package views

import (
	"fmt"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// SettingsView is the second window: the same tokens, a wider column.
func (a *App) SettingsView(c *ui.Context) {
	a.applyTheme(c)
	if a.scOpen {
		a.recordTick(c)
	}
	p := a.pal
	bar := c.TitleBar()

	ui.Column(c).Fill().Background(p.bg).Children(func() {
		ui.Row(c).Height(max(bar.Height, titlebarH)).
			Padding(0, bar.Right+6, 0, bar.Left+6).Gap(6).
			BorderWidth(0, 0, 1, 0).BorderColor(p.hairline).DragWindow().
			Children(func() {
				if a.iconBtn(c, iconBack, "返回列表").Clicked() && a.settingsWin != nil {
					a.settingsWin.Close()
				}
				ui.Text(c, "设置").FontSize(12.5).TextColor(p.text)
				ui.Spacer(c)
				if a.iconBtn(c, iconMin, "最小化").Clicked() && a.settingsWin != nil {
					a.settingsWin.Minimize()
				}
				if a.iconBtn(c, iconClose, "关闭设置").Clicked() && a.settingsWin != nil {
					a.settingsWin.Close()
				}
			})

		body := ui.Scroll(c).Grow(1).Padding(2, settingsPad, settingsPad, settingsPad)
		body.Children(func() { a.settingsBody(c) })

		if a.scOpen {
			a.shortcutDialog(c)
		}
	})
}

func (a *App) settingsBody(c *ui.Context) {
	p := a.pal

	a.sectionLabel(c, "通用")
	rows := []func(){
		func() {
			a.settingRow(c, "最大历史记录", "", func() {
				if ui.Select(c, &a.limitLabel, limitLabels).Label("最大历史记录").Changed() {
					for i, l := range limitLabels {
						if l == a.limitLabel {
							a.prefs.MaxItems = limitOptions[i]
							break
						}
					}
					_ = a.savePrefs()
				}
			})
		},
		func() {
			a.settingRow(c, "忽略重复内容", "相同内容只保留最新一条", func() {
				if ui.Switch(c, &a.prefs.Dedupe).Label("忽略重复内容").Changed() {
					_ = a.savePrefs()
				}
			})
		},
		func() {
			a.settingRow(c, "快捷键", "", func() {
				if a.linkButton(c, a.panelCombo.String(), "编辑快捷键").Clicked() {
					a.openShortcutDialog()
				}
			})
		},
	}
	if a.autoRunSet != nil {
		auto := func() {
			a.settingRow(c, "开机时自动启动", "登录系统后在后台常驻", func() {
				if ui.Switch(c, &a.prefs.AutoRun).Label("开机时自动启动").Changed() {
					if err := a.autoRunSet(a.prefs.AutoRun); err != nil {
						a.prefs.AutoRun = !a.prefs.AutoRun
						c.Toast("无法写入开机启动项")
						return
					}
					_ = a.savePrefs()
				}
			})
		}
		rows = append([]func(){auto}, rows...)
	}
	a.group(c, rows)

	a.sectionLabel(c, "外观")
	a.group(c, []func(){
		func() {
			a.settingRow(c, "主题", "", func() {
				if a.segmented(c, &a.themeChoice, themeLabels, 240) {
					a.prefs.Theme = themeValues[a.themeChoice]
					_ = a.savePrefs()
				}
			})
		},
		func() {
			a.settingRow(c, "紧凑行高", "列表里一屏看到更多条目", func() {
				if ui.Switch(c, &a.prefs.Compact).Label("紧凑行高").Changed() {
					_ = a.savePrefs()
				}
			})
		},
	})

	a.sectionLabel(c, "隐私")
	a.group(c, []func(){
		func() {
			a.settingRow(c, "暂停记录", "暂不写入新的剪贴项", func() {
				if ui.Switch(c, &a.prefs.Pause).Label("暂停记录").Changed() {
					_ = a.savePrefs()
				}
			})
		},
		func() {
			a.settingRow(c, "清除全部历史", "固定到顶部的条目会保留", func() {
				b := ui.ButtonBase(c).Height(24).Padding(0, 8).Radius(4).Label("清除全部历史")
				if b.Hovered() {
					b.Background(p.dangerSoft)
				}
				b.Children(func() {
					ui.Text(c, "清除").FontSize(11.5).TextColor(p.danger)
				})
				if b.Clicked() {
					n, _ := a.st.Stats()
					_ = a.st.Clear()
					a.refresh()
					if a.panel != nil {
						a.panel.Invalidate()
					}
					if n == 0 {
						c.Toast("没有可清除的记录")
					} else {
						c.Toast(fmt.Sprintf("已清除 %d 条历史", n))
					}
				}
			})
		},
	})

	count, bytes := a.st.Stats()
	ui.Column(c).AlignItems(ui.Center).Gap(6).Padding(14, 0, 0, 0).Children(func() {
		ui.Textf(c, "mygoclip %s · MyGo %s", Version, mygoVersion).
			FontSize(10).LetterSpacing(0.3).TextColor(p.faint)
		b := ui.ButtonBase(c).Height(18).Padding(0, 4).Radius(4).Label("打开数据目录").FocusRing(false)
		if b.Hovered() {
			b.Background(p.surfaceHover)
		}
		b.Children(func() {
			ui.Textf(c, "%d 条记录 · %s · 打开数据目录", count, humanBytes(bytes)).
				FontSize(10).TextColor(p.muted)
		})
		if b.Clicked() {
			mygo.Shell.ShowItemInFolder(a.st.Path())
		}
	})
}

// ---- shortcut dialog ----

func (a *App) shortcutDialog(c *ui.Context) {
	p := a.pal
	dim := ui.RGBA(9, 9, 11, 0.45)
	if !a.isDark() {
		dim = ui.RGBA(16, 24, 40, 0.28)
	}
	ui.Overlay(c, func() {
		back := ui.Row(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
			Background(dim).Justify(ui.Center).AlignItems(ui.Center).Modal()
		back.Children(func() {
			dlg := ui.Column(c).Width(324).Radius(4).Border(1, p.border).Background(p.bg).
				Shadow(0, 18, 44, 0, ui.RGBA(0, 0, 0, 0.45))
			dlg.Children(func() {
				ui.Row(c).Padding(9, 8, 4, 12).Justify(ui.SpaceBetween).AlignItems(ui.Center).
					Children(func() {
						ui.Text(c, "快捷键").FontSize(12.5).TextColor(p.text)
						if a.iconBtn(c, iconClose, "关闭").Clicked() {
							a.closeShortcutDialog()
						}
					})
				ui.Column(c).Padding(2, 8, 6, 8).Gap(2).Children(func() {
					a.shortcutRow(c, "panel", "唤出面板")
					a.shortcutRow(c, "search", "聚焦搜索")
				})
				ui.Row(c).Padding(8, 10, 9, 12).Gap(10).Justify(ui.SpaceBetween).
					AlignItems(ui.Center).BorderWidth(1, 0, 0, 0).BorderColor(p.hairline).
					Children(func() {
						col := p.muted
						if a.scHintErr {
							col = p.danger
						}
						ui.Text(c, a.scHint).FontSize(10).TextColor(col).Grow(1)
						primary := ui.ButtonBase(c).Height(24).Padding(0, 9).Radius(4).
							Label("完成").FocusRing(false)
						primary.Background(p.accent)
						primary.Children(func() {
							ui.Text(c, "完成").FontSize(11.5).TextColor(ui.Hex("#ffffff"))
						})
						if primary.Clicked() {
							a.closeShortcutDialog()
						}
					})
			})
		})
		if back.PressedOutside() {
			a.closeShortcutDialog()
		}
		if back.OverlayShortcut(0, ui.KeyEscape) {
			if a.recording != "" {
				a.cancelRecording()
			} else {
				a.closeShortcutDialog()
			}
		}
	})
}

func (a *App) shortcutRow(c *ui.Context, name, label string) {
	p := a.pal
	recording := a.recording == name
	row := ui.ButtonBase(c).Height(34).Padding(0, 8).Radius(4).Label(label).FocusRing(false)
	switch {
	case recording:
		row.Background(p.accentSoft).Border(1, p.accentLine)
	case row.Hovered():
		row.Background(p.surface)
	}
	row.Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(p.text).Grow(1)
		if recording {
			parts := heldModifierLabels(c.Modifiers())
			if len(parts) == 0 {
				ui.Text(c, "按下组合键…").FontSize(10.5).TextColor(p.accent)
			} else {
				a.keycaps(c, parts, true)
			}
			return
		}
		a.keycaps(c, a.comboFor(name).labels(), false)
	})
	if row.Clicked() && !recording {
		a.recording = name
		a.scHint = "按下新的组合键，Esc 取消"
		a.scHintErr = false
	}
}

func (a *App) comboFor(name string) combo {
	if name == "search" {
		return a.searchCombo
	}
	return a.panelCombo
}

func heldModifierLabels(mods ui.Modifiers) []string {
	var parts []string
	if mods&(ui.Ctrl|ui.Super) != 0 {
		if runtime.GOOS == "darwin" {
			parts = append(parts, "Cmd")
		} else {
			parts = append(parts, "Ctrl")
		}
	}
	if mods&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	if mods&ui.Shift != 0 {
		parts = append(parts, "Shift")
	}
	return parts
}

// keycaps draws a combination as key caps joined by "+", with an ellipsis
// while the user is still holding the modifiers.
func (a *App) keycaps(c *ui.Context, parts []string, recording bool) {
	p := a.pal
	ui.Row(c).Gap(3).AlignItems(ui.Center).Children(func() {
		for i, part := range parts {
			if i > 0 {
				ui.Text(c, "+").FontSize(10).TextColor(p.faint)
			}
			a.keycap(c, part)
		}
		if recording {
			if len(parts) > 0 {
				ui.Text(c, "+").FontSize(10).TextColor(p.faint)
			}
			ui.Text(c, "…").FontSize(10.5).TextColor(p.accent)
		}
	})
}

// ---- building blocks ----

func (a *App) linkButton(c *ui.Context, value, label string) ui.Element {
	p := a.pal
	b := ui.ButtonBase(c).Height(24).Padding(0, 4).Gap(3).Radius(4).Label(label).FocusRing(false)
	if b.Hovered() {
		b.Background(p.surfaceHover)
	}
	b.Children(func() {
		ui.Text(c, value).FontSize(11).TextColor(p.muted).SingleLine()
		ui.Icon(c, iconChevron).Size(12, 12).TextColor(p.muted)
	})
	return b
}

func (a *App) sectionLabel(c *ui.Context, s string) {
	ui.Text(c, s).FontSize(10.5).LetterSpacing(0.6).TextColor(a.pal.muted).
		Padding(10, 2, 5, 2)
}

// group draws the bordered card, with hairlines between its rows.
func (a *App) group(c *ui.Context, rows []func()) {
	p := a.pal
	ui.Column(c).Border(1, p.border).Radius(rowRadius).Background(p.group).Children(func() {
		for i, row := range rows {
			if i > 0 {
				ui.Box(c).Height(1).Background(p.hairline)
			}
			row()
		}
	})
}

func (a *App) settingRow(c *ui.Context, title, desc string, right func()) {
	p := a.pal
	ui.Row(c).Padding(8, 10).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Children(func() {
			ui.Text(c, title).FontSize(12.5).TextColor(p.text)
			if desc != "" {
				ui.Text(c, desc).FontSize(10.5).TextColor(p.muted)
			}
		})
		right()
	})
}

func (a *App) keycap(c *ui.Context, s string) {
	p := a.pal
	ui.Box(c).Height(20).MinWidth(20).Padding(0, 5).Radius(3).Border(1, p.border).
		Background(p.surface).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
		ui.Text(c, s).FontSize(10).TextColor(p.text)
	})
}
