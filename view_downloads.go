package main

import (

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// downloadsView is the merged download page: a tab bar that stays in place,
// with each tab keeping its own scroll position.
func (a *app) downloadsView(col colors) {
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Gap(12)).Children(func() {
		a.downloadsTabs(col)
		if a.view == viewHistory && a.history.loading && a.history.store == nil {
			loadingState(col, "正在加载下载历史…")
			return
		}
		scroll := ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Gap(18))
		if a.view == viewQueue {
			scroll = scroll.TrackScroll(a.queue.scroll)
		} else {
			scroll = scroll.TrackScroll(a.history.scroll)
		}
		scroll.Children(func() {
			if a.view == viewQueue {
				a.queueView(col)
			} else {
				a.historyView(col)
			}
		})
	})
}

func (a *app) downloadsTabs(col colors) {
	ui.Row().Style(s.Width(s.Fill), s.Height(30), s.Align(s.Center)).Children(func() {
		segW := float32(84)
		track := ui.Row().Style(s.Height(30), s.Padding(2), s.Radius(8), s.Align(s.Center), s.NoShrink(true))
		track.Draw(func(p *ui.Painter, r ui.Rect) {
			pos := a.downloadsAnim.Peek()
			chip := smoothRectPath(snapRect(p, r), 8)
			p.FillPath(&chip, col.chip)
			thumb := smoothRectPath(snapRect(p, ui.Rect{
				X: r.X + 2 + pos*segW, Y: r.Y + 2, W: segW, H: 26,
			}), 6)
			p.FillPath(&thumb, col.segThumb)
		})
		ui.Effect(func() {
			a.downloadsAnim.Get()
			track.Repaint()
		})
		track.Children(func() {
			for _, option := range []struct {
				view  viewID
				label string
			}{
				{viewQueue, "下载队列"},
				{viewHistory, "下载历史"},
			} {
				option := option
				active := a.view == option.view
				seg := ui.ButtonBase().Style(s.Width(segW), s.Height(26), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Label(option.label)
				seg.OnClick(func() {
					a.showDownloadsTab(option.view)
				})
				fg := col.muted
				if active {
					fg = col.text
				}
				seg.Children(func() {
					ui.Text(option.label).Style(s.FontSize(13), s.TextColor(fg), s.SingleLine(true))
				})
			}
		})
		ui.Spacer()
	})
}

func (a *app) showDownloadsTab(tab viewID) {
	if tab != viewQueue && tab != viewHistory {
		return
	}
	if a.view == tab {
		return
	}
	if a.view == viewHistory {
		a.resetHistorySelection()
	}
	a.view = tab
	a.viewSig.Set(a.view)
	a.downloadsTab = tab
	if a.downloadsAnim != nil {
		if tab == viewHistory {
			a.downloadsAnim.Set(1)
		} else {
			a.downloadsAnim.Set(0)
		}
	}
	if tab == viewHistory {
		a.pruneHistoryNow()
	}
	a.refresh()
}

// openQueueTab is used when a download starts, so the merged page opens on
// the queue side and any history selection is put away.
func (a *app) openQueueTab() {
	if a.view == viewHistory {
		a.resetHistorySelection()
	}
	a.view = viewQueue
	a.viewSig.Set(a.view)
	a.downloadsTab = viewQueue
	if a.downloadsAnim != nil {
		a.downloadsAnim.Set(0)
	}
}
