package main

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) cardHeader(col colors) {
	ui.Row().Style(s.Width(s.Fill), s.Height(headerH), s.NoShrink(true), s.Align(s.Center), s.Padding(0, 8, 0, 16)).DragWindow().Children(func() {
		ui.Text(a.pageTitle()).Style(s.FontSize(15), s.FontWeight(600), s.TextColor(col.text))
		ui.Spacer()
		a.headerActions(col)
		if runtime.GOOS != "darwin" {
			ui.Box().Style(s.Width(6))
			a.windowControls(col)
		}
	})
}

func (a *app) pageTitle() string {
	switch a.view {
	case viewPlaylists:
		return "歌单"
	case viewQueue, viewHistory:
		return "下载"
	case viewTagStudio:
		return "Tag Studio"
	case viewSettings:
		return "设置"
	default:
		return "搜索"
	}
}

func (a *app) headerActions(col colors) {
	switch a.view {
	case viewSearch, viewSettings:
		iconButton(col, iconFolder, "打开下载目录", a.openDownloadDir)
	case viewHistory:
		if a.history.selecting {
			allLabel := "全选"
			if a.allHistorySelected() {
				allLabel = "取消全选"
			}
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Textf("已选 %d", a.historySelectedCount()).Style(s.FontSize(12), s.TextColor(col.accent), s.Padding(0, 4))
				ghostButton(col, nil, allLabel, a.toggleAllHistory)
				if a.historySelectedCount() > 0 {
					dangerButton(col, "删除所选", func() {
						a.confirmDeleteHistory(a.historySelectedIDs())
					})
				}
				secondaryButton(col, nil, "退出", a.endHistorySelection)
			})
			return
		}
		iconButton(col, iconFolder, "打开下载目录", a.openDownloadDir)
	case viewTagStudio:
		st := &a.tagStudio
		if st.batchBusy {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Spinner().Style(s.Width(13), s.Height(13))
				ui.Textf("批量补全 %d/%d", st.batchDone, st.batchTotal).Style(s.FontSize(12), s.TextColor(col.muted))
			})
			return
		}
		a.tagBatchToggle(col)
	case viewQueue:
		_, done, skipped, _, active := a.queueCounts()
		if a.queue.downloading {
			ghostDangerButton(col, iconX, "取消", a.cancelQueue)
		}
		if !a.queue.downloading && done+skipped > 0 {
			iconButton(col, iconTrash, "清理已完成", a.clearCompleted)
		}
		if !a.queue.downloading && active > 0 {
			primaryButton(col, iconPlay, "开始", a.startQueue)
		}
	}
}

// tagBatchToggle is the header icon that switches Tag Studio between the
// editor and the batch table; the active tint marks batch mode.
func (a *app) tagBatchToggle(col colors) {
	st := &a.tagStudio
	tip := "批量模式"
	if st.batchMode {
		tip = "退出批量模式"
	}
	attrs := []s.Attr{
		s.Width(28), s.Height(26), s.Radius(6), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer),
	}
	if !st.batchMode {
		attrs = append(attrs, s.Hover(s.Background(col.cardHover)))
	}
	btn := ui.ButtonBase().Style(attrs...).Label(tip).Tooltip(tip)
	btn.OnClick(func() {
		if st.batchMode {
			a.exitTagBatch()
		} else {
			a.enterTagBatch()
		}
	})
	iconColor := hoverColor(btn, col.muted, col.text)
	if st.batchMode {
		// 批量模式只给图标本身上色，不加底框。
		iconColor = func() s.Color { return col.accent }
	}
	btn.Children(func() {
		ui.Icon(iconTable).Style(s.Width(16), s.Height(16), s.TextColor(iconColor))
	})
}

func (a *app) windowControls(col colors) {
	if a.win == nil {
		return
	}
	ui.Row().Style(s.Gap(2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		minimize := ui.ButtonBase().Style(
			s.Width(28), s.Height(26), s.Radius(6), s.Justify(s.Center), s.Align(s.Center), s.TextColor(col.muted),
			s.Hover(s.TextColor(col.text), s.Background(col.cardHover)),
			s.Pressed(s.Background(col.cardHover.Alpha(0.12))),
		).Label("最小化").Tooltip("最小化")
		minimize.Children(func() {
			ui.Icon(iconWinMinimize).Style(s.Width(15), s.Height(15))
		})
		minimize.OnClick(func() {
			a.win.Minimize()
		})

		ui.Dynamic(func() {
			_ = ui.Current().Size().Get()
			maximized := a.win.IsMaximized()
			label, icon := "最大化", iconWinMaximize
			if maximized {
				label, icon = "还原", iconWinRestore
			}
			maximize := ui.ButtonBase().Style(
				s.Width(28), s.Height(26), s.Radius(6), s.Justify(s.Center), s.Align(s.Center), s.TextColor(col.muted),
				s.Hover(s.TextColor(col.text), s.Background(col.cardHover)),
				s.Pressed(s.Background(col.cardHover.Alpha(0.12))),
			).Label(label).MaximizeButton()
			maximize.Children(func() {
				ui.Icon(icon).Style(s.Width(15), s.Height(15))
			})
			maximize.OnClick(func() {
				if a.win.IsMaximized() {
					a.win.Unmaximize()
				} else {
					a.win.Maximize()
				}
			})
		})

		closeButton := ui.ButtonBase().Style(
			s.Width(28), s.Height(26), s.Radius(6), s.Justify(s.Center), s.Align(s.Center), s.TextColor(col.muted),
			s.Hover(s.Background(col.red), s.TextColor(s.RGB(255, 255, 255))),
			s.Pressed(s.Background(col.red), s.TextColor(s.RGB(255, 255, 255))),
		).Label("关闭").Tooltip("关闭")
		closeButton.Children(func() {
			ui.Icon(iconX).Style(s.Width(15), s.Height(15))
		})
		closeButton.OnClick(func() {
			a.win.Close()
		})
	})
}
