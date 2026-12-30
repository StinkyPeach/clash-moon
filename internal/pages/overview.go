package pages

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	"clash-moon/internal/core"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

var overviewGradient = ui.GradientFill(ui.LinearGradient{From: widgets.Hex("#f0f9f6"), To: widgets.Hex("#b5e2d5"), Angle: 90})

func (a *State) renderOverview() {
	c := ui.Current()
	tr := locales.In(c.Locale())
	gap := ui.NewMemo(func() float32 { return min(16, max(12, c.Size().Get().Height*.016)) })
	ready := a.Saved.Current() != nil
	n := a.Current()

	ui.Column().Style(s.Gap(gap)).Children(func() {
		bannerPad := func() s.Edges { return s.Pad(0, min(32, max(16, a.width.Get()*.026))) }
		ui.Column().Style(s.Radius(10), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(widgets.Hex("#c7e4d8")), s.Height(84), overviewGradient, s.Justify(s.Center), s.Gap(6), s.Padding(bannerPad)).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Clip(r, 10, func() {
				for _, d := range []float32{24, 19, 14} {
					alpha := float32(1)
					if d > 14 {
						alpha = .22
					}
					p.Fill(ui.Rect{X: r.X + .7545*r.W - d, Y: r.Y + .29*r.H - d, W: 2 * d, H: 2 * d}, widgets.Hex("#fbfff0").Alpha(alpha), d)
				}
				// MyGo caches SVGs by pixel size. Stretch one raster across the
				// banner instead of rasterizing the mountains at every drag step.
				w, _ := assets.Peaks.Size()
				w = min(w, 4096/p.Scale()) // Painter.Image's SVG pixel limit at high DPI.
				p.Transform(ui.Matrix{A: r.W / w, D: 1, X: r.X, Y: r.Y}, func() {
					p.Image(assets.Peaks, ui.Rect{W: w, H: r.H}, ui.FillBox)
				})
			})
		}).Children(func() {
			widgets.Clickable(tr.OpenCoreSettings(), func() { a.Navigate(config.Kernel) }).Style(s.Height(24), s.AlignSelf(s.Start)).Style(s.BorderWidth(1), s.BorderColor(widgets.Hex("#c7e2d7")), s.Background(widgets.White.Alpha(.6))).Style(s.Padding(0, 7, 0, 7), s.Gap(5)).Children(func() {
				widgets.Text("Mihomo", 13, widgets.Ink).Style(s.FontWeight(600))
				widgets.Meta(cmp.Or(a.Status.Version, "—")).Style(s.Font(assets.CodeFamily()))
				widgets.Icon("chevron", 13, widgets.Accent)
			})
			widgets.Row(9).Style(s.Height(24)).Children(func() {
				widgets.Icon("shield", 15, widgets.Accent)
				widgets.Text(a.Saved.Mode+"模式", 13, widgets.Ink).Style(s.SingleLine(true))

				if a.Saved.Mode != "直连" {
					ui.Box().Style(s.Width(1), s.Height(15), s.Background(widgets.Hex("#a8cbbd")))
					name := cmp.Or(config.NodeLabel(n.Name), tr.NoNodeSelected())
					if !ready {
						name = tr.NoActiveProfile()
					}
					widgets.Clickable(name, func() {
						if ready {
							a.Navigate(config.Groups)
						} else {
							a.Navigate(config.Subs)
						}
					}).Style(s.Gap(6), s.Height(24)).Style(s.MinWidth(0), s.Shrink(1)).Children(func() {
						if n.Name != "" {
							widgets.Flag(n.Name)
						}
						widgets.RawText(name, 13, widgets.Ink).Style(s.FontWeight(600), s.SingleLine(true)).Style(s.Shrink(1))
						widgets.Icon("chevron", 13, widgets.Ink)
					})
				}
			})
		})
		stats := ui.NewMemo(func() [4][3]string {
			a.live.Get()
			up, down := a.Speeds()
			tcp, udp := 0, 0
			for _, v := range a.Status.Live {
				if v.Metadata.Network == "udp" {
					udp++
				} else {
					tcp++
				}
			}
			start, duration := "—", "00:00:00"
			if a.Status.Ready() {
				start = a.Status.Started.Format("15:04:05")
				sec := int64(time.Since(a.Status.Started).Seconds())
				duration = fmt.Sprintf("%02d:%02d:%02d", sec/3600, sec/60%60, sec%60)
			}
			return [4][3]string{
				{widgets.Rate(down), tr.TotalDownloaded(), widgets.Amount(a.Status.Down)},
				{widgets.Rate(up), tr.TotalUploaded(), widgets.Amount(a.Status.Up)},
				{strconv.Itoa(len(a.Status.Live)), fmt.Sprint("TCP  ", tcp), fmt.Sprint("UDP  ", udp)},
				{duration, tr.StartupTime(), start},
			}
		})
		cards := [...]struct{ title, icon, unit, bg, fg string }{
			{tr.DownloadRate(), "rateDown", "MB/s", "#e1f3e9", "#117856"},
			{tr.UploadRate(), "rateUp", "MB/s", "#e4effc", "#316faa"},
			{tr.ActiveConnections(), "chain", tr.ConnectionCountUnit(), "#efebfc", "#6b61ae"},
			{tr.Uptime(), "clock", "", "#f9eed9", "#93671e"},
		}
		kpi := ui.NewMemo(func() float32 {
			w := a.width.Get()
			if w < 370 {
				return 19
			}
			return min(32, max(23, w*.034))
		})
		cardHeight := func() float32 { return 89 + kpi.Get()*1.19 }
		cardPad := func() s.Edges { return s.Pad(12, min(22, max(10, a.width.Get()*.02)), 10) }
		card := func(i int) {
			v := cards[i]
			widgets.Panel().Style(s.Height(cardHeight), s.Padding(cardPad)).Children(func() {
				widgets.Row(4).Style(s.Height(26)).Children(func() {
					widgets.Text(v.title, 13, widgets.Muted).Style(s.FontWeight(600))
					widgets.Space()

					ui.Box().Style(s.Width(26), s.Height(26), s.Radius(7), s.Align(s.Center), s.Justify(s.Center), s.Background(widgets.Hex(v.bg))).Children(func() { widgets.Icon(v.icon, 16, widgets.Hex(v.fg)) })
				})
				widgets.Row(6).Style(s.Grow(1), s.Align(s.Baseline)).Children(func() {
					ui.Text(func() string { return stats.Get()[i][0] }).Style(s.FontSize(kpi), s.TextColor(widgets.Hex("#142e2b")), s.FontFeatures("tnum"), s.FontWeight(600), s.SingleLine(true))
					if v.unit != "" {
						widgets.Meta(v.unit).Style(s.SingleLine(true))
					}
				})
				widgets.Rule()
				widgets.Row(3).Style(s.Padding(7, 0, 0, 0)).Children(func() {
					widgets.RawText(func() string { return stats.Get()[i][1] }, 12, widgets.Muted).Style(s.SingleLine(true))
					widgets.Space()
					widgets.RawText(func() string { return stats.Get()[i][2] }, 12, widgets.Ink).Style(s.SingleLine(true))
				})
			})
		}
		ui.DynamicOn(func() int {
			w := a.width.Get()
			if w <= 680 || c.Locale() == "en" && w < 790 {
				return 2
			}
			return 4
		}, func(cols int) { widgets.Grid(4, cols, gap, card) })

		plotHeight := func() float32 { return min(232, max(136, c.Size().Get().Height*.19)) + 140 }
		pad := func() float32 { return min(24, max(14, (a.width.Get()+248)*.016)) }
		plotPad := func() s.Edges { return s.Pad(0, pad()) }
		ui.DynamicOn(func() bool { return a.width.Get() > 680 }, func(wide bool) {
			if !wide {
				widgets.Panel().Style(s.Height(plotHeight), s.Padding(plotPad)).Children(func() { Chart(a) })
				widgets.Panel().Style(s.Height(284), s.Padding(plotPad)).Children(func() { IpCard(a) })
				return
			}
			plotWidth := func() float32 {
				available := a.width.Get() - gap.Get()
				return min(available/2.7*1.7, available-320)
			}
			ui.Row().Style(s.Gap(gap), s.Align(s.Stretch)).Children(func() {
				widgets.Panel().Style(s.Width(plotWidth), s.Height(plotHeight), s.Padding(plotPad)).Children(func() { Chart(a) })
				widgets.Panel().Style(s.Grow(1), s.Basis(0)).Style(s.MinWidth(320), s.Padding(plotPad)).Children(func() { IpCard(a) })
			})
		})
		ui.DynamicOn(func() [2]bool {
			return [2]bool{a.width.Get() <= 420, a.width.Get() > 760}
		}, func(layout [2]bool) {
			stacked, inline := layout[0], layout[1]
			netInfo := func() {
				for _, pair := range [][2]string{{"当前节点", cmp.Or(config.NodeLabel(n.Name), "—")}, {"节点协议", cmp.Or(n.Type, "—")}, {"混合端口", a.Saved.Port()}} {
					r := widgets.Row(7)
					if !stacked {
						widgets.Flex(r)
					}
					r.Children(func() {
						widgets.Text(pair[0], 13, widgets.Muted).Style(s.SingleLine(true))
						if stacked {
							widgets.Space()
						}
						value := pair[1]
						if pair[0] == "混合端口" {
							value = widgets.OptionLabel(c.Locale(), value)
						}
						widgets.RawText(value, 13, widgets.Ink).Style(s.SingleLine(true)).Tooltip(value).Style(s.Shrink(1))
					})
				}
			}
			widgets.Panel().Style(s.Padding(func() s.Edges { return s.Pad(12, pad()) }), s.Gap(8)).Children(func() {
				widgets.Row(22).Style(s.Height(30)).Children(func() {
					widgets.Title(locales.In(c.Locale()).Network())
					if inline {
						netInfo()
					} else {
						widgets.Space()
					}
					widgets.Link(locales.In(c.Locale()).ProxyNodes(), func() { a.Navigate(config.Groups) })
				})
				if !inline {
					r := widgets.Row(6)
					if stacked {
						r.Style(s.Direction(s.Vertical)).Style(s.Align(s.Stretch))
					}
					r.Children(netInfo)
				}
			})
		})
	})
}

func IpCard(a *State) {
	// Traffic samples advance the countdown, but only a lookup or a change
	// of IP details needs to replace the card's controls.
	type details struct {
		exit     core.Exit
		message  string
		checking bool
	}
	ui.DynamicOn(func() details {
		a.live.Get()
		return details{a.Overview.Exit, a.Overview.IPMessage, a.Overview.Checking}
	}, func(_ details) { renderIPDetails(a) })
}

func renderIPDetails(a *State) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	x := a.Overview.Exit
	widgets.Row(8).Style(s.Height(50)).Children(func() {
		ui.Box().Style(s.Width(26), s.Height(26), s.Radius(7), s.Align(s.Center), s.Justify(s.Center), s.Background(widgets.Mint)).Children(func() { widgets.Icon("logPin", 16, widgets.Accent) })
		widgets.Title(tr.IpDetails())
		widgets.Space()
		widgets.Tool("refresh", tr.RefreshIpDetails(), a.Lookup).Tooltip(tr.QueryIpwhoIsThroughTheMixedPort()).Disabled(a.Overview.Checking || a.Saved.Mode == "直连" || a.Saved.Current() == nil)
	})
	widgets.Rule()
	ui.Column().Style(s.Grow(1), s.Gap(9), s.Justify(s.Center)).Children(func() {
		if x.IP == "" {
			label := cmp.Or(statusMessage(a.Overview.IPMessage), tr.NoExitIpAvailable())
			if a.Overview.Checking {
				label = tr.CheckingExitIp()
			} else if a.Saved.Mode == "直连" {
				label = tr.DirectModeHasNoProxyExitIp()
			} else if a.Saved.Current() == nil {
				label = tr.WaitingForAProfile()
			}
			widgets.Text(label, 13, widgets.Muted).Style(s.AlignSelf(s.Center))
			return
		}
		widgets.Row(6).Children(func() {
			widgets.Flag(x.Code)
			widgets.Text(x.Country, 14, widgets.Ink).Style(s.FontWeight(600), s.SingleLine(true)).Style(s.Shrink(1))
			widgets.Space()
			widgets.Meta("IP")
			ip, key, label := "••••••••", "eye", tr.ShowIpAddress()
			if a.Overview.Reveal {
				ip = x.IP
				key = "eyeOff"
				label = tr.HideIpAddress()
			}
			widgets.Text(ip, 13, widgets.Ink).Style(s.Font(assets.CodeFamily()), s.SingleLine(true)).Style(s.Shrink(1)).Tooltip(ip)
			widgets.Tool(key, label, func() { a.Overview.Reveal = !a.Overview.Reveal }).Style(s.Width(22), s.Height(22))
		})
		for _, v := range [][2]string{{tr.Asn(), fmt.Sprintf("AS%d", x.Connection.ASN)}, {tr.Isp(), x.Connection.ISP}, {tr.Organization(), x.Connection.Org}, {tr.Location(), widgets.OptionLabel(c.Locale(), x.City)}, {tr.TimeZone(), x.Timezone.ID}} {
			widgets.Row(8).Children(func() {
				widgets.Text(v[0], 13, widgets.Muted)
				widgets.Space()
				widgets.RawText(v[1], 13, widgets.Ink).Style(s.FontWeight(550), s.SingleLine(true)).Style(s.Shrink(1)).Tooltip(v[1])
			})
		}
	})
	widgets.Rule()
	widgets.Row(6).Style(s.Height(43)).Children(func() {
		widgets.Toggle("auto", tr.AutoRefreshIpDetails(), a.Overview.AutoIP, func(v bool) { a.Overview.AutoIP = v; a.UpdateIP() })
		widgets.RawText(func() string {
			a.live.Get()
			label := tr.AutoRefresh()
			if a.Overview.AutoIP && a.Saved.Current() != nil && a.Saved.Mode != "直连" && a.Status.Ready() {
				left := a.IPRemaining(time.Now())
				if a.Overview.Checking || a.Overview.LastIPCheck.IsZero() {
					left = a.Saved.IPRefreshInterval()
				}
				sec := int(math.Ceil(left.Seconds()))
				label += fmt.Sprintf(" · %02d:%02d", sec/60, sec%60)
			}
			return label
		}, 12, widgets.Muted).Style(s.SingleLine(true)).Tooltip(tr.IpRefreshHint(int(a.Saved.IPRefreshInterval() / time.Minute)))
		widgets.Space()
		coords := "—"
		if x.IP != "" {
			coords = fmt.Sprintf("%s, %.2f, %.2f", x.Code, x.Longitude, x.Latitude)
		}
		widgets.Meta(coords).Style(s.SingleLine(true), s.Shrink(1))
	})
}

func (a *State) CancelIPLookup() {
	if a.Overview.Cancel != nil {
		a.Overview.Cancel()
		a.Overview.Cancel = nil
	}
	a.Overview.Generation++
	a.Overview.Checking = false
	a.Overview.Reveal = false
}

func (a *State) InvalidateIP() {
	a.CancelIPLookup()
	a.Overview.Exit = core.Exit{}
	a.Overview.IPMessage = ""
	a.Overview.LastIPCheck = time.Time{}
}

func (a *State) IPRemaining(now time.Time) time.Duration {
	interval := a.Saved.IPRefreshInterval()
	if a.Overview.LastIPCheck.IsZero() {
		return 0
	}
	return max(0, a.Overview.LastIPCheck.Add(interval).Sub(now))
}

func (a *State) UpdateIP() {
	route := ipRoute{a.Saved.Active, a.Saved.Mode, a.Status.Primary(a.Saved.Mode).Now, a.Current().Name, a.Status.Started}
	if route != a.Overview.route || !a.Status.Ready() {
		a.InvalidateIP()
		a.Overview.route = route
	}
	if a.Page == config.Overview && a.Overview.AutoIP && !a.Overview.Checking && a.IPRemaining(time.Now()) == 0 {
		a.Lookup()
	}
}

func (a *State) Lookup() {
	if a.Win == nil || a.Overview.Checking || !a.Status.Ready() || a.Saved.Mode == "直连" || a.Saved.Current() == nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.Overview.Cancel = cancel
	a.Overview.Checking = true
	a.Overview.Generation++
	id, w, win := a.Overview.Generation, a.Saved, a.Win
	go func() {
		v, err := core.Lookup(w, ctx, mygo.App.Locale())
		cancel()
		win.Update(func() {
			defer a.tick()
			if a.Closing || id != a.Overview.Generation {
				return
			}
			a.Overview.Checking = false
			a.Overview.Exit = v
			a.Overview.IPMessage = ""
			a.Overview.LastIPCheck = time.Now()
			if err != nil {
				a.Overview.IPMessage = err.Error()
				a.Overview.Reveal = false
			}
		})
	}()
}
