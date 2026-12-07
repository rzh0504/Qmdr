package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// downloadsPageMount mounts the merged page once per tab and look: the
// queue's rows stay mounted, everything else re-renders on its own.
func (a *app) downloadsPageMount(c *ui.Context, col colors) {
	padColumn(func() {
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Gap(12)).Children(func() {
			ui.Dynamic(func() {
				_ = a.rev.Get()
				a.downloadsTabs(a.buildColors(c))
			})
			if a.view == viewQueue {
				a.queuePageBody(c, col)
			} else {
				a.historyPageBody(c, col)
			}
		})
	})
}

func (a *app) queuePageBody(c *ui.Context, col colors) {
	scroll := ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Gap(18)).TrackScroll(a.queue.scroll)
	scroll.Children(func() {
		ui.Dynamic(func() {
			_ = a.rev.Get()
			col := a.buildColors(c)
			if len(a.queue.items) == 0 && len(a.queue.pending) == 0 {
				emptyState(col, iconQueue, "队列为空", "在歌单中右键歌曲加入待下载队列，或直接下载歌曲。")
				return
			}
			if len(a.queue.pending) > 0 {
				a.pendingSection(col)
			}
			a.queueSection(col)
		})
		a.queueRows(col)
	})
}

func (a *app) historyPageBody(c *ui.Context, col colors) {
	ui.Dynamic(func() {
		_ = a.rev.Get()
		col := a.buildColors(c)
		if a.history.loading && a.history.store == nil {
			loadingState(col, "正在加载下载历史…")
			return
		}
		scroll := ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Gap(18)).TrackScroll(a.history.scroll)
		scroll.Children(func() {
			a.historyView(col)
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
