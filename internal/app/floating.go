package app

import (
	"math"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

const (
	MeterWidth  = 144
	MeterHeight = 48
	meterRamp   = 400 * time.Millisecond
)

// Each traffic sample starts a new segment at the current angle and speed.
// The painter evaluates it against the frame clock without rebuilding layout.
type Motion struct {
	at                   time.Time
	angle, speed, target float64
}

func (m *Motion) Update(now time.Time, enabled bool, up, down int64) {
	if !enabled {
		*m = Motion{}
		return
	}
	var target float64
	if total := float64(up) + float64(down); total > 0 {
		target = min(240, 30+30*math.Log2(1+total/65536))
	}
	if target == m.target {
		return
	}
	angle, speed := m.position(now)
	*m = Motion{at: now, angle: math.Mod(angle, 360), speed: speed, target: target}
}

func (m Motion) position(now time.Time) (float64, float64) {
	ramp := meterRamp.Seconds()
	dt := max(0, now.Sub(m.at).Seconds())
	if m.target == 0 {
		ramp = m.settleTime()
		if dt >= ramp || m.at.IsZero() {
			return 0, 0
		}
		// Settle upright, matching the incoming velocity and ending at rest.
		end := m.restAngle()
		t := dt / ramp
		return m.angle + (end-m.angle)*t*t*(3-2*t) + m.speed*dt*(1-t)*(1-t),
			(end-m.angle)*6*t*(1-t)/ramp + m.speed*(1-t)*(1-3*t)
	}
	blend := min(1, dt/ramp)
	speed := m.speed + (m.target-m.speed)*blend
	angle := m.angle + (m.speed+speed)*0.5*min(dt, ramp) + m.target*max(0, dt-ramp)
	return angle, speed
}

func (m Motion) restAngle() float64 {
	return 360 * math.Round((m.angle+m.speed*meterRamp.Seconds()/2)/360)
}

func (m Motion) settleTime() float64 {
	// Allow more time for a half-turn than for a small adjustment.
	return meterRamp.Seconds() + math.Abs(m.restAngle()-m.angle)/240
}

func (m Motion) Draw(p *ui.Painter, r ui.Rect, icon ui.ImageSource) {
	now := p.Now()
	angle, _ := m.position(now)
	if m.target > 0 || !m.at.IsZero() && now.Sub(m.at).Seconds() < m.settleTime() {
		p.AnimationFrame()
	}
	p.Transform(ui.Rotation(float32(math.Mod(angle, 360))).Around(r.X+r.W/2, r.Y+r.H/2), func() {
		p.Image(icon, r, ui.Contain)
	})
}

func MeterLine(icon string, color s.Color, n int64) {
	value, unit := widgets.MeterRate(n)
	widgets.Row(3).Style(s.Height(18)).Children(func() {
		widgets.Icon(icon, 14, color)
		widgets.Text(value, 13, color).Style(s.SingleLine(true), s.Width(41)).Style(s.TextAlign(s.End), s.FontFeatures("tnum")).Style(s.FontWeight(600))
		widgets.Text(unit, 11, color).Style(s.SingleLine(true), s.Width(30))
	})
}

func (a *Host) SyncMeter(visible bool, floating func()) {
	if !visible {
		if panel := a.Meter; panel != nil {
			a.Meter = nil
			a.Rotor = Motion{}
			panel.Destroy()
		}
		return
	}
	if a.Meter != nil {
		a.meterUpdate()
		return
	}
	area := mygo.Screen.PrimaryDisplay().WorkArea
	panel := mygo.NewWindow(mygo.WindowOptions{
		Title: locales.In(mygo.App.Locale()).ClashMoonTraffic(), Panel: true, Hidden: true, Frameless: true,
		X: area.X + max(0, area.Width-MeterWidth-24), Y: area.Y + 48,
		Width: MeterWidth, Height: MeterHeight, UseContentSize: true, DisableResize: true,
		StateKey: "traffic-widget", BackgroundColor: "#ffffff", CornerRadius: 10,
		Content: ui.View(floating),
	})
	a.Meter = panel
	// Keep the saved position, but discard the old resizable window's size.
	panel.SetContentSize(MeterWidth, MeterHeight)
	panel.OnClosed(func() {
		if a.Meter == panel {
			a.Meter = nil
		}
	})
	panel.ShowInactive()
}

type meterReading struct {
	up, down int64
	spin     bool
	icon     assets.TrayIcon
}

func (a *Host) reading() meterReading {
	up, down := a.Speeds()
	f := a.Saved.Forms[config.App]
	// The meter also follows mode changes when the system tray is hidden.
	return meterReading{
		up: up, down: down, spin: f.On("spin"),
		icon: assets.TrayFor(a.trayState(), f),
	}
}

func (a *Host) meterUpdate() {
	if sig := a.meterSignal; sig != nil {
		sig.Set(a.reading())
	}
}

func (a *Host) Floating() {
	sig := ui.NewSignal(a.reading())
	a.meterSignal = sig
	ui.OnCleanup(func() {
		if a.meterSignal == sig {
			a.meterSignal = nil
		}
	})
	var image assets.TrayImage
	ui.Dynamic(func() {
		v := sig.Get()
		a.renderMeter(v, image.Get(v.icon))
	})
}

func (a *Host) renderMeter(v meterReading, icon ui.ImageSource) {
	c := ui.Current()
	a.Rotor.Update(c.Now(), v.spin, v.up, v.down)
	widgets.Row(0).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(widgets.White)).Children(func() {
		ui.ButtonBase().Label(locales.In(c.Locale()).ShowMainWindow()).Style(s.Cursor(s.CursorPointer), s.Width(46), s.Height(MeterHeight), s.Align(s.Center), s.Justify(s.Center)).OnClick(a.Show).Children(func() {
			ui.Box().Style(s.Width(36), s.Height(36)).Draw(func(p *ui.Painter, r ui.Rect) {
				a.Rotor.Draw(p, r, icon)
			})
		})
		ui.Box().Style(s.Width(1), s.Height(28), s.Background(widgets.Line))
		widgets.Flex(ui.Column()).Style(s.Height(MeterHeight), s.Padding(0, 5, 0, 5)).Style(s.Justify(s.Center)).DragWindow().Children(func() {
			MeterLine("rateUp", widgets.Blue, v.up)
			MeterLine("rateDown", widgets.Accent, v.down)
		})
	})
}
