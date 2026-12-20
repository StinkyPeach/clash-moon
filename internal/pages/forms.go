package pages

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

func (a *State) Block(heading string, body func()) {
	widgets.Panel().Style(s.Radius(7), s.Padding(0, 18, 0, 18)).Children(func() {
		if heading != "" {
			widgets.Text(heading, 13, widgets.Accent).Style(s.FontWeight(650), s.Padding(12, 0, 10, 0))
		}
		body()
	})
}

func (a *State) Setting(key, label string, body func()) {
	col := ui.Column().Key(key).Style(s.BorderWidth(1), s.BorderWidth(1, 0, 0, 0), s.BorderColor(widgets.Line))
	col.Children(func() {
		row := widgets.Row(8).Style(s.MinHeight(48), s.Padding(6, 0, 6, 0))
		row.Style(s.Wrap(func() bool { return a.width.Get() < 490 }))
		if a.Page == config.TUN || a.Page == config.System {
			row.Style(s.MinHeight(52))
		}
		row.Children(func() {
			widgets.Text(label, 14, widgets.Ink).Style(s.FontWeight(500), s.Shrink(1)).Style(s.MinWidth(0))
			widgets.Space()
			body()
		})
		a.ErrorText(key)
	})
}

func (a *State) ErrorText(key string) {
	if a.ErrKey == key {
		widgets.RawText(statusMessage(a.ErrMsg), 13, widgets.Red).Style(s.Padding(0, 0, 8, 0)).ScrollIntoView(ui.ScrollIntoViewOptions{})
	}
}

func (a *State) Mark(e ui.Element, key string) {
	if a.ErrKey != key {
		return
	}

	e.Style(s.BorderWidth(1), s.BorderColor(widgets.Red))
	if a.WantFocus {
		e.AutoFocus()
		a.WantFocus = false
	}
}

func (a *State) Master(label string) {
	page := a.Page
	a.Setting("master", label, func() {
		widgets.Toggle("main", label, a.Saved.Enabled[page], func(v bool) { a.Toggle(page, v) }).Disabled(a.Busy)
	})
}

func (a *State) Check(k, label string, disabled ...bool) {
	f := a.Forms[a.Page]
	a.Setting(k, label, func() {
		widgets.Toggle(k, label, f.On(k), func(b bool) { f.Flag(k, b) }).Disabled(len(disabled) > 0 && disabled[0])
	})
}

func (a *State) Option(k, label string, options ...string) {
	a.Setting(k, label, func() { a.Pick(k, label, 184, options...) })
}

func (a *State) Pick(k, label string, width float32, options ...string) {
	f := a.Forms[a.Page]
	v := f[k]
	widgets.SelectBox(label, &v, options, width).OnChange(func() {
		f[k] = v
		if k == "language" {
			a.SetLanguage(v)
		}
	})
}

func (a *State) Segment(k, label string, items ...string) {
	f := a.Forms[a.Page]
	a.Setting(k, label, func() { widgets.Segments(items, f[k], func(v string) { f[k] = v }) })
}

func (a *State) EditField(k, label, hint string, width float32) ui.Element {
	c := ui.Current()
	f := a.Forms[a.Page]
	v := f[k]
	var e ui.Element

	reserved := float32(170)
	if a.Page == config.Kernel && k == "secret" {
		reserved += 48 // Generate and reveal buttons.
	}
	ui.Column().Key(k).Style(s.Width(func() float32 { return min(width, max(100, a.width.Get()-reserved)) })).Children(func() {
		props := widgets.Field{Placeholder: widgets.OptionLabel(c.Locale(), hint), Variant: widgets.Filled, Invalid: a.ErrKey == k}
		outlined := a.Page == config.System || a.Page == config.TUN
		if outlined {
			props.Variant = widgets.Outlined
		}
		e = widgets.BaseInput(&v, props).Label(widgets.OptionLabel(c.Locale(), label)).Style(s.Height(32), s.FontSize(13))
		if outlined {
			e.Style(s.Font(assets.CodeFamily()))
		}
	})
	e.OnChange(func() {
		f[k] = v
		if a.ErrKey == k {
			a.ErrKey = ""
			a.ErrMsg = ""
		}
	})
	a.Mark(e, k)
	return e
}

func (a *State) Scalar(k, label, hint string, w float32) {
	a.Setting(k, label, func() { a.EditField(k, label, hint, w) })
}

func (a *State) ListEdit(k, label, hint string) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	f := a.Forms[a.Page]
	rows := f.List(k)
	key := a.Page + "." + k
	var keyLabel, valueLabel, keyHint string
	switch k {
	case "policies":
		keyLabel, valueLabel, keyHint = tr.DomainOrRule(), tr.DnsResolver(), "+.example.com"
	case "entries":
		keyLabel, valueLabel, keyHint = tr.Domain(), tr.Address(), "example.com"
	}
	mapping := keyLabel != ""
	stacked := func() bool { return a.width.Get() < 470 }
	ui.Column().Key(k).Style(s.Gap(7), s.Padding(12, 0, 12, 0), s.BorderWidth(1), s.BorderWidth(1, 0, 0, 0), s.BorderColor(widgets.Line)).Children(func() {
		widgets.Row(10).Children(func() {
			widgets.Text(label, 14, widgets.Ink).Style(s.FontWeight(550))
			if a.Page == config.DNS {
				widgets.Meta(map[string]string{"bootstrap": "default-nameserver", "proxy": "proxy-server-nameserver", "servers": "nameserver", "direct": "direct-nameserver"}[k])
			}
		})
		if mapping {
			ui.Show(func() bool { return !stacked() }, func() {
				widgets.Row(8).Children(func() {
					widgets.Flex(widgets.Meta(keyLabel))
					widgets.Flex(widgets.Meta(valueLabel)).Style(s.Grow(1.5))
					ui.Box().Style(s.Width(30))
				})
			})
		}

		for i := 0; i <= len(rows); i++ {
			isNew := i == len(rows)
			v := a.Extra[key]
			if !isNew {
				v = rows[i]
			}
			put := func(val string) {
				if isNew {
					a.Extra[key] = val
				} else {
					r := f.List(k)
					if i < len(r) {
						r[i] = val
						f.Put(k, r)
					}
				}
			}

			widgets.Row(8).Children(func() {
				switch {
				case mapping:
					name, address := config.SplitMapping(v)
					commit := func() {
						domain, target := strings.TrimSpace(name), strings.TrimSpace(address)
						if isNew && domain == "" && target == "" {
							put("")
							return
						}
						put(domain + "=" + target)
					}
					field := func(value *string, title, placeholder string, grow float32) {
						col := ui.Column().Style(s.Grow(grow), s.MinWidth(0), s.Gap(4))
						col.Style(s.Basis(func() s.Length {
							if stacked() {
								return s.Fill
							}
							return 0
						})).Children(func() {
							ui.Show(stacked, func() { widgets.Meta(title) })
							e := widgets.BaseInput(value, widgets.Field{Variant: widgets.Filled, Placeholder: placeholder}).
								Label(fmt.Sprintf("%s %d %s", label, i+1, title)).Style(s.FontSize(13), s.Height(32))
							e.OnChange(commit)
							if *value == "" && v != "" {
								a.Mark(e, k)
							}
						})
					}
					widgets.Flex(ui.Row()).Style(s.Wrap(true), s.Gap(8)).Children(func() {
						field(&name, keyLabel, keyHint, 1)
						field(&address, valueLabel, hint, 1.5)
					})
				case k == "users":
					user, password, _ := strings.Cut(v, ":")
					commit := func() {
						if user == "" && password == "" {
							put("")
						} else {
							put(user + ":" + password)
						}
					}
					widgets.Flex(ui.Column()).Children(func() { widgets.Input("用户名", &user, "用户名").OnChange(commit) })
					widgets.Flex(ui.Column()).Children(func() {
						widgets.Password(&password, widgets.Field{Placeholder: tr.Password()}, tr.ShowPassword(), tr.HidePassword()).OnChange(commit)
					})
				default:
					widgets.Flex(ui.Column()).Children(func() {
						e := widgets.BaseInput(&v, widgets.Field{Variant: widgets.Filled, Placeholder: widgets.OptionLabel(c.Locale(), hint)}).Label(fmt.Sprintf("%s %d", widgets.OptionLabel(c.Locale(), label), i+1)).Style(s.FontSize(13), s.Height(32))
						e.OnChange(func() { put(v) })
						if i == 0 {
							a.Mark(e, k)
						}
					})
				}
				if isNew {
					widgets.Tool("plus", tr.AddItem(widgets.OptionLabel(c.Locale(), label)), func() {
						v := strings.TrimSpace(a.Extra[key])
						if v == "" {
							return
						}
						if mapping {
							name, address := config.SplitMapping(v)
							if name == "" || address == "" {
								a.ErrKey, a.ErrMsg, a.WantFocus = k, "请同时填写域名和地址", true
								return
							}
						}
						if slices.Contains(f.List(k), v) {
							a.Notify("此项已存在")
							return
						}
						f.Put(k, append(f.List(k), v))
						delete(a.Extra, key)
						if a.ErrKey == k {
							a.ErrKey, a.ErrMsg = "", ""
						}
					}).Style(s.Background(widgets.Mint))
				} else {
					widgets.Tool("trash", tr.RemoveItem(widgets.OptionLabel(c.Locale(), label)), func() { f.Put(k, slices.Delete(f.List(k), i, i+1)) }).Style(s.Background(widgets.Soft))
				}
			})
		}
		a.ErrorText(k)
	})
}
