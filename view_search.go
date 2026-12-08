package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/rzh0504/qmdr/internal/explorecache"
	"github.com/rzh0504/qmdr/internal/qqmusic"
)

// searchPageMount mounts the search page: the toolbar is made once so the
// field keeps its focus and selection through every background rebuild,
// and the body below re-renders as the state changes.
func (a *app) searchPageMount(col colors) {
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(12, 20, 20, 18)).Children(func() {
		a.searchToolbar(col)
		ui.Dynamic(func() {
			_ = a.rev.Get()
			a.searchBody(a.buildColors(ui.Current()))
		})
	})
}

func (a *app) searchToolbar(col colors) {
	ui.Column().Style(s.Gap(10), s.MinHeight(0), s.Padding(0, 0, 10, 0)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			searchBox(col, a.search.query, "搜索歌曲、歌手或专辑",
				func() { a.doSearch() },
				func() { a.clearSearch() },
			).Style(s.Grow(1))
			primaryButton(col, iconSearch, "搜索", func() {
				a.doSearch()
			})
		})
		// The suggestion row follows the loaded terms without touching the
		// field above it.
		ui.Dynamic(func() {
			_ = a.rev.Get()
			a.hotSearchRow(a.buildColors(ui.Current()))
		})
	})
}

func (a *app) hotSearchRow(col colors) {
	tags := a.search.hotSearches
	if len(tags) == 0 {
		tags = []string{"周杰伦", "华语流行", "深夜电台", "G.E.M. 邓紫棋", "陈奕迅"}
	}
	ui.Row().Style(s.Gap(2), s.Align(s.Center), s.Wrap(true)).Children(func() {
		ui.Text("试试").Style(s.FontSize(12), s.TextColor(col.faint), s.Padding(0, 6, 0, 0))
		for _, tag := range tags {
			tag := tag
			textLink(col, tag, func() {
				a.search.query.Set(tag)
				a.doSearch()
			})
		}
	})
}

const (
	searchPageSize          = 20
	searchLoadMoreThreshold = 120
	hotSearchCount          = 8
	exploreChartLimit       = 20
)

// exploreChartSpecs are the toplists on the search page, in order.
var exploreChartSpecs = []struct {
	id   int
	name string
}{
	{26, "热歌榜"},
	{62, "飙升榜"},
	{427, "新歌榜"},
}

// ensureExplore fills the page shown before a search with hot terms and the
// three toplist cards once per session. A same-day cache is shown as is;
// stale cached charts stay on screen while they refresh in the background.
func (a *app) ensureExplore() {
	if a.search.exploreLoading || a.search.exploreLoaded {
		return
	}
	if len(a.search.charts) > 0 {
		a.search.exploreLoaded = true
		if a.search.exploreDay != explorecache.Day(time.Now()) {
			a.loadExplore(true, true)
		}
		return
	}
	a.loadExplore(false, false)
}

// ensureHotSearches keeps the suggestion row populated even when the
// toplists are disabled; the same-day explore cache seeds it, and a failed
// attempt falls back to the fixed examples until the next day.
func (a *app) ensureHotSearches() {
	day := explorecache.Day(time.Now())
	if a.search.hotLoading || a.search.hotDay == day {
		return
	}
	a.search.hotLoading = true
	var hot []string
	a.async(&a.search.hotSlot, 20*time.Second,
		func(ctx context.Context) error {
			hot, _ = a.api.HotSearches(ctx, hotSearchCount)
			return nil
		},
		func(error) {
			a.search.hotLoading = false
			if len(hot) > 0 {
				a.search.hotSearches = hot
			}
			a.search.hotDay = day
		})
}

// loadExplore fetches the explore content. quiet keeps cached charts on
// screen and suppresses failure toasts, so a background refresh is silent.
func (a *app) loadExplore(force, quiet bool) {
	if a.search.exploreLoading || (a.search.exploreLoaded && !force) {
		return
	}
	a.search.exploreLoaded = true
	previous := append([]chartPreview(nil), a.search.charts...)
	a.search.exploreLoading = true
	var hot []string
	var charts []chartPreview
	a.async(&a.search.exploreSlot, 30*time.Second,
		func(ctx context.Context) error {
			hot, _ = a.api.HotSearches(ctx, hotSearchCount)
			charts = make([]chartPreview, 0, len(exploreChartSpecs))
			for _, spec := range exploreChartSpecs {
				chart, err := a.api.Chart(ctx, spec.id, exploreChartLimit)
				if err != nil {
					charts = append(charts, chartPreview{id: spec.id, name: spec.name, err: friendlyError(err)})
					continue
				}
				name := chart.Title
				if name == "" {
					name = spec.name
				}
				charts = append(charts, chartPreview{
					id:    spec.id,
					name:  name,
					songs: mapSearchSongs(chart.Songs),
				})
			}
			return nil
		},
		func(err error) {
			a.search.exploreLoading = false
			a.search.exploreLoaded = true
			if err != nil {
				if !quiet {
					a.toast = "加载热门内容失败：" + friendlyError(err)
				}
				return
			}
			if len(hot) > 0 {
				a.search.hotSearches = hot
				a.search.hotDay = explorecache.Day(time.Now())
			}
			old := make(map[int]chartPreview, len(previous))
			for _, chart := range previous {
				old[chart.id] = chart
			}
			failed := 0
			for i := range charts {
				if charts[i].err == "" {
					continue
				}
				failed++
				if prev, ok := old[charts[i].id]; ok && len(prev.songs) > 0 {
					charts[i] = prev
				}
			}
			a.search.charts = charts
			complete := failed == 0 && len(charts) == len(exploreChartSpecs)
			for _, chart := range charts {
				if len(chart.songs) == 0 {
					complete = false
					break
				}
			}
			if complete {
				day := explorecache.Day(time.Now())
				a.search.exploreDay = day
				a.saveExploreCache(day)
			}
			if !quiet && failed > 0 && len(previous) > 0 {
				if failed == len(charts) {
					a.toast = "榜单刷新失败"
				} else {
					a.toast = "部分榜单刷新失败"
				}
			}
		})
}

// searchBody draws what fills the room under the toolbar.
func (a *app) searchBody(col colors) {
	if a.showExplore {
		a.ensureExplore()
	} else {
		a.ensureHotSearches()
	}
	if a.search.loading {
		loadingState(col, "正在搜索…")
		return
	}
	if a.search.searched {
		a.searchResults(col)
		return
	}
	if !a.showExplore {
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			emptyState(col, iconSearch, "搜索", "支持歌曲、歌手、专辑搜索")
		})
		return
	}
	a.exploreView(col)
}

// searchScroll is the scrolling body of the page, following the state
// across rebuilds.
func (a *app) searchScroll(col colors, fn func()) {
	scroll := ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Gap(18)).TrackScroll(a.search.scroll)
	scroll.Children(fn)
}

func (a *app) exploreView(col colors) {
	if len(a.search.charts) == 0 {
		if a.search.exploreLoading {
			loadingState(col, "正在加载热门榜单…")
			return
		}
		softCard(col, func() {
			ui.Row().Style(s.Gap(9), s.Align(s.Center)).Children(func() {
				ui.Icon(iconAlert).Style(s.Width(15), s.Height(15), s.TextColor(col.red))
				ui.Text("热门内容暂时不可用").Style(s.FontSize(12), s.TextColor(col.muted), s.Grow(1), s.MaxLines(2))
				secondaryButton(col, iconRefresh, "重试", func() {
					a.loadExplore(true, false)
				})
			})
		})
		return
	}

	a.searchScroll(col, func() {
		sectionHeader(col, "热门榜单", nil)
		ui.Row().Style(s.Gap(14), s.Align(s.Start)).Children(func() {
			for _, chart := range a.search.charts {
				chart := chart
				a.chartCard(col, chart)
			}
		})
	})
}

func (a *app) chartCard(col colors, chart chartPreview) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
		ui.Text(chart.name).Style(s.FontSize(13), s.FontWeight(600), s.TextColor(col.text), s.SingleLine(true))
		if chart.err != "" {
			ui.Text(chart.err).Style(s.FontSize(11), s.TextColor(col.muted), s.MaxLines(2))
			textLink(col, "重试", func() {
				a.loadExplore(true, false)
			})
			return
		}
		if len(chart.songs) == 0 {
			ui.Text("暂无内容").Style(s.FontSize(11), s.TextColor(col.faint))
			return
		}
		sheet(col, func() {
			for i, song := range chart.songs {
				song := song
				a.chartSongRow(col, song, i)
			}
		})
	})
}

func (a *app) chartSongRow(col colors, song Song, index int) {
	row := ui.Row().Style(s.Gap(7), s.Padding(4, 6), s.Height(42), s.Radius(7), s.Align(s.Center), songRowHover(col))
	row.Children(func() {
		ui.Textf("%02d", index+1).Style(s.Width(17), s.FontSize(10), s.TextColor(col.faint))
		a.cover(col, song.AlbumMid, 26)
		ui.Column().Style(s.Gap(1), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(song.Title).Style(s.FontSize(12), s.FontWeight(400), s.TextColor(col.text), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			ui.Text(song.Artist).Style(s.FontSize(10), s.TextColor(col.muted), s.SingleLine(true), s.Ellipsis("…"))
		})
	})
	a.openSongMenu(row, song, func() bool { return false })
}

func (a *app) searchResults(col colors) {
	// The page fetches the next page as the end comes into view.
	ui.Effect(func() {
		y := a.search.scroll.Y()
		maxY := a.search.scroll.MaxY()
		if !a.search.hasMore || a.search.loading || a.search.loadingMore ||
			maxY <= 0 || y < maxY-searchLoadMoreThreshold {
			return
		}
		c := ui.Current()
		c.After(0, func() { a.loadMoreSearch() })
	})

	a.searchScroll(col, func() {
		sectionHeader(col, "搜索结果", func() {
			if !a.search.loading && a.search.err == "" && !a.search.hasMore {
				ui.Textf("%d 首", len(a.search.results)).Style(s.FontSize(12), s.TextColor(col.faint))
			}
			if len(a.search.results) > 0 && !a.search.loading {
				secondaryButton(col, iconDownload, "全部下载", func() {
					a.enqueueSongs(a.search.results)
				})
			}
		})

		switch {
		case a.search.err != "":
			softCard(col, func() {
				ui.Row().Style(s.Gap(9), s.Align(s.Center)).Children(func() {
					ui.Icon(iconAlert).Style(s.Width(15), s.Height(15), s.TextColor(col.red))
					ui.Text(a.search.err).Style(s.FontSize(12), s.TextColor(col.muted), s.Grow(1), s.MaxLines(2))
					secondaryButton(col, iconRefresh, "重试", func() {
						a.doSearch()
					})
				})
			})
		case len(a.search.results) == 0:
			emptyState(col, iconSearch, "没有找到相关歌曲", "换一个关键词试试。")
		default:
			sheet(col, func() {
				for i, song := range a.search.results {
					song := song
					row := a.songRow(col, song, songRowOptions{
						index: i,
						onDownload: func() {
							a.enqueueSongs([]Song{song})
						},
					})
					a.openSongMenu(row, song, func() bool { return false })
				}
			})
			if a.search.loadingMore {
				ui.Row().Style(s.Width(s.Fill), s.Height(36), s.Justify(s.Center), s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Spinner().Style(s.Width(13), s.Height(13))
					ui.Text("正在加载更多…").Style(s.FontSize(12), s.TextColor(col.muted))
				})
			}
		}
	})
}

func (a *app) doSearch() {
	query := strings.TrimSpace(a.search.query.Peek())
	if query == "" {
		a.setToast("请输入歌曲关键词")
		return
	}
	var page qqmusic.SearchPage
	a.search.loading = true
	a.search.searched = true
	a.search.err = ""
	a.search.results = nil
	a.search.searchID = ""
	a.search.page = 0
	a.search.hasMore = false
	a.search.loadingMore = false
	a.search.scroll.ScrollTo(0, 0)
	a.refresh()
	a.async(&a.search.slot, 20*time.Second,
		func(ctx context.Context) error {
			fetched, err := a.api.Search(ctx, query, "", 1, searchPageSize)
			page = fetched
			return err
		},
		func(err error) {
			a.search.loading = false
			if err != nil {
				a.search.err = friendlyError(err)
				return
			}
			a.search.results = mapSearchSongs(page.Songs)
			a.search.searchID = page.SearchID
			a.search.page = 1
			a.search.hasMore = page.HasMore
			if len(page.Songs) == 0 {
				a.toast = "没有找到相关歌曲"
			}
		})
}

// clearSearch empties the search box and removes its results, cancelling
// a search still in flight.
func (a *app) clearSearch() {
	a.search.slot.reset()
	a.search.query.Set("")
	a.search.searched = false
	a.search.loading = false
	a.search.err = ""
	a.search.results = nil
	a.search.searchID = ""
	a.search.page = 0
	a.search.hasMore = false
	a.search.loadingMore = false
	a.search.scroll.ScrollTo(0, 0)
	a.refresh()
}

func (a *app) loadMoreSearch() {
	if a.search.loading || a.search.loadingMore || !a.search.hasMore {
		return
	}
	query := strings.TrimSpace(a.search.query.Peek())
	searchID := a.search.searchID
	if query == "" || searchID == "" {
		return
	}
	next := a.search.page + 1
	var page qqmusic.SearchPage
	a.search.loadingMore = true
	a.refresh()
	a.async(&a.search.slot, 20*time.Second,
		func(ctx context.Context) error {
			fetched, err := a.api.Search(ctx, query, searchID, next, searchPageSize)
			page = fetched
			return err
		},
		func(err error) {
			a.search.loadingMore = false
			if err != nil {
				a.toast = "加载更多失败：" + friendlyError(err)
				return
			}
			a.search.page = next
			a.search.hasMore = page.HasMore
			a.search.results = appendSongs(a.search.results, mapSearchSongs(page.Songs))
		})
}

func mapSearchSongs(songs []qqmusic.Song) []Song {
	mapped := make([]Song, 0, len(songs))
	for _, song := range songs {
		mapped = append(mapped, songFromAPI(song))
	}
	return mapped
}

// appendSongs adds songs not already in base, keeping first-seen order, as
// pages of a search can overlap.
func appendSongs(base, more []Song) []Song {
	seen := make(map[string]bool, len(base)+len(more))
	for _, song := range base {
		if song.Mid != "" {
			seen[song.Mid] = true
		}
	}
	for _, song := range more {
		if song.Mid != "" {
			if seen[song.Mid] {
				continue
			}
			seen[song.Mid] = true
		}
		base = append(base, song)
	}
	return base
}

func songFromAPI(song qqmusic.Song) Song {
	artist := strings.Join(song.Artists, " / ")
	if artist == "" {
		artist = "未知歌手"
	}
	album := song.Album
	if album == "" {
		album = "未知专辑"
	}
	title := song.Title
	if title == "" {
		title = "未知歌曲"
	}
	duration := fmt.Sprintf("%02d:%02d", song.DurationSeconds/60, song.DurationSeconds%60)
	return Song{
		Mid:         song.Mid,
		Title:       title,
		Artist:      artist,
		Album:       album,
		AlbumMid:    song.AlbumMid,
		Duration:    duration,
		Quality:     song.Quality,
		VIP:         song.VIP,
		Track:       song.Track,
		Disc:        song.Disc,
		ReleaseDate: song.ReleaseDate,
		MediaMid:    song.File.MediaMid,
		SizeMaster:  song.File.SizeMaster,
		SizeAtmos2:  song.File.SizeAtmos2,
		SizeAtmos51: song.File.SizeAtmos51,
		SizeFLAC:    song.File.SizeFLAC,
		SizeMP3320:  song.File.SizeMP3320,
		SizeMP3128:  song.File.SizeMP3128,
	}
}
