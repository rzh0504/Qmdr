package main

// Tag Studio 编辑表单：顶部信息卡（封面 + 标题/歌手 + 操作）、基本信息分组、
// 歌词区。

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tagStudioFormMount makes the editor's fields once per file so typing
// keeps focus while the state around them updates; the summary card
// re-renders on its own.
func (a *app) tagStudioFormMount(c *ui.Context, col colors) {
	st := &a.tagStudio
	// 两段式：摘要与基本信息固定在上，歌词区吃掉剩余高度——全屏时文本框
	// 拉伸填满而不是在下方留白。
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(18)).Children(func() {
		ui.Dynamic(func() {
			_ = a.rev.Get()
			a.tagStudioSummary(a.buildColors(c))
		})
		a.settingsGroup(col, "基本信息", func() {
			a.settingRow(col, "标题", "", true, func() {
				a.tagField(col, st.fTitle, "歌曲标题", 320, func(v string) { st.draft.Title = v })
			})
			a.settingRow(col, "艺人", "", false, func() {
				a.tagField(col, st.fArtist, "歌手", 320, func(v string) { st.draft.Artist = v })
			})
			a.settingRow(col, "专辑", "", false, func() {
				a.tagField(col, st.fAlbum, "专辑名", 320, func(v string) { st.draft.Album = v })
			})
			divider(col)
			ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.Padding(11, 0), style.Align(style.End)).Children(func() {
				a.tagShortField(col, "音轨号", st.fTrack, "如 3 或 3/12", func(v string) { st.trackText = v })
				a.tagShortField(col, "碟号", st.fDisc, "如 1 或 1/2", func(v string) { st.discText = v })
				a.tagShortField(col, "日期", st.fDate, "如 2024-01-01", func(v string) { st.draft.Date = v })
				a.tagShortField(col, "流派", st.fGenre, "如 流行", func(v string) { st.draft.Genre = v })
				a.tagShortField(col, "语言", st.fLanguage, "如 国语", func(v string) { st.draft.Language = v })
			})
			divider(col)
			ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.Padding(11, 0), style.Align(style.End)).Children(func() {
				a.tagShortField(col, "作曲", st.fComposer, "作曲", func(v string) { st.draft.Composer = v })
				a.tagShortField(col, "作词", st.fLyricist, "作词", func(v string) { st.draft.Lyricist = v })
			})
		})
		lyrics := ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(150), style.Gap(8))
		lyrics.Children(func() {
			groupTitle(col, "歌词")
			card := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinHeight(0), style.Padding(2, 16))
			smoothFlat(card, col, 12, col.chip)
			card.Children(func() {
				a.tagStudioLyricsStatic(c, col)
			})
		})
	})
}

func (a *app) tagStudioSummary(col colors) {
	s := &a.tagStudio
	entry := s.activeEntry(s.selected)
	if entry == nil {
		return
	}
	softCard(col, func() {
		// 固定行高：不同文件的字形走不同字体回退，行高会有±1px差异，
		// 钉死高度让卡片在切换时完全不动。
		ui.Row().Style(style.Height(50), style.Gap(12), style.Align(style.Center)).Children(func() {
			// The cover: left-click picks a new image, right-click opens the
			// menu that removes the current one.
			cover := ui.ButtonBase().Style(style.Width(34), style.Height(34), style.Radius(4), style.Background(col.cardAlt), style.BorderWidth(1), style.BorderColor(col.border), style.Overflow(style.Clip), style.Cursor(style.CursorPointer), style.Hover(style.BorderColor(col.accent))).
				Label("更换封面").Tooltip("点击更换封面，右键移除（PNG / JPEG，8 MB 内）")
			cover.Children(func() {
				if s.cover != nil {
					ui.Image(s.cover).Fit(ui.Cover).Style(style.Width(34), style.Height(34))
				} else {
					ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						ui.Icon(iconDisc).Style(style.Width(15), style.Height(15), style.TextColor(col.faint))
					})
				}
			})
			cover.OnClick(func() {
				a.pickTagStudioCover()
			})
			cover.OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind != ui.PointerPress || ev.Button != 1 || len(s.draft.Cover) == 0 {
					return
				}
				a.contextMenu = contextMenuState{open: true, x: ev.Window.X, y: ev.Window.Y, items: []menuAction{
					{label: "移除封面", run: a.removeTagStudioCover},
				}}
				a.refresh()
			})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.Gap(2)).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Height(22), style.Gap(6), style.Align(style.Center)).Children(func() {
					ui.Text(func() string { return a.tagSummaryTitle(entry) }).Style(style.FontSize(14), style.FontWeight(600), style.TextColor(col.text), style.SingleLine(true), style.Ellipsis("…"), style.MaxWidth(style.Percent(

						60)), style.NoShrink(true))
					if s.dirty {
						badge := ui.Row().Style(style.Height(18), style.Padding(0, 7), style.Radius(9), style.Align(style.Center), style.NoShrink(true), style.Background(col.accent.Alpha(0.12)), style.BorderWidth(1), style.BorderColor(col.accent.Alpha(0.30)))
						badge.Children(func() {
							ui.Text("未保存").Style(style.FontSize(10), style.FontWeight(600), style.TextColor(col.accent), style.SingleLine(true))
						})
					}
					ui.Spacer()
				})
				ui.Row().Style(style.Width(style.Fill), style.Height(18), style.Align(style.Center)).Children(func() {
					ui.Text(func() string { return a.tagSummaryDetail(entry) }).Style(style.FontSize(12), style.TextColor(col.muted), style.SingleLine(true), style.Ellipsis("…"))
				})
			})
			ui.Row().Style(style.Gap(8), style.NoShrink(true), style.Align(style.Center)).Children(func() {
				switch {
				case s.metaBusy:
					ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
						ui.Spinner().Style(style.Width(13), style.Height(13))
						ui.Text("补全中…").Style(style.FontSize(12), style.TextColor(col.muted))
					})
				case entry.songMID != "":
					secondaryButton(col, nil, "从 QQ 音乐补全", a.fillTagStudioMeta)
				default:
					secondaryButton(col, iconSearch, "搜索匹配", a.openTagMatch)
				}
				if len(s.draft.Cover) > 0 {
					iconButton(col, iconTrash, "移除封面", a.removeTagStudioCover)
				}
				switch {
				case s.saving:
					ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
						ui.Spinner().Style(style.Width(13), style.Height(13))
						ui.Text("保存中…").Style(style.FontSize(12), style.TextColor(col.muted))
					})
				case s.dirty:
					secondaryButton(col, iconRefresh, "还原", a.revertTagStudio)
					primaryButton(col, iconCheck, "保存", a.saveTagStudio)
				default:
					primaryButtonDisabled(col, iconCheck, "保存")
				}
			})
		})
	})
}

// tagSummaryTitle prefers the draft, so the header updates as the user types.
func (a *app) tagSummaryTitle(entry *tagEntry) string {
	if title := strings.TrimSpace(a.tagStudio.fTitle.Get()); title != "" {
		return title
	}
	return entry.displayTitle()
}

// tagSummaryDetail is the artist · album line, also draft-first.
func (a *app) tagSummaryDetail(entry *tagEntry) string {
	s := &a.tagStudio
	artist := strings.TrimSpace(s.fArtist.Get())
	if artist == "" {
		artist = entry.displayArtist()
	}
	album := strings.TrimSpace(s.fAlbum.Get())
	if album == "" {
		album = entry.displayAlbum()
	}
	switch {
	case artist == "":
		return album
	case album == "":
		return artist
	}
	return artist + " · " + album
}

func (a *app) tagStudioLyricsStatic(c *ui.Context, col colors) {
	s := &a.tagStudio
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(11, 8), style.Gap(8)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
				ui.Text("歌词文本").Style(style.FontSize(13), style.TextColor(col.text))
				ui.Text("LRC 文本会写入 USLT / LYRICS，留空保存会移除歌词。").
					Style(style.FontSize(12), style.TextColor(col.muted))
			})
			ui.Dynamic(func() {
				_ = a.rev.Get()
				if s.lyricBusy {
					ui.Row().Style(style.Gap(5), style.Align(style.Center)).Children(func() {
						ui.Spinner().Style(style.Width(12), style.Height(12))
						ui.Text("获取中…").Style(style.FontSize(12), style.TextColor(col.muted))
					})
					return
				}
				secondaryButton(col, nil, "获取歌词", a.requestTagLyrics)
			})
		})
		frame := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinHeight(96), style.Padding(8, 6))
		var input *ui.TextAreaElement
		frame.Children(func() {
			input = ui.TextAreaBase(s.fLyrics)
			input.Lines(6, 12)
			input.OnChange(func() {
				s.draft.Lyrics = s.fLyrics.Peek()
				a.markTagDirty()
			})
			input.Style(style.FontSize(12), style.Height(style.Fill))
			input.FocusRing(false)
		})
		smoothField(frame, col, 7, col.control, col.fieldStroke, col.accent, func() bool { return input != nil && input.Focused() })
	})
}

// markTagDirty flags the draft as edited; the first edit re-renders the
// page so the summary's badge and the save buttons catch up.
func (a *app) markTagDirty() {
	if a.tagStudio.dirty {
		return
	}
	a.tagStudio.dirty = true
	a.refresh()
}

func (a *app) tagField(col colors, sig *ui.Signal[string], placeholder string, width float32, apply func(string)) {
	textFieldSignal(col, sig, placeholder, width, 30, func() {
		apply(sig.Peek())
		a.markTagDirty()
	}, nil)
}

// tagShortField is a label-above field for the compact rows of the tag
// form; it shares its row with its siblings.
func (a *app) tagShortField(col colors, label string, sig *ui.Signal[string], placeholder string, apply func(string)) {
	ui.Column().Style(style.Grow(1), style.MinWidth(110), style.Gap(4)).Children(func() {
		ui.Text(label).Style(style.FontSize(12), style.TextColor(col.muted))
		textFieldSignal(col, sig, placeholder, 0, 30, func() {
			apply(sig.Peek())
			a.markTagDirty()
		}, nil)
	})
}
