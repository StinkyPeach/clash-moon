package pages

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

func Render(a *State) {
	c := ui.Current()
	widgets.Apply()
	a.revision, a.live, a.edits, a.filters = ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	widgets.BindUpdates(widgets.Updates{Action: a.refresh, Edit: func() { bump(a.edits) }, Search: func() {
		if a.Page == config.Groups {
			a.Proxies.Refocus = true
		}
		bump(a.filters)
	}})
	ui.OnCleanup(func() {
		a.revision, a.live, a.edits, a.filters = nil, nil, nil, nil
		a.width, a.scrolls = nil, nil
	})
	ui.DynamicOn(a.revision.Get, func(int) { renderWindow(a) })
	widgets.ToastViewport(assets.Glyphs, locales.In(c.Locale()).Dismiss())
	ui.Watch(a.revision.Get, func(_, _ int) { a.Notifications() })
}

func renderWindow(a *State) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	rail := float32(248)
	if c.Locale() == "en" {
		rail = 276
	}
	if a.Slim {
		rail = 56
	}
	// Bind continuous dimensions to styles. Only a change of layout (such
	// as the number of columns) should replace controls during a resize.
	pad := ui.NewMemo(func() float32 {
		w := c.Size().Get().Width
		if w < 840 {
			return 10
		}
		return min(32, max(16, w*.02))
	})
	a.width = ui.NewMemo(func() float32 {
		return max(1, c.Size().Get().Width-rail-2*pad.Get()-15)
	})
	bg := widgets.Hex("#f6f8f9")
	if a.Page == config.Overview {
		bg = widgets.Hex("#f5f8f7")
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(bg), s.Font(assets.Family()), s.TextColor(widgets.Ink)).Children(func() {
		widgets.Flex(ui.Row().Style(s.Align(s.Stretch))).Children(func() {
			Rail(a, rail)
			pane := widgets.Flex(ui.Column()).Style(s.Padding(func() s.Edges {
				return s.Pad(0, pad.Get()+15, 0, pad.Get())
			}))
			dragging := ui.NewSignal(false)
			if a.Page == config.Subs && !a.Modal.Open && !a.Busy && !a.Closing {
				pane.OnFileDragOver(dragging.Set).OnFileDrop(func(files []string) {
					dragging.Set(false)
					if len(files) == 1 {
						ImportProfile(a, files[0])
					} else {
						a.Failure("请一次导入一个 YAML 文件")
					}
					a.refresh()
				})
			}
			pane.Children(func() {
				ui.Dynamic(func() {
					a.edits.Get()
					Heading(a)
				})
				if a.Status.Fault != "" {
					widgets.Row(8).Style(s.Background(widgets.Hex("#fceeee")), s.Radius(7)).Style(s.Padding(6, 10), s.Margin(0, 0, 10, 0)).Children(func() {
						widgets.Icon("warningSign", 16, widgets.Red)
						widgets.Flex(widgets.RawText(statusMessage(a.Status.Fault), 13, widgets.Red)).Style(s.MaxLines(2))
						if a.Status.PortConflict {
							if a.Dirty(config.Kernel) {
								widgets.Button("chip", tr.EditPorts(), false, func() { a.Navigate(config.Kernel) })
							} else {
								widgets.Button("shuffle", tr.FindFreePorts(), false, func() {
									a.Perform("已替换被占用的端口", a.Engine.RecoverPorts, func() {
										for _, k := range []string{"mixed", "socks", "http"} {
											a.Forms[config.Kernel][k] = a.Saved.Forms[config.Kernel][k]
										}
									})
								}).Disabled(a.Busy)
							}
						}
						widgets.Button("refresh", tr.Retry(), false, a.Restart)
					})
				}
				Body(a)
				ui.Show(dragging, ProfileDropOverlay)
			})
		})
		Footer(a)
		a.DialogView()
	})
}

func Body(a *State) {
	switch a.Page {
	case config.Groups:
		ui.DynamicOn(func() [2]int {
			return [2]int{a.filters.Get(), proxyColumns(a.width.Get())}
		}, func(key [2]int) { a.renderProxies(key[1]) })
		return
	case config.Rules:
		RuleBar(a)
	case config.Connections:
		ConnectionBar(a)
		if !a.Connections.Table {
			ui.Dynamic(func() { a.filters.Get(); a.renderConnections() })
			return
		}
	case config.Logs:
		LogBar(a)
		ui.Dynamic(func() { a.filters.Get(); a.renderLogs() })
		return
	}
	scroll := widgets.Flex(ui.ScrollView().Key(a.Page).TrackScroll(a.scroll(a.Page))).Style(s.MinHeight(0))
	scroll.Children(func() {
		ui.Column().Style(s.Gap(12), s.Padding(0, 0, 18, 0)).Children(func() {
			switch a.Page {
			case config.Overview:
				a.renderOverview()
			case config.Subs:
				a.renderSubscriptions()
			case config.Kernel, config.System, config.TUN, config.DNS, config.Sniff, config.App:
				Editor(a)
			case config.Rules:
				ui.Dynamic(func() { a.filters.Get(); a.renderRules() })
			case config.Connections:
				ui.Dynamic(func() { a.filters.Get(); a.renderConnections() })
			case config.Network:
				ui.DynamicOn(func() bool { return a.width.Get() >= 750 }, a.renderNetwork)
			}
		})
	})
}

func Heading(a *State) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	top, h := float32(20), float32(66)
	if a.Page == config.Overview {
		top = 16
		h = 60
	}
	widgets.Row(8).Style(s.Height(h), s.Padding(top, 0, h-top-34, 0)).Style(s.NoShrink(true)).Children(func() {
		widgets.Text(PageName(c.Locale(), a.Page), 24, widgets.Ink).Style(s.FontWeight(650), s.SingleLine(true)).Style(s.Shrink(1))
		widgets.Space()
		switch a.Page {
		case config.System, config.TUN, config.DNS, config.Sniff, config.App, config.Kernel:
			a.SaveButtons()
		case config.Groups:
			widgets.SelectBox("排序", &a.Proxies.Sort, []string{"订阅原序", "延迟升序", "延迟降序", "节点名称", "地区名称"}, 148)
		case config.Subs:
			remote := slices.ContainsFunc(a.Saved.Sources, func(p config.Source) bool { return p.URL != "" })
			widgets.ProgressButton("reload", tr.UpdateAll(), false, a.Subscriptions.RefreshingAll, func() { RefreshSources(a, "", false) }).Disabled(a.Busy || !remote || len(a.Subscriptions.Refreshing) > 0).DimDisabled(!a.Subscriptions.RefreshingAll)
		case config.Rules:
			widgets.Button("plus", tr.AddRule(), true, func() { AddRule(a) })
		case config.Connections:
			ConnectionTools(a)
		}
	})
}

func Footer(a *State) {
	c := ui.Current()
	widgets.Row(8).Style(s.Height(26), s.NoShrink(true)).Style(s.Background(widgets.Hex("#f1f3f5")), s.BorderWidth(1), s.BorderColor(widgets.Edge)).Style(s.BorderWidth(1, 0, 0, 0)).Style(s.Padding(0, 12, 0, 12)).Children(func() {
		tr := locales.In(c.Locale())
		label, fg := tr.MihomoStarting(), widgets.Muted
		if a.Status.Ready() {
			label = tr.MihomoRunning()
			fg = widgets.Accent
		} else if a.Status.Fault != "" {
			label = tr.CoreUnavailable()
			fg = widgets.Red
		}
		ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(fg))
		widgets.Text(label+tr.FooterMixedPort()+widgets.OptionLabel(c.Locale(), a.Saved.Port()), 11, widgets.Muted)
	})
}

func Editor(a *State) {
	switch a.Page {
	case config.System:
		a.renderSystemProxy()
	case config.TUN:
		a.renderTUN()
	case config.DNS:
		a.renderDNS()
	case config.Sniff:
		a.renderSniffer()
	case config.App:
		a.renderSettings()
	case config.Kernel:
		a.renderKernel()
	}
}
