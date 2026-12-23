package app

import (
	"cmp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	"clash-moon/internal/pages"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

const (
	menuWidth   = 268
	menuHeight  = 420
	detailWidth = 280
	menuGap     = 6
	menuInset   = 10
	flyoutWidth = menuWidth + menuGap + detailWidth + 2*menuInset
)

// One focusable surface keeps keyboard input and dismissal shared between
// the menu and its flyout. The transparent margin leaves room for shadows.
type trayMenu struct {
	a       *Host
	win     *mygo.Window
	left    bool
	section *ui.Signal[string]
	state   *ui.Signal[menuState]
	nodes   *ui.Signal[[]config.Node]
	cancel  func()
	pending bool
}

type menuState struct {
	mode, active, profile, node, testing, order string
	ready, fault, proxy, tun, floating, busy    bool
	updating, profiles                          int
}

func (a *Host) closeMenu() {
	if m := a.menu; m != nil && m.win != nil {
		m.win.Close()
	}
}

func (a *Host) toggleMenu() {
	if a.menu != nil {
		a.closeMenu()
		return
	}
	if a.Closing || a.Tray == nil {
		return
	}
	if a.Modal.Open {
		a.Show()
		return
	}
	anchor := a.Tray.Bounds()
	area := mygo.Screen.DisplayMatching(anchor).WorkArea
	left := anchor.X+anchor.Width/2 >= area.X+area.Width/2
	placement := mygo.PlacementTopStart
	if left {
		placement = mygo.PlacementTopEnd
	}
	if runtime.GOOS == "darwin" {
		placement = mygo.PlacementBottomStart
		if left {
			placement = mygo.PlacementBottomEnd
		}
	}
	m := &trayMenu{a: a, left: left}
	a.menu = m
	// Keep the native surface fixed. Resizing a tray-anchored window on
	// hover also repositions and repaints the primary menu on Windows.
	m.win = mygo.NewFlyout(mygo.FlyoutOptions{
		Tray: a.Tray, Placement: placement, Focusable: true, Hidden: true,
		Width: flyoutWidth, Height: menuHeight + 2*menuInset,
		Content: ui.View(m.view),
	})
	m.win.OnClosed(func() {
		if a.menu == m {
			a.menu = nil
			a.OnTrayRefresh = nil
		}
		m.win = nil
	})
	a.OnTrayRefresh = func(needsWindow bool) {
		if needsWindow {
			a.Show()
			return
		}
		m.sync()
	}
	m.win.Show()
}

func (a *Host) menuSnapshot() menuState {
	w := a.Saved
	name := ""
	if p := w.Current(); p != nil {
		name = p.Name
	}
	return menuState{mode: w.Mode, active: w.Active, profile: name, node: config.NodeLabel(a.Current().Name),
		ready: a.Status.Ready(), fault: a.Status.Fault != "", proxy: w.Enabled[config.System], tun: w.Enabled[config.TUN],
		floating: w.Forms[config.App].On("floating"), busy: a.Busy, testing: a.Proxies.TestingGroup, order: a.Proxies.Sort,
		updating: len(a.Subscriptions.Refreshing), profiles: len(w.Sources)}
}

func (v menuState) coreLabel(tr locales.Messages) string {
	if v.ready {
		return tr.MihomoRunning()
	}
	if v.fault {
		return tr.CoreUnavailable()
	}
	return tr.MihomoStarting()
}

func (m *trayMenu) sync() {
	if m.state == nil || m.pending {
		return
	}
	if m.state.Peek() == m.a.menuSnapshot() && (m.section.Peek() != config.Groups || config.SameNodes(m.nodes.Peek(), m.a.Status.Nodes)) {
		return
	}
	// Publish on the flyout's own UI context, even when the main window is minimized.
	m.pending = true
	m.win.Update(func() {
		m.pending = false
		if m.state != nil {
			m.state.Set(m.a.menuSnapshot())
			if m.section.Peek() == config.Groups {
				m.nodes.Set(m.a.Status.Nodes)
			}
		}
	})
}

func (m *trayMenu) stopHover() {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
}

func (m *trayMenu) open(section string) {
	m.stopHover()
	prev := m.section.Peek()
	if prev == section {
		return
	}
	if section == config.Groups {
		m.nodes.Set(m.a.Status.Nodes)
	}
	m.section.Set(section)
	if prev == config.Groups {
		m.nodes.Set(nil)
	}
}

func (m *trayMenu) hover(section string) func(bool) {
	c := ui.Current()
	return func(in bool) {
		m.stopHover()
		if in && m.section.Peek() != section {
			m.cancel = c.After(180*time.Millisecond, func() { m.cancel = nil; m.open(section) })
		}
	}
}

func (m *trayMenu) view() {
	widgets.ApplyFlyout()
	c := ui.Current()
	m.state = ui.NewSignal(m.a.menuSnapshot())
	m.section = ui.NewSignal("")
	m.nodes = ui.NewSignalFunc([]config.Node(nil), config.SameNodes)
	ui.OnCleanup(func() { m.stopHover(); m.state = nil; m.section = nil; m.nodes = nil })
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Font(assets.Family()), s.TextColor(widgets.Ink)).Children(func() {
		// Only the uncovered part of the surface dismisses the menu.
		ui.Box().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill)).OnClick(m.a.closeMenu)
		main := menuPanel(menuWidth).Style(s.Top(menuInset), s.Bottom(menuInset))
		if m.left {
			main.Style(s.Right(menuInset))
		} else {
			main.Style(s.Left(menuInset))
		}
		main.Children(func() {
			widgets.Flex(ui.ScrollView()).Children(func() {
				ui.Column().Children(func() { ui.DynamicOn(m.state.Get, m.primary) })
			})
		})
		ui.DynamicOn(m.section.Get, func(section string) {
			if section == "" {
				return
			}
			h := 300
			if section == config.Subs {
				h = 108 + min(5, max(1, len(m.a.Saved.Sources)))*34
			}
			panel := menuPanel(detailWidth).Style(s.Height(h), s.MaxHeight(s.Percent(94)))
			if section == config.Subs {
				// Keep short profile lists beside their trigger so the pointer
				// needn't cross other menu rows to reach them.
				panel.Style(s.Top(func() float32 {
					return max(menuInset, min(194, c.Size().Get().Height-float32(h)-menuInset-4))
				}))
			} else {
				panel.Style(s.Bottom(menuInset + 4))
			}
			if m.left {
				panel.Style(s.Left(menuInset))
			} else {
				panel.Style(s.Right(menuInset))
			}
			panel.OnHover(func(in bool) {
				if in {
					m.stopHover()
				}
			}).Children(func() {
				switch section {
				case config.Groups:
					m.picker()
				case config.Subs:
					ui.DynamicOn(m.state.Get, m.profiles)
				}
			})
		})
	})
	widgets.ToastViewport(assets.Glyphs, locales.In(c.Locale()).Dismiss())
}

func menuPanel(width int) ui.Element {
	return ui.Column().Style(s.Position(s.Absolute), s.Width(width), s.Padding(8), s.Radius(12), s.Background(widgets.White),
		s.BorderWidth(1), s.BorderColor(widgets.Edge), s.Shadow(s.BoxShadow{Y: 3, Blur: 10, Color: widgets.Ink.Alpha(.17)}))
}

func menuDivider() {
	ui.Box().Style(s.Height(1), s.Margin(4, 6), s.NoShrink(true), s.Background(widgets.Line))
}

func menuRow(label string, fn func()) ui.Element {
	return ui.ButtonBase().Label(label).OnClick(fn).Style(s.Height(34), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Start), s.Gap(10), s.Padding(0, 8), s.Radius(7),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(widgets.Hex("#e7f3ee"))), s.FocusVisible(s.Background(widgets.Mint)))
}

func menuText(label string, fg s.Color) ui.Element {
	return widgets.RawText(label, 13, fg).Style(s.SingleLine(true), s.FontWeight(500))
}

func (m *trayMenu) navigate(page string) {
	a := m.a
	a.Show()
	if page != "" && !a.Modal.Open {
		a.TrayAction(func() { a.Navigate(page) })
	}
}

func (m *trayMenu) primary(v menuState) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	a := m.a
	action := func(fn func()) func() {
		return func() {
			if !a.Busy {
				a.TrayAction(fn)
			}
		}
	}
	menuRow(tr.ShowMainWindow(), a.Show).Style(s.Height(56)).OnHover(m.hover("")).Children(func() {
		ui.Image(func() ui.ImageSource { return assets.Cat }).Style(s.Width(36), s.Height(36))
		ui.Column().Style(s.Gap(2)).Children(func() {
			widgets.RawText("Clash Moon", 17, widgets.Ink).Style(s.FontWeight(700))
			widgets.Row(6).Children(func() {
				dot := widgets.Muted
				if v.ready {
					dot = widgets.Hex("#20b569")
				} else if v.fault {
					dot = widgets.Red
				}
				ui.Box().Style(s.Width(7), s.Height(7), s.Background(dot), s.Radius(4))
				widgets.Meta(v.coreLabel(tr))
			})
		})
		widgets.Space()
		widgets.Icon("trayExternal", 17, widgets.Ink)
	})
	widgets.Row(3).Style(s.Height(36), s.Margin(5, 4), s.Padding(3), s.Radius(10), s.Background(widgets.Hex("#e6f1ec"))).OnHover(m.hover("")).Children(func() {
		for _, mode := range []string{"规则", "全局", "直连"} {
			label := widgets.OptionLabel(c.Locale(), mode)
			b := widgets.Flex(menuRow(label, action(func() { a.Mode(mode) }))).Style(s.Height(30), s.Justify(s.Center)).Disabled(v.busy).DimDisabled(false)
			fg := widgets.Muted
			if mode == v.mode {
				b.Style(s.Background(widgets.Accent), s.Hover())
				fg = widgets.White
			}
			b.Children(func() { menuText(label, fg).Style(s.FontWeight(600)) })
		}
	})
	toggle := func(icon, label string, on bool, fn func()) {
		menuRow(label, action(fn)).OnHover(m.hover("")).Disabled(v.busy).DimDisabled(false).Children(func() {
			widgets.Icon(icon, 18, widgets.Ink)
			menuText(label, widgets.Ink)
			widgets.Space()
			track := ui.Box().Style(s.Width(36), s.Height(19), s.Padding(2), s.Radius(10), s.Background(widgets.Hex("#c1ccc8")), s.Align(s.Start))
			if on {
				track.Style(s.Background(widgets.Accent), s.Align(s.End))
			}
			track.Children(func() {
				ui.Box().Style(s.Width(15), s.Height(15), s.Radius(8), s.Background(widgets.White), s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: widgets.Ink.Alpha(.16)}))
			})
		})
	}
	toggle("globe", tr.SystemProxy(), v.proxy, func() { a.Toggle(config.System, !v.proxy) })
	toggle("adapter", tr.Tun(), v.tun, func() { a.Toggle(config.TUN, !v.tun) })
	menuDivider()
	m.branch(config.Subs, "layers", tr.Subscription(), cmp.Or(v.profile, tr.NoActiveProfile()))
	m.branch(config.Groups, "network", tr.Proxies(), cmp.Or(v.node, tr.NoNodeSelected()))
	menuDivider()
	toggle("trayWidget", tr.ShowFloatingWidget(), v.floating, func() { a.SetFloating(!v.floating) })
	item := func(icon, label string, fn func()) ui.Element {
		return menuRow(label, fn).OnHover(m.hover("")).Children(func() {
			color := widgets.Ink
			if icon == "trayExit" {
				color = widgets.Red
			}
			widgets.Icon(icon, 18, color)
			menuText(label, widgets.Ink)
		})
	}
	menuDivider()
	item("gear", tr.SettingsLabel(), func() { m.navigate(config.App) })
	item("refresh", tr.RestartCore(), action(a.Restart)).Disabled(v.busy)
	item("trayExit", tr.TrayQuit(), func() { a.TrayAction(a.ConfirmQuit) })
}

func (m *trayMenu) branch(section, icon, label, value string) {
	active := func() bool { return m.section.Get() == section }
	b := menuRow(label, func() { m.open(section) }).OnHover(m.hover(section))
	b.Style(s.When(active, s.Background(widgets.Mint), s.Hover(s.Background(widgets.Mint))))
	b.Children(func() {
		ui.DynamicOn(active, func(on bool) {
			fg := widgets.Ink
			if on {
				fg = widgets.Accent
			}
			widgets.Icon(icon, 18, fg)
			menuText(label, fg)
			widgets.Flex(widgets.RawText(value, 12, widgets.Muted)).Style(s.SingleLine(true), s.TextAlign(s.End))
			widgets.Icon("chevron", 14, fg)
		})
	})
}

func menuLink(label, icon string, fn func()) {
	menuRow(label, fn).Children(func() {
		widgets.Icon(icon, 17, widgets.Muted)
		menuText(label, widgets.Ink)
		widgets.Space()
		widgets.Icon("trayArrow", 16, widgets.Accent)
	})
}

func (m *trayMenu) profiles(v menuState) {
	tr := locales.In(ui.Current().Locale())
	a := m.a
	widgets.Row(5).Style(s.Height(34), s.Padding(0, 8)).Children(func() {
		widgets.Title(tr.Subscription())
		widgets.Space()
		widgets.ProgressButton("reload", tr.UpdateAll(), false, a.Subscriptions.RefreshingAll, func() {
			a.TrayAction(func() { pages.RefreshSources(a.State, "", false) })
		}).Disabled(v.busy || v.updating != 0 || !slices.ContainsFunc(a.Saved.Sources, func(p config.Source) bool { return p.URL != "" }))
	})
	menuDivider()
	if len(a.Saved.Sources) == 0 {
		widgets.Meta(tr.NoProfiles()).Style(s.AlignSelf(s.Center))
		widgets.Space()
	} else {
		ui.List(a.Saved.Sources, func(p config.Source) string { return p.ID }, func(p config.Source, _ ui.ListRow) {
			on := p.ID == v.active
			widgets.Row(3).Children(func() {
				b := widgets.Flex(menuRow(p.Name, func() { a.TrayAction(func() { a.ActivateProfile(p.ID) }) })).Disabled(v.busy)
				if on {
					b.Style(s.Background(widgets.Mint), s.Hover())
				}
				b.Children(func() {
					if on {
						widgets.Icon("check", 15, widgets.Accent)
					} else {
						widgets.Icon("layers", 15, widgets.Muted)
					}
					widgets.Flex(menuText(p.Name, widgets.Ink)).Tooltip(p.Name)
				})
				if p.URL != "" {
					running := a.Subscriptions.Refreshing[p.ID]
					widgets.ProgressTool("reload", tr.Update()+p.Name, running, func() { a.TrayAction(func() { pages.RefreshOne(a.State, p.ID) }) }).Disabled(v.busy || running).DimDisabled(false)
				}
			})
		}).Style(s.Grow(1), s.MinHeight(0)).RowHeight(34)
	}
	menuDivider()
	menuLink(tr.ManageSubscriptions(), "layers", func() { m.navigate(config.Subs) })
}

type menuNode struct {
	name     string
	delay    int
	selected bool
}

func (m *trayMenu) picker() {
	tr := locales.In(ui.Current().Locale())
	a := m.a
	selected := ui.NewSignal("")
	choosing := ui.NewSignal(false)
	group := ui.NewMemoFunc(func() config.Node {
		nodes := m.nodes.Get()
		status := config.Status{Nodes: nodes}
		if name := selected.Get(); name != "" {
			if g := status.Find(name); len(g.All) > 0 {
				return g
			}
		}
		return status.Primary(m.state.Get().mode)
	}, func(a, b config.Node) bool {
		return a.Name == b.Name && a.Now == b.Now && a.Type == b.Type && slices.Equal(a.All, b.All)
	})
	widgets.Row(4).Style(s.Height(36)).Children(func() {
		widgets.Flex(menuRow(tr.TrayNodes(), func() { choosing.Set(!choosing.Peek()) })).Children(func() {
			widgets.RawText(func() string { return cmp.Or(group.Get().Name, tr.TrayNodes()) }, 15, widgets.Ink).Style(s.FontWeight(650), s.SingleLine(true), s.Shrink(1))
			ui.Icon(assets.Glyphs["chevron"]).Style(s.Rotate(90), s.FontSize(14), s.TextColor(widgets.Muted))
		})
		menuRow(tr.TestLatency(), func() {
			g := group.Peek()
			if g.Name != "" {
				a.TrayAction(func() { pages.TestGroup(a.State, g) })
			}
		}).Style(s.Gap(5)).Disabled(func() bool { return m.state.Get().busy || group.Get().Name == "" }).DimDisabled(false).Children(func() {
			ui.DynamicOn(func() bool { return m.state.Get().testing != "" }, func(on bool) { widgets.ProgressIcon("gauge", 17, widgets.Accent, on) })
			menuText(tr.TrayTest(), widgets.Accent)
		})
	})
	menuDivider()
	ui.Show(choosing, func() {
		names := func() []string {
			var result []string
			for _, n := range m.nodes.Get() {
				if len(n.All) > 0 {
					result = append(result, n.Name)
				}
			}
			return result
		}
		ui.List(names, func(name string) string { return name }, func(name string, _ ui.ListRow) {
			menuRow(name, func() { selected.Set(name); choosing.Set(false) }).Style(s.Width(s.Fill)).Children(func() {
				widgets.Icon("network", 16, widgets.Accent)
				widgets.Flex(menuText(name, widgets.Ink))
				ui.Show(func() bool { return name == group.Get().Name }, func() { widgets.Icon("check", 15, widgets.Accent) })
			})
		}).Style(s.Grow(1), s.MinHeight(0)).RowHeight(34)
	}, func() {
		ui.DynamicOn(func() string { return group.Get().Name }, func(name string) {
			if name == "" {
				ui.Column().Style(s.Grow(1), s.Justify(s.Center), s.Align(s.Center)).Children(func() { widgets.Meta(tr.NoNodesAvailable()) })
				return
			}
			a.nodeList(tr, group.Get, m.nodes.Get, m.state.Get)
		})
	})
	menuDivider()
	menuLink(tr.TrayManageGroups(), "network", func() { m.navigate(config.Groups) })
}

func menuDelays(nodes []config.Node) map[string]int {
	d := make(map[string]int, len(nodes))
	for _, n := range nodes {
		d[n.Name] = n.Delay
	}
	return d
}

func orderedMenuNodes(names []string, delays map[string]int, order string) []config.Node {
	list := make([]config.Node, 0, len(names))
	for _, name := range names {
		if delay, ok := delays[name]; ok {
			list = append(list, config.Node{Name: name, Delay: delay})
		}
	}
	pages.SortNodes(list, order)
	return list
}

func (a *Host) nodeList(tr locales.Messages, group func() config.Node, catalog func() []config.Node, state func() menuState) {
	query := ui.NewSignal("")
	ui.Row().Style(s.Height(32), s.Margin(3, 4, 6), s.Padding(0, 9), s.Gap(6), s.Radius(7), s.Align(s.Center), s.Background(widgets.Soft), s.FocusWithin(s.BorderColor(widgets.Accent)), s.BorderWidth(1), s.BorderColor(s.Transparent)).Children(func() {
		widgets.Icon("search", 15, widgets.Muted)
		ui.TextInputBase(query).Placeholder(tr.SearchNodes()).Label(tr.SearchNodes()).Style(s.Grow(1), s.MinWidth(0), s.FontSize(13)).FocusRing(false)
	})
	// Sort a private slice in subscription order, just like the proxy page.
	// Filtering the result doesn't sort again for every keystroke.
	order := ui.NewMemo(func() string { return state().order })
	ordered := ui.NewMemoFunc(func() []config.Node {
		return orderedMenuNodes(group().All, menuDelays(catalog()), order.Get())
	}, config.SameNodes)
	rows := ui.NewMemoFunc(func() []menuNode {
		nodes, current := ordered.Get(), group().Now
		filter := strings.ToLower(strings.TrimSpace(query.Get()))
		list := make([]menuNode, 0, len(nodes))
		for _, n := range nodes {
			if filter != "" && !strings.Contains(strings.ToLower(config.NodeLabel(n.Name)), filter) {
				continue
			}
			list = append(list, menuNode{n.Name, n.Delay, n.Name == current})
		}
		return list
	}, slices.Equal[[]menuNode])
	ui.Show(func() bool { return len(rows.Get()) == 0 }, func() { widgets.Meta(tr.NoMatchingNodes()).Style(s.AlignSelf(s.Center)) })
	list := ui.List(rows, func(n menuNode) string { return n.name }, func(n menuNode, _ ui.ListRow) {
		label := config.NodeLabel(n.name)
		b := menuRow(tr.Select()+label, func() {
			g := group()
			node := a.Status.Find(n.name)
			if !strings.EqualFold(g.Type, "selector") {
				ui.Current().AddToast(ui.Toast{Title: tr.TheCoreSelectsThisGroupAutomatically(), Timeout: 2 * time.Second})
				return
			}
			a.TrayAction(func() { a.SelectNode(g, node) })
		}).Style(s.Width(s.Fill), s.Height(30), s.Gap(7)).Disabled(func() bool { return n.delay < 0 || state().busy }).DimDisabled(false)
		fg := widgets.Ink
		if n.selected {
			b.Style(s.Background(widgets.Mint), s.Hover())
			fg = widgets.Accent
		}
		b.Children(func() {
			if n.selected {
				widgets.Icon("check", 14, widgets.Accent)
			} else {
				ui.Box().Style(s.Width(14))
			}
			widgets.Flag(n.name)
			widgets.Flex(menuText(label, fg)).Style(s.FontWeight(600)).Tooltip(label)
			delay, color := tr.Untested(), widgets.Muted
			if n.delay < 0 {
				delay, color = tr.Timeout(), widgets.Red
			} else if n.delay > 0 {
				delay, color = strconv.Itoa(n.delay)+" ms", widgets.Accent
				if n.delay > 150 {
					color = widgets.Hex("#ae720a")
				}
			}
			widgets.RawText(delay, 12, color).Style(s.FontFeatures("tnum"), s.FontWeight(550))
		})
	})
	list.Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Gap(1)).RowHeight(31)
}
