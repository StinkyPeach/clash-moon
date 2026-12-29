package pages

import (
	"bytes"
	"cmp"
	"encoding/base64"
	"image"
	"image/png"
	"net"
	"strconv"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	"clash-moon/internal/platform"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

func (a *State) renderSettings() {
	c := ui.Current()
	tr := locales.In(c.Locale())
	widgets.Row(24).Style(s.BorderWidth(1), s.BorderColor(widgets.Edge)).Style(s.BorderWidth(0, 0, 1, 0)).Children(func() {
		for i, name := range []string{"通用", "窗口与托盘", "关于"} {
			widgets.Tab(name, i == a.Settings.Tab, func() { a.Settings.Tab = i })
		}
	})
	f := a.Forms[config.App]
	unit := func(k, name, suffix string) {
		a.Setting(k, name, func() {
			a.EditField(k, name, "", 112)
			if suffix != "" {
				widgets.Meta(suffix)
			}
		})
	}

	switch a.Settings.Tab {
	case 0:
		a.Block(tr.GeneralPreferences(), func() {
			a.Option("language", "语言", "简体中文", "繁體中文", "English", "跟随系统")
			a.Check("autoStart", tr.LaunchAtLogin())
			a.Check("updateSubs", tr.UpdateProfilesOnStartup())
			a.Check("autoCheck", tr.CheckForUpdatesAutomatically())
			a.Check("autoDownload", tr.AutoDownload(), !f.On("autoCheck"))
			unit("ipRefreshMinutes", "IP 信息刷新间隔", tr.Min())
		})
		a.Block(tr.Subscription(), func() {
			unit("subTimeout", "订阅超时时间", tr.S())
			unit("aliases", "YAML 别名解析上限", "")
		})
		a.Block(tr.LatencyTests(), func() {
			a.Scalar("testUrl", tr.TestUrl(), "https://www.gstatic.com/generate_204", 460)
			unit("concurrency", "延迟测试并发数", "")
			unit("timeout", "延迟测试超时", tr.Ms())
		})
		a.Block(tr.Terminal(), func() {
			a.Setting("shell", tr.Shell(), func() {
				a.Pick("shell", "环境变量类型", 168, "PowerShell", "CMD", "Bash / Zsh")
				widgets.Button("clipboard", tr.Copy(), false, func() {
					v, err := a.Saved.Terminal(f["shell"])
					if err != nil {
						a.Failure(err.Error())
						return
					}
					mygo.Clipboard.WriteText(v)
					a.Success("已复制代理环境变量")
				})
			})
		})
		a.Block(tr.AppManagement(), func() {
			a.Setting("reset", tr.ResetApp(), func() {
				widgets.Button("", tr.Reset(), false, func() {
					a.Confirm("重置软件", locales.Messages.ConfirmReset, "重置", func() {
						a.Perform("已重置", a.Engine.Reset, func() {
							a.Forms = a.Saved.Copy().Forms
							a.SetLanguage(a.Forms[config.App]["language"])
							a.Extra = map[string]string{}
							a.Navigate(config.Overview)
						})
					})
				}).Style(s.TextColor(widgets.Red), s.Background(widgets.Hex("#fceeee")))
			})
			a.Setting("exit", tr.QuitApp(), func() {
				widgets.Button("", tr.QuitApp(), false, a.ConfirmQuit)
			})
		})
	case 1:
		a.Block(tr.Window(), func() {
			a.Check("floating", tr.ShowFloatingWidget())
			a.Check("spin", tr.RotateIconBasedOnTrafficSpeed(), !f.On("floating"))
		})
		a.Block(tr.Tray(), func() {
			a.Check("hideTray", tr.DisableTrayIcon())
			if f.On("hideTray") {
				return
			}
			a.Setting("custom", tr.CustomTrayIcon(), func() {
				states := []string{"默认图标", "系统代理", "虚拟网卡", "同时开启"}
				v := states[a.Settings.IconState]
				key := "icon." + v
				img := assets.TrayIcon
				if data := f[key]; data != "" {
					if a.Settings.Icons[data] == nil {
						// Only the selected tray preview is visible.
						clear(a.Settings.Icons)
						raw, _ := base64.StdEncoding.DecodeString(data)
						a.Settings.Icons[data], _ = ui.DecodeImage(raw)
					}
					if a.Settings.Icons[data] != nil {
						img = a.Settings.Icons[data]
					}
				}
				ui.Image(func() ui.ImageSource { return img }).Style(s.Width(30), s.Height(30))
				widgets.SelectBox("图标状态", &v, states, 135).OnChange(func() {
					for i, x := range states {
						if x == v {
							a.Settings.IconState = i
						}
					}
				})
				widgets.Button("", tr.ChooseIcon(), false, func() {
					a.File("选择托盘图标", func(_ string, b []byte) {
						info, _, err := image.DecodeConfig(bytes.NewReader(b))
						if err != nil || info.Width > 2048 || info.Height > 2048 {
							a.Notify("请使用尺寸不超过 2048 的 PNG 或 JPEG 图片")
							return
						}
						img, _, err := image.Decode(bytes.NewReader(b))
						if err != nil {
							a.Failure("图标无法读取")
							return
						}
						var buf bytes.Buffer
						if png.Encode(&buf, img) == nil {
							f[key] = base64.StdEncoding.EncodeToString(buf.Bytes())
						}
					})
				})
				if f[key] != "" {
					widgets.Button("", tr.Restore(), false, func() { delete(f, key); clear(a.Settings.Icons) })
				}
			})
		})
	case 2:
		a.Block(tr.App(), func() {
			widgets.Row(8).Style(s.Height(56)).Children(func() {
				ui.Image(func() ui.ImageSource { return assets.Cat }).Style(s.Width(30), s.Height(30))
				widgets.Title("Clash Moon")
				widgets.Space()
				widgets.Meta("v" + a.Updates.Version)
				a.updateButton(tr)
			})
			a.updateInfo(tr)
			a.Setting("core", tr.MihomoCore(), func() {
				widgets.Link(cmp.Or(a.Status.Version, "内核设置"), func() { a.Navigate(config.Kernel) })
				widgets.Button("refresh", tr.RestartCore(), false, a.Restart)
			})
		})
	}
}

func (a *State) ConfirmQuit() {
	a.Confirm("退出应用", locales.Messages.TheSystemProxyWillBeRestoredAndMihomoWillStop, "退出", mygo.App.Quit)
}

func (a *State) renderKernel() {
	c := ui.Current()
	tr := locales.In(c.Locale())
	f := a.Forms[config.Kernel]
	a.Block("", func() {
		widgets.Row(8).Style(s.Height(49)).Children(func() {
			widgets.Icon("chip", 18, widgets.Accent)
			widgets.Title("Mihomo")
			widgets.Pill(cmp.Or(a.Status.Version, "—"), false)
			widgets.Space()
			widgets.Button("refresh", tr.RestartCore(), false, a.Restart).Disabled(a.Busy)
		})
	})
	a.Block("", func() {
		for i, k := range []string{"mixed", "socks", "http"} {
			name := []string{tr.MixedPort(), tr.SocksPort(), tr.HttpPort()}[i]
			a.Setting(k, name, func() {
				a.EditField(k, name, "", 104).Disabled(!f.On(k + "On"))
				widgets.Tool("shuffle", tr.Randomize()+widgets.OptionLabel(c.Locale(), name), func() {
					PerformPort(a, k)
				}).Disabled(!f.On(k + "On"))
				widgets.Toggle("on", tr.Enable()+widgets.OptionLabel(c.Locale(), name), f.On(k+"On"), func(v bool) { f.Flag(k+"On", v) })
			})
		}
		a.Scalar("listen", tr.ListenAddress(), "默认", 330)
		a.Setting("secret", tr.ApiSecret(), func() {
			widgets.Tool("refresh", tr.GenerateSecret(), func() { f["secret"] = platform.RandomID() })
			v := f["secret"]
			if a.Settings.ShowSecret {
				a.EditField("secret", tr.ApiSecret(), "", 250)
			} else {
				w := func() float32 { return min(250, max(100, a.width.Get()-218)) }
				widgets.Password(&v, widgets.Field{Variant: widgets.Filled}, tr.ShowPassword(), tr.HidePassword()).Label(tr.ApiSecret()).Style(s.Width(w)).OnChange(func() { f["secret"] = v })
			}
			widgets.Tool("eye", tr.ShowOrHideSecret(), func() { a.Settings.ShowSecret = !a.Settings.ShowSecret })
		})
		a.Check("ipv6", "IPv6")
		a.Check("lan", tr.AllowLanConnections())
		a.ListEdit("allow", tr.AllowedIpRanges(), "IP 段")
		a.ListEdit("deny", tr.BlockedIpRanges(), "IP 段")
		a.ListEdit("users", tr.Authentication(), "")
		a.ListEdit("skip", tr.SkipAuthenticationFor(), "IP 段")
	})
	a.Block("", func() {
		a.Check("rtt", tr.Use1RttLatencyTests())
		a.Check("concurrent", tr.TcpConcurrency())
		a.Check("rememberNode", tr.RememberSelectedNodes())
		a.Check("fakeIP", tr.StoreFakeIps())
		a.Scalar("days", tr.LogRetentionDays(), "7", 104)
		a.Scalar("size", tr.LogSizeLimitMb(), "10", 104)
		a.Check("noFile", tr.DisableCoreLogFiles())
		a.Option("level", "日志等级", "调试", "信息", "警告", "错误", "静默")
		a.Option("process", "查找进程", "自动", "始终", "从不")
	})
}

func PerformPort(a *State, key string) {
	var port int
	a.Perform("", func() error {
		l, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			return err
		}
		port = l.Addr().(*net.TCPAddr).Port
		return l.Close()
	}, func() { a.Forms[config.Kernel][key] = strconv.Itoa(port) })
}
