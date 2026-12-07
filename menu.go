package main

import (
	"runtime"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) menu() *mygo.Menu {
	appItems := []*mygo.MenuItem{
		{Label: "关于 Qmdr", Click: func(*mygo.MenuItem, *mygo.Window) { a.showAbout() }},
		{Label: "检查更新…", Click: func(*mygo.MenuItem, *mygo.Window) { a.checkUpdates() }},
		mygo.Separator(),
		{Label: "设置…", Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) {
			a.openSettings()
		}},
		mygo.Separator(),
		{Role: mygo.RoleQuit, Label: "退出 Qmdr"},
	}
	appMenu := &mygo.MenuItem{Role: mygo.RoleAppMenu, Submenu: appItems}
	if runtime.GOOS != "darwin" {
		appMenu = &mygo.MenuItem{Label: "Qmdr", Submenu: appItems}
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		appMenu,
		{Role: mygo.RoleEditMenu},
		{Label: "视图", Submenu: []*mygo.MenuItem{
			a.menuPage("搜索", "CmdOrCtrl+1", "search"),
			a.menuPage("歌单", "CmdOrCtrl+2", "playlists"),
			a.menuPage("下载队列", "CmdOrCtrl+3", "queue"),
			a.menuPage("下载历史", "CmdOrCtrl+4", "history"),
			a.menuPage("Tag Studio", "CmdOrCtrl+5", "tagstudio"),
			mygo.Separator(),
			{Role: mygo.RoleToggleFullScreen},
		}},
		{Label: "窗口", Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleMinimize},
			{Role: mygo.RoleZoom},
			mygo.Separator(),
			{Role: mygo.RoleClose},
		}},
		{Label: "帮助", Submenu: []*mygo.MenuItem{
			{Label: "项目主页", Click: func(*mygo.MenuItem, *mygo.Window) { a.openProjectPage() }},
		}},
	})
}

func (a *app) menuPage(label, accelerator, page string) *mygo.MenuItem {
	return &mygo.MenuItem{
		Label:       label,
		Accelerator: accelerator,
		Click: func(*mygo.MenuItem, *mygo.Window) {
			a.update(func() { a.setPage(page) })
		},
	}
}

func (a *app) openSettings() {
	a.update(func() { a.setPage("settings") })
}

func (a *app) openURL(url string) {
	a.update(func() {
		if err := mygo.Shell.OpenExternal(url); err != nil {
			a.toast = "打开链接失败：" + err.Error()
		}
	})
}

func (a *app) openProjectPage() {
	a.openURL(repoURL)
}

func (a *app) showAbout() {
	a.update(func() { a.aboutOpen.Set(true) })
}

func (a *app) aboutModal(col colors) {
	a.modal(col, a.aboutOpen, "关于 Qmdr", 400, func(close func()) {
		ui.Row().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
			a.logoMark(col, 40)
			ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
								ui.Textf("Qmdr %s", appVersion).Style(s.FontSize(14), s.TextColor(col.text))
								ui.Text("QQ 音乐下载器").Style(s.FontSize(12), s.TextColor(col.muted))
								ui.Text("GPL-3.0 · MyGo 原生 UI").Style(s.FontSize(12), s.TextColor(col.faint))
			})
		})
		ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			secondaryButton(col, nil, "关闭", close)
			primaryButton(col, iconExternal, "项目主页", func() {
				close()
				a.openProjectPage()
			})
		})
	})
}
