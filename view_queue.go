package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/rzh0504/qmdr/internal/format"
)

func (a *app) queueView(col colors) {
	total, _, _, failed, active := a.queueCounts()
	if total == 0 && len(a.queue.pending) == 0 {
		emptyState(col, iconQueue, "队列为空", "在歌单中右键歌曲加入待下载队列，或直接下载歌曲。")
		return
	}

	items := a.filteredQueue()

	ui.Column().Style(s.Gap(10)).Children(func() {
		if len(a.queue.pending) > 0 {
			a.pendingSection(col)
		}
		if len(a.queue.items) > 0 {
			sectionHeader(col, "下载队列", func() {
				ui.Textf("进行中 %d · 失败 %d", active, failed).Style(s.FontSize(12), s.TextColor(col.faint))
			})

			ui.Row().Style(s.Height(32), s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				a.queueFilterTabs(col)
				ui.Spacer()
				if !a.queue.downloading && failed > 0 {
					ghostButton(col, iconTrash, "清理失败", a.clearFailed)
				}
				ui.Textf("%d 个任务", len(items)).Style(s.FontSize(12), s.TextColor(col.faint))
			})

			if len(items) == 0 {
				emptyState(col, iconQueue, "没有符合条件的任务", "切换筛选条件查看其他任务。")
			} else {
				sheet(col, func() {
					for _, item := range items {
						a.queueRow(col, item)
					}
				})
			}
		}
	})
}

func (a *app) queueFilterTabs(col colors) ui.Element {
	labels := []string{"全部", "进行中", "已下载", "失败"}
	track := ui.Row().Style(s.Height(28), s.Padding(2), s.Radius(7), s.Gap(1), s.Background(col.chip), s.Align(s.Center), s.NoShrink(true))
	track.Children(func() {
		for i, label := range labels {
			i, label := i, label
			attrs := []s.Attr{s.Height(24), s.Padding(0, 12), s.Radius(5), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)}
			thumb := []s.Attr{s.Background(col.segThumb)}
			if col.dark {
				thumb = append(thumb, s.Shadow(s.BoxShadow{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.25)}))
			} else {
				thumb = append(thumb, s.Shadow(
					s.BoxShadow{Y: 0.5, Blur: 1.5, Color: s.RGBA(0, 0, 0, 0.16)},
					s.BoxShadow{Spread: 0.5, Color: s.RGBA(0, 0, 0, 0.04)},
				))
			}
			attrs = append(attrs, s.Checked(thumb...), s.Hover(s.Background(col.cardHover)))
			seg := ui.ButtonBase().Style(attrs...).Label(label).Checked(func() bool { return i == a.queue.filter })
			seg.OnClick(func() {
				a.queue.filter = i
				a.refresh()
			})
			seg.Children(func() {
				ui.Text(label).Style(s.FontSize(13), s.SingleLine(true), s.TextColor(col.text))
			})
		}
	})
	return track
}

func (a *app) pendingSection(col colors) {
	sectionHeader(col, "待下载队列", func() {
		ui.Textf("%d 首", len(a.queue.pending)).Style(s.FontSize(12), s.TextColor(col.faint))
		ghostButton(col, nil, "清空", a.clearPending)
		primaryButton(col, iconDownload, "全部下载", a.startPendingDownloads)
	})
	sheet(col, func() {
		for i := len(a.queue.pending) - 1; i >= 0; i-- {
			i, song := i, a.queue.pending[i]
			row := ui.Row().Style(s.Gap(10), s.Padding(6, 10), s.Height(50), s.Radius(8), s.Align(s.Center), songRowHover(col))
			row.Children(func() {
				a.cover(col, song.AlbumMid, 30)
				ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(song.Title).Style(s.FontSize(13), s.TextColor(col.text), s.SingleLine(true))
					ui.Textf("%s · %s", song.Artist, song.Album).Style(s.FontSize(11), s.TextColor(col.muted), s.SingleLine(true))
				})
				ui.Text(song.Duration).Style(s.Width(38), s.FontSize(11), s.TextColor(col.faint), s.SingleLine(true))
				iconButton(col, iconTrash, "从待下载队列移除 "+song.Title, func() {
					a.removePending(i)
				})
			})
		}
	})
}

func (a *app) queueRow(col colors, item QueueItem) {
	row := ui.Row().Style(s.Gap(9), s.Padding(6, 10), s.Height(54), s.Radius(8), s.Align(s.Center), songRowHover(col))
	row.Children(func() {
		fg := col.muted
		switch item.Status {
		case StatusDownloading:
			fg = col.accent
		case StatusDone:
			fg = col.green
		case StatusFailed:
			fg = col.red
		case StatusCancelled:
			fg = col.gold
		}
		ui.Row().Style(s.Gap(6), s.Width(66), s.Align(s.Center)).Children(func() {
			statusIcon(col, item.Status)
			ui.Text(item.Status.Label()).Style(s.FontSize(11), s.TextColor(fg), s.SingleLine(true))
		})

		ui.Row().Style(s.Gap(9), s.Grow(1), s.MinWidth(0), s.Align(s.Center)).Children(func() {
			a.cover(col, item.Song.AlbumMid, 30)
			ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(item.Song.Title).Style(s.FontSize(13), s.FontWeight(400), s.TextColor(col.text), s.SingleLine(true))
					if item.Song.VIP {
						ui.Text("VIP").Style(s.FontSize(9), s.FontWeight(600), s.TextColor(col.gold))
					}
				})
				if item.Error != "" {
					ui.Text(item.Error).Style(s.FontSize(11), s.TextColor(col.red), s.SingleLine(true))
				} else {
					ui.Text(item.Song.Artist).Style(s.FontSize(12), s.TextColor(col.muted), s.SingleLine(true))
				}
			})
		})

		ui.Text(item.Quality).Style(s.Width(56), s.FontSize(11), s.TextColor(col.muted), s.SingleLine(true))
		ui.Text(format.ByteSize(item.FileSize)).Style(s.Width(70), s.FontSize(11), s.TextColor(col.muted), s.SingleLine(true))

		progressBox := ui.Box().Style(s.Width(84))
		progressBox.Children(func() {
			if item.Status == StatusDownloading {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					track := ui.Box().Style(s.Height(3), s.Grow(1), s.Radius(2), s.Background(col.chip))
					track.Children(func() {
						if item.Progress > 0 {
							ui.Box().Style(s.Height(3), s.Width(s.Percent(float32(item.Progress*100))), s.Radius(2), s.Background(col.accent))
						}
					})
					ui.Textf("%.0f%%", item.Progress*100).Style(s.Width(38), s.FontSize(11), s.TextColor(col.muted), s.TextAlign(s.End), s.SingleLine(true))
				})
			}
		})

		switch item.Status {
		case StatusDownloading:
			iconButton(col, iconX, "取消下载 "+item.Song.Title, func() {
				a.cancelTask(item.ID)
			})
		case StatusFailed, StatusCancelled:
			iconButton(col, iconRefresh, "重试 "+item.Song.Title, func() {
				a.retryItem(item.ID)
			})
		case StatusDone, StatusSkipped:
			iconButton(col, iconFolder, "打开下载目录", func() {
				a.openDownloadDir()
			})
		case StatusWaiting:
			iconButton(col, iconTrash, "移除 "+item.Song.Title, func() {
				a.removeItem(item.ID)
			})
		}
	})
}
