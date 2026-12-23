package app

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	"clash-moon/internal/core"
	"clash-moon/internal/pages"
	"clash-moon/internal/platform"
	"clash-moon/locales"
)

func Run(manifest []byte) {
	if (runtime.GOOS == "linux" || runtime.GOOS == "darwin") && len(os.Args) > 1 {
		// Privileged helpers never open the GUI, workspace or single-instance lock.
		switch os.Args[1] {
		case platform.TUNSessionFlag:
			if len(os.Args) != 3 {
				log.Fatal("invalid TUN session arguments")
			}
			if err := platform.ServeTUN(os.Args[2]); err != nil {
				log.Fatal(err)
			}
			return
		case packageInstallFlag:
			if runtime.GOOS != "linux" {
				log.Fatal("unsupported package installer")
			}
			if err := installSystemPackage(manifest, os.Args[2:]); err != nil {
				log.Fatal(err)
			}
			return
		}
	}
	root := os.Getenv("CLASH_MOON_HOME")
	if root == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		name := "clash-moon"
		if mygo.IsDev() {
			name += " Dev"
		}
		root = filepath.Join(dir, name)
	}
	exe, _ := os.Executable()
	bin := os.Getenv("CLASH_MOON_KERNEL")
	if bin == "" {
		name := "mihomo"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		bin = filepath.Join(filepath.Dir(exe), "mihomo", name)
		if runtime.GOOS == "darwin" {
			bin = filepath.Join(filepath.Dir(exe), "..", "Resources", "mihomo", name)
		}
		if _, err := os.Stat(bin); err != nil {
			bin = filepath.Join("resources", runtime.GOOS+"-"+runtime.GOARCH, "mihomo", name)
		}
	}
	bin, _ = filepath.Abs(bin)
	// The elevated instance must let the original app finish shutting down
	// before MyGo checks its single-instance lock or SQLite opens the workspace.
	resumeTUN, err := platform.AwaitRestart(os.Args[1:], root, bin)
	if err != nil {
		log.Fatal(err)
	}
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	engine, err := core.Open(root, bin)
	if err != nil {
		log.Fatal(err)
	}
	if len(os.Args) == 2 && os.Args[1] == "--migrate-only" {
		if err := engine.Shutdown(); err != nil {
			log.Fatal(err)
		}
		return
	}
	host := &Host{State: pages.New(engine.Workspace())}
	a := host.State
	a.OnDesktopSync = host.SyncDesktop
	a.OnMeterTitle = host.setMeterTitle
	a.Engine = engine
	host.configureUpdates(root, manifest)
	done := make(chan struct{})
	// GNOME repositions remapped Wayland windows. XWayland can keep the
	// original window minimized and out of the taskbar while in the tray.
	preferX11 := runtime.GOOS == "linux" && os.Getenv("DISPLAY") != "" &&
		os.Getenv("WAYLAND_DISPLAY") != "" && os.Getenv("GDK_BACKEND") == "" &&
		strings.Contains(strings.ToUpper(os.Getenv("XDG_CURRENT_DESKTOP")), "GNOME")
	if preferX11 {
		_ = os.Setenv("GDK_BACKEND", "x11,wayland")
	}
	host.wayland = os.Getenv("WAYLAND_DISPLAY") != "" && !strings.HasPrefix(os.Getenv("GDK_BACKEND"), "x11")
	mygo.App.WhenReady(func() {
		if preferX11 {
			_ = os.Unsetenv("GDK_BACKEND")
		}
		mygo.Theme.SetSource(mygo.ThemeLight)
		a.InitLanguage(a.Saved.Forms[config.App]["language"])
		openWindow(host, root, bin)
		if version := mygo.Updater.RolledBack(); version != "" {
			a.Notify(locales.In(mygo.App.Locale()).RolledBack() + " (v" + version + ")")
		}
		a.Perform("", func() error {
			if err := engine.Restart(); err != nil {
				return err
			}
			if resumeTUN && !engine.Workspace().Enabled[config.TUN] {
				return engine.Toggle(config.TUN, true)
			}
			return nil
		}, func() {
			if resumeTUN {
				a.Success("虚拟网卡已开启")
			}
			if a.Saved.Forms[config.App].On("updateSubs") {
				pages.RefreshSources(a, "", true)
			}
		})
		win := a.Win
		go func() {
			tick := time.NewTicker(time.Second)
			defer tick.Stop()
			for {
				select {
				case <-done:
					return
				case <-tick.C:
					win.Update(func() {
						a.Poll()
						a.UpdateTick(time.Now())
					})
				}
			}
		}()
	})
	mygo.App.OnQuit(func() {
		a.Closing = true
		a.CancelUpdate()
		host.closeMenu()
		close(done)
		if a.Overview.Cancel != nil {
			a.Overview.Cancel()
		}
		if err := engine.Shutdown(); err != nil {
			log.Print(err)
		}
	})
	if err := mygo.App.Run(); err != nil {
		_ = engine.Shutdown()
		log.Fatal(err)
	}
}

func openWindow(a *Host, root, bin string) {
	a.Win = mygo.NewWindow(mygo.WindowOptions{
		Title: "Clash Moon", Width: 1100, Height: 730,
		MinWidth: 620, MinHeight: 440,
		Content:  ui.View(func() { pages.Render(a.State) }),
		StateKey: "clash-moon-1.1", BackgroundColor: "#f5f8f7",
	})
	_ = a.Win.SetIcon(assets.IconPNG)
	a.RequestAdmin = func() { a.RestartAsAdmin(root, bin) }
	a.Win.OnRestore(a.Resume)
	a.Win.OnShow(a.Resume)
	// App.Quit and Relaunch also dispatch OnClose. Only a window-level
	// close should leave the proxy running in the background.
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		if a.InstallingUpdate() && !e.SessionEnding {
			e.PreventDefault()
			return
		}
		a.Closing = true
	})
	mygo.App.OnQuitCanceled(func() { a.Closing = false })
	a.Win.OnClose(func(e *mygo.CloseEvent) {
		if a.Closing {
			return
		}
		e.PreventDefault()
		if a.InstallingUpdate() {
			return
		}
		if a.Tray == nil {
			// Keep an accessible restore target when the tray is unavailable.
			a.Win.Minimize()
			return
		}
		if runtime.GOOS == "linux" && !a.wayland {
			// GNOME ignores minimize requests for windows already marked
			// skip-taskbar. Keep these requests in this order.
			a.inTray = true
			a.Win.Minimize()
			a.Win.SetSkipTaskbar(true)
			return
		}
		a.Win.Hide()
	})
	mygo.App.OnSecondInstance(func([]string, string) { a.Show() })
	if runtime.GOOS == "darwin" {
		mygo.App.OnActivate(func(bool) {
			if !a.Closing && (!a.Win.IsVisible() || a.Win.IsMinimized()) {
				a.Show()
			}
		})
	}
	a.SyncDesktop()
}
