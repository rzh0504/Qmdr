package main

import (
	"context"
	"log"
	"os"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/rzh0504/qmdr/internal/qqmusic"
	"github.com/rzh0504/qmdr/internal/settings"
)

func (a *app) viewRoot() {
	c := ui.Current()
	a.applyTheme(c)

	// Animated values belong to the component that makes them and stop
	// with it; the chrome's are made here, in the root view that lasts as
	// long as the window, and the handlers move them.
	if a.sidebarWidth == nil {
		start := float32(sidebarWidth)
		if a.sidebarCollapsed {
			start = sidebarRailWidth
		}
		a.sidebarWidth = ui.NewAnimated(start, ui.Animation{Duration: 200 * time.Millisecond})
	}
	if a.downloadsAnim == nil {
		start := float32(0)
		if a.view == viewHistory {
			start = 1
		}
		a.downloadsAnim = ui.NewAnimated(start, ui.Animation{Duration: 160 * time.Millisecond})
	}
	if a.tagStudio.sourceAnim == nil {
		start := float32(0)
		if a.tagStudio.source == "files" {
			start = 1
		}
		a.tagStudio.sourceAnim = ui.NewAnimated(start, ui.Animation{Duration: 160 * time.Millisecond})
	}

	// The window's wash stays put and only follows the theme; everything
	// that changes with state is made inside the dynamic regions below.
	bg := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Dynamic(func() s.Attr {
		_ = a.themeGen.Get()
		base, _ := a.backdrop(c.Theme().Dark)
		return ui.GradientFill(base)
	}))
	bg.Children(func() {
		row := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Dynamic(func() s.Attr {
			_ = a.themeGen.Get()
			_, glow := a.backdrop(c.Theme().Dark)
			return ui.GradientFill(glow)
		}))
		row.Children(func() {
			// The sidebar rebuilds with every change; it has no text
			// fields, so rebuilding costs nothing while typing elsewhere.
			ui.Dynamic(func() {
				_ = a.rev.Get()
				a.sidebar(a.buildColors(c))
			})
			main := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(cardGap, cardGap, cardGap, cardGap))
			main.Children(func() {
				content := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
				// The card's corner follows the window's own rounding so the
				// panel does not poke out rounder than the frame around it.
				smoothPanelLive(content, c, func() colors { return a.buildColors(c) }, 8, true)
				content.Children(func() {
					ui.Dynamic(func() {
						_ = a.rev.Get()
						a.cardHeader(a.buildColors(c))
					})
					a.pageSlotMount(c)
				})
			})
		})
	})

	// The window theme changing under a system appearance re-renders the
	// chrome: everything the refresh rebuilds then reads the new look.
	a.shellDark = ui.Untrack(func() bool { return c.Theme().Dark })
	ui.Effect(func() {
		dark := c.Theme().Dark
		if dark != a.shellDark {
			a.shellDark = dark
			c.Post(func() { a.refresh() })
		}
	})

	// Each toast shows once, posted after render so Toast's own signal
	// update never runs during a view pass.
	ui.Effect(func() {
		_ = a.rev.Get()
		if a.toast != "" {
			msg := a.toast
			a.toast = ""
			c.Post(func() { c.Toast(msg) })
		}
	})

	// Dialogs mount once and stay alive across ordinary state updates, so
	// inputs inside them keep focus while background work runs.
	a.qrModal()
	a.musicIDModal()
	a.clearHistoryModal()
	a.deleteHistoryModal()
	a.logoutModal()
	a.tagStudioDiscardModal()
	a.tagStudioLyricsModal()
	a.tagMatchModal()
	a.tagBatchConfirmModal()
	a.aboutModal()
	a.updateModal()

	// The taskbar badge and the context menu follow state changes.
	ui.Dynamic(func() {
		_ = a.rev.Get()
		a.syncBadge()
		a.menuView(a.buildColors(c))
	})
}

// pageMountKey remounts a page when its identity or look changes; the
// page stays mounted across ordinary state changes, which its own
// dynamic regions handle.
type pageMountKey struct {
	view viewID
	gen  int
	dark bool
}

// pageSlotMount mounts the current page once per identity change, so its
// static parts (text fields above all) survive background rebuilds.
func (a *app) pageSlotMount(c *ui.Context) {
	ui.DynamicOn(func() pageMountKey {
		return pageMountKey{view: a.viewSig.Get(), gen: a.themeGen.Get(), dark: c.Theme().Dark}
	}, func(key pageMountKey) {
		col := a.buildColors(c)
		switch key.view {
		case viewSearch:
			a.searchPageMount(col)
		case viewPlaylists:
			a.playlistsPageMount(c, col)
		case viewTagStudio:
			a.tagStudioPageMount(c, col)
		case viewQueue, viewHistory:
			a.downloadsPageMount(c, col)
		case viewSettings:
			a.settingsPageMount(c, col)
		}
	})
}

// padColumn is the room every page but search puts its content in.
func padColumn(fn func()) {
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(12, 20, 20, 18)).Children(fn)
}

func (a *app) openQR(kind string) {
	if a.login.qrCancel != nil {
		a.login.qrCancel()
		a.login.qrCancel = nil
	}
	a.login.qrType = kind
	a.login.qrOpen.Set(true)
	a.login.qrFailed = false
	a.login.qrStatus = "正在获取二维码…"
	a.login.qrBitmap = nil
	a.login.qrSeq++
	session := a.login.qrSeq
	ctx, cancel := context.WithCancel(context.Background())
	a.login.qrCancel = cancel
	a.refresh()

	go func() {
		current := func() bool { return a.login.qrOpen.Peek() && a.login.qrSeq == session }
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("qr login panic: %v", recovered)
				a.update(func() {
					if current() {
						a.login.qrBitmap = nil
						a.login.qrFailed = true
						a.login.qrStatus = "登录过程出现异常，请重试"
					}
				})
			}
		}()
		qr, err := func() (*qqmusic.QRLogin, error) {
			startCtx, startCancel := context.WithTimeout(ctx, 20*time.Second)
			defer startCancel()
			return a.api.StartQRLogin(startCtx, kind)
		}()
		if err != nil {
			a.update(func() {
				if current() {
					a.login.qrFailed = true
					a.login.qrStatus = "获取二维码失败：" + friendlyError(err)
				}
			})
			return
		}
		bitmap, decodeErr := ui.DecodeBitmap(qr.Image)
		if decodeErr != nil {
			a.update(func() {
				if current() {
					a.login.qrFailed = true
					a.login.qrStatus = "二维码解析失败，请重新获取"
				}
			})
			return
		}
		a.update(func() {
			if !current() {
				return
			}
			a.login.qrBitmap = bitmap
			a.login.qrStatus = "请使用手机扫码"
		})

		failures := 0
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			result, err := func() (qqmusic.LoginResult, error) {
				pollCtx, pollCancel := context.WithTimeout(ctx, 15*time.Second)
				defer pollCancel()
				return a.api.PollQRLogin(pollCtx, qr)
			}()
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				failures++
				if failures >= 3 {
					a.update(func() {
						if current() {
							a.login.qrBitmap = nil
							a.login.qrFailed = true
							a.login.qrStatus = "登录检查失败：" + friendlyError(err)
						}
					})
					return
				}
				if failures == 1 {
					a.update(func() {
						if current() {
							a.login.qrStatus = "网络波动，正在重试…"
						}
					})
				}
				continue
			}
			failures = 0
			done := result.Event == qqmusic.LoginDone
			stop := done || result.Event == qqmusic.LoginExpired || result.Event == qqmusic.LoginRefused
			a.update(func() {
				if !current() {
					return
				}
				a.login.qrStatus = result.Message
				if done {
					a.finishLogin()
					return
				}
				if stop {
					a.login.qrBitmap = nil
					a.login.qrFailed = true
				}
			})
			if stop {
				return
			}
		}
	}()
}

// resetUserProfile forgets the fetched profile when the account changes.
func (a *app) resetUserProfile() {
	a.login.profileSlot.reset()
	a.login.nick = ""
	a.login.avatar = nil
	a.login.profileFor = ""
	a.login.profileLoading = false
	a.login.profileDone = false
	a.login.vip = qqmusic.VipInfo{}
}

// loadUserProfile fetches the signed-in user's nickname and avatar once
// per account, quietly keeping the placeholder if it cannot.
func (a *app) loadUserProfile() {
	userID := a.api.UserID()
	if !a.api.HasCredential() || userID == "" {
		return
	}
	if a.login.profileLoading || (a.login.profileDone && a.login.profileFor == userID) {
		return
	}
	a.login.profileLoading = true
	a.login.profileFor = userID
	var nick string
	var avatar *ui.Bitmap
	var vip qqmusic.VipInfo
	a.async(&a.login.profileSlot, 20*time.Second,
		func(ctx context.Context) error {
			profile, err := a.api.UserProfile(ctx)
			if err != nil {
				return err
			}
			nick = profile.Nick
			if profile.AvatarURL != "" {
				data, err := a.api.FetchImage(ctx, profile.AvatarURL)
				if err == nil {
					avatar, _ = ui.DecodeBitmap(data)
				}
			}
			vip, err = a.api.VipInfo(ctx)
			if err != nil {
				log.Printf("load user vip: %v", err)
			}
			return nil
		},
		func(err error) {
			a.login.profileLoading = false
			a.login.profileDone = true
			if a.api.UserID() != userID {
				return
			}
			if err != nil {
				log.Printf("load user profile: %v", err)
				return
			}
			a.login.nick = nick
			a.login.vip = vip
			if avatar != nil {
				a.login.avatar = avatar
			}
		})
}

func (a *app) finishLogin() {
	a.login.loggedIn = a.api.HasCredential()
	a.login.userID = a.api.UserID()
	if a.login.userID == "" {
		a.login.userID = "未登录"
	}
	if a.api.Credential().LoginType == 1 {
		a.login.loginType = "微信"
	} else {
		a.login.loginType = "QQ"
	}
	a.resetUserProfile()
	a.playlists.owner = a.api.UserID()
	a.playlists.resetFetches()
	a.playlists.loading = false
	a.playlists.refreshing = false
	a.playlists.loadingSongs = false
	a.playlists.musicIDOpen.Set(false)
	a.playlists.musicIDInput.Set("")
	a.playlists.musicIDErr = ""
	if a.login.qrCancel != nil {
		a.login.qrCancel()
		a.login.qrCancel = nil
	}
	a.login.qrOpen.Set(false)
	a.login.qrFailed = false
	a.login.qrBitmap = nil
	a.login.qrStatus = ""
	a.playlists.err = ""
	a.playlists.notice = ""
	a.playlists.items = nil
	a.playlists.selected = -1
	a.playlists.songs = nil
	a.resetSongSelection()
	a.restorePlaylistCache()
	a.loadUserProfile()
	if a.api.CredentialSaveError() != nil {
		a.toast = "登录成功，但凭证保存失败，重启后需重新登录"
	} else {
		a.toast = "登录成功"
	}
	a.refresh()
}

func (a *app) stopQRPolling() {
	if a.login.qrCancel != nil {
		a.login.qrCancel()
		a.login.qrCancel = nil
	}
	a.login.qrFailed = false
	a.login.qrBitmap = nil
	a.login.qrStatus = ""
}

func (a *app) closeQR() {
	a.login.qrOpen.Set(false)
	a.stopQRPolling()
	a.refresh()
}

func (a *app) qrModal() {
	watchChange(a.login.qrOpen, func(open, _ bool) {
		if !open {
			a.stopQRPolling()
		}
	})
	ui.DialogBase(a.login.qrOpen, func(backdrop, panel ui.Element) {
		col := a.buildColors(ui.Current())
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.4)))
		panel.Style(s.Width(336), s.Padding(18))
		smoothPanel(panel, col, 16, col.card, false)
		panel.Style(s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: col.floatShadow}))
		panel.Children(func() {
			ui.Dynamic(func() {
				_ = a.rev.Get()
				col := a.buildColors(ui.Current())
				ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						ui.Textf("%s登录", a.login.qrType).Style(s.FontSize(15), s.FontWeight(600), s.TextColor(col.text), s.Grow(1))
						iconButton(col, iconX, "关闭", a.closeQR)
					})

					ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
						qr := ui.Box().Style(s.Width(208), s.Height(208), s.Radius(10), s.Padding(10), s.Background(s.RGB(255, 255, 255)), s.Align(s.Center), s.Justify(s.Center), s.BorderWidth(1), s.BorderColor(col.border))
						qr.Children(func() {
							switch {
							case a.login.qrBitmap != nil:
								ui.Image(a.login.qrBitmap).Style(s.Width(188), s.Height(188))
							case a.login.qrFailed:
								ui.Icon(iconAlert).Style(s.Width(22), s.Height(22), s.TextColor(col.red))
							default:
								ui.Spinner().Style(s.Width(22), s.Height(22))
							}
						})
					})

					statusColor := col.muted
					if a.login.qrFailed {
						statusColor = col.red
					}
					ui.Text(a.login.qrStatus).Style(s.FontSize(12), s.TextColor(statusColor))
					ui.Row().Style(s.Gap(6), s.Justify(s.End)).Children(func() {
						secondaryButton(col, nil, "关闭", a.closeQR)
						if a.login.qrBitmap != nil || a.login.qrFailed {
							primaryButton(col, iconRefresh, "重新获取", func() {
								a.openQR(a.login.qrType)
							})
						}
					})
				})
			})
		})
	})
}

func main() {
	mygo.App.SetName("Qmdr")
	mygo.App.SetVersion(appVersion)
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	a := newApp()
	mygo.Theme.SetSource(themeSource(a.appearance))
	mygo.App.SetMenu(a.menu())
	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		if a.win == nil {
			return
		}
		if a.win.IsMinimized() {
			a.win.Restore()
		}
		a.win.Focus()
	})

	mygo.App.WhenReady(func() {
		if err := os.MkdirAll(a.downloadDir, 0o755); err != nil {
			a.downloadDir = settings.DefaultDownloadDir()
			a.downloadDirSig.Set(a.downloadDir)
		}
		cleanPartFiles(a.downloadDir)
		options := mygo.WindowOptions{
			Title:           "Qmdr · QQ 音乐下载器",
			Width:           1200,
			Height:          800,
			MinWidth:        1000,
			MinHeight:       680,
			BackgroundColor: a.backgroundCSS(),
			Content:         ui.View(a.viewRoot),
		}
		if runtime.GOOS == "darwin" {
			options.TitleBarStyle = mygo.TitleBarHiddenInset
			options.TitleBarHeight = topBar
			options.TrafficLightPosition = &mygo.Point{X: 18, Y: barMid - 7}
		} else {
			options.TitleBarStyle = mygo.TitleBarHidden
			options.HideWindowButtons = true
			options.AutoHideMenuBar = true
		}
		a.win = mygo.NewWindow(options)
		applyAppIcon(a.win)
		a.win.OnClosed(func() {
			a.closed.Store(true)
			if a.queue.cancel != nil {
				a.queue.cancel()
			}
			if a.login.qrCancel != nil {
				a.login.qrCancel()
			}
			// Let queued writes finish before the store closes; a.closed
			// already stops their UI callbacks.
			a.drainDisk(2 * time.Second)
			if a.history.store != nil {
				_ = a.history.store.Close()
			}
		})
		a.loadUserProfile()
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if err := a.api.EnsureCredential(ctx); err != nil {
				log.Printf("refresh credential: %v", err)
			}
			// A restored cache only shows the last session's playlists; pull
			// the list and its songs once so the page opens current.
			a.update(func() {
				if a.api.HasCredential() {
					a.refreshPlaylists()
				}
			})
		}()
		go a.initHistory()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
