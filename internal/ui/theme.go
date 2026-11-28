// Package ui contains Clash Moon's native MyGo controls.
package ui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	White   = s.Hex("#ffffff")
	Ink     = s.Hex("#192f28")
	Muted   = s.Hex("#506862")
	Accent  = s.Hex("#11785b")
	Edge    = s.Hex("#d7e2de")
	Soft    = s.Hex("#f4f7f6")
	Mint    = s.Hex("#deefe5")
	Blue    = s.Hex("#316faa")
	Red     = s.Hex("#b54343")
	Line    = s.Hex("#e1eae6")
	hint    = s.Hex("#b0b0b0")
	subtle  = s.Hex("#8a8a8a")
	faint   = s.Hex("#eeeeee")
	errorBG = s.Hex("#fef8f7")
	light   = ui.Theme{
		Background: Soft, Surface: shade(.03), SurfaceHover: shade(.06), SurfacePressed: shade(.12), Border: shade(.12),
		Text: Ink, TextMuted: Muted, Accent: Accent, AccentHover: s.Hex("#05644d"), AccentPressed: s.Hex("#111111"), AccentText: s.Hex("#f8f8f8"),
		Danger: s.Hex("#f35837"), Warning: s.Hex("#feb400"), Success: s.Hex("#00a03f"), Selection: s.Hex("#ffef5c"),
		Focus: s.Hex("#0076e3").Alpha(.9), FocusRingWidth: 2, FocusRingOffset: 2, Scrollbar: hint, ScrollbarWidth: 6, Radius: 6, Spacing: 4, FontSize: 14,
	}
	dark = func() ui.Theme {
		t := light
		t.Dark = true
		t.Border = t.SurfaceHover
		return t
	}()
)

// Switches retain their velocity if the user reverses direction. Color
// changes have fixed durations and do not depend on the spring.
var (
	controlTint = colorFade(180*time.Millisecond, ui.EaseOut)
	fieldTint   = colorFade(150*time.Millisecond, ui.EaseOut)
	iconTint    = colorFade(160*time.Millisecond, settle)
	thumbSlide  = ui.Animate(&ui.Transition{
		Pose: true,
		Animation: ui.Animation{Spring: ui.SpringOptions{
			Duration: 331 * time.Millisecond, Bounce: .368,
		}},
	})
)

func colorFade(duration time.Duration, curve ui.Easing) s.Attr {
	return ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: duration, Ease: curve}})
}

// Fade the remaining distance quadratically, with a faster middle and
// zero velocity at the end of the animation.
func settle(t float32) float32 {
	remaining := 1 - t
	return 1 - remaining*remaining/(1+16*t*t)
}

func shade(alpha float32) s.Color { return s.RGBA(0, 0, 0, alpha) }
func Apply()                      { ui.Current().SetThemes(&light, &dark) }

func ApplyFlyout() {
	t := light
	t.Background = s.Transparent
	ui.Current().SetThemes(&t, &t)
}

// Lucide paths. See resources/THIRD-PARTY-NOTICES.txt.
func glyph(weight, path string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="` + weight + `" stroke-linecap="round" stroke-linejoin="round">` + path + `</svg>`))
}

var (
	eye       = glyph("2", `<path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/>`)
	eyeOff    = glyph("2", `<path d="M10.733 5.076a10.744 10.744 0 0 1 11.205 6.575 1 1 0 0 1 0 .696 10.747 10.747 0 0 1-1.444 2.49"/><path d="M14.084 14.158a3 3 0 0 1-4.242-4.242"/><path d="M17.479 17.499a10.75 10.75 0 0 1-15.417-5.151 1 1 0 0 1 0-.696 10.75 10.75 0 0 1 4.446-5.143"/><path d="m2 2 20 20"/>`)
	cross     = glyph("2", `<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`)
	check     = glyph("2", `<path d="M20 6 9 17l-5-5"/>`)
	checkMark = glyph("3", `<path d="M20 6 9 17l-5-5"/>`)
	copyIcon  = glyph("2", `<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>`)
)
