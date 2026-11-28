package app

import (
	"encoding/base64"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	"clash-moon/internal/pages"
	"clash-moon/locales"
)

type Host struct {
	*pages.State
	meterSignal *ui.Signal[meterReading]
	Meter       *mygo.Window
	Rotor       Motion
	Tray        *mygo.Tray
	TrayKey     string
	menu        *trayMenu
}

func (a *Host) Show() {
	a.closeMenu()
	if a.Win.IsMinimized() {
		a.Win.Restore()
	}
	a.Win.Show()
	a.Win.Focus()
}

func (a *Host) SyncDesktop() {
	w := a.Saved
	if a.Win == nil {
		return
	}
	f := w.Forms[config.App]
	key := trayName(w.Enabled[config.System], w.Enabled[config.TUN])
	asset := f["icon."+key]
	if f.On("hideTray") {
		if a.Tray != nil {
			a.closeMenu()
			a.Tray.Destroy()
			a.Tray = nil
		}
	} else {
		if a.Tray == nil {
			t, err := mygo.NewTray(mygo.TrayOptions{Icon: assets.IconPNG, ToolTip: "Clash Moon"})
			if err != nil {
				a.Failure(err.Error())
				return
			}
			a.Tray = t
			t.OnClick(a.Show)
			if runtime.GOOS == "linux" {
				// AppIndicator routes right clicks to the shell's menu.
				t.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
					{Label: "Clash Moon", Click: func(*mygo.MenuItem, *mygo.Window) { a.toggleMenu() }},
					{Label: locales.In(mygo.App.Locale()).ShowMainWindow(), Click: func(*mygo.MenuItem, *mygo.Window) { a.Show() }},
				}))
			} else {
				t.OnRightClick(a.toggleMenu)
			}
			a.TrayKey = "!"
		}
		if a.TrayKey != asset {
			b, err := base64.StdEncoding.DecodeString(asset)
			if len(b) == 0 || err != nil {
				b = assets.IconPNG
			}
			if err = a.Tray.SetIcon(b, false); err != nil {
				a.Failure(err.Error())
			}
			a.TrayKey = asset
		}
	}
	a.SyncMeter(f.On("floating"), a.Floating)
	if a.menu != nil {
		a.menu.sync()
	}
}

func trayName(proxy, tun bool) string {
	if proxy && tun {
		return "同时开启"
	}
	if proxy {
		return "系统代理"
	}
	if tun {
		return "虚拟网卡"
	}
	return "默认图标"
}

func (a *Host) setMeterTitle(title string) {
	if a.Meter != nil {
		a.Meter.SetTitle(title)
	}
}
