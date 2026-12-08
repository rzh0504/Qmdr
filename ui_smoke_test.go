package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/rzh0504/qmdr/internal/explorecache"
)

func TestViewRootSmoke(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AppData", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)

	a := newApp()
	defer a.drainDisk(2 * time.Second)
	a.search.exploreLoaded = true
	a.search.hotDay = explorecache.Day(time.Now())
	a.history.loading = false

	tester := ui.NewTester(a.viewRoot, 1200, 800)
	defer tester.Close()

	// Walk every main page through the sidebar and verify no untracked reads
	// or render-phase signal writes occur.
	for _, label := range []string{"搜索", "下载", "下载历史", "Tag Studio", "设置", "歌单"} {
		if err := tester.Click(label); err != nil {
			t.Fatalf("Click(%q): %v", label, err)
		}
		tester.Frame()
	}

	// Switch appearance in settings and trigger a toast.
	if err := tester.Click("设置"); err != nil {
		t.Fatalf("Click(设置): %v", err)
	}
	if err := tester.Click("暗色"); err != nil {
		t.Fatalf("Click(暗色): %v", err)
	}
	a.toast = "烟雾测试提示"
	a.rev.Set(a.rev.Peek() + 1)
	tester.Advance(50 * time.Millisecond)

	if untracked := tester.Untracked(); len(untracked) > 0 {
		t.Errorf("untracked signal reads:\n%v", untracked)
	}
	if writes := tester.OwnedWrites(); len(writes) > 0 {
		t.Errorf("render-phase signal writes:\n%v", writes)
	}
}
