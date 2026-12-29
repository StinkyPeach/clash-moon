package app

import (
	"encoding/base64"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/config"
	"clash-moon/internal/pages"
	"clash-moon/resources"
)

type Host struct {
	*pages.State
	meterSignal *ui.Signal[meterReading]
	Meter       *mygo.Window
	Rotor       Motion
	Tray        *mygo.Tray
	TrayKey     string
	retryTray   time.Time
	menu        *trayMenu
	nativeMenu  *systemTray
	wayland     bool
	inTray      bool
}

func (a *Host) Show() {
	a.closeMenu()
	if runtime.GOOS == "linux" {
		if a.inTray {
			a.inTray = false
			a.Win.SetSkipTaskbar(false)
			a.Win.Restore()
			a.Win.Focus()
			return
		}
		// GTK can retain the active flag after the close button hides
		// the window. A hidden window always needs to be presented.
		visible := a.Win.IsVisible()
		if visible && a.Win.IsFocused() && !a.Win.IsMinimized() {
			return
		}
		if a.wayland {
			// GTK remembers a title-bar minimize even when Wayland does
			// not report it through IsMinimized. Clear it before remapping
			// or GNOME may only post a window-needs-attention notification.
			if visible {
				a.Win.Hide()
			}
			a.Win.Restore()
			a.Win.Show()
			return
		}
		if a.Win.IsMinimized() {
			a.Win.Restore()
		}
		if visible {
			a.Win.Focus()
		} else {
			a.Win.Show()
		}
		return
	}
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
		a.retryTray = time.Time{}
		if a.Tray != nil {
			a.closeMenu()
			a.Tray.Destroy()
			a.Tray = nil
			a.nativeMenu = nil
		}
	} else if a.Tray != nil || !time.Now().Before(a.retryTray) {
		if a.Tray == nil {
			// Keep the tray available even if a saved custom image cannot load.
			opts := mygo.TrayOptions{
				Icon:           resources.TrayPNG,
				IconIsTemplate: resources.TrayIsTemplate,
				ToolTip:        "Clash Moon",
			}
			t, err := mygo.NewTray(opts)
			if err != nil {
				if a.retryTray.IsZero() {
					a.Failure(err.Error())
				}
				a.retryTray = time.Now().Add(30 * time.Second)
			} else {
				a.retryTray = time.Time{}
				a.Tray = t
				t.OnClick(a.Show)
				if runtime.GOOS == "linux" {
					// GNOME opens the exported menu itself for either button.
					// Only double-click is delivered as Activate (OnClick).
					a.nativeMenu = &systemTray{a: a}
				} else {
					t.OnRightClick(a.toggleMenu)
				}
				a.TrayKey = ""
			}
		}
		if a.Tray != nil && a.TrayKey != asset {
			icon, template := trayIcon(asset)
			if err := a.Tray.SetIcon(icon, template); err != nil {
				a.Failure(err.Error())
			}
			a.TrayKey = asset
		}
		if a.nativeMenu != nil {
			a.nativeMenu.sync()
		}
	}
	a.SyncMeter(f.On("floating"), a.Floating)
	if a.menu != nil {
		a.menu.sync()
	}
}

func trayIcon(asset string) ([]byte, bool) {
	// Only the built-in macOS mask should be tinted by the system.
	if asset != "" {
		if b, err := base64.StdEncoding.DecodeString(asset); err == nil && len(b) > 0 {
			return b, false
		}
	}
	return resources.TrayPNG, resources.TrayIsTemplate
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
