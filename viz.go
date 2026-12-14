package frostui

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

// Series is one line of a LiveChart: values from 0 to 100, oldest first.
type Series struct {
	Name   string
	Values []float64
	Tone   Tone
}

// LiveChart draws series as smoothed lines over a soft area on a 0–100
// grid, for figures sampled every second. label names it for screen
// readers.
func LiveChart(label string, height float32, series ...Series) ui.Element {
	return ui.Box().Style(style.Height(height)).Label(label).Role(ui.RoleImage).Draw(func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		for _, f := range []float32{0, 0.25, 0.5, 0.75, 1} {
			y := chart.Y(r, f)
			p.Line(r.X, y, r.X+r.W, y, 1, style.Palette.Border.Alpha(0.7))
		}
		for _, s := range series {
			n := len(s.Values)
			if n < 2 {
				continue
			}
			xs := make([]float32, n)
			ys := make([]float32, n)
			for i, v := range s.Values {
				xs[i] = float32(i) / float32(n-1)
				ys[i] = float32(math.Max(0, math.Min(100, v)) / 100)
			}
			color := ToneColor(t, s.Tone)
			p.FillPath(chart.Area(r, xs, nil, ys, chart.CurveMonotone), color.Alpha(0.12))
			p.StrokePath(chart.Line(r, xs, ys, chart.CurveMonotone), 2, color)
		}
	})
}

// Legend draws a colored square and a text, as a chart's key.
func Legend(tone Tone, text string) ui.Element {
	return ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
		ui.Box().Style(style.Width(10), style.Height(10), style.Radius(3), style.Background(themed(func(t *ui.Theme) style.Color { return ToneColor(t, tone) })))
		Muted(text)
	})
}

// Gauge draws an open ring filled to value of max, with big text in its
// middle and a caption under it: free space, a share in use.
func Gauge(value, maxValue float64, center, caption string, tone Tone, size float32) ui.Element {
	frac := 0.0
	if maxValue > 0 {
		frac = math.Max(0, math.Min(1, value/maxValue))
	}
	const sweep = 1.5 * math.Pi // three quarters of a circle, open at the bottom
	start := -sweep / 2
	return ui.Box().Style(style.Width(size), style.Height(size), style.Align(style.Center), style.Justify(style.Center)).Role(ui.RoleMeter).Label(caption + ": " + center).Draw(func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		outer := min(r.W, r.H) / 2
		inner := outer - size/11
		p.FillPath(chart.Sector(cx, cy, inner, outer, chart.Slice{Start: start, End: start + sweep}), style.Palette.Border)
		if frac > 0 {
			p.FillPath(chart.Sector(cx, cy, inner, outer, chart.Slice{Start: start, End: start + sweep*frac}), ToneColor(t, tone))
		}
	}).Children(func() {
		ui.Column().Style(style.Align(style.Center)).Children(func() {
			ui.Text(center).Style(style.FontSize(size/7), style.FontWeight(style.Bold), style.SingleLine(true))
			Caption(caption)
		})
	})
}

// Segment is one part of a SegmentBar.
type Segment struct {
	Label string
	Value float64
	Tone  Tone
}

// SegmentBar draws parts of a whole side by side in one bar, as where the
// disk goes, with a legend under it. total is the whole; what the parts
// leave is drawn empty.
func SegmentBar(label string, total float64, parts []Segment, legend func(Segment) string) ui.Element {
	return ui.Column().Style(style.Gap(SpaceS), style.Align(style.Stretch)).Children(func() {
		ui.Box().Style(style.Height(12)).Label(label).Role(ui.RoleImage).Draw(func(p *ui.Painter, r ui.Rect) {
			t := p.Theme()
			p.Fill(r, style.Palette.Border, 6)
			if total <= 0 {
				return
			}
			x := r.X
			for _, s := range parts {
				w := float32(s.Value/total) * r.W
				if w <= 0 {
					continue
				}
				p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, ToneColor(t, s.Tone), RadiusChip)
				x += w + 2
			}
		})
		ui.Row().Style(style.Gap(SpaceL), style.Wrap(true)).Children(func() {
			for _, s := range parts {
				text := s.Label
				if legend != nil {
					text = legend(s)
				}
				Legend(s.Tone, text)
			}
		})
	})
}

// ToggleTile is a large tile that shows a thing on or off, as a quick
// setting: an icon, a title on up to two lines and a line under it, filled
// with the accent while on. It is 210 wide at the theme's own text size,
// wider as the text is larger but never wider than its row, and at least
// 112 tall, taller where its text needs it; a title of one long word
// breaks inside it. onClick runs on a click, Enter or Space unless busy; the app
// decides what a click does (ask first). busy shows a spinner instead of
// the icon. It returns the tile.
func ToggleTile(icon, title, sub string, on, busy bool, onClick func()) ui.Element {
	bg, fg, muted := style.Attr(panelFace()), style.Palette.Text, style.Palette.TextMuted
	hover := style.Hover(style.Background(style.Palette.SurfaceHover))
	if on {
		bg, fg, muted = style.Background(style.Palette.Accent), style.Palette.AccentText, style.Palette.AccentText.Alpha(0.8)
		hover = style.Of()
	}
	c := ui.Current()
	width := func() float32 { return scaleText(c.Theme(), 210) }
	tile := ui.ButtonBase().Style(style.Direction(style.Vertical), style.Width(width), style.MaxWidth(style.Fill), style.MinHeight(112), style.Padding(14), style.Gap(SpaceS), style.Radius(RadiusCard), bg, hover,
		style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Align(style.Start), style.Cursor(style.CursorPointer)).
		Role(ui.RoleSwitch).Checked(on).Label(title).Description(sub).
		OnClick(func() {
			if !busy && onClick != nil {
				onClick()
			}
		})
	return tile.Children(func() {
		ui.Box().Style(style.Width(34), style.Height(34), style.Radius(4), style.Background(fg.Alpha(0.12)), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			if busy {
				ui.Spinner().Label("Working")
			} else {
				Icon(icon).Style(style.TextColor(fg))
			}
		})
		ui.Spacer()
		ui.Text(title).Style(style.Width(style.Fill), style.FontWeight(style.Bold), textSize(13.5), style.TextColor(fg), style.MaxLines(2))
		ui.Text(sub).Style(textSize(12), style.TextColor(muted), style.SingleLine(true))
	})
}
