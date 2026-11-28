package ui

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/assets"
	"clash-moon/locales"
)

// Reuse immutable paint attributes across menus and windows. The contact
// shadow defines the edge, while the wider shadows fall below the panel.
var (
	panelOutline  = style.BoxShadow{Spread: 1, Color: shade(.05)}
	dialogSurface = style.Of(
		style.Shadow(
			style.BoxShadow{Y: 38, Blur: 76, Color: shade(.07)},
			style.BoxShadow{Y: 15, Blur: 30, Color: shade(.074)},
			style.BoxShadow{Y: 4, Blur: 8, Color: shade(.049)},
			panelOutline,
		),
		style.Enter(style.Scale(.97), style.Opacity(0)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: settle},
			Pose:      true, Opacity: true, ExitDuration: -1,
		}),
	)
	menuDepth = style.Shadow(
		style.BoxShadow{Y: 16, Blur: 22, Color: shade(.049)},
		style.BoxShadow{Y: 7, Blur: 10, Color: shade(.041)},
		style.BoxShadow{Y: 2, Blur: 3, Spread: -1, Color: shade(.02)},
		panelOutline,
	)
	popupMotion = style.Of(
		style.Enter(style.Opacity(0), style.Y(-6), style.Scale(.96)),
		style.Exit(style.Opacity(0), style.Scale(.96)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut},
			Pose:      true, Opacity: true, ExitDuration: 75 * time.Millisecond,
		}),
	)
)

func Dialog(open *bool, title, closeLabel string, width float32, body func()) {
	if !*open {
		return
	}
	shown := ui.NewSignal(true)
	dismiss := Action(func() { *open = false })
	ui.Watch(shown.Get, func(v, prev bool) {
		if !v {
			dismiss()
		}
	})
	ui.DialogBase(shown, func(back, panel ui.Element) {
		back.Style(style.Padding(32, 16), style.Background(White.Alpha(.6)))
		// beta.13 detaches a focused editor before an animated exit delivers blur.
		// Keep the entry transition but release modal content immediately on close.
		panel.Style(style.Width(width), style.MaxWidth(style.Percent(100)), style.MaxHeight(style.Percent(100)), style.Radius(12), style.Overflow(style.Clip), style.Background(White), style.TextColor(Ink), style.FontSize(14), dialogSurface)
		panel.Children(func() {
			ui.Row().Style(style.MinHeight(48), style.Padding(8, 56, 8, 16)).Children(func() { ui.Text(title).Style(style.FontSize(14), style.FontWeight(600)) })
			ui.ScrollView().Style(style.Shrink(1)).Children(func() { ui.Column().Style(style.Padding(0, 16, 16, 16)).Children(body) })
			ui.ButtonBase().Label(closeLabel).Style(style.Width(32), style.Height(32), style.Radius(12), style.Cursor(style.CursorPointer), style.Position(style.Absolute), style.Top(8), style.Right(12), style.TextColor(subtle), style.Hover(style.Background(light.SurfaceHover), style.TextColor(Ink))).OnClick(dismiss).Children(func() { ui.Icon(cross).Style(style.FontSize(18)) })
		})
	})
}

type MenuItem struct {
	Key, Label      string
	Icon            *ui.SVG
	Divider, Danger bool
}

func Dropdown(items []MenuItem, trigger func(ui.Element), choose func(string)) {
	menu := ui.MenuBase(ui.NewSignal(false))
	trigger(menu.Trigger)
	menu.Popup(func(panel ui.Element) {
		panel.Style(style.Padding(4), style.Radius(6), style.MinWidth(220), style.Background(White), menuDepth, popupMotion)
		panel.Children(func() {
			for _, it := range items {
				if it.Divider {
					ui.Box().Style(style.Height(1), style.Margin(4, 0), style.AlignSelf(style.Stretch), style.Background(Edge))
					continue
				}
				fg, ic, highlight := Ink, Muted, light.Surface
				if it.Danger {
					fg, ic, highlight = light.Danger, light.Danger, errorBG
				}
				menu.Item().Label(it.Label).Style(style.Padding(6, 12), style.MinHeight(32), style.Radius(6), style.AlignSelf(style.Stretch), style.FontSize(14), style.TextColor(fg), style.Hover(style.Background(highlight)), style.FocusVisible(style.Background(highlight)), style.Pressed(style.Background(light.SurfaceHover))).OnClick(Action(func() { choose(it.Key) })).Children(func() {
					ui.Row().Style(style.Grow(1)).Children(func() {
						if it.Icon != nil {
							ui.Icon(it.Icon).Style(style.FontSize(14), style.TextColor(ic), style.Margin(0, 12, 0, 0))
						}
						ui.Text(it.Label).Style(style.Grow(1), style.SingleLine(true))
					})
				})
			}
		})
	}, ui.Placement{Side: ui.SideBottom, Align: style.End, Offset: 6})
}

func ToastViewport(icons map[string]*ui.SVG, closeLabel string) {
	c := ui.Current()
	ui.ToastViewportBase(func(viewport ui.Element) {
		viewport.Style(style.Align(style.Center), style.Justify(style.Start), style.Padding(14, 16))
	}, func(parts ui.ToastParts) {
		width := c.Size().Peek().Width
		t := parts.Toast
		icon, color, tint := "info", Blue, style.Hex("#e7f1fb")
		switch t.Type {
		case "success":
			icon, color, tint = "check", Accent, Mint
		case "error":
			icon, color, tint = "errorSign", Red, style.Hex("#fceaea")
		}

		parts.Root.Style(style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(9), style.Padding(9, 10, 9, 12), style.MaxWidth(min(460, width-32)), style.Background(White), style.BorderWidth(1), style.BorderColor(Edge), style.Radius(12), style.Shadow(style.BoxShadow{X: 0, Y: 5, Blur: 18, Spread: 0, Color: Ink.Alpha(.13)}), popupMotion).Children(func() {
			ui.Box().Style(style.Width(22), style.Height(22), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(11), style.Background(tint)).Children(func() { ui.Icon(icons[icon]).Style(style.FontSize(15), style.TextColor(color), style.NoShrink(true)) })
			ui.Text(t.Title).Style(style.FontSize(13), style.TextColor(Ink), style.FontWeight(550), style.Shrink(1), style.MinWidth(0))

			close := parts.CloseButton().Label(closeLabel).Style(style.Width(21), style.Height(21), style.NoShrink(true)).Style(style.Radius(6), style.Cursor(style.CursorPointer))
			close.Style(style.Hover(style.Background(Soft)))
			close.Children(func() {
				ui.Icon(icons["close"]).Style(style.FontSize(13), style.TextColor(Muted), style.NoShrink(true))
			})
		})

	})
}

// Use the prototype's menu groups while keeping the native SelectBase
// keyboard, dismissal and accessibility behavior.
var menuIcons = map[string]string{
	"订阅原序": "layers", "延迟升序": "sortAsc", "延迟降序": "sortDesc", "节点名称": "sortName", "地区名称": "globe",
	"全部类型": "layers", "Domain": "globe", "DomainSuffix": "network", "DomainKeyword": "search", "IP-CIDR": "server", "Match": "route",
	"完整域名": "globe", "域名后缀": "network", "域名关键词": "search", "IPv4 网段": "server",
	"代理": "group", "DIRECT": "arrow", "REJECT": "blocked", "列表顶部": "insertTop", "默认匹配之前": "insertBefore",
	"调试": "activity", "信息": "info", "警告": "warningSign", "错误": "errorSign", "致命": "blocked", "静默": "blocked",
	"时间": "clock", "上传量": "rateUp", "下载量": "rateDown", "上传速度": "sendRate", "下载速度": "getRate",
	"自动": "radar", "始终": "search", "从不": "blocked",
	"跟随系统": "monitor", "简体中文": "globe", "繁體中文": "globe", "English": "globe", "直连": "arrow",
	"PowerShell": "clipboard", "CMD": "clipboard", "Bash / Zsh": "clipboard",
	"默认图标": "monitor", "系统代理": "globe", "虚拟网卡": "adapter", "同时开启": "network",
}

func menuDivider(key, value string) bool {
	switch key {
	case "排序":
		return value == "延迟升序" || value == "节点名称"
	case "规则类型":
		return value == "Domain" || value == "Match" || value == "IPv4 网段"
	case "连接排序":
		return value == "上传量" || value == "上传速度"
	case "日志等级":
		return value == "警告"
	}
	return false
}

func MenuPanel(p, trigger ui.Element, width float32) {
	p.Style(style.Width(width), style.MaxHeight(320), style.Padding(5), style.Radius(10), style.BorderWidth(1), style.BorderColor(Edge), style.Background(White), style.Shadow(style.BoxShadow{Y: 8, Blur: 22, Color: Ink.Alpha(.13)}), popupMotion)
}

// MyGo interns a complete static style. Binding just the border or angle
// would give every remounted selector its own merged style slots.
var selectArrow = style.Of(style.FontSize(14), style.TextColor(Muted), style.NoShrink(true), style.Rotate(90))
var selectArrowOpen = style.Of(selectArrow, style.Rotate(-90))

type selectStyles struct{ closed, open style.Attr }

var selectSizes = make(map[[2]float32]selectStyles)

func selectorStyles(w, h float32) selectStyles {
	size := [2]float32{w, h}
	if v, ok := selectSizes[size]; ok {
		return v
	}
	closed := style.Of(style.Width(w), style.MinWidth(0), style.Height(h), style.Radius(6),
		style.Background(White), style.Padding(0, 10), style.Gap(6), style.Align(style.Center),
		style.Cursor(style.CursorPointer), controlTint, style.BorderWidth(1),
		style.BorderColor(Edge), style.Hover(style.BorderColor(Accent)))
	v := selectStyles{closed, style.Of(closed, style.BorderColor(Accent))}
	// The current controls use fixed sizes. Bound the cache for resizable controls.
	if len(selectSizes) >= 32 {
		clear(selectSizes)
	}
	selectSizes[size] = v
	return v
}

func SelectBox(key string, v *string, items []string, w float32) ui.Element {
	c := ui.Current()
	choice := ui.NewSignal(*v)
	list := ui.SelectBase(choice)
	sort := key == "排序"
	if c.Locale() == "en" {
		switch key {
		case "排序":
			w = max(w, 196)
		case "连接排序", "筛选地区", "图标状态":
			w = max(w, 158)
		}
	}
	height := float32(36)
	if sort {
		height = 34
	}

	styles := selectorStyles(w, height)
	trigger := list.Trigger.Key(key).Label(OptionLabel(c.Locale(), key)).Unselectable()
	trigger.OnChange(Action(func() { *v = choice.Peek() }))
	trigger.Style(style.Dynamic(func() style.Attr {
		if list.Open() {
			return styles.open
		}
		return styles.closed
	})).Children(func() {
		weight := 500
		if sort {
			Icon("sortNodes", 16, Accent)
			Text(locales.In(c.Locale()).Sort(), 13, Muted).Style(style.SingleLine(true))
			weight = 600
		}
		Flex(Text(*v, 13, Ink)).Style(style.SingleLine(true), style.FontWeight(style.Weight(weight)))

		ui.Icon(assets.Glyphs["chevron"]).Style(style.Dynamic(func() style.Attr {
			if list.Open() {
				return selectArrowOpen
			}
			return selectArrow
		}))
	})
	menuW := max(w, 172)
	if c.Locale() == "en" || c.Locale() == "zh-Hant" {
		menuW = max(menuW, 222)
	}
	if key == "规则类型" {
		menuW = max(menuW, 208)
	}
	list.Popup(func(p ui.Element) {
		MenuPanel(p, trigger, menuW)
		p.Children(func() {
			ui.ScrollView().Style(style.Shrink(1)).Children(func() {
				for i, x := range items {
					if i > 0 && menuDivider(key, x) {
						ui.Box().Style(style.Margin(4, 8), style.Height(1), style.Background(Edge))
					}

					option := list.Item(x).Label(OptionLabel(c.Locale(), x)).Style(style.AlignSelf(style.Stretch), style.Align(style.Center)).Style(style.Height(36), style.Padding(0, 10, 0, 10)).Style(style.Gap(10), style.Radius(6)).Style(style.Cursor(style.CursorPointer))
					fg, ic := Ink, Muted
					selected := x == *v
					weight := 400
					if selected {
						fg = Hex("#10654e")
						ic = fg
						weight = 600
						option.Style(style.Background(Mint))
					} else {
						option.Style(style.Hover(style.Background(Hex("#f0f5f3"))))
					}
					option.Style(style.Focused(style.BorderWidth(2), style.BorderColor(Accent), style.Padding(0, 8)))
					icon := menuIcons[x]
					if key == "筛选地区" {
						icon = "globe"
					}
					if icon == "" {
						icon = "layers"
					}
					option.Children(func() {
						Icon(icon, 16, ic)
						Flex(Text(x, 13, fg)).Style(style.SingleLine(true), style.FontWeight(style.Weight(weight))).Tooltip(OptionLabel(c.Locale(), x))
						if selected {
							Icon("check", 16, fg)
						}
					})
				}
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: style.End, Offset: 6})
	return trigger
}
