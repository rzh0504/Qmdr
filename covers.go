package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/rzh0504/qmdr/internal/fsutil"
)

const (
	coverThumbSize  = 150
	maxCachedCovers = 500
	coverFetchLimit = 4
	// A failed cover may be fetched again after a while: the failure is
	// often a passing network hiccup, not a song without a cover.
	coverRetryAfter = 5 * time.Minute
)

var coverMidPattern = regexp.MustCompile(`^[A-Za-z0-9]+$`)

// coverEntry is a fetched cover, or a failure remembered until its retry
// time passes: a nil bitmap means the fetch failed at at, so a failing
// album does not retry every frame yet does not stay dark for the whole
// session.
type coverEntry struct {
	bitmap *ui.Bitmap
	at     time.Time
}

func coverCachePath(albumMid string) string {
	if !coverMidPattern.MatchString(albumMid) {
		return ""
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "Qmdr", "covers", fmt.Sprintf("%s-%d.img", albumMid, coverThumbSize))
}

func readCoverCache(albumMid string) ([]byte, bool) {
	path := coverCachePath(albumMid)
	if path == "" {
		return nil, false
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) < 1024 {
		return nil, false
	}
	return data, true
}

func writeCoverCache(albumMid string, data []byte) {
	path := coverCachePath(albumMid)
	if path == "" || len(data) < 1024 {
		return
	}
	_ = fsutil.WriteFileAtomic(path, data, 0o644)
}

func (a *app) cover(col colors, albumMid string, size float32) ui.Element {
	bitmap := a.coverBitmap(albumMid)
	box := ui.Box().Style(s.Width(size), s.Height(size), s.Radius(4), s.Background(col.cardAlt), s.BorderWidth(1), s.BorderColor(col.border), s.Overflow(s.Clip))
	box.Children(func() {
		if bitmap != nil {
			ui.Image(bitmap).Fit(ui.Cover).Style(s.Width(size), s.Height(size))
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Icon(iconMusic).Style(s.FontSize(size*0.38), s.TextColor(col.muted))
		})
	})
	return box
}

func (a *app) coverBitmap(albumMid string) *ui.Bitmap {
	if albumMid == "" {
		return nil
	}
	if entry, ok := a.covers.cache[albumMid]; ok {
		if entry.bitmap != nil {
			return entry.bitmap
		}
		if time.Since(entry.at) < coverRetryAfter {
			return nil
		}
		delete(a.covers.cache, albumMid)
	}
	if a.covers.loading[albumMid] {
		return nil
	}
	// Evict before fetching: waiting for an insertion to make room would
	// freeze the cache once it is full and nothing is in flight.
	if len(a.covers.cache) >= maxCachedCovers {
		a.evictOldestCover()
	}
	a.covers.loading[albumMid] = true
	go a.loadCover(albumMid)
	return nil
}

func (a *app) loadCover(albumMid string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("cover load panic: %v", recovered)
			a.finishCover(albumMid, nil, fmt.Errorf("封面加载异常"))
		}
	}()
	a.covers.sem <- struct{}{}
	defer func() { <-a.covers.sem }()

	if data, ok := readCoverCache(albumMid); ok {
		a.finishCover(albumMid, data, nil)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	data, _, err := a.api.Cover(ctx, albumMid, coverThumbSize)
	cancel()
	if err == nil {
		writeCoverCache(albumMid, data)
	}
	a.finishCover(albumMid, data, err)
}

func (a *app) finishCover(albumMid string, data []byte, err error) {
	var bitmap *ui.Bitmap
	if err == nil {
		bitmap, err = ui.DecodeBitmap(data)
		if err != nil {
			_ = os.Remove(coverCachePath(albumMid))
		}
	}
	a.update(func() {
		delete(a.covers.loading, albumMid)
		if len(a.covers.cache) >= maxCachedCovers {
			a.evictOldestCover()
		}
		if err != nil {
			a.covers.cache[albumMid] = coverEntry{at: time.Now()}
			return
		}
		a.covers.cache[albumMid] = coverEntry{bitmap: bitmap, at: time.Now()}
	})
}

// evictOldestCover drops the oldest entry when the cache is full, so a
// long session keeps fetching covers instead of freezing at the cap. A
// row whose cover is evicted refills from the disk cache within a frame
// or two.
func (a *app) evictOldestCover() {
	oldest, oldestAt := "", time.Time{}
	for mid, entry := range a.covers.cache {
		if oldest == "" || entry.at.Before(oldestAt) {
			oldest, oldestAt = mid, entry.at
		}
	}
	if oldest != "" {
		delete(a.covers.cache, oldest)
	}
}
