package pages

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

func (a *State) renderNetwork(wide bool) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	r := ui.Row().Style(s.Align(s.Start), s.Gap(16))
	if !wide {
		r.Style(s.Direction(s.Vertical)).Style(s.Align(s.Stretch))
	}
	r.Children(func() {
		stack := ui.Column().Style(s.Gap(14))
		if wide {
			widgets.Flex(stack)
		}
		stack.Children(func() {
			for i, group := range [][]string{{config.System, config.TUN}, {config.Kernel}, {config.DNS, config.Sniff}} {
				widgets.Panel().Style(s.Padding(20), s.Gap(10)).Children(func() {
					widgets.Title([]string{"接管方式", "本地端口", "高级接入"}[i])
					for _, p := range group {
						widgets.Rule()
						if p == config.Kernel {
							widgets.Row(8).Children(func() {
								widgets.Title(tr.MixedPort())
								widgets.Space()
								f := a.Forms[config.Kernel]
								v := f["mixed"]
								widgets.Input("混合端口", &v, "7890").Style(s.Width(130)).OnChange(func() { f["mixed"] = v })
								widgets.Button("check", tr.SavePort(), true, func() {
									k := maps.Clone(a.Saved.Forms[config.Kernel])
									k["mixed"] = f["mixed"]
									a.Perform("已保存端口", func() error { return a.Engine.Save(config.Kernel, k) }, nil)
								})
							})
							continue
						}
						widgets.Row(10).Children(func() {
							ui.Column().Children(func() {
								widgets.Link(PageName(c.Locale(), p), func() { a.Navigate(p) })
								f := a.Saved.Forms[p]
								if p == config.System {
									widgets.Meta(f["host"] + " · " + widgets.OptionLabel(c.Locale(), f["mode"]))
								} else if p == config.TUN {
									widgets.Meta(fmt.Sprintf("%s · %s · MTU %s", f["name"], f["stack"], f["mtu"]))
								}
							})
							widgets.Space()
							widgets.Toggle(p, PageName(c.Locale(), p), a.Saved.Enabled[p], func(v bool) { a.Toggle(p, v) })
						})
					}
				})
			}
		})
		info := ui.Column().Style(s.Gap(12), s.Padding(18))
		if wide {
			info.Style(s.Width(270))
		}
		info.Children(func() {
			widgets.Title(tr.ChooseHowToConnect())
			widgets.Title(tr.EverydayBrowsing())
			widgets.Meta(tr.SystemProxyDescription())
			widgets.Title(tr.OtherApps())
			widgets.Meta(tr.TunDescription())
		})
	})
}

func (a *State) renderSystemProxy() {
	c := ui.Current()
	tr := locales.In(c.Locale())
	f := a.Forms[config.System]
	a.Block("", func() {
		a.Master(tr.EnableSystemProxy())
		a.Scalar("host", tr.ProxyHost(), "127.0.0.1", 460)
		a.Segment("mode", tr.ProxyMode(), "手动", "PAC")
	})
	if f["mode"] == "PAC" {
		widgets.Panel().Style(s.Padding(18), s.Gap(10)).Children(func() {
			widgets.Row(8).Children(func() {
				widgets.Title(tr.PacScript())
				widgets.Meta(tr.Lines(strings.Count(f["pac"], "\n") + 1))
				widgets.Space()
				widgets.Button("edit", tr.EditPacScript(), false, func() {
					st := &editor.State{Buffer: editor.NewBuffer(f["pac"])}
					st.Buffer.SetLanguage(editor.LanguageFor("proxy.js"))
					a.ShowDialog("编辑 PAC 脚本", "确认", 780, func() {
						editor.View(st).Style(s.Height(340), s.Width(s.Fill)).Style(s.BorderWidth(1), s.BorderColor(widgets.Edge), s.Radius(6))
					}, func() {
						src := st.Buffer.String()
						if !strings.Contains(src, "FindProxyForURL") {
							a.Modal.Err = "请定义 FindProxyForURL 函数"
							return
						}
						f["pac"] = src
						a.Modal.Open = false
					})
				})
			})
			widgets.JavaScript(f["pac"], tr.Copy(), tr.Copied())
			a.ErrorText("pac")
		})
		return
	}
	list := f.List("bypass")
	widgets.Panel().Style(s.Padding(18), s.Gap(6)).Children(func() {
		widgets.Row(8).Style(s.Wrap(true), s.Padding(0, 0, 6, 0)).Children(func() {
			widgets.Title(tr.ProxyBypass())
			widgets.Pill(strconv.Itoa(len(list)), false)
			widgets.Space()
			widgets.Button("reload", tr.AddDefaults(), false, func() { f.Put("bypass", config.AddDefaults(f.List("bypass"))) }).Disabled(len(config.AddDefaults(slices.Clone(list))) == len(list))
			widgets.Button("plus", tr.AddAddress(), false, func() { f.Put("bypass", append([]string{" "}, list...)); a.WantFocus = true })
		})
		a.ErrorText("bypass")

		for i, v := range list {
			widgets.Row(10).Style(s.Height(42), s.BorderWidth(1), s.BorderColor(widgets.Line)).Style(s.BorderWidth(1, 0, 0, 0)).Children(func() {
				widgets.Meta(fmt.Sprintf("%02d", i+1)).Style(s.Font(assets.CodeFamily()), s.Width(26))
				widgets.Flex(ui.Column()).Children(func() {
					if v == " " {
						v = ""
					}
					input := widgets.BaseInput(&v, widgets.Field{Variant: widgets.Borderless, Placeholder: tr.BypassAddress()}).Label(tr.ProxyBypassAddress(i+1)).Style(s.Font(assets.CodeFamily()), s.FontSize(13)).OnChange(func() { items := f.List("bypass"); items[i] = v; f.Put("bypass", items) })
					if i == 0 && a.WantFocus && a.ErrKey == "" {
						input.AutoFocus()
						a.WantFocus = false
					}
				})
				widgets.Tool("trash", tr.RemoveAddress(), func() { f.Put("bypass", slices.Delete(f.List("bypass"), i, i+1)) })
			})
		}
	})
}

func (a *State) renderTUN() {
	c := ui.Current()
	tr := locales.In(c.Locale())
	a.Block("", func() {
		a.Master(tr.EnableTun())
		a.Segment("stack", tr.TunStack(), "gVisor", "Mixed", "System", "Mips")
		a.Scalar("name", tr.InterfaceName(), config.DefaultTUNName(), 168)
		a.Check("strict", tr.StrictRouting())
		a.Check("autoRoute", tr.AutomaticallyConfigureRoutes())
		a.Check("autoInterface", tr.DetectOutboundInterface())
		a.Scalar("mtu", "MTU", "1500", 168)
		a.Scalar("dns", tr.DnsHijacking(), "any:53", 460)
		a.Scalar("exclude", tr.ExcludedSubnets(), "例：172.20.0.0/16", 460)
	})
}
