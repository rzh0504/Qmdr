package main

import (

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// sidebarItems is the nav the sidebar offers; one renderer serves both the
// expanded rows and the collapsed rail.
var sidebarItems = []struct {
	key   string
	icon  *ui.SVG
	label string
}{
	{"search", iconSearch, "搜索"},
	{"playlists", iconLibrary, "歌单"},
	{"downloads", iconDownload, "下载"},
	{"tagstudio", iconTag, "Tag Studio"},
	{"settings", iconSettings, "设置"},
}

const (
	sidebarWidth     = 216
	sidebarRailWidth = 64
	// The labels fade out over the fade range and the tree switches to the
	// rail at the split, so a toggle glides instead of snapping.
	sidebarSplit = (sidebarWidth + sidebarRailWidth) / 2
	sidebarFade  = 55

	// The nav icon is 20px in both trees and glides from the expanded row's
	// left edge to the rail's center; the rail rows grow taller and spread
	// apart on the way.
	sidebarIconPad  = float32(9)
	sidebarRailIcon = float32(sidebarRailWidth-20-24) / 2
	sidebarChipPad  = float32(10)
	sidebarRailChip = float32(sidebarRailWidth-20-26) / 2
)

func (a *app) sidebar(col colors) {
	c := ui.Current()
	bar := c.TitleBar().Get()
	// The width is one animated value for the life of the window; the
	// parts of the side follow it through bindings, so toggling glides
	// without rebuilding anything.
	width := func() float32 { return a.sidebarWidth.Get() }
	rail := func() bool { return width() < sidebarSplit }
	alpha := func() float32 { return min(max((width()-sidebarSplit)/sidebarFade, 0), 1) }
	glide := func() float32 {
		return min(max((sidebarWidth-width())/(sidebarWidth-sidebarRailWidth), 0), 1)
	}

	side := ui.Column().Style(s.Width(width), s.NoShrink(true), s.Height(s.Fill), s.Padding(0, 10, 10, 10))

	side.Children(func() {
		ui.Show(rail, func() {
			// The rail's top slot is the expand button alone, centered on
			// the nav icons' axis below.
			ui.Row().Style(s.Height(topBar), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).DragWindow().Children(func() {
				a.sidebarToggle(col, true)
			})
		}, func() {
			ui.Row().Style(s.Height(topBar), s.NoShrink(true), s.Align(s.Center), s.Padding(0, bar.Left+10, 0, 10), s.Gap(8)).DragWindow().Children(func() {
				// 品牌徽标：颜色随主题（浅色深字、深色白字），随折叠渐隐。
				ui.Icon(qmdrBadge).Style(s.Width(41), s.Height(18), s.TextColor(func() s.Color { return col.text.Alpha(alpha()) }))
				ui.Spacer()
				a.sidebarToggle(col, false)
			})
		})

		ui.Column().Style(s.Gap(func() float32 { return 2 + 4*glide() })).Children(func() {
			for _, item := range sidebarItems {
				a.navItem(col, item.key, item.icon, item.label, alpha, glide)
			}
		})

		ui.Spacer()

		a.accountChip(col, alpha, glide)
	})
}

// sidebarToggle draws the collapse affordance: a 20px chevron in the title
// bar, at its far corner when expanded and centered on the rail's icon axis
// when collapsed.
func (a *app) sidebarToggle(col colors, rail bool) {
	icon, tip := iconChevronLeft, "收起侧栏"
	if rail {
		icon, tip = iconChevronRight, "展开侧栏"
	}
	btn := ui.ButtonBase().Style(
		s.Width(32), s.Height(30), s.Radius(8), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(col.cardHover)),
	).Label(tip)
	btn.OnClick(func() {
		a.toggleSidebar()
	})
	fg := hoverColor(btn, col.muted, col.text)
	btn.Children(func() {
		ui.Icon(icon).Style(s.Width(20), s.Height(20), s.TextColor(fg))
	})
}

// navItem renders one nav entry in both trees: the icon glides from the row's
// left edge to the rail's center while the label fades out, so a collapse
// reads as one continuous motion and the resting rail is centered.
func (a *app) navItem(col colors, key string, icon *ui.SVG, label string, alpha, glide func() float32) {
	active := a.pageKey() == key
	pad := func() float32 { return sidebarIconPad + (sidebarRailIcon-sidebarIconPad)*glide() }
	row := ui.ButtonBase().Style(
		s.Width(s.Fill), s.Height(func() float32 { return 34 + 4*glide() }),
		s.Padding(func() s.Edges { return s.Pad(0, 9, 0, pad()) }),
		s.Gap(12), s.Radius(8), s.Justify(s.Start), s.Align(s.Center), s.Cursor(s.CursorPointer),
	).Label(label)
	attrs := []s.Attr{s.Hover(s.Background(col.cardHover))}
	if active {
		attrs = append([]s.Attr{s.Background(col.rowSelected)}, append(chosenAttrs(col), attrs...)...)
	}
	row.Style(attrs...)
	row.OnClick(func() {
		a.setPage(key)
		a.refresh()
	})
	fg := col.muted
	if active {
		fg = col.text
	}
	row.Children(func() {
		ui.Box().Style(s.Width(24), s.Height(24)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(icon).Style(s.Width(20), s.Height(20), s.TextColor(fg))
			})
			if key == "downloads" {
				ui.Show(func() bool { return glide() > 0.5 && a.sidebarBusy() }, func() {
					ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Width(6), s.Height(6), s.Radius(3), s.Background(col.accent))
				})
			}
		})
		ui.Text(label).Style(s.FontSize(14), s.FontWeight(400), s.TextColor(func() s.Color { return fg.Alpha(alpha()) }), s.Grow(1), s.SingleLine(true), s.Ellipsis("…"))
		if key == "downloads" {
			_, _, _, _, activeCount := a.queueCounts()
			if count := activeCount + len(a.queue.pending); count > 0 {
				ui.Show(func() bool { return alpha() > 0 }, func() {
					ui.Textf("%d", count).Style(s.FontSize(12), s.TextColor(func() s.Color { return col.muted.Alpha(alpha()) }))
				})
			}
		}
	})
}

// sidebarBusy reports whether the downloads entry deserves its badge dot.
func (a *app) sidebarBusy() bool {
	_, _, _, _, active := a.queueCounts()
	return active+len(a.queue.pending) > 0
}

// toggleSidebar flips the sidebar between the full width and the icon rail;
// the choice is persisted with the rest of the settings. The width itself
// eases there through the sidebar animation.
func (a *app) toggleSidebar() {
	a.sidebarCollapsed = !a.sidebarCollapsed
	a.saveSettings()
	if a.sidebarWidth != nil {
		target := float32(sidebarWidth)
		if a.sidebarCollapsed {
			target = sidebarRailWidth
		}
		a.sidebarWidth.Set(target)
	}
	a.refresh()
}

// accountChip renders the account entry in both trees: the avatar glides to
// the rail's center while the name, membership and chevron fade out. There
// is no card fill in either state — only a hover tint for the click target.
func (a *app) accountChip(col colors, alpha, glide func() float32) {
	chip := ui.ButtonBase().Style(
		s.Width(s.Fill), s.Height(50),
		s.Padding(func() s.Edges {
			pad := sidebarChipPad + (sidebarRailChip-sidebarChipPad)*glide()
			return s.Pad(0, 10*(1-glide()), 0, pad)
		}),
		s.Gap(12), s.Radius(8), s.Justify(s.Start), s.Align(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(col.cardHover)),
	).Label("账号设置")
	chip.OnClick(func() {
		a.setPage("settings")
		a.refresh()
	})
	chip.Children(func() {
		a.avatar(col, 26)
		ui.Show(func() bool { return alpha() > 0 }, func() {
			ui.Column().Style(s.Gap(1), s.Grow(1), s.MinWidth(0)).Children(func() {
				name := a.login.userID
				if a.login.nick != "" {
					name = a.login.nick
				}
				ui.Text(name).Style(s.FontSize(12), s.FontWeight(400), s.TextColor(func() s.Color { return col.text.Alpha(alpha()) }), s.SingleLine(true), s.Ellipsis("…"))
				if a.login.loggedIn {
					detail, fg := "已登录", col.muted
					if label := a.vipLabel(); label != "" {
						detail, fg = label, a.vipColor(col)
					}
					ui.Text(detail).Style(s.FontSize(11), s.TextColor(func() s.Color { return fg.Alpha(alpha()) }), s.SingleLine(true), s.Ellipsis("…"))
				}
			})
			ui.Icon(iconChevronRight).Style(s.Width(13), s.Height(13), s.TextColor(func() s.Color { return col.faint.Alpha(alpha()) }))
		})
	})
}

func (a *app) logoMark(col colors, size float32) {
	if a.brandIcon != nil {
		ui.Image(a.brandIcon).Style(s.Width(size), s.Height(size))
		return
	}
	ui.Box().Style(s.Width(size), s.Height(size), s.Radius(size*0.26), s.Background(col.accent)).
		Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(iconMusic).Style(s.Width(size*0.5), s.Height(size*0.5), s.TextColor(col.accentText))
			})
		})
}

func (a *app) avatar(col colors, size float32) {
	box := ui.Box().Style(s.Width(size), s.Height(size), s.Radius(size/2), s.Background(col.chip), s.Overflow(s.Clip))
	box.Children(func() {
		if a.login.avatar != nil {
			ui.Image(a.login.avatar).Fit(ui.Cover).Style(s.Width(size), s.Height(size))
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text("Q").Style(s.FontSize(float32(int(size*0.4+0.5))), s.FontWeight(600), s.TextColor(col.text))
		})
	})
}
