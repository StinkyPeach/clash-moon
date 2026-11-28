package pages

import (
	"cmp"
	"errors"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/platform"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

type dialog struct {
	Open           bool
	Title, ok, Err string
	width          float32
	Body           func()
	Submit         func()
	actions        func()
}

func (a *State) ShowDialog(name, accept string, width float32, body func(), submit func()) {
	a.Modal = dialog{Open: true, Title: name, ok: accept, width: width, Body: body, Submit: submit}
}

func (a *State) Confirm(name string, message func(locales.Messages) string, ok string, fn func()) {
	a.ShowDialog(name, ok, 430, func() {
		c := ui.Current()
		widgets.RawText(message(locales.In(c.Locale())), 14, widgets.Muted)
	}, func() { a.Modal.Open = false; fn() })
}

func (a *State) DialogView() {
	c := ui.Current()
	d := &a.Modal
	if d.Body == nil {
		return
	}
	if !d.Open {
		*d = dialog{}
		return
	}

	widgets.Dialog(&d.Open, widgets.OptionLabel(c.Locale(), d.Title), locales.In(c.Locale()).Close(), d.width, func() {
		ui.Column().Style(s.Gap(10)).Children(func() {
			d.Body()
			if d.Err != "" {
				widgets.RawText(statusMessage(d.Err), 13, widgets.Red)
			}
			widgets.Row(8).Style(s.Padding(8, 0, 0, 0)).Children(func() {
				if d.actions != nil {
					d.actions()
					return
				}
				widgets.Space()
				cancel := "取消"
				if d.Submit == nil {
					cancel = "关闭"
				}
				widgets.Button("", cancel, false, func() { d.Open = false })
				if d.Submit != nil {
					widgets.Button("", d.ok, true, d.Submit).Disabled(a.Busy)
				}
			})
		})
	})
}

func (a *State) Details(name string, values [][2]string) {
	a.ShowDialog(name, "", 540, func() {
		c := ui.Current()
		for _, v := range values {
			value := cmp.Or(v[1], "—")
			if v[0] == "地区" || v[0] == "延迟" {
				value = widgets.OptionLabel(c.Locale(), value)
			}
			widgets.Row(10).Children(func() {
				widgets.Meta(v[0]).Style(s.Width(108))
				widgets.Flex(widgets.RawText(value, 14, widgets.Ink)).Selectable()
			})
		}
	}, nil)
}

type notification struct {
	Message string
	kind    string
	dismiss bool
}

func (a *State) Notify(msg string) { a.Notice = notification{Message: msg, kind: "info"} }

func (a *State) Success(msg string) {
	a.Notice = notification{Message: msg, kind: "success"}
}

func (a *State) Failure(msg string) {
	a.Notice = notification{Message: msg, kind: "error"}
}

// One message at a time. MyGo owns its expiry, hover pause and accessibility.
func (a *State) Notifications() {
	c := ui.Current()
	const id = "moon-status"

	n := a.Notice
	a.Notice = notification{}
	if n.dismiss {
		c.CloseToast(id)
	}
	if n.Message != "" {
		timeout := 3 * time.Second
		switch n.kind {
		case "success":
			timeout = 2 * time.Second
		case "error":
			timeout = 6 * time.Second
		}
		c.AddToast(ui.Toast{ID: id, Title: statusMessage(n.Message), Type: n.kind, Timeout: timeout})
	}
}

func (a *State) OperationError(err error) {
	if errors.Is(err, platform.ErrTUNRequiresAdmin) && a.RequestAdmin != nil {
		a.ConfirmAdmin()
		return
	}
	if a.Modal.Open {
		a.Modal.Err = err.Error()
		return
	}
	a.Failure(err.Error())
}

func (a *State) ConfirmAdmin() {
	a.Notice = notification{dismiss: true}
	dirty := false
	for page := range a.Forms {
		if a.Dirty(page) {
			dirty = true
			break
		}
	}
	a.ShowDialog("开启虚拟网卡", "以管理员身份重启", 418, func() {
		c := ui.Current()
		widgets.Row(12).Style(s.Align(s.Start)).Children(func() {
			ui.Box().Style(s.Width(40), s.Height(40), s.NoShrink(true), s.Radius(12), s.Background(widgets.Mint), s.Align(s.Center), s.Justify(s.Center)).Children(func() { widgets.Icon("shield", 22, widgets.Accent) })
			widgets.Flex(ui.Column()).Style(s.Gap(6)).Children(func() {
				widgets.Title(locales.In(c.Locale()).AdministratorAccessRequired())
				widgets.Text(locales.In(c.Locale()).AdminRestartPrompt(), 13, widgets.Muted).Style(s.LineHeight(1.55))
			})
		})
		if dirty {
			widgets.Text(locales.In(c.Locale()).AdminUnsavedWarning(), 13, widgets.Hex("#8a571c")).Style(s.Background(widgets.Hex("#fff6e7")), s.Padding(9, 12)).Style(s.Radius(7))
		}
	}, func() {
		if !a.Modal.Open || a.Busy {
			return
		}
		a.Modal.Open = false
		a.RequestAdmin()
	})
}
