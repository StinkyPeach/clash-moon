package ui

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/loading"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"rsc.io/qr"
)

func BaseIconButton(icon *ui.SVG, label string, click func()) ui.Element {
	return ui.ButtonBase().Style(s.Width(34), s.Height(34), s.Radius(6), s.Cursor(s.CursorPointer), s.TextColor(Muted), s.BorderWidth(1), s.BorderColor(s.Transparent), s.Hover(s.Background(light.SurfaceHover)), s.Pressed(s.Background(light.SurfaceHover)), iconTint).Label(label).Tooltip(label).OnClick(Action(click)).Children(func() { ui.Icon(icon).Style(s.FontSize(20)) })
}

// Reuse the two thumb positions across remounts. A function-valued X
// allocates a private style slot for every switch in the window.
var switchTrack = s.Of(
	s.Width(36), s.Height(22), s.Padding(2), s.Radius(100), s.Cursor(s.CursorPointer), s.Scale(.91),
	s.Background(s.Hex("#c9d6cf")), s.Checked(s.Background(Accent)),
	s.Shadow(s.BoxShadow{Y: 1.5, Blur: 3, Color: shade(.12), Inset: true}), controlTint,
)
var switchThumb = s.Of(
	s.Width(18), s.Height(18), s.Radius(9), s.Background(White), s.X(0),
	s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: shade(.14)}),
	thumbSlide,
)
var switchThumbOn = s.Of(switchThumb, s.X(14))

func Switch(value *bool) ui.Element {
	on := ui.NewSignal(*value)
	return ui.SwitchBase(on).Style(switchTrack).OnChange(Action(func() { *value = on.Peek() })).Children(func() {
		ui.Box().Style(s.Dynamic(func() s.Attr {
			if on.Get() {
				return switchThumbOn
			}
			return switchThumb
		}))
	})
}

func Checkbox(value *bool, label string) ui.Element {
	on := ui.NewSignal(*value)
	return ui.CheckboxBase(on).Label(label).Style(s.Gap(8), s.Cursor(s.CursorPointer)).OnChange(Action(func() { *value = on.Peek() })).Children(func() {
		ui.Box().Style(s.Width(16), s.Height(16), s.Radius(4), s.BorderWidth(1), s.BorderColor(faint), s.Background(func() s.Color {
			if on.Get() {
				return Accent
			}
			return White
		}), s.TextColor(White), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Show(on, func() { ui.Icon(checkMark).Style(s.FontSize(12)) }) })
		if label != "" {
			ui.Text(label).Style(s.SingleLine(true))
		}
	})
}

func Card() ui.Element {
	return ui.Column().Style(s.Background(White), s.BorderWidth(1), s.BorderColor(Edge), s.Radius(10), s.NoShrink(true))
}

func BaseClickable(name string, fn func()) ui.Element {
	return ui.ButtonBase().Label(name).Style(s.Cursor(s.CursorPointer), s.Radius(6), s.Hover(s.Background(s.Hex("#e7f3ee"))), controlTint).OnClick(Action(fn))
}

func BaseProgressIcon(icon *ui.SVG, size float32, fg s.Color, running bool) {
	if running {
		loading.Ring(loading.Options{Size: size, Color: fg, Duration: 800 * time.Millisecond}).Style(s.NoShrink(true))
		return
	}
	ui.Icon(icon).Style(s.FontSize(size), s.TextColor(fg), s.NoShrink(true))
}

func BaseButton(icon *ui.SVG, label string, primary, running bool, fn func()) ui.Element {
	fg, bg, bd, over := Ink, White, s.Hex("#cbd8d3"), Soft
	if primary {
		fg, bg, bd, over = White, Accent, Accent, s.Hex("#05644d")
	}
	return BaseClickable(label, fn).Style(s.Height(32), s.Padding(0, 11), s.Gap(6), s.Radius(5), s.Background(bg), s.Hover(s.Background(over)), s.BorderWidth(1), s.BorderColor(bd), s.TextColor(fg)).Children(func() {
		if icon != nil {
			BaseProgressIcon(icon, 14, fg, running)
		}
		ui.Text(label).Style(s.FontSize(13), s.SingleLine(true), s.FontWeight(550))
	})
}

type Variant uint8

const (
	Outlined Variant = iota
	Filled
	Borderless
)

type Field struct {
	Placeholder string
	Prefix      *ui.SVG
	Variant     Variant
	Invalid     bool
}

func BaseInput(value *string, f Field) ui.Element {
	return f.build(value, nil)
}

func Password(value *string, f Field, show, hide string) ui.Element {
	return f.build(value, &[2]string{show, hide})
}

func (f Field) build(value *string, password *[2]string) ui.Element {
	bg, border := s.Transparent, s.Transparent
	if f.Variant == Filled {
		bg = light.Surface
	}
	if f.Variant == Outlined {
		bg, border = White, faint
	}
	if f.Invalid {
		border = light.Danger
	}
	row := ui.Row().Style(s.MinHeight(32), s.Padding(0, 12), s.Gap(8), s.Radius(6), s.Align(s.Center), s.FontSize(14), s.TextColor(Ink), s.Cursor(s.CursorText), s.Background(bg), s.BorderWidth(1), s.BorderColor(border), fieldTint)
	if f.Variant == Outlined {
		row.Style(s.Hover(s.BorderColor(Edge)), s.FocusWithin(s.BorderColor(Accent)))
	}
	if f.Variant == Filled {
		row.Style(s.Hover(s.Background(light.SurfaceHover)))
	}
	var input ui.Element
	text := ui.NewSignal(*value)
	row.Children(func() {
		if f.Prefix != nil {
			ui.Icon(f.Prefix).Style(s.TextColor(subtle))
		}
		ed := ui.TextInputBase(text).Placeholder(f.Placeholder).OnChange(func() { *value = text.Peek(); Edited() })
		input = ed.Element.Style(s.Grow(1), s.MinWidth(0), s.PlaceholderColor(hint)).FocusRing(false)
		if password != nil {
			hidden := ui.NewSignal(true)
			ed.Password(hidden)
			ui.ButtonBase().Label(func() string {
				if hidden.Get() {
					return password[0]
				}
				return password[1]
			}).Style(s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer), s.TextColor(subtle), s.Hover(s.TextColor(Ink))).OnClick(func() { hidden.Set(!hidden.Peek()) }).Children(func() {
				ui.Show(hidden, func() { ui.Icon(eyeOff).Style(s.FontSize(16)) }, func() { ui.Icon(eye).Style(s.FontSize(16)) })
			})
		}
	})
	return input
}

func tokenColor(kind editor.TokenKind) s.Color {
	switch kind {
	case editor.TokenComment, editor.TokenMeta:
		return hint
	case editor.TokenOperator, editor.TokenKeyword, editor.TokenConstant, editor.TokenPunctuation:
		return s.Hex("#0076e3")
	case editor.TokenString, editor.TokenRegexp:
		return light.Success
	case editor.TokenNumber, editor.TokenProperty, editor.TokenTag:
		return s.Hex("#ec5e41")
	case editor.TokenType:
		return light.Warning
	case editor.TokenFunction:
		return s.Hex("#0072f5")
	case editor.TokenAttribute:
		return s.Hex("#bd54c6")
	case editor.TokenInvalid:
		return light.Danger
	}
	return Ink
}

// Carry tokenizer state between lines so multiline strings and comments keep their style.
func highlight(src string) []ui.Span {
	lang := editor.LanguageNamed("js")
	if lang == nil || lang.Tokenizer == nil {
		return []ui.Span{{Text: src, Style: s.TextColor(Ink)}}
	}
	var spans []ui.Span
	var state uint64
	var tokens []editor.Token
	for part := range strings.SplitAfterSeq(src, "\n") {
		line, newline := strings.CutSuffix(part, "\n")
		tokens, state = lang.Tokenizer.Tokenize(line, state, tokens[:0])
		pos := 0
		for _, t := range tokens {
			end := min(t.End, len(line))
			if end <= pos {
				continue
			}
			spans = append(spans, ui.Span{Text: line[pos:end], Style: s.Of(s.TextColor(tokenColor(t.Kind)), s.Italic(t.Kind == editor.TokenComment))})
			pos = end
		}
		if tail := line[pos:]; tail != "" {
			spans = append(spans, ui.Span{Text: tail, Style: s.TextColor(Ink)})
		}
		if newline {
			spans = append(spans, ui.Span{Text: "\n"})
		}
	}
	return spans
}

func JavaScript(src, copyLabel, copiedLabel string) {
	c := ui.Current()
	src = strings.TrimRight(strings.TrimLeft(src, "\r\n"), " \t\r\n")
	root := ui.Column().Style(s.AlignSelf(s.Stretch), s.Radius(6), s.Overflow(s.Clip), s.Background(shade(.015))).Role(ui.RoleGroup).Label("JavaScript")

	copied := ui.NewSignal(false)
	root.Children(func() {
		ui.Column().Style(s.AlignSelf(s.Stretch), s.Font("monospace"), s.FontSize(13), s.LineHeight(1.8), s.TabSize(4), s.Padding(16)).Children(func() { ui.Spans(highlight(src)) })
		ui.ButtonBase().Style(s.Position(s.Absolute), s.Top(8), s.Right(8), s.Width(24), s.Height(24), s.Radius(4), s.Cursor(s.CursorPointer), s.TextColor(subtle), s.Hover(s.Background(light.SurfaceHover))).Label(func() string {
			if copied.Get() {
				return copiedLabel
			}
			return copyLabel
		}).OnClick(func() { c.WriteClipboard(src); copied.Set(true); c.After(2*time.Second, func() { copied.Set(false) }) }).Children(func() {
			ui.Show(copied, func() { ui.Icon(check).Style(s.FontSize(16), s.TextColor(Accent)) }, func() { ui.Icon(copyIcon).Style(s.FontSize(16)) })
		})
	})
}

type matrix struct {
	value  string
	code   *qr.Code
	bounds ui.Rect
	scale  float32
	path   *ui.Path
}

// Cache runs of adjacent modules, snapping edges to device pixels at each DPI.
func (m *matrix) draw(p *ui.Painter, r ui.Rect) {
	if m.code == nil {
		return
	}
	if m.path == nil || r != m.bounds || p.Scale() != m.scale {
		m.bounds, m.scale, m.path = r, p.Scale(), new(ui.Path)
		snap := func(origin float32, i int) float32 {
			v := origin + r.W*float32(i)/float32(m.code.Size)
			return float32(math.Round(float64(v*m.scale))) / m.scale
		}
		for y := 0; y < m.code.Size; y++ {
			for x := 0; x < m.code.Size; {
				if !m.code.Black(x, y) {
					x++
					continue
				}
				left := snap(r.X, x)
				for x < m.code.Size && m.code.Black(x, y) {
					x++
				}
				right, top, bottom := snap(r.X, x), snap(r.Y, y), snap(r.Y, y+1)
				m.path.MoveTo(left, top).LineTo(right, top).LineTo(right, bottom).LineTo(left, bottom).Close()
			}
		}
	}
	p.FillPath(m.path, s.RGB(0, 0, 0))
}

func QRCode(value string, size float32) ui.Element {
	root := ui.Box().Style(s.Padding(16), s.Radius(16), s.Background(White), s.NoShrink(true), s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: faint, Inset: true}))

	m := &matrix{}
	if value != m.value {
		code, _ := qr.Encode(value, qr.M)
		*m = matrix{value: value, code: code}
	}
	return root.Children(func() {
		ui.Box().Style(s.Width(size), s.Height(size)).Role(ui.RoleImage).Label(value).Draw(m.draw)
	})
}
