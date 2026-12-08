package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func b2f(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

// liftShadows raise a surface off the card with shadows alone.
func liftShadows(col colors) []s.BoxShadow {
	if col.dark {
		return []s.BoxShadow{
			{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.20)},
			{Y: 2, Blur: 2, Spread: -1, Color: s.RGBA(0, 0, 0, 0.20)},
			{Y: 4, Blur: 6, Spread: -3, Color: s.RGBA(0, 0, 0, 0.24)},
		}
	}
	return []s.BoxShadow{
		{Y: 1, Blur: 2, Color: col.shadow},
		{Y: 1, Blur: 6, Color: col.shadow2},
	}
}

// liftAttrs raise a surface off the card with shadows alone.
func liftAttrs(col colors) []s.Attr {
	return []s.Attr{s.Shadow(liftShadows(col))}
}

// raisedAttrs lift a surface off the card, with a lit edge in the dark.
func raisedAttrs(col colors) []s.Attr {
	attrs := liftAttrs(col)
	if col.dark {
		attrs = append(attrs, s.BorderWidth(1), s.BorderColor(col.edge))
	}
	return attrs
}

// chosenAttrs lift a chosen row a hair: a tight ring and a soft hint of a
// shadow, lighter than a card's. In the dark it rises as a pane does.
func chosenAttrs(col colors) []s.Attr {
	if col.dark {
		return raisedAttrs(col)
	}
	return []s.Attr{s.Shadow(
		s.BoxShadow{Spread: 0.5, Color: s.RGBA(0, 0, 0, 0.06)},
		s.BoxShadow{Y: 0.5, Blur: 2, Color: s.RGBA(0, 0, 0, 0.05)},
	)}
}

func lift(e ui.Element, col colors) ui.Element {
	return e.Style(liftAttrs(col)...)
}

func raised(e ui.Element, col colors) ui.Element {
	return e.Style(raisedAttrs(col)...)
}

func chosen(e ui.Element, col colors) ui.Element {
	return e.Style(chosenAttrs(col)...)
}

// face gives a control its face: a fill standing on a soft shadow, with no
// outline in the light and a lit edge in the dark.
func face(e ui.Element, col colors, bg s.Color) ui.Element {
	e = e.Style(s.Background(bg))
	if col.dark {
		return raised(e, col)
	}
	return e.Style(s.Shadow(
		s.BoxShadow{Y: 0.5, Blur: 1.5, Color: s.RGBA(0, 0, 0, 0.13)},
		s.BoxShadow{Spread: 0.5, Color: s.RGBA(0, 0, 0, 0.05)},
	))
}

// sheet is a list on the card's face: a soft group that rows sit on.
func sheet(col colors, fn func()) ui.Element {
	e := ui.Column().Style(s.Width(s.Fill), s.Padding(4), s.Gap(1))
	smoothFlat(e, col, 12, col.chip)
	return e.Children(fn)
}

func softCard(col colors, fn func()) ui.Element {
	e := ui.Column().Style(s.Width(s.Fill), s.Padding(12, 14), s.Gap(8))
	smoothFlat(e, col, 10, col.chip)
	return e.Children(fn)
}

// loadingState fills the room left in its parent with a centered indicator.
func loadingState(col colors, label string) ui.Element {
	return ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Row().Style(s.Gap(9), s.Align(s.Center)).Children(func() {
			ui.Spinner().Style(s.Width(16), s.Height(16))
			ui.Text(label).Style(s.FontSize(12), s.TextColor(col.muted))
		})
	})
}

func groupTitle(col colors, title string) ui.Element {
	return ui.Text(title).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(col.muted), s.Padding(0, 4))
}

func sectionHeader(col colors, title string, trailing func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(0, 4)).Children(func() {
		ui.Text(title).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(col.muted), s.Grow(1))
		if trailing != nil {
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(trailing)
		}
	})
}

func emptyState(col colors, icon *ui.SVG, title, subtitle string) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Padding(36), s.Align(s.Center), s.Justify(s.Center), s.Gap(0)).Children(func() {
		ui.Box().Style(s.Width(48), s.Height(48), s.Radius(13), s.Background(col.chip)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(icon).Style(s.Width(22), s.Height(22), s.TextColor(col.faint))
			})
		})
		ui.Text(title).Style(s.FontSize(15), s.FontWeight(600), s.TextColor(col.text), s.Margin(14, 0, 0, 0))
		ui.Text(subtitle).Style(s.FontSize(12), s.TextColor(col.muted), s.MaxWidth(380), s.TextAlign(s.Center), s.LineHeight(1.45), s.Margin(5, 0, 0, 0))
	})
}

func divider(col colors) ui.Element {
	return ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(col.text.Alpha(0.07)))
}
