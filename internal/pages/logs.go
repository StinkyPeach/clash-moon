package pages

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

func LogBar(a *State) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	widgets.Row(8).Style(s.Margin(0, 0, 12, 0)).Children(func() {
		widgets.Search("筛选日志", &a.Logs.LogSearch)
		widgets.SelectBox("日志等级", &a.Logs.Level, []string{"调试", "信息", "警告", "错误", "致命"}, 100)
		widgets.IconButton("logPin", tr.JumpToLatest(), func() {
			// The button refreshes the page before the next layout. Keep the
			// request on the scroll state shared by the old and new lists.
			a.scroll(config.Logs).ScrollTo(0, math.MaxFloat32)
		})
		widgets.IconButton("trash", tr.ClearLogs(), func() {
			a.Confirm("清空日志", locales.Messages.ClearAllLogsInThisWindow, "清空", func() { a.Perform("日志已清空", func() error { return a.Engine.Clear(false) }, nil) })
		}).Style(s.Background(widgets.White), s.TextColor(widgets.Red)).Style(s.BorderWidth(1), s.BorderColor(widgets.Edge))
	})
}

func (a *State) renderLogs() {
	c := ui.Current()
	tr := locales.In(c.Locale())
	levels := []string{"DEBUG", "INFO", "WARN", "ERROR", "FATAL"}
	threshold := slices.Index([]string{"调试", "信息", "警告", "错误", "致命"}, a.Logs.Level)
	levelIndex := func(level string) int {
		if i := slices.Index(levels, level); i >= 0 {
			return i
		}
		return 1
	}
	events := a.Status.Events
	var matches []int
	filtered := threshold > 0 || a.Logs.LogSearch != ""
	if filtered {
		for i, v := range events {
			if levelIndex(v.Level) >= threshold && (a.Logs.LogSearch == "" || widgets.Match(a.Logs.LogSearch, v.Level, v.Message)) {
				matches = append(matches, i)
			}
		}
	}
	count := len(events)
	if filtered {
		count = len(matches)
	}
	if count == 0 {
		widgets.Empty("logs", tr.NoLogs(), tr.NoEntriesMatchTheseFilters())
		return
	}
	indices := make([]int, count)
	for i := range indices {
		indices[i] = i
	}
	list := ui.List(indices, func(i int) int { return i }, func(i int, row ui.ListRow) {
		if filtered {
			i = matches[i]
		}
		v := events[i]
		n := levelIndex(v.Level)
		widgets.Panel().Style(s.Padding(11, 16), s.Gap(6)).Style(s.MinHeight(69)).Children(func() {
			widgets.Row(10).Children(func() {
				widgets.Text(v.Level, 14, []s.Color{widgets.Muted, widgets.Blue, widgets.Hex("#93671e"), widgets.Red, widgets.Red}[n]).Style(s.FontWeight(650))
				widgets.Meta(v.Time.Format("15:04:05"))
			})
			widgets.RawText(v.Message, 13, widgets.Ink).Style(s.Font(assets.CodeFamily())).Selectable()
		})
	})
	state := a.scroll(config.Logs)
	list.Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0), s.Gap(8)).EstimatedRowHeight(70).Element.TrackScroll(state)
	if ui.Untrack(func() bool { return state.Y() >= state.MaxY()-1 }) {
		list.FollowEnd()
	}
}
