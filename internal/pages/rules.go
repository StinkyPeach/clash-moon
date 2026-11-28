package pages

import (
	"cmp"
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/config"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

func ruleName(t string) string {
	return cmp.Or(map[string]string{"DOMAIN": "Domain", "DOMAIN-SUFFIX": "DomainSuffix", "DOMAIN-KEYWORD": "DomainKeyword", "MATCH": "Match"}[t], t)
}

func AddRule(a *State) {
	kind, val, target, pos := "域名后缀", "", "代理", "列表顶部"
	a.ShowDialog("添加规则", "保存规则", 470, func() {
		c := ui.Current()
		widgets.Meta(locales.In(c.Locale()).RuleType())
		widgets.SelectBox("规则类型", &kind, []string{"完整域名", "域名后缀", "域名关键词", "IPv4 网段"}, 240)
		widgets.Meta(locales.In(c.Locale()).MatchValue())
		widgets.Input("匹配内容", &val, map[string]string{"域名后缀": "example.com", "完整域名": "api.example.com", "域名关键词": "example", "IPv4 网段": "192.168.1.0/24"}[kind])
		widgets.Meta(locales.In(c.Locale()).TargetPolicy())
		widgets.SelectBox("目标策略", &target, []string{"代理", "DIRECT", "REJECT"}, 240)
		widgets.Meta(locales.In(c.Locale()).InsertAt())
		widgets.SelectBox("插入位置", &pos, []string{"列表顶部", "默认匹配之前"}, 240)
	}, func() {
		k := map[string]string{"完整域名": "DOMAIN", "域名后缀": "DOMAIN-SUFFIX", "域名关键词": "DOMAIN-KEYWORD", "IPv4 网段": "IP-CIDR"}[kind]
		w := a.Saved.Copy()
		if err := config.AddRule(&w, k, val, target, pos); err != nil {
			a.Modal.Err = err.Error()
			return
		}
		x, y, z := val, target, pos
		a.Perform("已添加规则", func() error { return a.Engine.Insert(k, x, y, z) }, func() { a.Modal.Open = false })
	})
}

func RuleBar(a *State) {
	items := []string{"全部类型"}
	for _, v := range a.Status.Rules {
		key := ruleName(v.Type)
		if !slices.Contains(items, key) {
			items = append(items, key)
		}
	}
	widgets.Row(8).Style(s.Margin(0, 0, 12, 0)).Children(func() {
		widgets.Search("筛选规则、类型或策略", &a.Rules.RuleSearch)
		widgets.SelectBox("规则类型", &a.Rules.RuleType, items, 160)
	})
}

func (a *State) renderRules() {
	c := ui.Current()
	tr := locales.In(c.Locale())
	var rows []config.Rule
	for _, r := range a.Status.Rules {
		if (a.Rules.RuleType == "全部类型" || a.Rules.RuleType == ruleName(r.Type)) && widgets.Match(a.Rules.RuleSearch, r.Payload, ruleName(r.Type), r.Proxy) {
			rows = append(rows, r)
		}
	}
	if len(rows) == 0 {
		widgets.Empty("fork", tr.NoMatchingRules(), tr.CheckTheFiltersOrTheActiveProfile())
		return
	}
	ui.Column().Style(s.Gap(8)).Children(func() {
		for i, r := range rows {
			if i >= a.Limit(config.Rules) {
				a.More(config.Rules)
				break
			}

			widgets.Panel().Key(r.Index).Style(s.Padding(12, 16), s.MinHeight(74)).Style(s.Justify(s.Center)).Children(func() {
				widgets.Row(14).Children(func() {
					widgets.Flex(ui.Column()).Style(s.Gap(5)).Children(func() {
						widgets.RawText(r.Payload, 15, widgets.Ink).Style(s.SingleLine(true)).Tooltip(tr.RuleNumber(r.Index+1, r.Payload))
						widgets.Row(6).Children(func() { widgets.Tag(ruleName(r.Type)); widgets.Tag(config.NodeLabel(r.Proxy)) })
					})
					if a.Saved.Mode != "规则" || r.Off {
						widgets.Meta(tr.NotApplied())
					} else {
						label, bg := "未命中规则", widgets.Soft
						if r.Hits > 0 {
							label = "已命中"
							bg = widgets.Mint
						}
						hint := tr.ActiveConnectionsOnlyMatchesChecks()
						ui.Show(func() bool { return a.width.Get() > 560 }, func() {
							widgets.Meta(label).Tooltip(hint)
						})
						widgets.Meta(fmt.Sprintf("%d/%d", r.Hits, r.Checks)).Tooltip(hint)
						widgets.Text(fmt.Sprintf("%.1f%%", 100*float64(r.Hits)/float64(max(1, r.Checks))), 12, widgets.Accent).Style(s.TextAlign(s.Center), s.Width(62)).Style(s.Padding(4, 0, 4, 0), s.Background(bg)).Style(s.Radius(14)).Tooltip(hint)
					}
					widgets.Toggle("enabled", tr.EnableRule()+r.Payload, !r.Off, func(b bool) { a.Perform("", func() error { return a.Engine.Rule(r.Index, b) }, nil) }).Disabled(a.Saved.Current() == nil)
				})
			})
		}
	})
}
