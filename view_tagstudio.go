package main

// Tag Studio 页面骨架与列表：视图入口、侧栏（来源切换/筛选/排序）、列表行、
// 面板分发，以及本地文件夹来源的文件管理。

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/rzh0504/qmdr/internal/tag"
)

// maxTagFolderFiles caps how many audio files one folder scan adds, so a
// huge tree cannot flood the list.
const maxTagFolderFiles = 500

// tagSortNatural is the list's own order: the history source shows the
// download order, the files source shows the order files were opened.
const tagSortNatural = "下载时间"

var tagSortOptions = []string{tagSortNatural, "标题", "艺人", "专辑"}

// tagSortPair is one entry's sort key with its index into the entry list.
type tagSortPair struct {
	index int
	key   string
}

type tagPanelPhase int

const (
	tagPanelLoading tagPanelPhase = iota
	tagPanelEmpty
	tagPanelError
	tagPanelForm
)

type tagPanelKey struct {
	phase tagPanelPhase
	path  string
	gen   int
	dark  bool
}

// tagStudioPageMount mounts the page once per look: the editor's fields
// and the filter are made here so typing survives the page's updates,
// and the list and the editor's card re-render on their own.
func (a *app) tagStudioPageMount(c *ui.Context, col colors) {
	st := &a.tagStudio
	if st.source == "" {
		st.source = "history"
	}
	if st.sortBy == "" {
		st.sortBy = tagSortNatural
	}
	a.ensureTagHistoryReady(c)
	ui.Show(st.batchModeSig, func() {
		a.tagBatchPageMount(c, col)
	}, func() {
		ui.Shortcut(ui.Cmd, ui.KeyS, a.saveTagStudio)
		ui.Shortcut(ui.Alt, ui.KeyLeft, func() { a.tagStudioStep(-1) })
		ui.Shortcut(ui.Alt, ui.KeyRight, func() { a.tagStudioStep(1) })
		padColumn(func() {
			ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch), style.Gap(16)).Children(func() {
				a.tagStudioSidebarStatic(c, col)
				a.tagStudioPanelMount(c, col)
			})
		})
	})
}

func (a *app) tagStudioSidebarStatic(c *ui.Context, col colors) {
	st := &a.tagStudio
	ui.Column().Style(style.Width(264), style.Height(style.Fill), style.MinHeight(0), style.Gap(12)).Children(func() {
		ui.Dynamic(func() {
			_ = a.rev.Get()
			col := a.buildColors(c)
			ui.Row().Style(style.Height(30), style.Width(style.Fill), style.Align(style.Center), style.Gap(4)).Children(func() {
				a.tagStudioSourceSwitch(col)
				ui.Spacer()
				if st.source == "history" {
					iconButton(col, iconRefresh, "刷新下载历史", a.refreshTagHistory)
				}
			})
		})
		searchBox(col, st.filter, "筛选标题、艺人或路径", nil, func() {
			st.filter.Set("")
		})
		ui.Row().Style(style.Width(style.Fill), style.Height(34), style.Gap(7), style.Padding(0, 11), style.Align(style.Center)).Children(func() {
			ui.Text("排序").Style(style.FontSize(12), style.TextColor(col.faint), style.NoShrink(true))
			selectControl(col, &st.sortBy, tagSortOptions, 120, col.control, a.refresh)
		})
		ui.Dynamic(func() {
			_ = a.rev.Get()
			_ = st.filter.Get()
			col := a.buildColors(c)
			matched := a.matchedTagEntries()
			listPanel(col, st.listScroll, func() {
				if len(matched) == 0 {
					if len(st.activeEntries()) == 0 {
						if st.source == "files" {
							ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.Padding(56, 0, 0, 0)).Children(func() {
								a.tagFolderInvite(col)
							})
						} else {
							ui.Text("暂无文件").Style(style.FontSize(12), style.TextColor(col.faint), style.Padding(8, 10))
						}
					} else {
						ui.Text("没有匹配的文件").Style(style.FontSize(12), style.TextColor(col.faint), style.Padding(8, 10))
					}
					return
				}
				for _, index := range matched {
					a.tagEntryRow(col, index)
				}
			})
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
				if len(matched) == len(st.activeEntries()) {
					ui.Textf("共 %d 个文件", len(matched)).Style(style.FontSize(11), style.TextColor(col.faint), style.Padding(0, 4))
				} else {
					ui.Textf("匹配 %d / 共 %d 个文件", len(matched), len(st.activeEntries())).Style(style.FontSize(11), style.TextColor(col.faint), style.Padding(0, 4))
				}
				if st.source == "files" {
					ui.Spacer()
					ghostButton(col, iconFolder, "选择文件夹", a.pickTagFolder)
				}
			})
		})
	})
}

// tagStudioPanelMount keeps the editor mounted across ordinary updates: it
// is made anew only when the file it shows or the look changes, so its
// fields keep their focus while the state around them changes.
func (a *app) tagStudioPanelMount(c *ui.Context, col colors) {
	ui.DynamicOn(func() tagPanelKey {
		_ = a.rev.Get()
		return tagPanelKey{
			phase: a.tagPanelPhaseOf(c),
			path:  a.tagStudio.loadedPath,
			gen:   a.themeGen.Get(),
			dark:  c.Theme().Dark,
		}
	}, func(key tagPanelKey) {
		col := a.buildColors(c)
		st := &a.tagStudio
		switch key.phase {
		case tagPanelLoading:
			if st.source == "history" && !st.historyReady && a.history.loading {
				loadingState(col, "正在加载下载历史…")
			} else {
				loadingState(col, "正在读取标签…")
			}
		case tagPanelEmpty:
			if len(st.activeEntries()) > 0 {
				emptyState(col, iconTag, "选择一个文件开始编辑",
					"从左侧列表选择文件，或打开本地的 MP3 / FLAC 文件。")
			} else {
				a.tagStudioEmptyState(col)
			}
		case tagPanelError:
			if entry := st.activeEntry(st.selected); entry != nil {
				a.tagStudioReadError(col, entry)
			}
		case tagPanelForm:
			a.tagStudioFormMount(c, col)
		}
	})
}

// ensureTagHistoryReady fills the list from the download history once it
// has loaded, however long after the page was opened.
func (a *app) ensureTagHistoryReady(c *ui.Context) {
	st := &a.tagStudio
	if st.source == "history" && !st.historyReady && !a.history.loading {
		st.historyReady = true
		a.rebuildTagHistory(false)
		if st.selected < 0 && len(st.historyEntries) > 0 {
			st.selected = 0
			// Show the loading state right away unless the entry is already
			// in the editor; the entry itself loads once the render is
			// done, since filling the form's signals is not a render's job.
			first := st.historyEntries[0]
			if !(first.loaded && samePath(st.loadedPath, first.path)) {
				st.loading = true
			}
			c.Post(func() { a.loadTagEntry(0, true) })
		}
	}
}

func (a *app) tagPanelPhaseOf(c *ui.Context) tagPanelPhase {
	st := &a.tagStudio
	a.ensureTagHistoryReady(c)
	if st.source == "history" && !st.historyReady && a.history.loading {
		return tagPanelLoading
	}
	entries := st.activeEntries()
	if len(entries) == 0 || st.selected < 0 || st.selected >= len(entries) {
		return tagPanelEmpty
	}
	entry := &entries[st.selected]
	if st.loading && st.loadedPath == "" {
		return tagPanelLoading
	}
	if entry.err != "" && !entry.loaded {
		return tagPanelError
	}
	return tagPanelForm
}

// matchedTagEntries returns the indices of the active entries that pass the
// current filter, in the display order, so the list, its count and the
// prev/next navigation all agree and the match runs once per frame.
func (a *app) matchedTagEntries() []int {
	s := &a.tagStudio
	entries := s.activeEntries()
	var indices []int
	if strings.TrimSpace(s.filter.Peek()) == "" {
		indices = make([]int, len(entries))
		for i := range indices {
			indices[i] = i
		}
	} else {
		indices = make([]int, 0, len(entries))
		for i := range entries {
			if a.tagEntryMatches(i) {
				indices = append(indices, i)
			}
		}
	}
	return a.sortedTagIndices(indices)
}

// sortedTagIndices orders the indices by the sort the sidebar picked: the
// natural list order, or an ascending field sort that keeps the natural
// order for equal keys.
func (a *app) sortedTagIndices(indices []int) []int {
	s := &a.tagStudio
	if s.sortBy == "" || s.sortBy == tagSortNatural {
		return indices
	}
	entries := s.activeEntries()
	pairs := make([]tagSortPair, len(indices))
	for i, index := range indices {
		key := ""
		switch s.sortBy {
		case "标题":
			key = entries[index].displayTitle()
		case "艺人":
			key = entries[index].displayArtist()
		case "专辑":
			key = entries[index].displayAlbum()
		}
		pairs[i] = tagSortPair{index: index, key: strings.ToLower(key)}
	}
	sort.SliceStable(pairs, func(x, y int) bool {
		return pairs[x].key < pairs[y].key
	})
	for i, pair := range pairs {
		indices[i] = pair.index
	}
	return indices
}

// tagStudioSourceSwitch changes sources through a request so a dirty draft
// is not dropped without confirmation. The highlight is a thumb painted in
// the track's Draw phase (under the labels) that eases to the active segment.
func (a *app) tagStudioSourceSwitch(col colors) {
	s := &a.tagStudio
	segW := float32(78)
	track := ui.Row().Style(style.Height(30), style.Padding(2), style.Radius(8), style.Align(style.Center), style.NoShrink(true))
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		pos := a.tagStudio.sourceAnim.Peek()
		chip := smoothRectPath(snapRect(p, r), 8)
		p.FillPath(&chip, col.chip)
		thumb := smoothRectPath(snapRect(p, ui.Rect{
			X: r.X + 2 + pos*segW, Y: r.Y + 2, W: segW, H: 26,
		}), 6)
		p.FillPath(&thumb, col.segThumb)
	})
	ui.Effect(func() {
		s.sourceAnim.Get()
		track.Repaint()
	})
	track.Children(func() {
		for _, option := range []struct {
			key   string
			label string
		}{
			{"history", "下载历史"},
			{"files", "本地文件夹"},
		} {
			option := option
			active := s.source == option.key
			seg := ui.ButtonBase().Style(style.Width(segW), style.Height(26), style.Radius(6), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).Label(option.label)
			seg.OnClick(func() {
				a.requestTagSource(option.key)
			})
			fg := col.muted
			if active {
				fg = col.text
			}
			seg.Children(func() {
				ui.Text(option.label).Style(style.FontSize(12), style.TextColor(fg), style.SingleLine(true))
			})
		}
	})
}

func (a *app) tagEntryRow(col colors, index int) {
	s := &a.tagStudio
	entry := &s.activeEntries()[index]
	selected := index == s.selected
	row := ui.ButtonBase().Style(style.Width(style.Fill), style.Height(54), style.Padding(6, 8), style.Gap(9), style.Radius(8), style.Align(style.Center)).Label(entry.displayTitle())
	if selected {
		row.Style(append([]style.Attr{style.Background(col.rowSelected)}, chosenAttrs(col)...)...)
	} else {
		row.Style(style.Hover(style.Background(col.sheetHover)))
	}
	row.OnClick(func() {
		if index == a.tagStudio.selected {
			return
		}
		index := index
		a.requestTagStudioAction(func() { a.loadTagEntry(index, false) })
	})
	row.Children(func() {
		switch {
		case entry.cover != nil:
			// The entry is loaded: show the cover embedded in the file, the
			// same art the editor panel shows.
			thumb := ui.Box().Style(style.Width(34), style.Height(34), style.Radius(4), style.Background(col.cardAlt), style.BorderWidth(1), style.BorderColor(col.border), style.Overflow(style.Clip))
			thumb.Children(func() {
				ui.Image(entry.cover).Fit(ui.Cover).Style(style.Width(34), style.Height(34))
			})
		case entry.albumMID != "":
			a.cover(col, entry.albumMID, 34)
		default:
			box := ui.Box().Style(style.Width(34), style.Height(34), style.Radius(4), style.Background(col.cardAlt), style.BorderWidth(1), style.BorderColor(col.border), style.Overflow(style.Clip))
			box.Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
					ui.Icon(iconMusic).Style(style.Width(15), style.Height(15), style.TextColor(col.muted))
				})
			})
		}
		ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0)).Children(func() {
			ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
				ui.Text(entry.displayTitle()).Style(style.FontSize(13), style.TextColor(col.text), style.SingleLine(true), style.Ellipsis("…"), style.Grow(1), style.MinWidth(0))
				if selected && s.dirty {
					ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(col.accent), style.NoShrink(true))
				}
			})
			detail := entry.displayArtist()
			if album := entry.displayAlbum(); album != "" {
				if detail != "" {
					detail += " · "
				}
				detail += album
			}
			if detail == "" {
				detail = filepath.Dir(entry.path)
			}
			ui.Text(detail).Style(style.FontSize(11), style.TextColor(col.muted), style.SingleLine(true), style.Ellipsis("…"))
		})
		if entry.missing {
			ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(col.red), style.NoShrink(true))
		}
		ui.Text(entry.formatLabel()).Style(style.FontSize(10), style.TextColor(col.faint), style.NoShrink(true))
	})
}

func (a *app) tagStudioEmptyState(col colors) {
	s := &a.tagStudio
	title, hint := "下载历史为空", "下载过的歌曲会出现在这里。"
	if s.source == "files" {
		title, hint = "未选择本地文件夹", "选择一个文件夹，扫描其中的 MP3 / FLAC 添加到列表。"
	} else if a.history.err != "" {
		title, hint = "下载历史不可用", a.history.err
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		ui.Column().Style(style.Width(420)).Children(func() {
			emptyState(col, iconTag, title, hint)
			if s.source == "history" {
				ui.Row().Style(style.Gap(8), style.Justify(style.Center)).Children(func() {
					secondaryButton(col, iconRefresh, "重新加载", a.retryTagHistory)
				})
			}
		})
	})
}

func (a *app) tagStudioReadError(col colors, entry *tagEntry) {
	message := entry.err
	if entry.missing {
		message = "文件不存在或已被移动"
	}
	softCard(col, func() {
		ui.Row().Style(style.Gap(9), style.Align(style.Center)).Children(func() {
			ui.Icon(iconAlert).Style(style.Width(15), style.Height(15), style.TextColor(col.red))
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(3)).Children(func() {
				ui.Text("无法读取标签："+message).Style(style.FontSize(12), style.TextColor(col.red), style.MaxLines(3))
				ui.Text(entry.path).Style(style.FontSize(11), style.TextColor(col.muted), style.SingleLine(true), style.Ellipsis("…")).Tooltip(entry.path)
				if entry.missing && a.tagStudio.source == "history" {
					ui.Text("可在下载历史中删除这条记录。").Style(style.FontSize(11), style.TextColor(col.faint))
				}
			})
			secondaryButton(col, iconRefresh, "重试", func() {
				a.loadTagEntry(a.tagStudio.selected, true)
			})
			if a.tagStudio.source == "files" {
				index := a.tagStudio.selected
				secondaryButton(col, iconTrash, "从列表移除", func() {
					a.removeTagFile(index)
				})
			}
		})
	})
}

func (a *app) tagEntryMatches(index int) bool {
	s := &a.tagStudio
	query := strings.ToLower(strings.TrimSpace(s.filter.Peek()))
	if query == "" {
		return true
	}
	entry := s.activeEntry(index)
	if entry == nil {
		return false
	}
	haystack := strings.ToLower(strings.Join([]string{
		entry.displayTitle(), entry.displayArtist(), entry.displayAlbum(), entry.path,
	}, " "))
	return strings.Contains(haystack, query)
}

// pickTagFolder opens a folder dialog and adds every MP3 / FLAC inside it,
// scanned recursively, to the local files list.
func (a *app) pickTagFolder() {
	win := a.win
	if win == nil {
		return
	}
	go func() {
		dirs, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    win,
			Title:     "选择本地文件夹",
			Directory: true,
		})
		if err != nil {
			a.update(func() { a.toast = "打开文件夹选择器失败：" + err.Error() })
			return
		}
		if len(dirs) == 0 {
			return
		}
		var paths []string
		truncated := false
		err = filepath.WalkDir(dirs[0], func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !tag.Supported(path) {
				return nil
			}
			if len(paths) >= maxTagFolderFiles {
				truncated = true
				return filepath.SkipAll
			}
			paths = append(paths, path)
			return nil
		})
		if err != nil {
			a.update(func() { a.toast = "扫描文件夹失败：" + friendlyError(err) })
			return
		}
		sort.Strings(paths)
		a.update(func() {
			a.addTagFiles(paths)
			if truncated {
				a.toast = "文件夹较大，仅加载前 " + strconv.Itoa(maxTagFolderFiles) + " 个音频文件"
			}
		})
	}()
}

// tagFolderInvite is the empty local folder list's centered call to action.
func (a *app) tagFolderInvite(col colors) {
	invite := ui.ButtonBase().Style(style.Direction(style.Vertical), style.Width(200), style.Height(92), style.Radius(10), style.Background(col.cardAlt), style.BorderWidth(1), style.BorderColor(col.border), style.Justify(style.Center), style.Align(style.Center), style.Gap(8), style.Cursor(style.CursorPointer)).Label("选择本地文件夹")
	invite.Style(style.Hover(style.BorderColor(col.accent)))
	invite.OnClick(func() {
		a.pickTagFolder()
	})
	invite.Children(func() {
		ui.Icon(iconFolder).Style(style.Width(26), style.Height(26), style.TextColor(col.muted))
		ui.Text("选择本地文件夹").Style(style.FontSize(12), style.TextColor(col.muted))
	})
}

func (a *app) addTagFiles(paths []string) {
	s := &a.tagStudio
	first := ""
	added := 0
	for _, path := range paths {
		if !tag.Supported(path) {
			continue
		}
		if a.tagFileIndex(path) >= 0 {
			continue
		}
		entry := a.tagEntryFromPath(path)
		s.fileEntries = append(s.fileEntries, entry)
		added++
		if first == "" {
			first = path
		}
	}
	if added == 0 {
		a.setToast("没有可添加的新文件（可能已在列表中）")
		return
	}
	a.toast = fmt.Sprintf("已添加 %d 个本地文件", added)
	target := first
	a.requestTagStudioAction(func() {
		if s.sourceAnim != nil {
			s.sourceAnim.Set(1)
		}
		s.source = "files"
		index := a.tagFileIndex(target)
		if index < 0 {
			return
		}
		s.selected = -1
		a.clearTagDraft()
		a.loadTagEntry(index, false)
	})
}

// tagEntryFromPath fills a file entry with what the download history knows
// about the path, so QQ Music lookups also work for files opened from disk.
func (a *app) tagEntryFromPath(path string) tagEntry {
	entry := tagEntry{path: path}
	for _, record := range a.history.items {
		if !samePath(record.FilePath, path) {
			continue
		}
		entry.historyID = record.ID
		entry.songMID = record.SongMID
		entry.albumMID = record.AlbumMID
		entry.title = record.Title
		entry.artist = record.Artist
		entry.album = record.Album
		entry.size = record.FileSize
		break
	}
	return entry
}

func (a *app) tagFileIndex(path string) int {
	for i := range a.tagStudio.fileEntries {
		if samePath(a.tagStudio.fileEntries[i].path, path) {
			return i
		}
	}
	return -1
}

func (a *app) removeTagFile(index int) {
	s := &a.tagStudio
	if index < 0 || index >= len(s.fileEntries) {
		return
	}
	remove := func() {
		s.fileEntries = append(s.fileEntries[:index], s.fileEntries[index+1:]...)
		if s.selected == index {
			a.clearTagDraft()
			s.selected = -1
			if len(s.fileEntries) > 0 {
				s.selected = min(index, len(s.fileEntries)-1)
				a.loadTagEntry(s.selected, false)
			}
			return
		}
		if s.selected > index {
			s.selected--
		}
	}
	if index == s.selected && s.dirty {
		a.requestTagStudioAction(remove)
		return
	}
	remove()
	a.refresh()
}

// activeEntries returns the list the current source shows.
func (s *tagStudioState) activeEntries() []tagEntry {
	if s.source == "files" {
		return s.fileEntries
	}
	return s.historyEntries
}

func (s *tagStudioState) activeEntry(index int) *tagEntry {
	entries := s.activeEntries()
	if index < 0 || index >= len(entries) {
		return nil
	}
	return &entries[index]
}

func (e *tagEntry) displayTitle() string {
	if e.loaded && strings.TrimSpace(e.info.Title) != "" {
		return e.info.Title
	}
	if strings.TrimSpace(e.title) != "" {
		return e.title
	}
	base := filepath.Base(e.path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func (e *tagEntry) displayArtist() string {
	if e.loaded && strings.TrimSpace(e.info.Artist) != "" {
		return e.info.Artist
	}
	return e.artist
}

func (e *tagEntry) displayAlbum() string {
	if e.loaded && strings.TrimSpace(e.info.Album) != "" {
		return e.info.Album
	}
	return e.album
}

func (e *tagEntry) formatLabel() string {
	ext := strings.TrimPrefix(strings.ToUpper(filepath.Ext(e.path)), ".")
	if ext == "" {
		return "未知格式"
	}
	return ext
}

func pathKey(path string) string {
	key := filepath.Clean(path)
	if runtime.GOOS == "windows" {
		return strings.ToLower(key)
	}
	return key
}

func samePath(a, b string) bool {
	return pathKey(a) == pathKey(b)
}
