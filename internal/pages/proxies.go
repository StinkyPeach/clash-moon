package pages

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

func proxyColumns(width float32) int {
	if width <= 450 {
		return 1
	}
	if width <= 670 {
		return 2
	}
	return 3
}

type proxySection struct {
	group config.Node
	nodes []config.Node
	areas []string
}

func (a *State) renderProxies() {
	c := ui.Current()
	tr := locales.In(c.Locale())
	if a.Saved.Current() == nil || len(a.Status.Nodes) == 0 {
		widgets.Empty("network", tr.NoNodesAvailable(), tr.ActivateAParsedProfileFirst())
		widgets.Button("layers", tr.ManageSubscriptions(), true, func() { a.Navigate(config.Subs) }).Style(s.AlignSelf(s.Center))
		return
	}
	table := make(map[string]config.Node, len(a.Status.Nodes))
	var groups []config.Node
	for _, n := range a.Status.Nodes {
		table[n.Name] = n
		if len(n.All) > 0 && (n.Name != "GLOBAL" || a.Saved.Mode == "全局") {
			groups = append(groups, n)
		}
	}
	if len(groups) == 0 && len(table["GLOBAL"].All) > 0 {
		groups = append(groups, table["GLOBAL"])
	}
	if a.Saved.Mode == "全局" {
		slices.SortStableFunc(groups, func(x, y config.Node) int {
			if x.Name == "GLOBAL" {
				return -1
			}
			if y.Name == "GLOBAL" {
				return 1
			}
			return 0
		})
	}

	sections := make([]proxySection, len(groups))
	for index, g := range groups {
		nodes := make([]config.Node, 0, len(g.All))
		areas := []string{"全部地区"}
		for _, name := range g.All {
			n, ok := table[name]
			if !ok {
				continue
			}
			if !a.Proxies.Filters[g.Name] {
				nodes = append(nodes, n)
				continue
			}
			code, area := config.NodeRegion(name)
			if !slices.Contains(areas, area) {
				areas = append(areas, area)
			}
			if (a.Proxies.Region == "全部地区" || area == a.Proxies.Region) && widgets.Match(a.Proxies.Query, config.NodeLabel(name), code, area, widgets.OptionLabel(c.Locale(), area), n.Type) {
				nodes = append(nodes, n)
			}
		}
		if !a.Proxies.Folded[g.Name] {
			SortNodes(nodes, a.Proxies.Sort)
		}

		sections[index] = proxySection{g, nodes, areas}
	}

	// Crossing a column breakpoint only changes how the sorted nodes
	// are packed into rows. Keep the filtered sections across resizes.
	ui.DynamicOn(func() int { return proxyColumns(a.width.Get()) }, func(cols int) {
		a.renderProxyRows(sections, cols)
	})
}

func (a *State) renderProxyRows(sections []proxySection, cols int) {
	tr := locales.In(ui.Current().Locale())
	type groupRow struct {
		group int
		start int // -1 for the group header and optional filter
	}
	rowCount := len(sections)
	for _, part := range sections {
		if !a.Proxies.Folded[part.group.Name] {
			rowCount += (len(part.nodes) + cols - 1) / cols
		}
	}
	rows := make([]groupRow, 0, rowCount)
	locate := -1
	for index, part := range sections {
		g, nodes := part.group, part.nodes
		rows = append(rows, groupRow{index, -1})
		if a.Proxies.Folded[g.Name] {
			continue
		}
		if a.Proxies.Locate == g.Name {
			for i, n := range nodes {
				if n.Name == g.Now {
					locate = len(rows) + i/cols
					break
				}
			}
		}
		for start := 0; start < len(nodes); start += cols {
			rows = append(rows, groupRow{index, start})
		}
	}
	a.Proxies.Locate = ""

	list := ui.List(rows, func(item groupRow) groupRow { return item }, func(item groupRow, row ui.ListRow) {
		part := sections[item.group]
		g := part.group
		if item.start < 0 {
			ui.Column().Key(g.Name).Style(s.Gap(8)).Children(func() {
				GroupHeader(a, g, len(part.nodes), part.areas)
				if len(part.nodes) == 0 && !a.Proxies.Folded[g.Name] {
					widgets.Empty("search", tr.NoMatchingNodes(), tr.TryADifferentKeywordOrRegion())
				}
			})
			return
		}
		ui.Row().Key(g.Name).Style(s.Gap(8), s.Align(s.Stretch)).Children(func() {
			for col := range cols {
				i := item.start + col
				widgets.Flex(ui.Column().Key(col)).Children(func() {
					if i < len(part.nodes) {
						NodeCard(a, g, part.nodes[i])
					}
				})
			}
		})
	})
	list.Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0), s.Gap(8), s.Padding(0, 0, 18, 0)).EstimatedRowHeight(62).Element.TrackScroll(a.scroll(config.Groups))
	if locate >= 0 {
		list.ScrollTo(locate, s.Center)
	}
}

func NodeCount(a *State) int {
	if a.Saved.Current() == nil {
		return 0
	}
	n := 0
	for _, node := range a.Status.Nodes {
		if len(node.All) == 0 && !slices.Contains([]string{"DIRECT", "REJECT", "COMPATIBLE", "PASS", "REJECT-DROP", "GLOBAL"}, node.Name) {
			n++
		}
	}
	return n
}

func latency(n int) string {
	if n < 0 {
		return "超时"
	}
	if n == 0 {
		return "未测速"
	}
	return fmt.Sprintf("%d ms", n)
}

func GroupHeader(a *State, g config.Node, count int, areas []string) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	fold := func() { a.Proxies.Folded[g.Name] = !a.Proxies.Folded[g.Name] }
	widgets.Panel().Style(s.Height(62), s.Padding(0, 12, 0, 12)).Style(s.Justify(s.Center)).Children(func() {
		widgets.Row(4).Children(func() {
			widgets.Flex(widgets.Clickable(tr.ExpandOrCollapseItem()+g.Name, fold)).Style(s.Direction(s.Vertical), s.Align(s.Start)).Style(s.Gap(3), s.Height(52)).Children(func() {
				widgets.RawText(g.Name, 15, widgets.Ink).Style(s.FontWeight(600), s.SingleLine(true))
				widgets.Row(6).Children(func() {
					widgets.Meta(g.Type)
					widgets.Flag(g.Now)
					widgets.RawText(config.NodeLabel(g.Now), 12, widgets.Muted).Style(s.SingleLine(true), s.Shrink(1))
				})
			})
			widgets.Pill(strconv.Itoa(count), false)
			widgets.Tool("search", tr.SearchNodes(), func() {
				a.Proxies.Filters[g.Name] = !a.Proxies.Filters[g.Name]
				a.Proxies.Folded[g.Name] = false
				a.Proxies.Query = ""
				a.Proxies.Region = "全部地区"
			})
			widgets.Tool("target", tr.LocateCurrentNode(), func() {
				a.Proxies.Query = ""
				a.Proxies.Region = "全部地区"
				a.Proxies.Folded[g.Name] = false
				a.Proxies.Locate = g.Name
			}).Disabled(g.Now == "")
			testing := a.Proxies.TestingGroup == g.Name && a.Busy
			widgets.ProgressTool("gauge", tr.TestLatency(), testing, func() {
				TestGroup(a, g)
			}).Disabled(a.Busy).DimDisabled(false)
			arrow := widgets.Tool("chevron", tr.ToggleExpanded(), fold)
			if !a.Proxies.Folded[g.Name] {
				arrow.Style(s.Rotate(90))
			}
		})
	})
	if a.Proxies.Folded[g.Name] {
		return
	}
	if a.Proxies.Filters[g.Name] {
		widgets.Row(8).Children(func() {
			widgets.Flex(ui.Column()).Children(func() {
				widgets.SearchField("搜索节点", &a.Proxies.Query, a.Proxies.Refocus)
				a.Proxies.Refocus = false
			})
			widgets.SelectBox("筛选地区", &a.Proxies.Region, areas, 120)
			widgets.Tool("close", tr.ClearFilters(), func() { a.Proxies.Query = ""; a.Proxies.Region = "全部地区" })
		})
	}
}

func (a *State) SelectNode(g, n config.Node) {
	if g.Now == n.Name {
		return
	}
	if n.Delay < 0 {
		a.Notify("节点已超时，请重新测速")
		return
	}
	if !strings.EqualFold(g.Type, "selector") {
		a.Notify("此代理组由内核自动选择")
		return
	}
	a.Perform("已切换节点", func() error { return a.Engine.Select(g.Name, n.Name) }, nil)
}

func NodeCard(a *State, g, n config.Node) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	selected := g.Now == n.Name
	label := config.NodeLabel(n.Name)
	over := ui.NewSignal(false)
	ui.Box().Key(n.Name).OnHover(over.Set).Style(s.Height(62)).Children(func() {
		b := widgets.Clickable(tr.Select()+label, func() {
			a.SelectNode(g, n)
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical)).Style(s.Align(s.Stretch), s.Padding(9, 12)).Style(s.Gap(5), s.BorderWidth(1), s.BorderColor(widgets.Edge)).Style(s.Radius(8))
		if selected {
			b.Style(s.Background(widgets.Mint), s.BorderWidth(2), s.BorderColor(widgets.Accent))
		}
		if n.Delay < 0 {
			b.Disabled(true)
		}
		b.Children(func() {
			widgets.Row(6).Style(s.Padding(0, 20, 0, 0)).Children(func() {
				widgets.Flag(n.Name)
				widgets.RawText(label, 14, widgets.Ink).Style(s.SingleLine(true), s.Shrink(1)).Tooltip(label)
				if selected {
					widgets.Icon("check", 15, widgets.Accent)
				}
			})
			widgets.Row(8).Children(func() {
				widgets.Meta(n.Type)
				if n.UDP {
					widgets.Meta("UDP")
				}
				widgets.Space()
				fg := widgets.Accent
				if n.Delay < 0 {
					fg = widgets.Red
				} else if n.Delay > 150 {
					fg = widgets.Hex("#93671e")
				}
				widgets.Text(latency(n.Delay), 12, fg).Style(s.Font(assets.CodeFamily()), s.FontWeight(600))
			})
		})

		ui.Show(over, func() {
			widgets.Tool("info", tr.NodeDetails(), func() {
				_, area := config.NodeRegion(n.Name)
				a.Details("节点详情", [][2]string{{"名称", label}, {"地区", area}, {"协议", n.Type}, {"延迟", latency(n.Delay)}, {"代理组", g.Name}})
			}).Style(s.Position(s.Absolute), s.Top(4)).Style(s.Right(4), s.Width(24), s.Height(24))
		})
	})
}

func TestGroup(a *State, g config.Node) {
	if a.Busy || a.Engine == nil {
		return
	}
	a.Proxies.TestingGroup = g.Name
	names := slices.Clone(g.All)
	e := a.Engine
	a.Perform("测速完成", func() error { return e.Test(names) }, nil)
}

func SortNodes(nodes []config.Node, order string) {
	if order == "订阅原序" {
		return
	}
	var col *collate.Collator
	if order == "节点名称" || order == "地区名称" {
		col = collate.New(language.SimplifiedChinese, collate.Numeric)
	}
	slices.SortStableFunc(nodes, func(a, b config.Node) int {
		switch order {
		case "节点名称":
			return col.CompareString(config.NodeLabel(a.Name), config.NodeLabel(b.Name))
		case "地区名称":
			_, x := config.NodeRegion(a.Name)
			_, y := config.NodeRegion(b.Name)
			return cmp.Or(col.CompareString(x, y), col.CompareString(config.NodeLabel(a.Name), config.NodeLabel(b.Name)))
		}
		if a.Delay <= 0 || b.Delay <= 0 {
			if a.Delay == b.Delay {
				return 0
			}
			if a.Delay <= 0 && b.Delay <= 0 {
				return cmp.Compare(b.Delay, a.Delay)
			}
			if a.Delay <= 0 {
				return 1
			}
			return -1
		}
		if order == "延迟降序" {
			return cmp.Compare(b.Delay, a.Delay)
		}
		return cmp.Compare(a.Delay, b.Delay)
	})
}
