package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	"clash-moon/locales"
)

func Row(g float32) ui.Element { return ui.Row().Style(s.Gap(g), s.Align(s.Center)) }

func Flex(e ui.Element) ui.Element {
	return e.Style(s.Grow(1), s.Basis(0)).Style(s.MinWidth(0))
}

func Space() { ui.Box().Style(s.Grow(1)) }

func Text(v string, size float32, color s.Color) ui.Element {
	c := ui.Current()
	return RawText(OptionLabel(c.Locale(), v), size, color)
}

// User-supplied values must never be looked up as interface labels.
func RawText[V ui.StringValue](v V, size float32, color s.Color) ui.Element {
	return ui.Text(v).Style(s.FontSize(size), s.TextColor(color))
}

func Title(v string) ui.Element { return Text(v, 15, Ink).Style(s.FontWeight(600)) }

func Meta(v string) ui.Element { return Text(v, 12, Muted) }

func Icon(key string, n float32, fg s.Color) {
	i := assets.Glyphs[key]
	if i == nil {
		i = assets.Glyphs["info"]
	}
	ui.Icon(i).Style(s.FontSize(n), s.TextColor(fg), s.NoShrink(true))
}

func Rule() { ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(Line)) }

func Panel() ui.Element {
	return Card()
}

func Pill[V ui.StringValue](v V, active bool) {
	bg, fg := Hex("#eaf2ee"), Hex("#245343")
	if active {
		bg = White
		fg = Accent
	}

	RawText(v, 12, fg).Style(s.SingleLine(true), s.FontWeight(600), s.Padding(2, 7), s.Background(bg), s.Radius(12))
}

func Clickable(name string, fn func()) ui.Element {
	c := ui.Current()
	return BaseClickable(OptionLabel(c.Locale(), name), fn)
}

func Tool(key, label string, fn func()) ui.Element {
	return ProgressTool(key, label, false, fn)
}

func ProgressIcon(key string, size float32, fg s.Color, running bool) {
	BaseProgressIcon(assets.Glyphs[key], size, fg, running)
}

func ProgressTool(key, label string, running bool, fn func()) ui.Element {
	c := ui.Current()
	b := Clickable(label, fn).Tooltip(OptionLabel(c.Locale(), label)).Style(s.Width(30), s.Height(30), s.Align(s.Center), s.Justify(s.Center))
	fg := Muted

	b.Style(s.Hover(s.TextColor(Accent)))
	if key == "trash" {
		fg = Red
	}
	if running {
		fg = Accent
	}
	b.Children(func() { ProgressIcon(key, 16, fg, running) })
	return b
}

func Button(key, label string, primary bool, fn func()) ui.Element {
	return ProgressButton(key, label, primary, false, fn)
}

func ProgressButton(key, label string, primary, running bool, fn func()) ui.Element {
	c := ui.Current()
	return BaseButton(assets.Glyphs[key], OptionLabel(c.Locale(), label), primary, running, fn)
}

func Link(label string, fn func()) ui.Element {
	return Clickable(label, fn).Style(s.Height(28), s.Gap(4)).Children(func() { Text(label, 13, Accent).Style(s.SingleLine(true)); Icon("chevron", 13, Accent) })
}

func Toggle(key, label string, value bool, fn func(bool)) ui.Element {
	c := ui.Current()

	return Switch(&value).Label(OptionLabel(c.Locale(), label)).OnChange(func() { fn(value) })
}

func Segments(labels []string, selected string, fn func(string)) {
	Row(3).Style(s.Padding(3), s.Height(36), s.Radius(6), s.Background(Soft), s.BorderWidth(1), s.BorderColor(Edge)).Children(func() {
		for _, name := range labels {
			b := Clickable(name, func() { fn(name) }).Style(s.Height(28), s.Padding(0, 14, 0, 14), s.Radius(4))
			fg := Muted
			if name == selected {
				b.Style(s.Background(Accent))
				fg = White
			}
			b.Children(func() { Text(name, 13, fg).Style(s.FontWeight(550), s.SingleLine(true)) })
		}
	})
}

func Input(k string, v *string, hint string) ui.Element {
	c := ui.Current()

	return BaseInput(v, Field{Placeholder: OptionLabel(c.Locale(), hint)}).Label(OptionLabel(c.Locale(), k)).Style(s.Height(34), s.FontSize(13), s.Radius(6), s.MinWidth(0))
}

func Search(k string, v *string) ui.Element {
	return Flex(ui.Column().Key(k)).Children(func() {
		SearchField(k, v, false)
	})
}

// A filter inside a virtualized group header can be remounted as the
// filtered rows change. Return focus to that field only.
func SearchField(k string, v *string, focus bool) {
	c := ui.Current()
	input := BaseInput(v, Field{Placeholder: OptionLabel(c.Locale(), k), Prefix: assets.Glyphs["search"]}).OnChange(Filtered).Label(OptionLabel(c.Locale(), k)).Style(s.Height(34), s.FontSize(13), s.MinWidth(0))
	if focus {
		input.AutoFocus()
	}
}

func Tick(v *bool, label string) {
	c := ui.Current()

	Checkbox(v, OptionLabel(c.Locale(), label))
}

func Empty(key, name, desc string) {
	Panel().Style(s.Align(s.Center), s.Padding(42, 12), s.Gap(10)).Children(func() { Icon(key, 28, Accent); Title(name); Meta(desc).Style(s.TextAlign(s.Center)) })
}

func Tab(label string, active bool, fn func()) {
	b := Clickable(label, fn).Style(s.Padding(0, 4, 0, 4), s.Height(40), s.Radius(0))
	color := Muted
	if active {
		color = Accent

		b.Style(s.BorderWidth(3), s.BorderColor(Accent)).Style(s.BorderWidth(0, 0, 3, 0))
	}
	b.Children(func() { Text(label, 14, color).Style(s.FontWeight(550)) })
}

func IconButton(key, label string, fn func()) ui.Element {
	c := ui.Current()
	return BaseIconButton(assets.Glyphs[key], OptionLabel(c.Locale(), label), fn)
}

func Meter(used, total int64, on bool, h float32) {
	bg, fg := Hex("#e3ece8"), Accent
	if on {
		bg = White.Alpha(.3)
		fg = White
	}
	pct := float32(0)
	if total > 0 {
		pct = min(100, float32(used)*100/float32(total))
	}

	ui.Box().Style(s.Height(h), s.Radius(h/2), s.Background(bg)).Children(func() {
		ui.Box().Style(s.Width(s.Percent(pct)), s.Height(h), s.Radius(h/2), s.Background(fg))
	})
}

var Hex = s.Hex

func Grid[G s.NumberValue](n, cols int, gap G, fn func(int)) {
	ui.Column().Style(s.Gap(gap)).Children(func() {
		for start := 0; start < n; start += cols {
			ui.Row().Key(start).Style(s.Gap(gap), s.Align(s.Stretch)).Children(func() {
				for i := start; i < start+cols; i++ {
					Flex(ui.Column().Key(i)).Children(func() {
						if i < n {
							fn(i)
						}
					})
				}
			})
		}
	})
}

func Rate(n int64) string { return fmt.Sprintf("%.2f", float64(n)/1048576) }

func Tag(name string) {
	RawText(name, 12, Ink).Style(s.SingleLine(true), s.Shrink(1), s.Padding(2, 6), s.BorderWidth(1), s.BorderColor(Edge), s.Radius(5), s.Background(Hex("#f8fafb"))).Tooltip(name)
}

func Age(tr locales.Messages, t time.Time) string {
	d := time.Since(t)
	if d < time.Minute {
		return tr.SAgo(max(0, int(d.Seconds())))
	}
	if d < time.Hour {
		return tr.MinAgo(int(d.Minutes()))
	}
	return t.Local().Format("01-02 15:04")
}

func Amount(n int64) string {
	v := float64(n)
	for _, unit := range []string{"B", "KB", "MB", "GB", "TB"} {
		if v < 1024 {
			if unit == "B" {
				return fmt.Sprintf("%d B", n)
			}
			return fmt.Sprintf("%.2f %s", v, unit)
		}
		v /= 1024
	}
	return fmt.Sprintf("%.2f PB", v)
}

func MeterRate(bytes int64) (string, string) {
	v := float64(max(0, bytes))
	units := [...]string{"B/s", "KB/s", "MB/s", "GB/s", "TB/s", "PB/s", "EB/s"}
	i := 0
	for v >= 1024 && i < len(units)-1 {
		v /= 1024
		i++
	}
	digits := 0
	if i > 0 && v < 99.995 {
		digits = 2
	} else if i > 0 && v < 999.95 {
		digits = 1
	}
	if v >= 1023.5 {
		return "1.00", units[i+1]
	}
	return strconv.FormatFloat(v, 'f', digits, 64), units[i]
}

func Flag(name string) {
	code, _ := config.NodeRegion(name)
	if img := assets.Glyphs[code]; img != nil {
		ui.Image(img).Fit(ui.FillBox).Style(s.Width(19), s.Height(13), s.Radius(2))
	} else {
		Icon("globe", 14, Accent)
	}
}

func Match(q string, fields ...string) bool {
	return strings.Contains(strings.ToLower(strings.Join(fields, " ")), strings.ToLower(strings.TrimSpace(q)))
}
