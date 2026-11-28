package pages

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

func (a *State) renderSubscriptions() {
	c := ui.Current()
	tr := locales.In(c.Locale())
	widgets.Row(8).Children(func() {
		widgets.Flex(widgets.Row(8)).Style(s.Height(36), s.Background(widgets.White)).Style(s.BorderWidth(1), s.BorderColor(widgets.Edge), s.Radius(7)).Style(s.Padding(0, 10, 0, 10)).Children(func() {
			ui.Show(func() bool { return a.width.Get() > 480 }, func() {
				widgets.Meta(tr.ProfileUrl())
				ui.Box().Style(s.Height(20), s.Width(1), s.Background(widgets.Edge))
			})
			widgets.Flex(ui.Column()).Children(func() {
				widgets.BaseInput(&a.Subscriptions.Address, widgets.Field{Placeholder: tr.EnterAProfileUrl(), Variant: widgets.Borderless}).Label(tr.ProfileUrl()).Style(s.FontSize(13))
			})
			widgets.Tool("clipboard", tr.PasteUrl(), func() { a.Subscriptions.Address = strings.TrimSpace(mygo.Clipboard.ReadText()) })
			widgets.Tick(&a.Subscriptions.Via, "代理")
		})
		draft := func() config.Source {
			p := config.Source{URL: strings.TrimSpace(a.Subscriptions.Address), Proxy: a.Subscriptions.Via}
			if u, e := url.Parse(p.URL); e == nil {
				p.Name = u.Hostname()
			}
			return p
		}
		widgets.Button("", tr.Import(), true, func() { SubmitSource(a, draft(), false) }).Style(s.Width(68), s.Height(36)).Disabled(func() bool { a.edits.Get(); return strings.TrimSpace(a.Subscriptions.Address) == "" || a.Busy })
		ImportMenu(a, draft)
	})
	widgets.Rule()
	if len(a.Saved.Sources) == 0 {
		widgets.Empty("layers", tr.NoProfiles(), tr.PasteAUrlOrClickToAddAProfile())
		return
	}
	const gap, minCard = 12, 240
	ui.DynamicOn(func() int {
		return max(1, min(3, int((a.width.Get()+gap)/(minCard+gap))))
	}, func(cols int) { a.subscriptionCards(cols, gap) })
}

func (a *State) ActivateProfile(id string) {
	p := a.Saved.Source(id)
	if p == nil || id == a.Saved.Active {
		return
	}
	if p.Body == "" {
		a.Notify("订阅待解析，请先更新")
		return
	}
	a.Perform("已切换订阅", func() error { return a.Engine.Activate(id) }, nil)
}

func (a *State) subscriptionCards(cols, gap int) {
	c := ui.Current()
	tr := locales.In(c.Locale())
	const maxCard = 300
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(float32(cols*(maxCard+gap)-gap))).Children(func() {
		widgets.Grid(len(a.Saved.Sources), cols, gap, func(i int) {
			p := a.Saved.Sources[i]
			on := p.ID == a.Saved.Active
			bg, fg := widgets.White, widgets.Ink
			if on {
				bg = widgets.Accent
				fg = widgets.White
			}
			ui.Box().Key(p.ID).Style(s.Height(103), s.Radius(10), s.BorderWidth(1), s.BorderColor(widgets.Edge), s.Background(bg)).Children(func() {
				b := widgets.Clickable(tr.ProfileCard()+p.Name, func() {
					a.ActivateProfile(p.ID)
				}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical)).Style(s.Padding(14), s.Radius(10)).Style(s.Align(s.Stretch), s.Justify(s.SpaceBetween))
				if on {
					b.Style(s.Background(widgets.Accent), s.Hover())
				}
				b.Children(func() {
					widgets.Row(5).Style(s.Padding(0, 58, 0, 0)).Style(s.Height(24)).Children(func() {
						if on {
							ui.Box().Style(s.Width(16), s.Height(16), s.Align(s.Center), s.Justify(s.Center), s.Radius(8), s.Background(widgets.White)).Children(func() { widgets.Icon("check", 13, widgets.Accent) })
						}
						widgets.RawText(p.Name, 16, fg).Style(s.FontWeight(650), s.SingleLine(true)).Style(s.Shrink(1)).Tooltip(p.Name)
					})
					widgets.Row(6).Children(func() {
						label := Quota(&p, false)
						if a.Subscriptions.Refreshing[p.ID] {
							label = "正在更新…"
						}
						widgets.Text(label, 12, fg).Style(s.SingleLine(true))
						widgets.Space()
						widgets.Text(Expiry(&p), 12, fg).Tooltip(tr.Expires())
					})
					widgets.Meter(p.Used, p.Total, on, 9)
				})
				widgets.Row(0).Style(s.Position(s.Absolute), s.Top(10)).Style(s.Right(9)).Children(func() {
					running := a.Subscriptions.Refreshing[p.ID]
					refresh := widgets.Clickable(tr.Update()+p.Name, func() { RefreshOne(a, p.ID) }).Style(s.Width(30), s.Height(30), s.Justify(s.Center), s.Align(s.Center)).Tooltip(tr.UpdateProfile()).Disabled(p.URL == "" || a.Busy || running).DimDisabled(p.URL == "")
					if on {
						refresh.Style(s.Hover(s.Background(s.Palette.AccentHover)))
					}
					refresh.Children(func() { widgets.ProgressIcon("reload", 16, fg, running) })
					items := []widgets.MenuItem{{Key: "二维码", Label: "显示二维码", Icon: assets.Glyphs["grid"]}, {Key: "编辑信息", Label: "编辑信息", Icon: assets.Glyphs["edit"]}, {Key: "编辑订阅", Label: "编辑订阅", Icon: assets.Glyphs["logs"]}, {Key: "打开文件", Label: "打开文件", Icon: assets.Glyphs["folder"]}, {Divider: true}, {Key: "删除", Label: "删除", Danger: true, Icon: assets.Glyphs["trash"]}}
					for i := range items {
						items[i].Label = widgets.OptionLabel(c.Locale(), items[i].Label)
					}
					widgets.Dropdown(items, func(t ui.Element) {
						t.Style(s.Width(28), s.Height(30), s.Radius(6)).Style(s.Cursor(s.CursorPointer)).Label(tr.ProfileMenu() + p.Name).Children(func() { widgets.Icon("more", 18, fg) })
					}, func(choice string) { SourceAction(a, choice, p) })
				})
			})
		})
	})
}

func Expiry(p *config.Source) string {
	if p.Expires <= 0 {
		return "—"
	}
	return time.Unix(p.Expires, 0).Format("2006/01/02")
}

func Quota(p *config.Source, rail bool) string {
	if p.Body == "" {
		return "待解析"
	}
	if p.URL == "" {
		return "本地订阅"
	}
	if p.Total <= 0 {
		return "暂无用量信息"
	}
	if rail {
		return fmt.Sprintf("%.2f / %.0f GB", float64(p.Used)/1073741824, float64(p.Total)/1073741824)
	}
	return fmt.Sprintf("%.2f GB / %.1f GB", float64(p.Used)/1073741824, float64(p.Total)/1073741824)
}

func SourceAction(a *State, which string, p config.Source) {
	switch which {
	case "二维码":
		if p.URL == "" {
			a.Confirm("缺少订阅地址", locales.Messages.EditTheProfileDetailsAndEnterAUrlFirst, "编辑信息", func() { SourceEditor(a, p) })
			return
		}
		a.ShowDialog("显示二维码", "", 370, func() {
			c := ui.Current()
			widgets.RawText(p.Name, 15, widgets.Ink).Style(s.FontWeight(600), s.AlignSelf(s.Center))
			widgets.QRCode(p.URL, 224).Style(s.AlignSelf(s.Center))
			widgets.Meta(locales.In(c.Locale()).ThisQrCodeContainsProfileCredentialsKeepItPrivate()).Style(s.AlignSelf(s.Center))
		}, nil)
	case "编辑信息":
		SourceEditor(a, p)
	case "编辑订阅":
		YAMLEditor(a, p)
	case "打开文件":
		a.File("打开订阅文件", func(path string, b []byte) {
			if p.Name == "" {
				p.Name = filepath.Base(path)
			}
			p.Body = string(b)
			YAMLEditor(a, p)
		})
	case "删除":
		a.Confirm("删除订阅", func(t locales.Messages) string { return t.DeleteThisCannotBeUndone(p.Name) }, "删除", func() { a.Perform("已删除订阅", func() error { return a.Engine.Delete(p.ID) }, nil) })
	}
}

// A blank path opens the system picker. Both paths create a new profile.
func ImportProfile(a *State, path string) {
	e, win := a.Engine, a.Win
	title := locales.In(mygo.App.Locale()).OpenProfileFile()
	a.Perform("", func() error {
		if path == "" {
			files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
				Parent: win, Title: title,
				Filters: []mygo.FileFilter{{Name: "YAML", Extensions: []string{"yaml", "yml"}}},
			})
			if err != nil || len(files) == 0 {
				return err
			}
			path = files[0]
		}
		return e.ImportFile(path)
	}, func() {
		if path != "" {
			a.Success("订阅已导入")
		}
	})
}

func SubmitSource(a *State, p config.Source, modal bool) {
	p.URL = strings.TrimSpace(p.URL)
	p.Name = strings.TrimSpace(p.Name)
	if err := a.Saved.CheckSource(p); err != nil {
		if modal {
			a.Modal.Err = err.Error()
		} else {
			a.Failure(err.Error())
		}
		return
	}
	a.Modal.Open = false
	e := a.Engine
	if p.ID == "" && p.Body == "" {
		var id string
		a.Perform("", func() error { var err error; id, err = e.Register(p); return err }, func() { a.Subscriptions.Address = ""; RefreshOne(a, id) })
		return
	}
	a.Perform("订阅已保存", func() error { return e.Import(p) }, func() { a.Subscriptions.Address = "" })
}

func ProfileDropOverlay() {
	c := ui.Current()
	tr := locales.In(c.Locale())

	ui.Column().Key("profile-drop").Style(s.Position(s.Absolute), s.Top(12), s.Right(12), s.Bottom(12), s.Left(12), s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Radius(14), s.Background(widgets.Hex("#e6f7ef").Alpha(.95))).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) { p.StrokeDashed(r, widgets.Accent.Alpha(.75), 14, 1.5) }).Children(func() {
		widgets.Icon("cloudDown", 36, widgets.Accent)
		widgets.Text(tr.DropToImportProfile(), 17, widgets.Accent).Style(s.FontWeight(600))
		widgets.Text(tr.SupportsYamlYmlFiles(), 13, widgets.Muted)
	})
}

func ImportMenu(a *State, draft func() config.Source) {
	c := ui.Current()

	open := ui.NewSignal(false)
	m := ui.MenuBase(open)
	trigger := m.Trigger.Key("import-menu").Style(s.Width(36), s.Height(36), s.Align(s.Center), s.Justify(s.Center), s.Radius(6), s.Background(widgets.White), s.Cursor(s.CursorPointer), s.BorderWidth(1), s.BorderColor(widgets.Edge), s.Hover(s.Background(widgets.Soft), s.BorderColor(widgets.Accent))).Disabled(a.Busy).Label(locales.In(c.Locale()).AddProfile())
	trigger.Children(func() { widgets.Icon("plus", 20, widgets.Muted) })
	m.Popup(func(panel ui.Element) {
		widgets.MenuPanel(panel, trigger, 172)
		panel.Children(func() {
			for _, option := range []struct{ icon, label string }{{"link", "订阅链接导入"}, {"folder", "本地文件导入"}} {
				m.Item().Label(widgets.OptionLabel(c.Locale(), option.label)).Style(s.Height(36), s.AlignSelf(s.Stretch), s.Align(s.Center), s.Gap(10), s.Padding(0, 10), s.Radius(6), s.Cursor(s.CursorPointer), s.Hover(s.Background(widgets.Mint)), s.FocusVisible(s.Background(widgets.Mint))).OnClick(widgets.Action(func() {
					if option.label == "订阅链接导入" {
						SourceEditor(a, draft())
					} else {
						ImportProfile(a, "")
					}
				})).Children(func() {
					widgets.Icon(option.icon, 16, widgets.Muted)
					widgets.Text(option.label, 13, widgets.Ink).Style(s.SingleLine(true))
				})
			}
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6})
}

func RefreshOne(a *State, id string) {
	RefreshSources(a, id, false)
}

// UI owns the progress map. Background downloads never take the global busy flag.
func RefreshSources(a *State, only string, silent bool) {
	if a.Engine == nil || a.Closing {
		return
	}
	var pending []config.Source
	for _, p := range a.Saved.Sources {
		if p.URL != "" && (only == "" || p.ID == only) && !a.Subscriptions.Refreshing[p.ID] {
			a.Subscriptions.Refreshing[p.ID] = true
			pending = append(pending, p)
		}
	}
	if len(pending) == 0 {
		return
	}
	if only == "" {
		a.Subscriptions.RefreshingAll = true
	}
	e, win := a.Engine, a.Win
	go func() {
		for _, p := range pending {
			err := e.Refresh(p.ID)
			win.Update(func() {
				defer a.refresh()
				if a.Closing {
					return
				}
				delete(a.Subscriptions.Refreshing, p.ID)
				if len(a.Subscriptions.Refreshing) == 0 {
					a.Subscriptions.RefreshingAll = false
				}
				if err != nil {
					a.Failure(p.Name + " · " + err.Error())
				} else {
					// Ignore any poll that captured the profile before replacement.
					a.Epoch++
					if !silent && only != "" {
						a.Success("订阅已更新")
					}
				}
				a.Poll()
			})
		}
	}()
}

func YAMLEditor(a *State, p config.Source) *editor.State {
	// Start a fresh editing session even when reopening the same profile.
	st := &editor.State{
		Buffer: editor.NewBuffer(config.DisplayYAML(p.Body)), Label: "订阅内容", Placeholder: "YAML",
		TabSize: 2, SoftWrap: true, NoScrollPastEnd: true, KeepScrollbars: true,
	}
	st.Buffer.SetLanguage(editor.LanguageFor("profile.yaml"))
	st.Select(0, 0)
	st.ScrollTo(0)
	a.ShowDialog("编辑订阅", "保存", 880, func() {
		c := ui.Current()
		widgets.Row(8).Children(func() {
			widgets.Icon("layers", 16, widgets.Accent)
			widgets.Flex(widgets.RawText(p.Name, 14, widgets.Ink)).Style(s.FontWeight(600), s.SingleLine(true))
			widgets.Pill("YAML", false)
			ui.Dynamic(func() {
				st.Version()
				widgets.Meta(locales.In(c.Locale()).Lines(st.Buffer.LineCount()))
			})
			widgets.Tool("search", locales.In(c.Locale()).FindCtrlF(), func() { st.Run(editor.Find) })
		})
		st.Label = locales.In(c.Locale()).ProfileContent()

		editor.View(st).AutoFocus().Style(s.Height(func() float32 { return min(620, max(160, c.Size().Get().Height-240)) })).Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(widgets.Edge)).Style(s.Radius(7))
	}, func() {
		value := st.Buffer.String()
		e := a.Engine
		if strings.TrimSpace(value) == "" {
			a.Modal.Err = "请填写 YAML 内容"
			return
		}
		if p.ID == "" {
			p.Body = value
			SubmitSource(a, p, true)
			return
		}
		a.Perform("订阅已保存", func() error { return e.Edit(p.ID, value) }, func() { a.Modal.Open = false })
	})
	return st
}

func SourceEditor(a *State, p config.Source) {
	heading, ok := "添加订阅", "添加"
	if p.ID != "" {
		heading = "编辑信息"
		ok = "保存"
	}
	a.ShowDialog(heading, ok, 480, func() {
		c := ui.Current()
		widgets.Meta(locales.In(c.Locale()).ProfileName())
		widgets.Input("名称", &p.Name, "订阅名称")
		widgets.Meta(locales.In(c.Locale()).ProfileUrl())
		widgets.Input("地址", &p.URL, "https://example.com/subscribe")
		widgets.Tick(&p.Proxy, "通过代理导入")
	}, func() { SubmitSource(a, p, true) })
}
