package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/rzh0504/qmdr/internal/history"
)

const (
	contextMenuItemH     = 30
	contextMenuSeparator = 9
	contextMenuPadding   = 4
	contextMenuRadius    = 10
)

// songMenuItems lists the actions a song row's context menu offers.
// selecting is passed by the playlists page only, so a hidden selection
// mode there never changes the menu of another list.
func (a *app) songMenuItems(song Song, selecting bool) []menuAction {
	if selecting {
		return []menuAction{
			{label: "下载选中歌曲", disabled: a.selectedSongCount() == 0, run: a.downloadSelectedSongs},
			{label: "选中项加入待下载队列", run: a.addSelectedToPending},
			{separator: true},
			{label: "全选", run: a.selectAllSongs},
			{label: "退出多选", run: a.endSongSelection},
		}
	}
	return []menuAction{
		{label: "下载这首歌", run: func() { a.downloadSongNow(song) }},
		{label: "加入待下载队列", run: func() { a.addToPending(song) }},
	}
}

// openSongMenu opens the menu at the pointer when row is right-clicked;
// selecting is read at the click, for rows that outlive a mode change.
func (a *app) openSongMenu(row ui.Element, song Song, selecting func() bool) {
	row.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerPress || ev.Button != 1 {
			return
		}
		a.contextMenu = contextMenuState{open: true, x: ev.Window.X, y: ev.Window.Y, items: a.songMenuItems(song, selecting())}
		a.refresh()
	})
}

// openHistoryMenu opens the menu at the pointer when a history row was
// right-clicked. It is the shortcut into Tag Studio for a downloaded file,
// and it carries the record actions the page's selection mode uses.
func (a *app) openHistoryMenu(row ui.Element, record history.Record) {
	row.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerPress || ev.Button != 1 {
			return
		}
		items := []menuAction{}
		if a.history.selecting {
			allLabel := "全选"
			if a.allHistorySelected() {
				allLabel = "取消全选"
			}
			items = append(items,
				menuAction{label: "删除选中记录", disabled: a.historySelectedCount() == 0,
					run: func() { a.confirmDeleteHistory(a.historySelectedIDs()) }},
				menuAction{separator: true},
				menuAction{label: allLabel, run: a.toggleAllHistory},
				menuAction{label: "退出多选", run: a.endHistorySelection},
			)
		} else {
			items = append(items,
				menuAction{label: "编辑标签", run: func() { a.openTagStudioRecord(record) }},
				menuAction{label: "在文件夹中显示", run: func() { a.showHistoryFile(record.FilePath) }},
				menuAction{separator: true},
				menuAction{label: "删除这条记录", run: func() {
					a.confirmDeleteHistory([]int64{record.ID})
				}},
				menuAction{label: "多选", run: func() { a.beginHistorySelectionWith(record) }},
			)
		}
		a.contextMenu = contextMenuState{open: true, x: ev.Window.X, y: ev.Window.Y, items: items}
		a.refresh()
	})
}

// contextMenuWidthFor fits the menu to its longest label, so short menus
// do not carry the width of the longest selection item.
func contextMenuWidthFor(items []menuAction) float32 {
	width := float32(0)
	for _, item := range items {
		if item.separator {
			continue
		}
		width = max(width, 40+13*float32(len([]rune(item.label))))
	}
	return max(140, min(width, 220))
}

func (a *app) closeMenu() {
	if !a.contextMenu.open {
		return
	}
	a.contextMenu.open = false
	a.refresh()
}

// menuView draws the context menu above the window with a continuous
// rounded rectangle; the system's menu only takes the corner Windows draws.
func (a *app) menuView(col colors) {
	c := ui.Current()
	if !a.contextMenu.open {
		return
	}
	menu := a.contextMenu
	height := float32(2 * contextMenuPadding)
	for _, item := range menu.items {
		if item.separator {
			height += contextMenuSeparator
		} else {
			height += contextMenuItemH
		}
	}
	width := contextMenuWidthFor(menu.items)
	size := c.Size().Get()
	x := min(max(menu.x, 8), max(8, size.Width-width-8))
	y := min(max(menu.y, 8), max(8, size.Height-height-8))

	ui.Overlay(func() {
		back := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0))
		back.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress {
				a.closeMenu()
			}
		})
		panel := ui.Column().Style(s.Position(s.Absolute), s.Left(x), s.Top(y), s.Width(width), s.Padding(contextMenuPadding))
		// The opaque base keeps the surface solid even if a repaint skips
		// the smooth path fill; the stroke makes the edge unmistakable.
		panel.Style(s.Background(col.card))
		smoothPanel(panel, col, contextMenuRadius, col.card, false)
		panel.Style(s.Shadow(s.BoxShadow{Y: 12, Blur: 32, Color: col.floatShadow}))
		if !col.dark {
			panel.DrawOver(func(p *ui.Painter, r ui.Rect) {
				path := smoothRectPath(snapRect(p, r), contextMenuRadius)
				p.StrokePath(&path, 1, col.border)
			})
		}
		panel.Children(func() {
			for _, item := range menu.items {
				item := item
				if item.separator {
					ui.Row().Style(s.Height(contextMenuSeparator), s.Width(s.Fill), s.Align(s.Center), s.Padding(0, 8)).Children(func() {
						ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(col.border))
					})
					continue
				}
				row := ui.ButtonBase().Style(s.Height(contextMenuItemH), s.Width(s.Fill), s.Radius(7), s.Padding(0, 10), s.Justify(s.Start), s.Align(s.Center))
				textColor := col.text
				if item.disabled {
					textColor = col.faint
				} else {
					row.Style(s.Cursor(s.CursorPointer), s.Hover(s.Background(col.rowSelected)))
					row.OnClick(func() {
						a.contextMenu.open = false
						item.run()
						a.refresh()
					})
				}
				row.Children(func() {
					ui.Text(item.label).Style(s.FontSize(13), s.TextColor(textColor), s.SingleLine(true))
				})
			}
		})
		panel.OverlayShortcut(0, ui.KeyEscape, func() {
			a.closeMenu()
		})
	})
}
