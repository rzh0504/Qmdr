package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func statusIconSVG(status QueueStatus) *ui.SVG {
	switch status {
	case StatusDownloading:
		return iconDownload
	case StatusDone:
		return iconCheck
	case StatusFailed:
		return iconAlert
	case StatusCancelled:
		return iconX
	default:
		return iconClock
	}
}

func statusIconTint(col colors, status QueueStatus) s.Color {
	switch status {
	case StatusDownloading:
		return col.accent
	case StatusDone:
		return col.green
	case StatusFailed:
		return col.red
	case StatusCancelled:
		return col.gold
	default:
		return col.muted
	}
}

func statusIcon(col colors, status QueueStatus) ui.Element {
	return ui.Icon(statusIconSVG(status)).Style(s.Width(14), s.Height(14), s.TextColor(statusIconTint(col, status)))
}

func playlistIcon(col colors, playlist Playlist, size float32) ui.Element {
	icon := iconPlaylist
	tint := col.faint
	if playlist.DirID == 201 {
		icon, tint = iconHeartFilled, col.red
	}
	box := ui.Box().Style(s.Width(size), s.Height(size))
	box.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Icon(icon).Style(s.Width(size*0.46), s.Height(size*0.46), s.TextColor(tint))
		})
	})
	return box
}

type songRowOptions struct {
	index       int
	selected    bool
	selectMode  bool
	onSelect    func()
	onLongPress func()
	onDownload  func()
}

// songRowHover styles a row's hover: the row lightens and lifts a hair.
func songRowHover(col colors) s.Attr {
	attrs := append([]s.Attr{s.Background(col.rowSelected)}, chosenAttrs(col)...)
	return s.Hover(attrs...)
}

func (a *app) songRow(col colors, song Song, opts songRowOptions) ui.Element {
	attrs := []s.Attr{s.Gap(10), s.Padding(7, 10), s.Height(52), s.Radius(8), s.Align(s.Center)}
	switch {
	case opts.selectMode && opts.selected:
		fill := col.accent.Alpha(0.06)
		if col.dark {
			fill = col.accent.Alpha(0.12)
		}
		attrs = append(attrs, s.Background(fill), s.Cursor(s.CursorPointer))
	case opts.selectMode:
		attrs = append(attrs, s.Cursor(s.CursorPointer), songRowHover(col))
	default:
		attrs = append(attrs, songRowHover(col))
	}
	row := ui.Row().Style(attrs...)
	if opts.onLongPress != nil {
		row.OnLongPress(func() {
			a.playlists.suppressClick = true
			opts.onLongPress()
		})
	}
	if opts.selectMode && opts.onSelect != nil {
		row.OnClick(func() {
			if a.playlists.suppressClick {
				a.playlists.suppressClick = false
				return
			}
			opts.onSelect()
		})
	}
	row.Children(func() {
		if opts.selectMode {
			ui.Row().Style(s.Width(24), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				songSelectionMark(col, opts.selected)
			})
		} else {
			ui.Textf("%02d", opts.index+1).Style(s.Width(24), s.FontSize(11), s.TextColor(col.faint), s.SingleLine(true))
		}
		a.cover(col, song.AlbumMid, 34)
		ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(song.Title).Style(s.FontSize(13), s.FontWeight(400), s.TextColor(col.text), s.SingleLine(true)).TooltipTruncated()
				if song.VIP {
					ui.Text("VIP").Style(s.FontSize(9), s.FontWeight(600), s.TextColor(col.gold), s.SingleLine(true))
				}
				if song.Quality != "" {
					ui.Text(song.Quality).Style(s.FontSize(10), s.TextColor(col.muted), s.SingleLine(true))
				}
			})
			ui.Textf("%s · %s", song.Artist, song.Album).Style(s.FontSize(12), s.TextColor(col.muted), s.SingleLine(true))
		})
		ui.Text(song.Duration).Style(s.Width(38), s.FontSize(11), s.TextColor(col.faint), s.SingleLine(true))
		if !opts.selectMode && opts.onDownload != nil {
			iconButton(col, iconDownload, "下载 "+song.Title, opts.onDownload)
		}
	})
	return row
}

func songSelectionMark(col colors, selected bool) ui.Element {
	if selected {
		box := ui.Box().Style(s.Width(16), s.Height(16), s.Radius(5), s.Background(col.accent), s.Align(s.Center), s.Justify(s.Center))
		box.Children(func() {
			ui.Icon(iconCheck).Style(s.Width(10), s.Height(10), s.TextColor(col.accentText))
		})
		return box
	}
	return ui.Box().Style(s.Width(16), s.Height(16), s.Radius(5), s.BorderWidth(1), s.BorderColor(col.fieldStroke))
}
