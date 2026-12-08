package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// modal draws a dialog in the app's own look: a dimmed backdrop and a
// smooth panel with a title and close button, around body. close dismisses
// it, for the body's own buttons. Colors are resolved each time the dialog
// opens so the dialog stays mounted across ordinary state updates.
func (a *app) modal(open *ui.Signal[bool], title string, width float32, body func(col colors, close func())) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		col := a.buildColors(ui.Current())
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.4)))
		panel.Style(s.Width(width), s.Padding(18))
		smoothPanel(panel, col, 16, col.card, false)
		panel.Style(s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: col.floatShadow}))
		close := func() {
			open.Set(false)
			a.refresh()
		}
		panel.Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Text(title).Style(s.FontSize(15), s.FontWeight(600), s.TextColor(col.text), s.Grow(1))
					iconButton(col, iconX, "关闭", close)
				})
				body(col, close)
			})
		})
	})
}
