package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// hoverColor follows e's hover state for children whose text brightens
// with it. e's own background says the same with s.Hover.
func hoverColor(e ui.Element, normal, hover s.Color) func() s.Color {
	hov := ui.NewSignal(false)
	e.OnHover(func(in bool) { hov.Set(in) })
	return func() s.Color {
		if hov.Get() {
			return hover
		}
		return normal
	}
}

func ghostButton(col colors, icon *ui.SVG, label string, onClick func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Gap(5), s.Padding(3, 8), s.Radius(6), s.Align(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(col.cardHover)),
	).Label(label)
	if onClick != nil {
		btn.OnClick(onClick)
	}
	fg := hoverColor(btn, col.muted, col.text)
	btn.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(fg))
		}
		ui.Text(label).Style(s.FontSize(12), s.TextColor(fg), s.SingleLine(true))
	})
	return btn
}

func ghostDangerButton(col colors, icon *ui.SVG, label string, onClick func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Gap(5), s.Padding(3, 8), s.Radius(6), s.Align(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(col.red.Alpha(0.07))),
	).Label(label)
	if onClick != nil {
		btn.OnClick(onClick)
	}
	btn.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(col.red))
		}
		ui.Text(label).Style(s.FontSize(12), s.TextColor(col.red), s.SingleLine(true))
	})
	return btn
}

func iconButton(col colors, icon *ui.SVG, label string, onClick func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Width(28), s.Height(26), s.Radius(6), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(col.cardHover)),
		s.Pressed(s.Background(col.cardHover.Alpha(0.12))),
	).Label(label).Tooltip(label)
	if onClick != nil {
		btn.OnClick(onClick)
	}
	fg := hoverColor(btn, col.muted, col.text)
	btn.Children(func() {
		ui.Icon(icon).Style(s.Width(15), s.Height(15), s.TextColor(fg))
	})
	return btn
}

func primaryButton(col colors, icon *ui.SVG, label string, onClick func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Height(30), s.Padding(0, 14), s.Gap(6), s.Radius(8), s.Align(s.Center), s.Cursor(s.CursorPointer),
		// Native fill: at this size its edge stays crisp at fractional scale,
		// where a path fill can leave a pixel of raggedness on the accent.
		s.Background(col.accent),
		s.Hover(s.Background(col.accentHover)),
		s.Pressed(s.Background(col.accentPressed)),
	).Label(label)
	if onClick != nil {
		btn.OnClick(onClick)
	}
	btn.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(col.accentText))
		}
		ui.Text(label).Style(s.FontSize(13), s.FontWeight(400), s.TextColor(col.accentText), s.SingleLine(true))
	})
	return btn
}

func primaryButtonDisabled(col colors, icon *ui.SVG, label string) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Height(30), s.Padding(0, 14), s.Gap(6), s.Radius(8), s.Align(s.Center),
		s.Background(col.chip),
	).Label(label).Disabled(true)
	btn.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(col.faint))
		}
		ui.Text(label).Style(s.FontSize(13), s.FontWeight(400), s.TextColor(col.faint), s.SingleLine(true))
	})
	return btn
}

func dangerButton(col colors, label string, onClick func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Height(30), s.Padding(0, 14), s.Gap(6), s.Radius(8), s.Align(s.Center), s.Cursor(s.CursorPointer),
		s.Background(col.red),
		s.Hover(s.Background(col.red.Alpha(0.9))),
		s.Pressed(s.Background(col.red.Alpha(0.82))),
	).Label(label)
	if onClick != nil {
		btn.OnClick(onClick)
	}
	fg := s.RGB(255, 255, 255)
	if col.dark {
		fg = s.RGB(29, 29, 31)
	}
	btn.Children(func() {
		ui.Text(label).Style(s.FontSize(13), s.FontWeight(400), s.TextColor(fg), s.SingleLine(true))
	})
	return btn
}

func secondaryButton(col colors, icon *ui.SVG, label string, onClick func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Height(30), s.Padding(0, 12), s.Gap(6), s.Align(s.Center), s.Cursor(s.CursorPointer),
	).Label(label)
	smoothFace(btn, col, 8, col.control, col.controlHover, col.cardAlt)
	if onClick != nil {
		btn.OnClick(onClick)
	}
	btn.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(col.muted))
		}
		ui.Text(label).Style(s.FontSize(13), s.FontWeight(400), s.TextColor(col.text), s.SingleLine(true))
	})
	return btn
}

func chipButton(col colors, icon *ui.SVG, label string, onClick func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Gap(4), s.Padding(2, 6), s.Radius(5), s.Align(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(col.cardHover)),
	).Label(label)
	if onClick != nil {
		btn.OnClick(onClick)
	}
	fg := hoverColor(btn, col.muted, col.text)
	btn.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(12), s.Height(12), s.TextColor(fg))
		}
		ui.Text(label).Style(s.FontSize(12), s.TextColor(fg), s.SingleLine(true))
	})
	return btn
}

func textLink(col colors, label string, onClick func()) ui.Element {
	return chipButton(col, nil, label, onClick)
}
