package pages

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/config"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

func WindowSamples(data []config.Sample, seconds int64) []config.Sample {
	return windowSamples(nil, data, seconds)
}

func windowSamples(out, data []config.Sample, seconds int64) []config.Sample {
	if len(data) == 0 {
		return nil
	}
	start := data[len(data)-1].At - seconds
	step := max(1, seconds/150)
	for i := 0; i < len(data); {
		v := data[i]
		i++
		// Anchor averages to the clock so scrolling never regroups old samples.
		// Drop the leftmost bucket as a whole once its start leaves the window.
		bucket := v.At / step
		if bucket*step < start {
			continue
		}
		n := int64(1)
		for i < len(data) && data[i].At/step == bucket {
			v.Up += data[i].Up
			v.Down += data[i].Down
			v.At = data[i].At
			n++
			i++
		}
		v.Up /= n
		v.Down /= n
		out = append(out, v)
	}
	return out
}

func scale(data []config.Sample) float32 {
	maxVal := int64(1 << 20)
	for _, s := range data {
		maxVal = max(maxVal, s.Up, s.Down)
	}
	return float32(math.Exp2(math.Ceil(math.Log2(float64(maxVal)))))
}

// The rail shows only the last five minutes of downloads. Draw the zero
// baseline even before the first sample, keeping it clear of the clip edge.
func DrawRailChart(a *State, p *ui.Painter, r ui.Rect, data []config.Sample, color style.Color) {
	var end int64
	if len(data) > 0 {
		end = data[len(data)-1].At
	}
	peak := int64(1 << 20)
	for len(data) > 0 && data[0].At < end-300 {
		data = data[1:]
	}
	for _, s := range data {
		peak = max(peak, s.Down)
	}
	base := r.Y + r.H*.95
	path := a.Overview.ChartPath.Reset()
	path.MoveTo(r.X, base)
	for _, s := range data {
		x := r.X + r.W*(1-float32(end-s.At)/300)
		path.LineTo(x, base-r.H*.9*float32(s.Down)/float32(peak))
	}
	if len(data) == 0 {
		path.LineTo(r.X+r.W, base)
	}
	p.StrokePath(path, 1.5, color)
	path.LineTo(r.X+r.W, r.Y+r.H).LineTo(r.X, r.Y+r.H).Close()
	p.FillPathGradient(path, ui.LinearGradient{From: color.Alpha(.30), To: color.Alpha(.04), Angle: 180})
}

func DrawChart(a *State, p *ui.Painter, r ui.Rect, data []config.Sample, seconds int64) {
	for i := range 5 {
		y := r.Y + float32(i)*r.H/4
		for x := r.X; x < r.X+r.W; x += 7 {
			p.Line(x, y, x+3, y, 1, widgets.Edge)
		}
	}
	if len(data) == 0 {
		return
	}
	maxY := scale(data)
	end := data[len(data)-1].At
	bottom := r.Y + r.H
	for series := range 2 {
		path := a.Overview.ChartPath.Reset()
		color := widgets.Accent
		if series == 1 {
			color = widgets.Blue
		}
		first := float32(-1)
		for _, s := range data {
			if s.At < end-seconds {
				continue
			}
			v := s.Down
			if series == 1 {
				v = s.Up
			}
			x := r.X + r.W*(1-float32(end-s.At)/float32(seconds))
			y := bottom - r.H*float32(v)/maxY
			if first < 0 {
				path.MoveTo(x, y)
				first = x
			} else {
				path.LineTo(x, y)
			}
		}
		if first < 0 {
			continue
		}
		if series == 0 {
			p.StrokePath(path, 1.7, color)
			path.LineTo(r.X+r.W, bottom).LineTo(first, bottom).Close()
			p.FillPathGradient(path, ui.LinearGradient{From: color.Alpha(.21), To: color.Alpha(.015), Angle: 180})
		} else {
			path.Dash(0, 4, 2)
			p.StrokePath(path, 1.4, color)
		}
	}
}

func Chart(a *State) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	widgets.Row(4).Style(style.Height(50)).Children(func() {
		widgets.Title(tr.Traffic())
		widgets.Space()
		widgets.Row(2).Style(style.Padding(3), style.Background(widgets.Hex("#edf3f0"))).Style(style.Radius(7)).Children(func() {
			for i, v := range []string{"5 分钟", "30 分钟", "1 小时"} {
				b := widgets.Clickable(v, func() { a.Overview.RangeIndex = i; a.Overview.Cursor = -1 }).Style(style.Height(24), style.Padding(0, 9, 0, 9)).Style(style.Radius(5))
				fg := widgets.Muted
				if a.Overview.RangeIndex == i {
					b.Style(style.Background(widgets.White), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: widgets.Ink.Alpha(.12)}))
					fg = widgets.Accent
				}
				b.Children(func() { widgets.Text(v, 12, fg).Style(style.SingleLine(true)) })
			}
		})
	})
	widgets.Rule()
	seconds := []int64{300, 1800, 3600}[a.Overview.RangeIndex]
	var data []config.Sample
	var end int64
	var peak float32
	sample := func() {
		data = windowSamples(data[:0], a.Status.History, seconds)
		end = time.Now().Unix()
		if len(data) > 0 {
			end = data[len(data)-1].At
		}
		peak = scale(data)
	}
	sample()
	ui.Effect(func() { a.live.Get(); sample() })
	widgets.Row(5).Style(style.Height(45)).Children(func() {
		widgets.Meta("MB/s")
		widgets.Space()
		for i, v := range []string{"下载", "上传"} {
			fg := widgets.Accent
			if i == 1 {
				fg = widgets.Blue
			}
			ui.Box().Style(style.Width(14), style.Height(2)).Draw(func(p *ui.Painter, r ui.Rect) {
				if i == 0 {
					p.Fill(r, fg, 0)
				} else {
					p.Line(r.X, r.Y, r.X+6, r.Y, 2, fg)
					p.Line(r.X+9, r.Y, r.X+14, r.Y, 2, fg)
				}
			})
			widgets.Meta(v)
		}
	})
	ui.Row().Style(style.Grow(1), style.Align(style.Stretch)).Children(func() {
		ui.Column().Style(style.Width(26), style.Justify(style.SpaceBetween)).Children(func() {
			for i := 4; i >= 0; i-- {
				widgets.RawText(func() string {
					a.live.Get()
					return strconv.FormatFloat(float64(peak)*float64(i)/4194304, 'f', -1, 64)
				}, 10, widgets.Muted)
			}
		})
		chart := widgets.Flex(ui.Box()).Focusable().Label(tr.TrafficChartKeyboardHint()).Style(style.Cursor(style.CursorPointer))
		idx := ChartCursor(a, chart, func() []config.Sample { return data }, seconds)
		position := func(i int) float32 { return 1 - float32(end-data[i].At)/float32(seconds) }
		chart.Draw(func(p *ui.Painter, r ui.Rect) {
			DrawChart(a, p, r, data, seconds)
			if i := idx.Peek(); i >= 0 && i < len(data) {
				x := r.X + r.W*position(i)
				p.Line(x, r.Y, x, r.Y+r.H, 1, widgets.Muted)
				for j, n := range []int64{data[i].Down, data[i].Up} {
					y := r.Y + r.H*(1-float32(n)/peak)
					p.Fill(ui.Rect{X: x - 3, Y: y - 3, W: 6, H: 6}, []style.Color{widgets.Accent, widgets.Blue}[j], 3)
				}
			}
		})
		chart.Children(func() {
			ui.Dynamic(func() {
				if i := idx.Get(); i >= 0 {
					a.live.Get()
					if i < len(data) {
						chartTip(data[i], position(i))
					}
				}
			})
		})
	})
	widgets.Row(0).Style(style.Padding(0, 0, 0, 26)).Style(style.Height(43)).Children(func() {
		widgets.Flex(ui.Box()).Style(style.Height(16)).Children(func() {
			steps := 5
			if seconds == 1800 {
				steps = 6
			} else if seconds == 3600 {
				steps = 4
			}
			for i := 0; i <= steps; i++ {
				label := func() string {
					a.live.Get()
					return time.Unix(end-seconds*int64(steps-i)/int64(steps), 0).Format("15:04")
				}
				offset := float32(-50)
				if i == 0 {
					offset = 0
				} else if i == steps {
					offset = -100
				}
				widgets.RawText(label, 11, widgets.Muted).Style(style.SingleLine(true), style.FontFeatures("tnum")).Style(style.Position(style.Absolute), style.Left(style.Percent(float32(i)*100/float32(steps)))).Style(style.Pose(style.Transform{XPercent: offset}))
			}
		})
	})
}

// Choose the nearest plotted sample, leaving unsampled history blank.
func nearestSample(data []config.Sample, seconds int64, fraction float32) int {
	if len(data) == 0 {
		return -1
	}
	end := data[len(data)-1].At
	age := float64(1-fraction) * float64(seconds)
	if age > float64(end-data[0].At)+0.5 {
		return -1
	}
	best := -1
	distance := math.Inf(1)
	for i, v := range data {
		if delta := math.Abs(float64(end-v.At) - age); delta < distance {
			best, distance = i, delta
		}
	}
	return best
}

func ChartCursor(a *State, chart ui.Element, samples func() []config.Sample, seconds int64) *ui.Signal[int] {
	idx := ui.NewSignal(min(a.Overview.Cursor, len(samples())-1))
	var pointer bool
	var x float32
	set := func(i int) {
		if i != idx.Peek() {
			a.Overview.Cursor = i
			idx.Set(i)
			chart.Repaint()
		}
	}
	follow := func() {
		if w := chart.Bounds().W; w > 0 {
			set(nearestSample(samples(), seconds, x/w))
		}
	}
	ui.Watch(a.live.Get, func(_, _ int) {
		if pointer {
			follow()
		} else if idx.Peek() >= len(samples()) {
			set(-1)
		}
		chart.Repaint()
	})
	chart.OnHover(func(in bool) {
		if !in {
			pointer = false
			set(-1)
		}
	}).OnPointerMove(func(px, py float32) { pointer = true; x = px; follow() })
	chart.OnShortcut(0, ui.KeyLeft, func() {
		pointer = false
		n := len(samples())
		if n == 0 {
			return
		}
		i := idx.Peek()
		if i < 0 {
			i = n
		}
		set(max(0, i-1))
	})
	chart.OnShortcut(0, ui.KeyRight, func() { pointer = false; set(min(len(samples())-1, idx.Peek()+1)) })
	chart.OnShortcut(0, ui.KeyEscape, func() { pointer = false; set(-1) })
	return idx
}

func chartTip(sample config.Sample, pos float32) {
	c := ui.Current()
	width := float32(138)
	if c.Locale() == "en" {
		width = 176
	}

	tip := ui.Column().Style(style.Position(style.Absolute), style.Left(style.Percent(pos*100)), style.Top(6), style.Width(width), style.Gap(5), style.Padding(9, 11), style.Radius(8), style.BorderWidth(1), style.BorderColor(widgets.Edge), style.Background(widgets.White), style.Shadow(style.BoxShadow{X: 0, Y: 2, Blur: 10, Spread: 0, Color: widgets.Ink.Alpha(.12)})).IgnoreInput(true)
	if pos > .5 {
		tip.Style(style.X(-width - 10))
	} else {
		tip.Style(style.X(10))
	}
	tip.Children(func() {
		widgets.Text(time.Unix(sample.At, 0).Format("15:04:05"), 12, widgets.Ink).Style(style.FontFeatures("tnum"), style.FontWeight(600))
		for i, n := range []int64{sample.Down, sample.Up} {
			color := []style.Color{widgets.Accent, widgets.Blue}[i]
			value, unit := widgets.MeterRate(n)
			widgets.Row(4).Children(func() {
				ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(color))
				widgets.Text([]string{"下载", "上传"}[i], 12, widgets.Muted)
				widgets.Space()
				widgets.Text(value+" "+unit, 12, color).Style(style.SingleLine(true), style.FontWeight(600)).Style(style.FontFeatures("tnum"))
			})
		}
	})
}
