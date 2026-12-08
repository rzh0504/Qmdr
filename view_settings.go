package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/rzh0504/qmdr/internal/qqmusic"
	"github.com/rzh0504/qmdr/internal/settings"
)

// settingsPageMount mounts the settings form: the groups whose fields the
// user edits are made once so their inputs keep focus, and the parts that
// follow the account or an update re-render on their own.
func (a *app) settingsPageMount(c *ui.Context, col colors) {
	ui.Column().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Padding(12, 20, 20, 18), s.Gap(18)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
				form := ui.Column().Style(s.Width(s.Fill), s.MaxWidth(720), s.Gap(22))
				form.Children(func() {
					ui.Dynamic(func() {
						_ = a.rev.Get()
						col := a.buildColors(c)
						a.settingsGroup(col, "账号", func() {
							a.accountSettings(col)
						})
					})
					ui.Dynamic(func() {
						_ = a.rev.Get()
						a.appearanceSettings(a.buildColors(c))
					})
					a.settingsGroup(col, "下载", func() {
						a.downloadSettings(col)
					})
					a.settingsGroup(col, "搜索", func() {
						a.settingRow(col, "搜索页显示榜单信息", "未搜索时显示热歌榜、飙升榜、新歌榜；关闭后不请求榜单，热搜词仍会加载", true, func() {
							toggleSwitch(col, &a.showExplore, func() {
								a.saveSettings()
								if a.showExplore {
									a.ensureExplore()
								}
							})
						})
					})
					a.settingsGroup(col, "关于", func() {
						a.aboutSettings(col)
					})
				})
			})
		})
	})
}

func (a *app) settingsGroup(col colors, title string, fn func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		groupTitle(col, title)
		group := ui.Column().Style(s.Width(s.Fill), s.Padding(2, 16))
		smoothFlat(group, col, 12, col.chip)
		group.Children(fn)
	})
}

func (a *app) settingRow(col colors, label, detail string, first bool, control func()) {
	if !first {
		divider(col)
	}
	ui.Row().Style(s.Width(s.Fill), s.MinHeight(46), s.Padding(11, 0), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(label).Style(s.FontSize(13), s.TextColor(col.text))
			if detail != "" {
				ui.Text(detail).Style(s.FontSize(12), s.TextColor(col.muted), s.LineHeight(1.35))
			}
		})
		ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(control)
	})
}

func (a *app) textField(col colors, value *string, placeholder string, width, height float32, onChange, onSubmit func()) ui.Element {
	sig := ui.NewSignal(*value)
	return textFieldSignal(col, sig, placeholder, width, height, func() {
		*value = sig.Peek()
		if onChange != nil {
			onChange()
		}
	}, onSubmit)
}

// textFieldSignal is the text field of a value kept in a signal: it
// survives rebuilds of the page around it with its text and focus.
// onChange runs on the user's edits only, not when the app writes the
// signal.
func textFieldSignal(col colors, value *ui.Signal[string], placeholder string, width, height float32, onChange, onSubmit func()) ui.Element {
	// A zero width makes the field share its row with siblings instead of
	// taking a fixed size.
	var frame ui.Element
	if width > 0 {
		frame = ui.Row().Style(s.Width(width), s.Height(height), s.Padding(0, 10), s.Align(s.Center))
	} else {
		frame = ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Height(height), s.Padding(0, 10), s.Align(s.Center))
	}
	var input *ui.TextInputElement
	frame.Children(func() {
		input = ui.TextInputBase(value).
			Placeholder(placeholder).
			OnSubmit(func() {
				if onSubmit != nil {
					onSubmit()
				}
			}).
			OnChange(func() {
				if onChange != nil {
					onChange()
				}
			})
		input.Label(placeholder)
		input.Style(s.FontSize(13), s.Grow(1), s.MinWidth(0), s.Height(height-4))
		input.FocusRing(false)
	})
	smoothField(frame, col, 7, col.control, col.fieldStroke, col.accent, func() bool { return input != nil && input.Focused() })
	return frame
}

func (a *app) accountSettings(col colors) {
	ui.Row().Style(s.Width(s.Fill), s.MinHeight(58), s.Padding(11, 0), s.Gap(10), s.Align(s.Center)).Children(func() {
		a.avatar(col, 34)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			title := "未登录"
			detail := "登录后可读取歌单并下载"
			if a.login.loggedIn {
				title = "Qmdr 账号"
				if a.login.nick != "" {
					title = a.login.nick
				}
				detail = a.login.userID
				vip := a.login.vip
				if (vip.SuperVIP || vip.GreenVip) && vip.Expiry != "" {
					detail += " · 会员至 " + vip.Expiry
				}
			}
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(title).Style(s.FontSize(13), s.FontWeight(400), s.TextColor(col.text), s.SingleLine(true), s.Ellipsis("…"), s.MaxWidth(240))
				if a.login.loggedIn {
					if label := a.vipLabel(); label != "" {
						vipBadge(col, a.vipColor(col), label)
					}
				}
				ui.Spacer()
			})
			ui.Text(detail).Style(s.FontSize(12), s.TextColor(col.muted))
		})
		if a.login.loggedIn {
			ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(col.green))
				ui.Text("已登录（"+a.login.loginType+"）").Style(s.FontSize(12), s.TextColor(col.muted))
			})
		}
	})
	if !a.login.loggedIn {
		a.settingRow(col, "登录方式", "", false, func() {
			primaryButton(col, iconLogin, "QQ 登录", func() {
				a.openQR("QQ")
			})
			secondaryButton(col, iconLogin, "微信登录", func() {
				a.openQR("微信")
			})
		})
	}
	a.settingRow(col, "本地凭证", "重新读取或导出保存的登录凭证", false, func() {
		ghostButton(col, iconRefresh, "重新加载", func() {
			a.reloadCredential()
		})
		ghostButton(col, iconExternal, "导出 JSON", func() {
			a.exportCredential()
		})
	})
	if a.login.loggedIn {
		a.settingRow(col, "退出登录", "", false, func() {
			ghostDangerButton(col, iconLogout, "退出登录", func() {
				a.login.confirmLogout.Set(true)
				a.refresh()
			})
		})
	}
}

// vipBadge is the small membership tag shown next to the account name.
func vipBadge(col colors, fg s.Color, label string) ui.Element {
	badge := ui.Row().Style(s.Height(18), s.Padding(0, 7), s.Radius(9), s.Align(s.Center), s.Background(fg.Alpha(0.12)), s.BorderWidth(1), s.BorderColor(fg.Alpha(0.30)))
	badge.Children(func() {
		ui.Text(label).Style(s.FontSize(10), s.FontWeight(600), s.TextColor(fg), s.SingleLine(true))
	})
	return badge
}

// vipColor follows the official badge hues: gold for SVIP, green for 绿钻.
func (a *app) vipColor(col colors) s.Color {
	if a.login.vip.SuperVIP {
		return col.vipGold
	}
	return col.vipGreen
}

// vipLabel is the membership tier shown beside the signed-in account.
func (a *app) vipLabel() string {
	vip := a.login.vip
	switch {
	case vip.SuperVIP:
		return "SVIP"
	case vip.GreenVip && vip.Level > 0:
		return fmt.Sprintf("绿钻 Lv.%d", vip.Level)
	case vip.GreenVip:
		return "绿钻"
	default:
		return ""
	}
}

func (a *app) logoutModal(col colors) {
	a.modal(col, a.login.confirmLogout, "退出登录", 380, func(close func()) {
		ui.Row().Style(s.Gap(10), s.Align(s.Start)).Children(func() {
			ui.Icon(iconAlert).Style(s.Width(20), s.Height(20), s.TextColor(col.gold))
			ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text("确定退出登录并清除本地凭据吗？").Style(s.FontSize(14), s.TextColor(col.text), s.LineHeight(1.35))
				ui.Text("本地保存的登录凭证会被删除，之后需要重新扫码登录。").Style(s.FontSize(12), s.TextColor(col.muted), s.LineHeight(1.35))
			})
		})
		ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			secondaryButton(col, nil, "取消", close)
			dangerButton(col, "退出登录", func() {
				close()
				a.logout()
			})
		})
	})
}

func (a *app) appearanceSettings(col colors) {
	a.settingsGroup(col, "外观", func() {
		a.settingRow(col, "主题", "", true, func() {
			stringSegmented(col, &a.appearance,
				[]string{"light", "dark", "system"},
				[]string{"亮色", "暗色", "跟随系统"},
				a.applyAppearance)
		})
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		groupTitle(col, "背景")
		ui.Row().Style(s.Gap(12), s.Wrap(true)).Children(func() {
			for _, w := range backgroundWashes {
				a.backgroundTile(col, w)
			}
		})
	})
}

func (a *app) applyAppearance() {
	a.saveSettings()
	mygo.Theme.SetSource(themeSource(a.appearance))
	// Apply the look before the re-render so every rebuilt region reads
	// the new theme, not the one still in effect.
	a.applyTheme(ui.Current())
	a.syncWindowBackground()
	a.bumpTheme()
	a.refresh()
}

func (a *app) backgroundTile(col colors, w wash) {
	selected := a.background == w.id
	tile := ui.ButtonBase().Style(s.Direction(s.Vertical), s.Width(104), s.Gap(8), s.Align(s.Stretch), s.Cursor(s.CursorPointer)).Label(w.name)
	tile.OnClick(func() {
		a.background = w.id
		a.saveSettings()
		a.applyTheme(ui.Current())
		a.syncWindowBackground()
		a.bumpTheme()
		a.refresh()
	})
	tile.Children(func() {
		swatch := ui.Box().Style(s.Width(104), s.Height(68))
		base, glow := w.gradients(col.dark)
		smoothGradientTile(swatch, col, 12, base, glow)
		swatch.Children(func() {
			ui.Box().Style(s.Position(s.Absolute), s.Top(12), s.Left(26), s.Right(8), s.Bottom(8), s.Radius(7), s.Background(col.card))
			ui.Box().Style(s.Position(s.Absolute), s.Top(20), s.Left(8), s.Width(12), s.Height(4), s.Radius(2), s.Background(col.faint.Alpha(0.5)))
			if selected {
				ui.Box().Style(s.Position(s.Absolute), s.Top(6), s.Right(6), s.Width(18), s.Height(18), s.Radius(9), s.Align(s.Center), s.Justify(s.Center), s.Background(col.accent)).Children(func() {
					ui.Icon(iconCheck).Style(s.Width(10), s.Height(10), s.TextColor(col.accentText))
				})
			}
		})
		labelColor, weight := col.muted, s.Weight(400)
		if selected {
			labelColor, weight = col.text, s.Weight(600)
		}
		ui.Text(w.name).Style(s.FontSize(13), s.TextColor(labelColor), s.FontWeight(weight), s.TextAlign(s.Center))
	})
}

func (a *app) downloadSettings(col colors) {
	a.settingRow(col, "下载目录", "", true, func() {
		textFieldSignal(col, a.downloadDirSig, "选择下载目录", 300, 30, func() {
			a.downloadDir = a.downloadDirSig.Peek()
			a.scheduleSettingsSave()
		}, a.saveSettingsNow)
		secondaryButton(col, iconFolder, "选择…", func() {
			a.pickDir()
		})
	})
	a.settingRow(col, "文件命名", "支持 {artist}、{album}、{title}，用 / 分目录", false, func() {
		textFieldSignal(col, a.nameTemplateSig, settings.DefaultNameTemplate, 300, 30, func() {
			a.nameTemplate = a.nameTemplateSig.Peek()
			a.scheduleSettingsSave()
		}, a.saveSettingsNow)
	})
	a.settingRow(col, "默认音质", "", false, func() {
		selectControl(col, &a.quality, qualityOptions, 160, col.control, func() {
			a.saveSettings()
		})
	})
	a.settingRow(col, "封面尺寸", "", false, func() {
		selectControl(col, &a.coverSize, coverSizeOptions, 100, col.control, func() {
			a.saveSettings()
		})
	})
	a.settingRow(col, "下载并发", "同时下载的歌曲数量", false, func() {
		stepperControl(col, &a.concurrency, 1, 8, 1, func() {
			a.saveSettings()
		})
	})
	a.settingRow(col, "覆盖已存在的文件", "关闭时，同名文件会自动跳过", false, func() {
		toggleSwitch(col, &a.overwrite, a.saveSettings)
	})
	a.settingRow(col, "歌词包含翻译", "歌曲有官方翻译时，在歌词中附加译文", false, func() {
		toggleSwitch(col, &a.lyricsTrans, a.saveSettings)
	})
	a.settingRow(col, "下载历史保留", "超出保存天数的记录会自动清理，不会删除文件", false, func() {
		selectControl(col, &a.historyKeep, historyKeepOptions, 120, col.control, func() {
			a.saveSettings()
			a.pruneHistoryNow()
		})
	})
	a.settingRow(col, "任务日志", "导出最近 7 天的下载与错误日志", false, func() {
		secondaryButton(col, iconExternal, "导出 txt", a.exportLogs)
	})
}

func (a *app) aboutSettings(col colors) {
	ui.Row().Style(s.Width(s.Fill), s.MinHeight(56), s.Padding(11, 0), s.Align(s.Center)).Children(func() {
		a.logoMark(col, 24)
		ui.Column().Style(s.Gap(2), s.Padding(0, 0, 0, 10)).Children(func() {
			ui.Text("Qmdr").Style(s.FontSize(13), s.FontWeight(400), s.TextColor(col.text))
			ui.Textf("版本 %s · GPL-3.0", appVersion).
				Style(s.FontSize(12), s.TextColor(col.muted))
		})
		ui.Spacer()
		ui.Dynamic(func() {
			_ = a.rev.Get()
			if a.updating {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Spinner().Style(s.Width(13), s.Height(13))
					ui.Text("检查中…").Style(s.FontSize(12), s.TextColor(col.muted))
				})
				return
			}
			secondaryButton(col, iconUpdate, "检查更新", a.checkUpdates)
		})
	})
	a.settingRow(col, "开源仓库", "github.com/rzh0504/Qmdr", false, func() {
		secondaryButton(col, iconExternal, "打开", func() {
			a.openProjectPage()
		})
	})
}

func (a *app) pickDir() {
	win := a.win
	if win == nil {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    win,
			Title:     "选择下载目录",
			Directory: true,
		})
		a.update(func() {
			if err != nil {
				a.toast = "打开目录选择器失败：" + err.Error()
				return
			}
			if len(paths) == 0 {
				a.toast = "已取消目录选择"
				return
			}
			a.downloadDir = paths[0]
			a.downloadDirSig.Set(paths[0])
			a.saveSettings()
			a.appendLog("下载目录已更新："+a.downloadDir, "info")
			a.toast = "下载目录已更新"
		})
	}()
}

func (a *app) reloadCredential() {
	ok := a.api.ReloadCredential()
	a.login.loggedIn = ok
	a.login.userID = a.api.UserID()
	if a.login.userID == "" {
		a.login.userID = "未登录"
	}
	if a.api.Credential().LoginType == 1 {
		a.login.loginType = "微信"
	} else {
		a.login.loginType = "QQ"
	}
	a.playlists.resetFetches()
	a.playlists.loading = false
	a.playlists.refreshing = false
	a.playlists.loadingSongs = false
	a.playlists.owner = a.api.UserID()
	a.playlists.musicIDOpen.Set(false)
	a.playlists.musicIDInput.Set("")
	a.playlists.musicIDErr = ""
	a.playlists.err = ""
	a.playlists.notice = ""
	a.playlists.items = nil
	a.playlists.selected = -1
	a.playlists.songs = nil
	a.resetSongSelection()
	a.restorePlaylistCache()
	a.resetUserProfile()
	if ok {
		a.loadUserProfile()
		a.setToast("已重新加载本地凭证")
	} else {
		a.setToast("未找到有效凭证")
	}
}

func (a *app) exportCredential() {
	path := qqmusic.CredentialPath()
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		a.setToast("没有可导出的本地凭证")
		return
	}
	win := a.win
	if win == nil {
		return
	}
	go func() {
		selected, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      win,
			Title:       "导出凭证 JSON",
			DefaultPath: "qqmusic_cred.json",
			Filters:     []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}},
		})
		if err != nil {
			a.update(func() { a.toast = "导出凭证失败：" + err.Error() })
			return
		}
		if selected == "" {
			return
		}
		if !strings.HasSuffix(strings.ToLower(selected), ".json") {
			selected += ".json"
		}
		if err := os.WriteFile(selected, data, 0o600); err != nil {
			a.update(func() { a.toast = "写入凭证失败：" + err.Error() })
			return
		}
		a.update(func() { a.toast = "凭证已导出" })
	}()
}
