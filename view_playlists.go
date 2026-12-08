package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/rzh0504/qmdr/internal/qqmusic"
)

// playlistsPageMount mounts the page once per sign-in and look: the song
// list's rows stay mounted, and the parts that follow the state around
// them re-render on their own.
func (a *app) playlistsPageMount(c *ui.Context, col colors) {
	ui.DynamicOn(func() bool {
		_ = a.rev.Get()
		return a.login.loggedIn
	}, func(loggedIn bool) {
		col := a.buildColors(c)
		if !loggedIn {
			a.playlistsSignedOut(col)
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Gap(16)).Children(func() {
			ui.Dynamic(func() {
				_ = a.rev.Get()
				a.playlistSidebar(a.buildColors(c))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.MinHeight(0), s.Gap(12)).Children(func() {
				ui.Dynamic(func() {
					_ = a.rev.Get()
					a.playlistPreviewHeader(a.buildColors(c))
				})
				a.playlistSongsMount(c, col)
			})
		})
	})
}

// playlistsSignedOut replaces the empty two-pane layout with a single login
// prompt, since the page has nothing usable before signing in.
func (a *app) playlistsSignedOut(col colors) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Column().Style(s.Width(420)).Children(func() {
			emptyState(col, iconLogin, "登录后读取歌单", "QQ 音乐歌单需要登录后才能读取和下载。")
			ui.Row().Style(s.Gap(8), s.Justify(s.Center)).Children(func() {
				primaryButton(col, iconLogin, "QQ 登录", func() {
					a.openQR("QQ")
				})
				secondaryButton(col, iconLogin, "微信登录", func() {
					a.openQR("微信")
				})
			})
		})
	})
}

func (a *app) viewingOtherPlaylists() bool {
	owner := strings.TrimSpace(a.playlists.owner)
	return owner != "" && owner != a.api.UserID()
}

func listPanel(col colors, scroll *ui.ScrollState, fn func()) ui.Element {
	panel := ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(4))
	smoothFlat(panel, col, 12, col.chip)
	panel.Children(func() {
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Gap(1)).TrackScroll(scroll).Children(fn)
	})
	return panel
}

func (a *app) playlistSidebar(col colors) {
	ui.Column().Style(s.Width(264), s.Height(s.Fill), s.MinHeight(0), s.Gap(12)).Children(func() {
		title := "我的歌单"
		if a.viewingOtherPlaylists() {
			title = "其他用户的歌单"
		}
		ui.Row().Style(s.Height(44), s.Width(s.Fill), s.Align(s.Center), s.Padding(0, 4)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(title).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(col.muted))
					if len(a.playlists.items) > 0 {
						ui.Textf("%d", len(a.playlists.items)).Style(s.FontSize(12), s.TextColor(col.faint))
					}
				})
				if a.viewingOtherPlaylists() {
					ui.Text(a.playlists.owner).Style(s.FontSize(11), s.TextColor(col.faint), s.SingleLine(true), s.Ellipsis("…"))
				}
			})
			if a.playlists.loading || a.playlists.refreshing {
				ui.Row().Style(s.Gap(4), s.Align(s.Center), s.Padding(2, 6)).Children(func() {
					ui.Spinner().Style(s.Width(12), s.Height(12))
					ui.Text("刷新").Style(s.FontSize(12), s.TextColor(col.faint))
				})
			} else {
				chipButton(col, iconRefresh, "刷新", a.refreshPlaylists)
			}
			if a.viewingOtherPlaylists() {
				chipButton(col, iconChevronLeft, "返回我的", a.loadOwnPlaylists)
			} else {
				chipButton(col, iconUser, "按 ID 查看", a.openMusicIDModal)
			}
		})

		if len(a.playlists.items) == 0 {
			sheet(col, func() {
				title := "还没有歌单"
				hint := "点击刷新按钮读取歌单。"
				switch {
				case !a.login.loggedIn:
					title = "未登录"
					hint = "请先在设置页登录。"
				case a.viewingOtherPlaylists():
					title = "没有公开歌单"
					hint = "该用户没有可读取的公开歌单，或 ID 无效。"
				}
				emptyState(col, iconLibrary, title, hint)
			})
			if a.playlists.err != "" {
				ui.Text(a.playlists.err).Style(s.FontSize(11), s.TextColor(col.red), s.MaxLines(2), s.Padding(0, 4))
			}
			return
		}

		listPanel(col, a.playlists.listScroll, func() {
			for i, playlist := range a.playlists.items {
				i, playlist := i, playlist
				selected := i == a.playlists.selected
				attrs := []s.Attr{s.Gap(9), s.Padding(6, 8), s.Height(46), s.Radius(8), s.Align(s.Center), s.Cursor(s.CursorPointer)}
				if selected {
					attrs = append(append([]s.Attr{s.Background(col.rowSelected)}, chosenAttrs(col)...), attrs...)
				} else {
					attrs = append(attrs, s.Hover(s.Background(col.sheetHover)))
				}
				btn := ui.ButtonBase().Style(attrs...).Label(playlist.Name)
				btn.OnClick(func() {
					a.loadPlaylistSongs(i)
				})
				btn.Children(func() {
					playlistIcon(col, playlist, 30)
					ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text(playlist.Name).Style(s.FontSize(13), s.FontWeight(400), s.TextColor(col.text), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
						ui.Textf("%d 首", playlist.Count).Style(s.FontSize(11), s.TextColor(col.muted), s.SingleLine(true))
					})
				})
			}
		})
	})
}

// playlistPreviewHeader is the selected playlist's line: its name, the
// counts and the actions of the moment.
func (a *app) playlistPreviewHeader(col colors) {
	p := &a.playlists
	if len(p.items) == 0 || p.selected < 0 || p.selected >= len(p.items) {
		return
	}
	playlist := p.items[p.selected]
	selectedCount := a.selectedSongCount()

	ui.Row().Style(s.Height(44), s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		playlistIcon(col, playlist, 44)
		ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(playlist.Name).Style(s.FontSize(16), s.FontWeight(600), s.TextColor(col.text), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			if a.playlists.selecting {
				ui.Textf("已选 %d / %d 首", selectedCount, len(a.playlists.songs)).
					Style(s.FontSize(12), s.TextColor(col.accent))
			} else {
				ui.Textf("%d 首", playlist.Count).Style(s.FontSize(12), s.TextColor(col.muted))
			}
		})
		if a.playlists.loadingSongs {
			ui.Spinner().Style(s.Width(15), s.Height(15))
		} else if len(a.playlists.songs) > 0 {
			ui.Row().Style(s.Gap(6), s.NoShrink(true), s.Align(s.Center)).Children(func() {
				if a.playlists.selecting {
					allLabel := "全选"
					if a.allSongsSelected() {
						allLabel = "取消全选"
					}
					ghostButton(col, nil, allLabel, a.toggleAllSongs)
					if selectedCount > 0 {
						primaryButton(col, iconDownload, "下载所选", a.downloadSelectedSongs)
					} else {
						primaryButtonDisabled(col, iconDownload, "下载所选")
					}
					secondaryButton(col, nil, "退出", a.endSongSelection)
				} else {
					primaryButton(col, iconDownload, "下载歌单", a.downloadCurrentPlaylist)
				}
			})
		}
	})
}

type playlistPhase int

const (
	plPhaseNoSelection playlistPhase = iota
	plPhaseLoading
	plPhaseError
	plPhaseEmpty
	plPhaseList
)

type playlistMountKey struct {
	phase playlistPhase
	gen   int
	dark  bool
}

// playlistSongsMount keeps the song list mounted across ordinary updates:
// it is made anew only when the list itself changes phase or the look
// changes, so background updates do not rebuild a thousand rows.
func (a *app) playlistSongsMount(c *ui.Context, col colors) {
	ui.DynamicOn(func() playlistMountKey {
		_ = a.rev.Get()
		return playlistMountKey{phase: a.playlistPhaseOf(), gen: a.themeGen.Get(), dark: c.Theme().Dark}
	}, func(key playlistMountKey) {
		col := a.buildColors(c)
		switch key.phase {
		case plPhaseNoSelection:
			sheet(col, func() {
				emptyState(col, iconPlay, "选择一个歌单", "左侧选择歌单后，这里会显示歌曲。")
			})
		case plPhaseLoading:
			loadingState(col, "正在加载歌曲…")
		case plPhaseError:
			softCard(col, func() {
				ui.Row().Style(s.Gap(9), s.Align(s.Center)).Children(func() {
					ui.Icon(iconAlert).Style(s.Width(15), s.Height(15), s.TextColor(col.red))
					ui.Text(a.playlists.err).Style(s.FontSize(12), s.TextColor(col.red), s.Grow(1), s.MaxLines(2))
					secondaryButton(col, iconRefresh, "重试", func() {
						a.loadPlaylistSongs(a.playlists.selected)
					})
				})
			})
		case plPhaseEmpty:
			sheet(col, func() {
				emptyState(col, iconMusic, "歌单为空", "这个歌单暂时没有可下载的歌曲。")
			})
		case plPhaseList:
			ui.Show(func() bool { _ = a.rev.Get(); return a.playlists.notice != "" }, func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(7), s.Align(s.Center), s.Padding(0, 4)).Children(func() {
					ui.Icon(iconAlert).Style(s.Width(14), s.Height(14), s.TextColor(col.gold))
					ui.Text(func() string { _ = a.rev.Get(); return a.playlists.notice }).Style(s.FontSize(12), s.TextColor(col.muted), s.Grow(1), s.MaxLines(2))
				})
			})
			listPanel(col, a.playlists.songsScroll, func() {
				ui.For(func() []string { _ = a.playlists.songsRev.Get(); return a.playlistSongKeys() },
					func(key string) string { return key },
					func(key string) { a.playlistSongRowLive(col, key) })
			})
		}
	})
}

func (a *app) playlistPhaseOf() playlistPhase {
	p := &a.playlists
	if len(p.items) == 0 || p.selected < 0 || p.selected >= len(p.items) {
		return plPhaseNoSelection
	}
	if p.loadingSongs {
		return plPhaseLoading
	}
	if p.err != "" {
		return plPhaseError
	}
	if len(p.songs) == 0 {
		return plPhaseEmpty
	}
	return plPhaseList
}

// playlistSongKeys names the rows by their place and MID: a reload that
// reorders the list makes the rows anew, any other update keeps them.
func (a *app) playlistSongKeys() []string {
	songs := a.playlists.songs
	keys := make([]string, len(songs))
	for i, song := range songs {
		keys[i] = strconv.Itoa(i) + ":" + song.Mid
	}
	return keys
}

func (a *app) playlistSongAt(key string) (int, *Song) {
	head, mid, ok := strings.Cut(key, ":")
	if !ok {
		return -1, nil
	}
	index, err := strconv.Atoi(head)
	if err != nil || index < 0 || index >= len(a.playlists.songs) {
		return -1, nil
	}
	song := &a.playlists.songs[index]
	if song.Mid != mid {
		return -1, nil
	}
	return index, song
}

// playlistSongRowLive is one song of the selected playlist, made once per
// key: selection and mode follow the update through bindings.
func (a *app) playlistSongRowLive(col colors, key string) {
	index, songPtr := a.playlistSongAt(key)
	if songPtr == nil {
		return
	}
	song := *songPtr
	selected := func() bool {
		return a.playlists.selectingSig.Get() && a.playlists.selectedSet.Has(song.Mid)
	}

	row := ui.Row().Style(
		s.Gap(10), s.Padding(7, 10), s.Height(52), s.Radius(8), s.Align(s.Center),
		songRowHover(col),
		s.Dynamic(func() s.Attr {
			if selected() {
				fill := col.accent.Alpha(0.06)
				if col.dark {
					fill = col.accent.Alpha(0.12)
				}
				return s.Of(s.Background(fill), s.Cursor(s.CursorPointer))
			}
			if a.playlists.selectingSig.Get() {
				return s.Cursor(s.CursorPointer)
			}
			return s.Attr{}
		}),
	)
	row.OnLongPress(func() {
		if a.playlists.selecting {
			return
		}
		a.playlists.suppressClick = true
		a.beginSongSelectionWith(song)
	})
	row.OnClick(func() {
		if !a.playlists.selecting {
			return
		}
		if a.playlists.suppressClick {
			a.playlists.suppressClick = false
			return
		}
		a.toggleSongSelection(song)
	})
	row.Children(func() {
		ui.Dynamic(func() {
			if a.playlists.selectingSig.Get() {
				picked := a.playlists.selectedSet.Has(song.Mid)
				ui.Row().Style(s.Width(24), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					songSelectionMark(col, picked)
				})
				return
			}
			ui.Textf("%02d", index+1).Style(s.Width(24), s.FontSize(11), s.TextColor(col.faint), s.SingleLine(true))
		})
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
	})
	a.openSongMenu(row, song, func() bool { return a.playlists.selecting })
}

func (a *app) setPlaylistSongs(songs []Song) {
	a.playlists.songs = songs
	if a.playlists.songsRev != nil {
		a.playlists.songsRev.Set(a.playlists.songsRev.Peek() + 1)
	}
}

func (a *app) beginSongSelectionWith(song Song) {
	if strings.TrimSpace(song.Mid) == "" {
		a.setToast("歌曲缺少 MID，无法下载")
		return
	}
	if !a.playlists.selecting {
		a.playlists.selecting = true
		if a.playlists.selectingSig != nil {
			a.playlists.selectingSig.Set(true)
		}
		a.playlists.selectedMids = make(map[string]bool)
		if a.playlists.selectedSet != nil {
			a.playlists.selectedSet.Clear()
		}
	}
	a.playlists.selectedMids[song.Mid] = true
	if a.playlists.selectedSet != nil {
		a.playlists.selectedSet.Add(song.Mid)
	}
	if a.selectedSongCount() == 0 {
		a.resetSongSelection()
	}
	a.refresh()
}

func (a *app) endSongSelection() {
	a.resetSongSelection()
	a.refresh()
}

func (a *app) resetSongSelection() {
	a.playlists.selecting = false
	if a.playlists.selectingSig != nil {
		a.playlists.selectingSig.Set(false)
	}
	a.playlists.selectedMids = make(map[string]bool)
	if a.playlists.selectedSet != nil {
		a.playlists.selectedSet.Clear()
	}
	a.playlists.suppressClick = false
}

func (a *app) toggleSongSelection(song Song) {
	if !a.playlists.selecting {
		return
	}
	if strings.TrimSpace(song.Mid) == "" {
		a.setToast("歌曲缺少 MID，无法下载")
		return
	}
	if a.playlists.selectedMids[song.Mid] {
		delete(a.playlists.selectedMids, song.Mid)
		if a.playlists.selectedSet != nil {
			a.playlists.selectedSet.Delete(song.Mid)
		}
		if a.selectedSongCount() == 0 {
			a.resetSongSelection()
		}
	} else {
		a.playlists.selectedMids[song.Mid] = true
		if a.playlists.selectedSet != nil {
			a.playlists.selectedSet.Add(song.Mid)
		}
	}
	a.refresh()
}

func (a *app) toggleAllSongs() {
	if a.allSongsSelected() {
		a.resetSongSelection()
	} else {
		a.selectAllSongs()
		return
	}
	a.refresh()
}

func (a *app) selectAllSongs() {
	next := make(map[string]bool, len(a.playlists.songs))
	keys := make([]string, 0, len(a.playlists.songs))
	for _, song := range a.playlists.songs {
		if strings.TrimSpace(song.Mid) != "" {
			if !next[song.Mid] {
				next[song.Mid] = true
				keys = append(keys, song.Mid)
			}
		}
	}
	a.playlists.selectedMids = next
	if a.playlists.selectedSet != nil {
		a.playlists.selectedSet.Replace(keys...)
	}
	if len(next) == 0 {
		a.resetSongSelection()
	}
	a.refresh()
}

func (a *app) allSongsSelected() bool {
	if len(a.playlists.songs) == 0 {
		return false
	}
	for _, song := range a.playlists.songs {
		if !a.playlists.selectedMids[song.Mid] {
			return false
		}
	}
	return true
}

func (a *app) selectedSongCount() int {
	count := 0
	for _, song := range a.playlists.songs {
		if a.playlists.selectedMids[song.Mid] {
			count++
		}
	}
	return count
}

func (a *app) selectedSongsInOrder() []Song {
	songs := make([]Song, 0, len(a.playlists.selectedMids))
	for _, song := range a.playlists.songs {
		if a.playlists.selectedMids[song.Mid] {
			songs = append(songs, song)
		}
	}
	return songs
}

func (a *app) addSelectedToPending() {
	songs := a.selectedSongsInOrder()
	if len(songs) == 0 {
		a.setToast("请先选择歌曲")
		return
	}
	a.addToPending(songs...)
}

func (a *app) downloadSongNow(song Song) {
	if a.enqueueSongs([]Song{song}) {
		a.resetSongSelection()
	}
}

func (a *app) downloadSelectedSongs() {
	songs := a.selectedSongsInOrder()
	if len(songs) == 0 {
		a.setToast("请先选择要下载的歌曲")
		return
	}
	if a.enqueueSongs(songs) {
		a.resetSongSelection()
	}
}

func (a *app) downloadCurrentPlaylist() {
	if a.enqueueSongs(a.playlists.songs) {
		a.resetSongSelection()
	}
}

func (a *app) pruneSongSelection() {
	if !a.playlists.selecting {
		return
	}
	if len(a.playlists.songs) == 0 {
		a.resetSongSelection()
		return
	}
	next := make(map[string]bool, len(a.playlists.selectedMids))
	keys := make([]string, 0, len(a.playlists.selectedMids))
	for _, song := range a.playlists.songs {
		if a.playlists.selectedMids[song.Mid] && !next[song.Mid] {
			next[song.Mid] = true
			keys = append(keys, song.Mid)
		}
	}
	a.playlists.selectedMids = next
	if a.playlists.selectedSet != nil {
		a.playlists.selectedSet.Replace(keys...)
	}
	if a.selectedSongCount() == 0 {
		a.resetSongSelection()
	}
}

func (a *app) refreshPlaylists() {
	owner := strings.TrimSpace(a.playlists.owner)
	if owner == "" || owner == "未登录" {
		owner = a.api.UserID()
	}
	if len(a.playlists.items) == 0 {
		a.loadPlaylistsFor(owner)
		return
	}
	a.refreshPlaylistsQuiet(owner)
}

func (a *app) refreshPlaylistsQuiet(owner string) {
	if a.playlists.loading || a.playlists.refreshing || a.playlists.loadingSongs {
		return
	}
	if !a.api.HasCredential() {
		a.setToast("请先登录后读取歌单")
		return
	}
	owner = strings.TrimSpace(owner)
	if owner == "" || owner == "未登录" {
		owner = a.api.UserID()
	}
	if owner == "" {
		return
	}
	a.playlists.owner = owner
	a.playlists.refreshing = true
	a.refresh()
	var list []Playlist
	a.async(&a.playlists.slot, 25*time.Second,
		func(ctx context.Context) error {
			items, err := a.api.UserPlaylists(ctx, owner)
			if err != nil {
				return err
			}
			list = mapPlaylists(items)
			return nil
		},
		func(err error) {
			a.playlists.refreshing = false
			if err != nil {
				a.toast = "刷新失败：" + friendlyError(err)
				return
			}
			a.applyPlaylistsQuiet(list)
			if !a.playlists.loadingSongs {
				a.refreshSelectedSongsQuiet()
			}
		})
}

func (a *app) applyPlaylistsQuiet(playlists []Playlist) {
	if playlistsEqual(a.playlists.items, playlists) {
		return
	}
	var selectedTID, selectedDirID int64
	if a.playlists.selected >= 0 && a.playlists.selected < len(a.playlists.items) {
		selected := a.playlists.items[a.playlists.selected]
		selectedTID, selectedDirID = selected.TID, selected.DirID
	}
	a.playlists.items = playlists
	a.playlists.selected = -1
	if selectedTID != 0 || selectedDirID != 0 {
		for i, playlist := range playlists {
			if playlist.TID == selectedTID && playlist.DirID == selectedDirID {
				a.playlists.selected = i
				break
			}
		}
	}
	if a.playlists.selected < 0 {
		a.setPlaylistSongs(nil)
		a.playlists.songsSlot.reset()
		a.playlists.loadingSongs = false
		a.playlists.err = ""
		a.playlists.notice = ""
		a.resetSongSelection()
	}
	if !a.viewingOtherPlaylists() {
		a.savePlaylistCache()
	}
}

func (a *app) refreshSelectedSongsQuiet() {
	if a.playlists.loadingSongs {
		return
	}
	index := a.playlists.selected
	if index < 0 || index >= len(a.playlists.items) {
		return
	}
	playlist := a.playlists.items[index]
	if playlist.DirID == 201 && a.viewingOtherPlaylists() {
		return
	}
	owner := a.playlists.owner
	tid, dirID := playlist.TID, playlist.DirID
	var page qqmusic.PlaylistPage
	a.async(&a.playlists.songsSlot, 30*time.Second,
		func(ctx context.Context) error {
			fetched, err := a.api.PlaylistSongs(ctx, tid, dirID)
			page = fetched
			return err
		},
		func(err error) {
			if a.playlists.owner != owner {
				return
			}
			if a.playlists.selected < 0 || a.playlists.selected >= len(a.playlists.items) {
				return
			}
			current := a.playlists.items[a.playlists.selected]
			if current.TID != tid || current.DirID != dirID {
				return
			}
			if err != nil {
				// A quiet refresh stays quiet when it still has content to
				// show; it only reports the failure when the panel is empty.
				if len(a.playlists.songs) == 0 {
					a.playlists.err = friendlyError(err)
				}
				return
			}
			a.playlists.err = ""
			a.playlists.notice = truncationNotice(page)
			mapped := mapSongs(page)
			if songsEqual(a.playlists.songs, mapped) {
				return
			}
			a.setPlaylistSongs(mapped)
			a.pruneSongSelection()
			if !a.viewingOtherPlaylists() {
				a.savePlaylistCache()
			}
		})
}

func truncationNotice(page qqmusic.PlaylistPage) string {
	if !page.Truncated {
		return ""
	}
	if page.Total > 0 {
		return fmt.Sprintf("歌单共 %d 首，已加载前 %d 首", page.Total, len(page.Songs))
	}
	return fmt.Sprintf("歌单较大，已加载前 %d 首", len(page.Songs))
}

func playlistsEqual(a, b []Playlist) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func songsEqual(a, b []Song) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (a *app) loadOwnPlaylists() {
	a.playlists.musicIDOpen.Set(false)
	a.playlists.musicIDErr = ""
	a.playlists.listScroll.ScrollTo(0, 0)
	owner := a.api.UserID()
	a.playlists.resetFetches()
	a.playlists.loading = false
	a.playlists.refreshing = false
	a.playlists.loadingSongs = false
	a.playlists.owner = owner
	a.playlists.err = ""
	a.playlists.notice = ""
	a.playlists.items = nil
	a.playlists.selected = -1
	a.setPlaylistSongs(nil)
	a.resetSongSelection()
	a.restorePlaylistCache()
	if len(a.playlists.items) > 0 {
		a.refresh()
		return
	}
	a.loadPlaylistsFor(owner)
}

func (a *app) loadPlaylistsFor(owner string) {
	if !a.api.HasCredential() {
		a.setToast("请先登录后读取歌单")
		return
	}
	owner = strings.TrimSpace(owner)
	if owner == "" || owner == "未登录" {
		owner = a.api.UserID()
	}
	if owner == "" {
		a.setToast("缺少 music ID")
		return
	}
	a.playlists.songsSlot.reset()
	a.playlists.listScroll.ScrollTo(0, 0)
	a.playlists.owner = owner
	a.playlists.loading = true
	a.playlists.refreshing = false
	a.playlists.loadingSongs = false
	a.playlists.err = ""
	a.playlists.notice = ""
	a.playlists.items = nil
	a.playlists.selected = -1
	a.setPlaylistSongs(nil)
	a.resetSongSelection()
	a.playlists.musicIDOpen.Set(false)
	a.playlists.musicIDErr = ""
	a.refresh()
	var list []Playlist
	a.async(&a.playlists.slot, 25*time.Second,
		func(ctx context.Context) error {
			items, err := a.api.UserPlaylists(ctx, owner)
			if err != nil {
				return err
			}
			list = mapPlaylists(items)
			return nil
		},
		func(err error) {
			a.playlists.loading = false
			if err != nil {
				a.playlists.err = friendlyError(err)
				a.toast = "读取歌单失败"
				return
			}
			a.playlists.items = list
			a.playlists.selected = -1
			a.setPlaylistSongs(nil)
			if !a.viewingOtherPlaylists() {
				a.savePlaylistCache()
			}
			if len(list) == 0 {
				if a.viewingOtherPlaylists() {
					a.toast = "该用户没有公开歌单"
				} else {
					a.toast = "没有找到歌单"
				}
				return
			}
			a.loadPlaylistSongs(0)
		})
}

func (a *app) openMusicIDModal() {
	a.playlists.musicIDInput.Set("")
	a.playlists.musicIDErr = ""
	a.playlists.musicIDOpen.Set(true)
	a.refresh()
}

func (a *app) closeMusicIDModal() {
	a.playlists.musicIDOpen.Set(false)
	a.playlists.musicIDErr = ""
	a.refresh()
}

func (a *app) submitMusicID() {
	id := strings.TrimSpace(a.playlists.musicIDInput.Peek())
	if !validMusicID(id) {
		a.playlists.musicIDErr = "请输入数字 music ID"
		a.refresh()
		return
	}
	if !a.api.HasCredential() {
		a.playlists.musicIDErr = "请先登录后再查看歌单"
		a.refresh()
		return
	}
	a.playlists.musicIDOpen.Set(false)
	a.playlists.musicIDErr = ""
	if id == a.api.UserID() {
		a.loadOwnPlaylists()
		return
	}
	a.loadPlaylistsFor(id)
}

func validMusicID(id string) bool {
	if id == "" {
		return false
	}
	for _, r := range id {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func (a *app) musicIDModal() {
	ui.DialogBase(a.playlists.musicIDOpen, func(backdrop, panel ui.Element) {
		col := a.buildColors(ui.Current())
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.4)))
		panel.Style(s.Width(376), s.Padding(18))
		smoothPanel(panel, col, 16, col.card, false)
		panel.Style(s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: col.floatShadow}))
		panel.Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Text("查看用户歌单").Style(s.FontSize(15), s.FontWeight(600), s.TextColor(col.text), s.Grow(1))
					iconButton(col, iconX, "关闭", a.closeMusicIDModal)
				})
				ui.Text("输入 QQ 音乐的数字 music ID，查看该用户公开的歌单。其他用户的「我喜欢」不可读取。").
					Style(s.FontSize(12), s.TextColor(col.muted), s.MaxWidth(340), s.LineHeight(1.45))
				textFieldSignal(col, a.playlists.musicIDInput, "QQ 音乐数字 ID", 340, 34, nil, a.submitMusicID)
				ui.Dynamic(func() {
					_ = a.rev.Get()
					if a.playlists.musicIDErr != "" {
						ui.Text(a.playlists.musicIDErr).Style(s.FontSize(12), s.TextColor(col.red))
					}
				})
				ui.Row().Style(s.Gap(6), s.Justify(s.End)).Children(func() {
					secondaryButton(col, nil, "取消", a.closeMusicIDModal)
					primaryButton(col, iconUser, "查看", a.submitMusicID)
				})
			})
		})
	})
}

func (a *app) loadPlaylistSongs(index int) {
	if index < 0 || index >= len(a.playlists.items) {
		return
	}
	a.resetSongSelection()
	playlist := a.playlists.items[index]
	if a.playlists.selected != index {
		a.playlists.songsScroll.ScrollTo(0, 0)
	}
	a.playlists.selected = index
	if playlist.DirID == 201 && a.viewingOtherPlaylists() {
		a.playlists.songsSlot.reset()
		a.playlists.loadingSongs = false
		a.playlists.err = "其他用户的「我喜欢」不公开"
		a.playlists.notice = ""
		a.setPlaylistSongs(nil)
		a.refresh()
		return
	}
	a.playlists.loadingSongs = true
	a.playlists.err = ""
	a.playlists.notice = ""
	a.setPlaylistSongs(nil)
	a.refresh()
	var page qqmusic.PlaylistPage
	a.async(&a.playlists.songsSlot, 30*time.Second,
		func(ctx context.Context) error {
			fetched, err := a.api.PlaylistSongs(ctx, playlist.TID, playlist.DirID)
			page = fetched
			return err
		},
		func(err error) {
			a.playlists.loadingSongs = false
			if err != nil {
				a.playlists.err = friendlyError(err)
				return
			}
			a.setPlaylistSongs(mapSongs(page))
			a.playlists.notice = truncationNotice(page)
			a.savePlaylistCache()
		})
}

func mapPlaylists(items []qqmusic.Playlist) []Playlist {
	mapped := make([]Playlist, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, Playlist{
			DirID: item.DirID,
			TID:   item.TID,
			Name:  item.Name,
			Count: item.SongCount,
		})
	}
	return mapped
}

func mapSongs(page qqmusic.PlaylistPage) []Song {
	mapped := make([]Song, 0, len(page.Songs))
	for _, song := range page.Songs {
		mapped = append(mapped, songFromAPI(song))
	}
	return mapped
}
