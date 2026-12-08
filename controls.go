package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// watchChange follows sig and runs apply only on changes made after the
// watch is made: ui.Watch itself also runs apply once with the value the
// signal starts with.
func watchChange[T comparable](sig *ui.Signal[T], apply func(v, prev T)) {
	first := true
	ui.Watch(sig.Get, func(v, prev T) {
		if first {
			first = false
			return
		}
		apply(v, prev)
	})
}

func searchBox(col colors, query *ui.Signal[string], placeholder string, onSubmit, onClear func()) ui.Element {
	row := ui.Row().Style(s.Gap(7), s.Padding(0, 11), s.Height(34), s.Align(s.Center))
	var input *ui.TextInputElement
	row.Children(func() {
		ui.Icon(iconSearch).Style(s.Width(15), s.Height(15), s.TextColor(col.faint))
		input = ui.TextInputBase(query).
			Placeholder(placeholder).
			OnSubmit(func() {
				if onSubmit != nil {
					onSubmit()
				}
			})
		input.Label(placeholder)
		input.Style(s.FontSize(13), s.Grow(1), s.MinWidth(0), s.Height(26))
		input.FocusRing(false)
		ui.Show(func() bool { return query.Get() != "" }, func() {
			iconButton(col, iconX, "清空搜索", onClear)
		})
	})
	smoothField(row, col, 8, col.control, col.fieldStroke, col.accent, func() bool { return input != nil && input.Focused() })
	return row
}

func selectControl(col colors, value *string, options []string, width float32, bg s.Color, onChange func()) ui.Element {
	sig := ui.NewSignal(*value)
	sel := ui.SelectBase(sig)
	trigger := sel.Trigger.Style(s.Height(30), s.Padding(0, 10), s.Gap(8), s.Align(s.Center), s.Cursor(s.CursorPointer)).Label(func() string { return sig.Get() })
	if width > 0 {
		trigger = trigger.Style(s.Width(width))
	}
	smoothFlatStates(trigger, col, 7, bg, bg.Mix(col.text, 0.04), bg.Mix(col.text, 0.08))
	// smoothFlat 的自定义填充会盖住 Border 属性，描边需要用 DrawOver 补画。
	trigger.DrawOver(func(p *ui.Painter, r ui.Rect) {
		path := smoothRectPath(snapRect(p, r), 7)
		p.StrokePath(&path, 1, col.fieldStroke)
	})
	watchChange(sig, func(v, _ string) {
		*value = v
		if onChange != nil {
			onChange()
		}
	})
	trigger.Children(func() {
		ui.Text(sig).Style(s.FontSize(13), s.TextColor(col.text), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		ui.Icon(iconChevronDown).Style(s.Width(13), s.Height(13), s.TextColor(col.muted))
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(s.Padding(4), s.Radius(10), s.Background(col.card), s.BorderWidth(1), s.BorderColor(col.border),
			s.Shadow(
				s.BoxShadow{Y: 1, Blur: 3, Color: col.shadow},
				s.BoxShadow{Y: 8, Blur: 24, Color: col.floatShadow},
			))
		for _, option := range options {
			option := option
			item := sel.Item(option).Style(s.Height(28), s.Padding(0, 10), s.Radius(6), s.Align(s.Center), s.TextColor(col.text),
				s.Focused(s.Background(col.accent), s.TextColor(col.accentText)),
				s.Dynamic(func() s.Attr {
					if option == sig.Get() {
						return s.Background(col.chip)
					}
					return s.Attr{}
				}))
			item.Children(func() {
				ui.Text(option).Style(s.FontSize(13), s.SingleLine(true))
			})
		}
	})
	return trigger
}

func segmentedControl(col colors, index *ui.Signal[int], labels ...string) ui.Element {
	seg := ui.SegmentedBase(index)
	thumb := s.Shadow(s.BoxShadow{Y: 0.5, Blur: 1.5, Color: s.RGBA(0, 0, 0, 0.16)},
		s.BoxShadow{Spread: 0.5, Color: s.RGBA(0, 0, 0, 0.04)})
	if col.dark {
		thumb = s.Shadow(s.BoxShadow{Y: 1, Blur: 1, Color: s.RGBA(0, 0, 0, 0.25)})
	}
	seg.Group.Style(s.Height(28), s.Padding(2), s.Radius(7), s.Background(col.chip), s.Align(s.Center)).Children(func() {
		for n, label := range labels {
			if n > 0 {
				ui.Box().Style(s.Width(1), s.Height(12), s.NoShrink(true), s.Dynamic(func() s.Attr {
					if n != index.Get() && n-1 != index.Get() {
						return s.Background(col.text.Alpha(0.14))
					}
					return s.Attr{}
				}))
			}
			seg.Segment().Style(s.Height(s.Fill), s.Padding(0, 12), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
				s.Checked(s.Background(col.segThumb), thumb)).Children(func() {
				ui.Text(label).Style(s.FontSize(13), s.TextColor(col.text), s.SingleLine(true))
			})
		}
	})
	return seg.Group
}

func stringSegmented(col colors, value *string, values, labels []string, onChange func()) ui.Element {
	index := 0
	for i, v := range values {
		if v == *value {
			index = i
			break
		}
	}
	sig := ui.NewSignal(index)
	watchChange(sig, func(v, _ int) {
		if v >= 0 && v < len(values) {
			*value = values[v]
			if onChange != nil {
				onChange()
			}
		}
	})
	return segmentedControl(col, sig, labels...)
}

func stepperControl(col colors, value *float64, lo, hi, step float64, onChange func()) ui.Element {
	sig := ui.NewSignal(*value)
	watchChange(sig, func(v, _ float64) {
		*value = v
		if onChange != nil {
			onChange()
		}
	})
	box := ui.Row().Style(s.Height(30), s.Padding(2, 3), s.Align(s.Center))
	box.Style(s.Background(col.control), s.Radius(7))
	box.Children(func() {
		minus := ui.ButtonBase().Style(s.Width(24), s.Height(26), s.Radius(5), s.Justify(s.Center), s.Align(s.Center),
			s.Hover(s.Background(col.cardHover))).Label("减少").Tooltip("减少")
		minus.OnClick(func() {
			sig.Set(min(hi, max(lo, sig.Peek()-step)))
		})
		minus.Children(func() {
			ui.Icon(iconMinus).Style(s.Width(13), s.Height(13), s.TextColor(col.muted))
		})
		ui.Textf("%.0f", sig).Style(s.Width(28), s.FontSize(13), s.TextAlign(s.Center), s.TextColor(col.text))
		plus := ui.ButtonBase().Style(s.Width(24), s.Height(26), s.Radius(5), s.Justify(s.Center), s.Align(s.Center),
			s.Hover(s.Background(col.cardHover))).Label("增加").Tooltip("增加")
		plus.OnClick(func() {
			sig.Set(min(hi, max(lo, sig.Peek()+step)))
		})
		plus.Children(func() {
			ui.Icon(iconPlus).Style(s.Width(13), s.Height(13), s.TextColor(col.muted))
		})
	})
	return box
}

func toggleSwitch(col colors, on *bool, onChange func()) ui.Element {
	sig := ui.NewSignal(*on)
	watchChange(sig, func(v, _ bool) {
		*on = v
		if onChange != nil {
			onChange()
		}
	})
	sw := ui.SwitchBase(sig).Style(
		s.Width(38), s.Height(22), s.Radius(11), s.Padding(2), s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			if sig.Get() {
				return s.Background(col.accent)
			}
			return s.Background(col.text.Alpha(0.14))
		}),
		ui.Animate(&ui.Transition{Colors: true}),
	)
	sw.Children(func() {
		ui.Box().Style(s.Width(18), s.Height(18), s.Radius(9), s.Background(s.RGB(255, 255, 255)),
			s.Shadow(
				s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.22)},
				s.BoxShadow{Spread: 0.5, Color: s.RGBA(0, 0, 0, 0.06)},
			),
			s.Dynamic(func() s.Attr {
				if sig.Get() {
					return s.Translate(16, 0)
				}
				return s.Translate(0, 0)
			}),
			ui.Animate(&ui.Transition{}),
		)
	})
	return sw
}
