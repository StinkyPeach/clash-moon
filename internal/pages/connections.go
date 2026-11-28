package pages

import (
	"cmp"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/config"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

func List(a *State) []config.Connection {
	if a.Connections.Paused {
		return a.Connections.Frozen
	}
	if a.Connections.Closed {
		return a.Status.Past
	}
	return a.Status.Live
}

func Disconnect(a *State, id string) {
	a.Perform("连接已关闭", func() error { return a.Engine.Disconnect(id) }, func() {
		a.Connections.Frozen = slices.DeleteFunc(a.Connections.Frozen, func(v config.Connection) bool { return id == "" || v.ID == id })
	})
}

func (a *State) renderConnections() {
	c := ui.Current()
	tr := locales.In(c.Locale())
	source := List(a)
	rows := make([]int, 0, len(source))
	for i, r := range source {
		m := r.Metadata
		if a.Connections.ConnSearch == "" || widgets.Match(a.Connections.ConnSearch, r.Target(), m.DestinationIP, m.Process, m.Network, m.Type, r.Rule, r.RulePayload, strings.Join(r.Chains, " ")) {
			rows = append(rows, i)
		}
	}
	if len(rows) == 0 {
		widgets.Empty("chain", tr.NoConnections(), tr.NoConnectionsMatchTheseFilters())
		return
	}
	key := func(r config.Connection) int64 {
		switch a.Connections.Order {
		case "上传量":
			return r.Upload
		case "下载量":
			return r.Download
		case "上传速度":
			return r.UpSpeed
		case "下载速度":
			return r.DownSpeed
		}
		if a.Connections.Closed {
			return r.Closed.UnixNano()
		}
		return r.Start.UnixNano()
	}
	slices.SortStableFunc(rows, func(i, j int) int {
		x, y := source[i], source[j]
		if a.Connections.Ascending {
			return cmp.Compare(key(x), key(y))
		}
		return cmp.Compare(key(y), key(x))
	})
	drawRow := func(r config.Connection) {
		m := r.Metadata
		labels := make([]string, len(r.Chains))
		for i, name := range r.Chains {
			labels[i] = config.NodeLabel(name)
		}
		chain := strings.Join(labels, " → ")
		proto := m.Type + " (" + strings.ToUpper(m.Network) + ")"
		stamp := r.Start
		if a.Connections.Closed {
			stamp = r.Closed
		}
		detail := func() {
			info := [][2]string{{"目标", r.Target()}, {"目标地址", m.DestinationIP + ":" + m.DestinationPort}, {"来源", m.SourceIP}, {"进程", m.Process}, {"协议", proto}, {"命中规则", r.Rule + " " + r.RulePayload}, {"代理链路", chain}, {"上传 / 下载", widgets.Amount(r.Upload) + " / " + widgets.Amount(r.Download)}, {"开始时间", r.Start.Local().Format(time.DateTime)}}
			if a.Connections.Closed {
				info = append(info, [2]string{"关闭时间", stamp.Local().Format(time.DateTime)})
			} else {
				info = append(info, [2]string{"上传 / 下载速度", widgets.Amount(r.UpSpeed) + "/s / " + widgets.Amount(r.DownSpeed) + "/s"})
			}
			a.Details("连接详情", info)
		}
		ui.Box().Key(r.ID).Children(func() {
			b := widgets.Clickable(tr.View()+r.Target(), detail).Style(s.Width(s.Fill), s.Height(74)).Style(s.Padding(0, 16, 0, 16), s.Gap(12)).Style(s.Radius(10), s.BorderWidth(1), s.BorderColor(widgets.Edge))
			b.Style(s.Background(widgets.White))
			if a.Connections.Table {
				b.Style(s.Height(48), s.Padding(0, 12, 0, 12)).Style(s.Gap(10)).Children(func() {
					values := []string{r.Target(), proto, chain, widgets.Amount(r.Upload), widgets.Amount(r.Download)}
					if !a.Connections.Closed {
						values = append(values, widgets.Amount(r.UpSpeed)+"/s", widgets.Amount(r.DownSpeed)+"/s")
					}
					values = append(values, stamp.Local().Format("15:04:05"))
					for _, v := range values {
						widgets.Flex(widgets.RawText(v, 12, widgets.Ink)).Style(s.SingleLine(true)).Tooltip(v)
					}
					ui.Box().Style(s.Width(30))
				})
			} else {
				b.Children(func() {
					widgets.Icon("monitor", 22, widgets.Accent)
					widgets.Flex(ui.Column()).Style(s.Gap(6)).Children(func() {
						widgets.Row(6).Style(s.Padding(0, 28, 0, 0)).Children(func() {
							ui.Show(func() bool { return a.width.Get() > 470 }, func() {
								widgets.Meta(m.SourceIP)
								widgets.Icon("chevron", 12, widgets.Muted)
							})
							widgets.Flex(widgets.RawText(r.Target(), 15, widgets.Ink)).Style(s.SingleLine(true))
							widgets.RawText(func() string {
								a.live.Get()
								return widgets.Age(tr, stamp)
							}, 12, widgets.Muted)
						})
						widgets.Row(6).Children(func() {
							widgets.Tag(proto)
							widgets.Tag(chain)
							widgets.Tag("↑ " + widgets.Amount(r.Upload) + "   ↓ " + widgets.Amount(r.Download))
							ui.Show(func() bool { return !a.Connections.Closed && a.width.Get() > 680 }, func() {
								widgets.Tag("↑ " + widgets.Amount(r.UpSpeed) + "/s   ↓ " + widgets.Amount(r.DownSpeed) + "/s")
							})
						})
					})
				})
			}
			if !a.Connections.Closed {
				widgets.Tool("close", tr.CloseConnection()+r.Target(), func() { Disconnect(a, r.ID) }).Style(s.Position(s.Absolute), s.Top(7)).Style(s.Right(7))
			}
		})
	}

	if !a.Connections.Table {
		list := ui.List(rows, func(i int) int { return i }, func(i int, row ui.ListRow) { drawRow(source[i]) })
		list.Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0), s.Gap(8)).RowHeight(74).Element.TrackScroll(a.scroll("live"))

		return
	}
	show := func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			if a.Connections.Table {
				widgets.Row(10).Style(s.Padding(0, 12, 0, 12)).Children(func() {
					for _, label := range Columns(a) {
						widgets.Flex(widgets.Meta(label))
					}
					ui.Box().Style(s.Width(30))
				})
			}
			for i, r := range rows {
				if i >= a.Limit(config.Connections) {
					a.More(config.Connections)
					break
				}
				drawRow(source[r])
			}
		})
	}
	ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(func() float32 { return max(a.width.Get()-4, 880) })).Children(show)
	})
}

func Columns(a *State) []string {
	v := []string{"目标", "协议", "链路", "上传量", "下载量"}
	if !a.Connections.Closed {
		return append(v, "上传速度", "下载速度", "开始时间")
	}
	return append(v, "关闭时间")
}

func ConnectionTools(a *State) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	ui.Show(func() bool { return a.width.Get() > 535 }, func() {
		totals := ui.NewMemo(func() [2]int64 {
			a.filters.Get()
			var up, down int64
			for _, r := range List(a) {
				up += r.Upload
				down += r.Download
			}
			return [2]int64{up, down}
		})
		widgets.Icon("rateUp", 16, widgets.Blue)
		widgets.RawText(func() string { return widgets.Amount(totals.Get()[0]) }, 12, widgets.Muted)
		widgets.Icon("rateDown", 16, widgets.Accent)
		widgets.RawText(func() string { return widgets.Amount(totals.Get()[1]) }, 12, widgets.Muted)
	})
	widgets.Tool("columns", tr.SwitchBetweenCardsAndTable(), func() { a.Connections.Table = !a.Connections.Table })
	if a.Connections.Closed {
		widgets.Tool("trash", tr.ClearHistory(), func() {
			a.Confirm("清空关闭记录", locales.Messages.ConfirmClearClosed, "清空", func() { a.Perform("已清空", func() error { return a.Engine.Clear(true) }, nil) })
		})
		return
	}
	k, label := "pause", "暂停刷新"
	if a.Connections.Paused {
		k = "play"
		label = "继续刷新"
	}
	widgets.Tool(k, label, func() {
		a.Connections.Paused = !a.Connections.Paused
		a.Connections.Frozen = nil
		if a.Connections.Paused {
			a.Connections.Frozen = slices.Clone(a.Status.Live)
		}
	})
	widgets.Tool("close", tr.CloseAllConnections(), func() {
		a.Confirm("关闭全部连接", locales.Messages.DisconnectAllWarning, "全部关闭", func() { Disconnect(a, "") })
	})
}

func ConnectionBar(a *State) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	widgets.Row(8).Style(s.Wrap(true), s.Margin(0, 0, 12, 0)).Children(func() {
		ui.DynamicOn(func() [2]int {
			a.live.Get()
			return [2]int{len(a.Status.Live), len(a.Status.Past)}
		}, func(_ [2]int) {
			widgets.Tab(tr.Active(len(a.Status.Live)), !a.Connections.Closed, func() { a.Connections.Closed = false; a.Connections.Paused = false; a.Connections.Frozen = nil })
			widgets.Tab(tr.Closed(len(a.Status.Past)), a.Connections.Closed, func() {
				a.Connections.Closed = true
				a.Connections.Paused = false
				a.Connections.Frozen = nil
				if strings.Contains(a.Connections.Order, "速度") {
					a.Connections.Order = "时间"
				}
			})
		})
		widgets.Search("筛选域名、进程、协议或链路", &a.Connections.ConnSearch).Style(s.MinWidth(138))
		options := []string{"时间", "上传量", "下载量"}
		if !a.Connections.Closed {
			options = append(options, "上传速度", "下载速度")
		}
		widgets.SelectBox("连接排序", &a.Connections.Order, options, 112)
		key := "sortDesc"
		if a.Connections.Ascending {
			key = "sortAsc"
		}
		widgets.IconButton(key, "反转排序", func() { a.Connections.Ascending = !a.Connections.Ascending }).Style(s.Background(widgets.White), s.BorderWidth(1), s.BorderColor(widgets.Edge))
	})
}
