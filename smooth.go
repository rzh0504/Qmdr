package main

import (
	"math"
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// cornerExtent is how far the continuous corner's curve runs along an
// edge, in radii, as Core Animation draws it.
const cornerExtent = 1.528665

// smoothCornerCurve is a unit-radius continuous corner from its top edge
// to its left edge: points (u, v) inside those edges, from (extent, 0) to
// (0, extent).
var smoothCornerCurve = buildSmoothCorner(24)

func buildSmoothCorner(steps int) []ui.Point {
	extent := float32(cornerExtent)
	points := make([]ui.Point, 0, steps+1)
	for i := 0; i <= steps; i++ {
		v := extent * float32(i) / float32(steps)
		lo, hi := float32(0), extent
		for range 24 {
			mid := (lo + hi) / 2
			if cornerDistance(mid, v) > 0 {
				lo = mid
			} else {
				hi = mid
			}
		}
		points = append(points, ui.Point{X: (lo + hi) / 2, Y: v})
	}
	return points
}

// cornerDistance is the continuous corner's value at (u, v), in a radius
// of one: about the signed distance to its edge near it, positive outside.
func cornerDistance(u, v float32) float32 {
	extent := float32(cornerExtent)
	ax := max(0, 1-u/extent)
	ay := max(0, 1-v/extent)
	l := float32(math.Sqrt(float64(ax*ax + ay*ay)))
	hi, lo := max(ax, ay), min(ax, ay)
	rho := float32(0)
	if hi > 0 {
		rho = min(lo/hi, 1)
	}
	p := (((-0.926054*rho+3.15601)*rho-3.64122)*rho+1.26803)*rho + 0.268531
	f := l + 1 - 1/(1-rho*rho*min(l, 1)*p)
	return min(max(extent-u, extent-v), 0) + extent*(f-1)
}

// snapRect rounds a rectangle's edges to whole device pixels, as native
// fills do, so that its straight edges stay crisp.
func snapRect(p *ui.Painter, r ui.Rect) ui.Rect {
	scale := p.Scale()
	if scale <= 0 {
		return r
	}
	x0 := float32(math.Round(float64(r.X*scale))) / scale
	y0 := float32(math.Round(float64(r.Y*scale))) / scale
	x1 := float32(math.Round(float64((r.X+r.W)*scale))) / scale
	y1 := float32(math.Round(float64((r.Y+r.H)*scale))) / scale
	return ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// smoothRectPath returns the continuous rounded rectangle of radius, as
// MyGo draws on macOS, for renderers that round corners circularly.
func smoothRectPath(r ui.Rect, radius float32) ui.Path {
	rad := min(radius, min(r.W, r.H)/2)
	rad = min(rad, min(r.W, r.H)/(2*cornerExtent))
	var p ui.Path
	if rad <= 0 || r.W <= 0 || r.H <= 0 {
		p.MoveTo(r.X, r.Y).LineTo(r.X+r.W, r.Y).
			LineTo(r.X+r.W, r.Y+r.H).LineTo(r.X, r.Y+r.H).Close()
		return p
	}
	extent := rad * cornerExtent
	points := smoothCornerCurve

	p.MoveTo(r.X+extent, r.Y)
	p.LineTo(r.X+r.W-extent, r.Y)
	for _, pt := range points {
		p.LineTo(r.X+r.W-pt.X*rad, r.Y+pt.Y*rad)
	}
	p.LineTo(r.X+r.W, r.Y+r.H-extent)
	for i := len(points) - 1; i >= 0; i-- {
		pt := points[i]
		p.LineTo(r.X+r.W-pt.X*rad, r.Y+r.H-pt.Y*rad)
	}
	p.LineTo(r.X+extent, r.Y+r.H)
	for _, pt := range points {
		p.LineTo(r.X+pt.X*rad, r.Y+r.H-pt.Y*rad)
	}
	p.LineTo(r.X, r.Y+extent)
	for i := len(points) - 1; i >= 0; i-- {
		pt := points[i]
		p.LineTo(r.X+pt.X*rad, r.Y+pt.Y*rad)
	}
	p.Close()
	return p
}

// smoothFlat fills a flat surface, with no shadow, in a continuous
// rounded rectangle on platforms whose renderer rounds corners
// circularly.
func smoothFlat(e ui.Element, col colors, radius float32, fill s.Color) ui.Element {
	e = e.Style(s.Radius(radius))
	if runtime.GOOS == "darwin" {
		return e.Style(s.Background(fill))
	}
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		path := smoothRectPath(snapRect(p, r), radius)
		p.FillPath(&path, fill)
	})
	return e
}

// smoothFlatStates fills a control whose fill follows hover and press,
// keeping the continuous corner: the states repaint the drawn fill.
func smoothFlatStates(e ui.Element, col colors, radius float32, normal, hover, pressed s.Color) ui.Element {
	hov := ui.NewSignal(false)
	prs := ui.NewSignal(false)
	e.OnHover(func(in bool) { hov.Set(in) })
	e.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			prs.Set(true)
		case ui.PointerRelease, ui.PointerCancel:
			prs.Set(false)
		}
	})
	e = e.Style(s.Radius(radius))
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		fill := normal
		if prs.Peek() {
			fill = pressed
		} else if hov.Peek() {
			fill = hover
		}
		path := smoothRectPath(snapRect(p, r), radius)
		p.FillPath(&path, fill)
	})
	ui.Effect(func() {
		hov.Get()
		prs.Get()
		e.Repaint()
	})
	return e
}

// smoothGradientTile fills a tile with its base and glow gradients in a
// continuous rounded rectangle, with its shadow and dark edge.
func smoothGradientTile(e ui.Element, col colors, radius float32, base, glow ui.LinearGradient) ui.Element {
	e = e.Style(s.Radius(radius))
	e = lift(e, col)
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		path := smoothRectPath(snapRect(p, r), radius)
		p.FillPathGradient(&path, base)
		p.FillPathGradient(&path, glow)
		if col.dark {
			p.StrokePath(&path, 1, col.edge)
		}
	})
	return e
}

// smoothFace fills and lifts a control's face in a continuous rounded
// rectangle, with the shadow of its secondary buttons, following hover
// and press.
func smoothFace(e ui.Element, col colors, radius float32, normal, hover, pressed s.Color) ui.Element {
	if col.dark {
		e = lift(e, col)
	} else {
		e = e.Style(s.Shadow(
			s.BoxShadow{Y: 0.5, Blur: 1.5, Color: s.RGBA(0, 0, 0, 0.13)},
			s.BoxShadow{Spread: 0.5, Color: s.RGBA(0, 0, 0, 0.05)},
		))
	}
	return smoothFlatStates(e, col, radius, normal, hover, pressed)
}

// smoothField fills a text field's frame in a continuous rounded
// rectangle, with its inside stroke and the glow of a focus. focused is
// followed: the glow eases in and out with it.
func smoothField(e ui.Element, col colors, radius float32, fill, stroke, focus s.Color, focused func() bool) ui.Element {
	e = e.Style(s.Radius(radius))
	e = e.Style(s.Shadow(func() []s.BoxShadow {
		if !focused() {
			return nil
		}
		return []s.BoxShadow{{Blur: 3.5, Color: focus.Alpha(0.32)}}
	}))
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		path := smoothRectPath(snapRect(p, r), radius)
		p.FillPath(&path, fill)
		p.StrokePath(&path, 1, stroke)
		if focused() {
			p.StrokePath(&path, 1, focus.Alpha(0.75))
		}
	})
	ui.Effect(func() {
		focused()
		e.Repaint()
	})
	return e
}

// smoothPanel fills e's surface with a continuous rounded rectangle on
// platforms whose renderer rounds corners circularly; on macOS MyGo draws
// it continuously already, and e keeps its background, border and clip.
func smoothPanel(e ui.Element, col colors, radius float32, fill s.Color, clip bool) ui.Element {
	e = e.Style(s.Radius(radius))
	if runtime.GOOS == "darwin" {
		e = e.Style(s.Background(fill))
		e = raised(e, col)
		if clip {
			e = e.Style(s.Overflow(s.Clip))
		}
		return e
	}
	e = lift(e, col)
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		path := smoothRectPath(snapRect(p, r), radius)
		p.FillPath(&path, fill)
		if col.dark {
			p.StrokePath(&path, 1, col.edge)
		}
	})
	return e
}

// smoothPanelLive fills a panel that outlives rebuilds: the fill follows
// the theme in effect at paint time, and a theme change repaints it.
func smoothPanelLive(e ui.Element, c *ui.Context, colOf func() colors, radius float32, clip bool) ui.Element {
	e = e.Style(s.Radius(radius))
	if clip {
		e = e.Style(s.Overflow(s.Clip))
	}
	e = e.Style(s.Shadow(func() []s.BoxShadow {
		_ = c.Theme().Dark
		return liftShadows(colOf())
	}))
	if runtime.GOOS == "darwin" {
		e = e.Style(
			s.Background(func() s.Color {
				_ = c.Theme().Dark
				return colOf().card
			}),
			s.Dynamic(func() s.Attr {
				_ = c.Theme().Dark
				col := colOf()
				if col.dark {
					return s.Of(s.BorderWidth(1), s.BorderColor(col.edge))
				}
				return s.BorderWidth(0)
			}),
		)
		return e
	}
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		col := colOf()
		path := smoothRectPath(snapRect(p, r), radius)
		p.FillPath(&path, col.card)
		if col.dark {
			p.StrokePath(&path, 1, col.edge)
		}
	})
	ui.Effect(func() {
		_ = c.Theme().Dark
		e.Repaint()
	})
	return e
}
