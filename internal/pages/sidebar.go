package pages

import (
	"cmp"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

var symbolsByPage = map[string]string{config.Overview: "grid", config.Groups: "network", config.System: "globe", config.TUN: "adapter", config.DNS: "server", config.Sniff: "radar", config.Subs: "layers", config.Rules: "fork", config.Connections: "chain", config.Logs: "logs", config.App: "gear", config.Kernel: "chip", config.Network: "route"}

func Rail(a *State, width float32) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	ui.Column().Style(s.Width(width), s.NoShrink(true), s.Background(widgets.Hex("#f1f6f4")), s.BorderWidth(1), s.BorderWidth(0, 1, 0, 0), s.BorderColor(widgets.Edge)).Children(func() {
		head := widgets.Row(4).Style(s.Height(56), s.Padding(0, 12, 0, 12))
		if a.Slim {
			head.Style(s.Direction(s.Vertical), s.Height(120)).Style(s.Padding(6))
		}
		head.Children(func() {
			brand := widgets.Clickable(tr.BackToOverview(), func() { a.Navigate(config.Overview) }).Style(s.Height(36), s.Gap(8)).Style(s.Justify(s.Start))
			if !a.Slim {
				widgets.Flex(brand)
			}
			brand.Children(func() {
				ui.Image(func() ui.ImageSource { return assets.Cat }).Style(s.Width(30), s.Height(30), s.NoShrink(true))
				if !a.Slim {
					// Header padding, two controls, gaps, and the cat are fixed.
					available := width - 24 - 2*34 - 2*4 - 30 - 8 - 1
					widgets.Text("Clash Moon", assets.BrandSize(available), widgets.Ink).Style(s.FontWeight(650), s.SingleLine(true)).Style(s.NoShrink(true))
				}
			})
			for _, key := range []string{"gear", "sidebar"} {
				label := "设置"
				if key == "sidebar" {
					label = "折叠导航栏"
					if a.Slim {
						label = "展开导航栏"
					}
				}
				b := widgets.Clickable(label, func() {
					if key == "gear" {
						a.Navigate(config.App)
					} else {
						a.Slim = !a.Slim
					}
				}).Tooltip(widgets.OptionLabel(c.Locale(), label)).Style(s.Width(34), s.Height(36), s.NoShrink(true)).Style(s.Justify(s.Center), s.Align(s.Center))
				if key == "gear" && a.Page == config.App || key == "sidebar" && a.Slim {
					b.Style(s.Background(widgets.Mint), s.Hover())
				}
				b.Children(func() {
					n := float32(19)
					if key == "sidebar" {
						n = 22
					}
					widgets.Icon(key, n, widgets.Hex("#366052"))
				})
			}
		})
		widgets.Flex(ui.ScrollView().TrackScroll(a.scroll("rail"))).Children(func() {
			col := ui.Column().Style(s.Gap(8), s.Padding(2, 16, 12, 10))
			if a.Slim {
				col.Style(s.Padding(4, 7), s.Gap(5))
			}
			col.Children(func() {
				if a.Slim {
					for _, p := range []string{config.Overview, config.Groups, config.Subs, config.System, config.TUN, config.DNS, config.Sniff, config.Network, config.Rules, config.Connections, config.Logs, config.Kernel} {
						b := widgets.Clickable(PageName(c.Locale(), p), func() { a.Navigate(p) }).Tooltip(PageName(c.Locale(), p)).Style(s.Height(40), s.Justify(s.Center), s.Align(s.Center))
						fg := widgets.Muted
						if a.Page == p {
							b.Style(s.Background(widgets.Accent), s.Hover())
							fg = widgets.White
						}
						b.Children(func() { widgets.Icon(symbolsByPage[p], 19, fg) })
					}
					return
				}
				b := widgets.Clickable("概览", func() { a.Navigate(config.Overview) }).Style(s.Height(40), s.Radius(10)).Style(s.Padding(0, 12, 0, 12), s.Gap(10)).Style(s.Margin(0, 0, 4, 0))
				fg := widgets.Ink
				if a.Page == config.Overview {
					fg = widgets.White
					b.Style(s.Background(widgets.Accent), s.Hover())
				}
				b.Children(func() {
					widgets.Icon("grid", 18, fg)
					widgets.Text(tr.Overview(), 14, fg).Style(s.FontWeight(600))
					widgets.Space()
					widgets.Icon("chevron", 15, fg)
				})
				widgets.Row(3).Style(s.Height(40), s.Padding(3)).Style(s.Radius(10), s.BorderWidth(1), s.BorderColor(widgets.Edge)).Style(s.Background(widgets.Hex("#e2ece7"))).Children(func() {
					for _, m := range []string{"规则", "全局", "直连"} {
						b := widgets.Flex(widgets.Clickable(m+"模式", func() { a.Mode(m) })).Style(s.Height(32), s.Radius(7))
						fg := widgets.Muted
						if a.Saved.Mode == m {
							b.Style(s.Background(widgets.Accent), s.Hover())
							fg = widgets.White
						}
						b.Children(func() { widgets.Text(m, 13, fg).Style(s.FontWeight(600)) })
					}
				})
				Pair(a, config.System, config.TUN)
				SourceTile(a)
				Pair(a, config.Groups, config.Rules)
				RateTile(a)
				Pair(a, config.DNS, config.Sniff)
				Pair(a, config.Kernel, config.Logs)
			})
		})
	})
}

func Pair(a *State, left, right string) {
	c := ui.Current()
	widgets.Row(8).Style(s.Height(68)).Children(func() {
		for _, p := range []string{left, right} {
			active := a.Page == p
			fg, bg, ic := widgets.Ink, widgets.White, widgets.Muted
			if active {
				fg = widgets.White
				bg = widgets.Accent
				ic = widgets.White
			}
			border := widgets.Edge
			if active && (p == config.System || p == config.TUN || p == config.DNS || p == config.Sniff) {
				fg, bg, ic, border = widgets.Accent, widgets.White, widgets.Accent, widgets.Accent
			}
			tile := widgets.Flex(ui.Box().Key(p)).Style(s.Height(68), s.BorderWidth(1), s.BorderColor(border)).Style(s.Radius(10), s.Background(bg))
			tile.Children(func() {
				label := PageName(c.Locale(), p)
				counter := ""
				isToggle := false
				switch p {
				case config.Groups:
					label = "代理组"
					counter = strconv.Itoa(NodeCount(a))
				case config.Rules:
					label = "规则"
					counter = strconv.Itoa(len(a.Status.Rules))
				case config.Logs:
					label = "日志"
				case config.Kernel:
					label = "内核"
					counter = cmp.Or(a.Status.Version, "—")
				default:
					isToggle = true
				}

				b := widgets.Clickable(locales.In(c.Locale()).Open()+PageName(c.Locale(), p), func() { a.Navigate(p) }).Style(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical)).Style(s.Padding(10, 12), s.Align(s.Stretch)).Style(s.Justify(s.SpaceBetween), s.Radius(10))
				if active {
					b.Style(s.Background(bg), s.Hover())
				}
				b.Children(func() {
					widgets.Row(2).Style(s.Height(20)).Children(func() {
						widgets.Icon(symbolsByPage[p], 18, ic)
						widgets.Space()
						if counter != "" {
							if p == config.Kernel {
								widgets.Text(counter, 10, widgets.Accent).Style(s.SingleLine(true), s.Padding(2, 5)).Style(s.Background(widgets.Mint), s.Radius(10))
							} else {
								widgets.Pill(counter, active)
							}
						}
					})
					widgets.Row(4).Children(func() {
						if c.Locale() == "en" {
							switch p {
							case config.DNS:
								label = "DNS"
							case config.Sniff:
								label = "嗅探"
							case config.Rules:
								label = "Rules"
							}
						}
						widgets.Text(label, 14, fg).Style(s.FontWeight(600), s.SingleLine(true))
						if p == config.Kernel {
							widgets.Text("Mihomo", 11, ic).Style(s.SingleLine(true))
						}
					})
				})
				if isToggle {
					// A short operation elsewhere must not dim every switch on the rail.
					widgets.Toggle("rail."+p, label, a.Saved.Enabled[p], func(v bool) { a.Toggle(p, v) }).Style(s.Position(s.Absolute), s.Top(8)).Style(s.Right(9)).Disabled(a.Busy).DimDisabled(false)
				}
			})
		}
	})
}

func SourceTile(a *State) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	p := a.Saved.Current()
	active := a.Page == config.Subs
	fg, bg := widgets.Ink, widgets.White
	if active {
		bg = widgets.Accent
		fg = widgets.White
	}
	name := tr.ManageSubscriptions()
	if p != nil {
		name = p.Name
	}
	ui.Box().Style(s.Height(82), s.BorderWidth(1), s.BorderColor(widgets.Edge), s.Background(bg), s.Radius(10)).Children(func() {
		b := widgets.Clickable(tr.Subscriptions(), func() { a.Navigate(config.Subs) }).Style(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical)).Style(s.Padding(10, 12), s.Align(s.Stretch)).Style(s.Justify(s.SpaceBetween))
		if active {
			b.Style(s.Background(bg), s.Hover())
		}
		b.Children(func() {
			widgets.Row(8).Style(s.Padding(0, 21, 0, 0)).Children(func() {
				widgets.Icon("layers", 18, fg)
				widgets.Flex(widgets.RawText(name, 14, fg)).Style(s.FontWeight(600), s.SingleLine(true)).Tooltip(name)
			})
			if p == nil {
				widgets.Text(tr.SelectOrImportAProfile(), 12, fg)
			} else {
				widgets.Row(2).Children(func() {
					widgets.Text(Quota(p, true), 11, fg).Style(s.SingleLine(true))
					widgets.Space()
					widgets.Text(Expiry(p), 11, fg).Style(s.SingleLine(true))
				})
				widgets.Meter(p.Used, p.Total, active, 6)
			}
		})
		refreshing := p != nil && a.Subscriptions.Refreshing[p.ID]
		unavailable := p == nil || p.URL == ""
		refresh := widgets.Clickable(tr.UpdateCurrentProfile(), func() {
			if p != nil {
				RefreshOne(a, p.ID)
			}
		}).Tooltip(tr.UpdateCurrentProfile()).Style(s.Width(30), s.Height(30), s.Justify(s.Center), s.Align(s.Center)).Style(s.Position(s.Absolute), s.Right(6)).Style(s.Top(4)).Disabled(unavailable || a.Busy || refreshing).DimDisabled(unavailable)
		if active {
			refresh.Style(s.Background(widgets.Accent), s.Hover(s.Background(s.Palette.AccentHover)))
		}
		refresh.Children(func() { widgets.ProgressIcon("reload", 16, fg, refreshing) })
	})
}

func RateTile(a *State) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	on := a.Page == config.Connections
	fg, bg := widgets.Ink, widgets.White
	if on {
		fg = widgets.White
		bg = widgets.Accent
	}
	icon, arrow, stroke := widgets.Muted, widgets.Accent, widgets.Hex("#39a984")
	if on {
		icon, arrow, stroke = widgets.White, widgets.White, widgets.White
	}
	b := widgets.Clickable(tr.Connections(), func() { a.Navigate(config.Connections) }).Style(s.Height(93), s.Direction(s.Vertical)).Style(s.Justify(s.Start), s.Align(s.Stretch)).Style(s.Radius(10), s.Overflow(s.Clip)).Style(s.BorderWidth(1), s.BorderColor(widgets.Edge), s.Padding(10, 0, 0, 0)).Style(s.Gap(6))
	b.Style(s.Background(bg))
	if on {
		b.Style(s.Hover())
	}
	b.Children(func() {
		widgets.Row(8).Style(s.Height(20), s.Padding(0, 12, 0, 12)).Children(func() {
			widgets.Icon("chain", 19, icon)
			widgets.Text(tr.Connections(), 14, fg).Style(s.FontWeight(600))
			widgets.Space()
			widgets.Pill(func() string {
				a.live.Get()
				return strconv.Itoa(len(a.Status.Live))
			}, on)
		})
		widgets.Row(3).Style(s.Height(17), s.Padding(0, 12, 0, 12)).Children(func() {
			for i, key := range []string{"rateUp", "rateDown"} {
				if i == 1 {
					widgets.Space()
				}
				widgets.Icon(key, 14, arrow)
				widgets.RawText(func() string {
					a.live.Get()
					up, down := a.Speeds()
					return widgets.Rate([2]int64{up, down}[i]) + " MB/s"
				}, 12, fg).Style(s.FontWeight(550), s.SingleLine(true))
			}
		})
		plot := ui.Box().Style(s.Height(32), s.Width(s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			DrawRailChart(a, p, r, a.Status.History, stroke)
		})
		ui.Watch(a.live.Get, func(_, _ int) { plot.Repaint() })
	})
}
