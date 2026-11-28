package pages

import (
	"maps"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/config"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

func (a *State) Dirty(page string) bool {
	for k, v := range a.Extra {
		if strings.HasPrefix(k, page+".") && v != "" {
			return true
		}
	}
	current, saved := a.Forms[page], a.Saved.Forms[page]
	for k, v := range current {
		if saved[k] != v {
			return true
		}
	}
	for k, v := range saved {
		if current[k] != v {
			return true
		}
	}
	return false
}

func (a *State) Undo(page string) {
	a.Forms[page] = maps.Clone(a.Saved.Forms[page])
	if page == config.App {
		a.SetLanguage(a.Forms[config.App]["language"])
	}
	a.ErrKey = ""
	a.ErrMsg = ""
	for key := range a.Extra {
		if strings.HasPrefix(key, page+".") {
			delete(a.Extra, key)
		}
	}
}

func (a *State) SaveButtons() {
	c := ui.Current()
	tr := locales.In(c.Locale())
	page := a.Page
	dirty := a.Dirty(page)
	if dirty {
		ui.Show(func() bool { return a.width.Get() > 460 }, func() { widgets.Meta(tr.Unsaved()) })
	}
	cancel := widgets.Button("", tr.Discard(), false, func() {
		if page == config.App {
			a.Undo(page)
		} else {
			a.Confirm("撤销更改", locales.Messages.DiscardUnsavedChangesOnThisPage, "撤销更改", func() { a.Undo(page) })
		}
	})
	save := widgets.Button("check", tr.Save(), true, a.Save)
	if !dirty || a.Busy {
		cancel.Disabled(true).Style(s.Background(widgets.Hex("#edf1f0")))
		save.Disabled(true).Style(s.Background(widgets.Hex("#dcebe4")), s.BorderWidth(1), s.BorderColor(widgets.Edge), s.TextColor(widgets.Hex("#416554")))
	}
	if dirty && !a.Modal.Open && !a.Busy {
		ui.Shortcut(ui.Ctrl, ui.KeyS, widgets.Action(a.Save))
	}
}

func (a *State) Save() {
	page := a.Page
	draft := maps.Clone(a.Forms[page])
	for k, v := range a.Extra {
		if strings.HasPrefix(k, page+".") && strings.TrimSpace(v) != "" {
			key := strings.TrimPrefix(k, page+".")
			value := strings.TrimSpace(v)
			if !slices.Contains(draft.List(key), value) {
				draft.Put(key, append(draft.List(key), value))
			}
		}
	}
	if key, msg := config.Validate(page, draft); msg != "" {
		a.ErrKey = key
		a.ErrMsg = msg
		a.WantFocus = true
		if page == config.App {
			a.Settings.Tab = 0
		}
		return
	}
	a.ErrKey = ""
	a.ErrMsg = ""
	if a.Engine == nil {
		a.Saved.Forms[page] = draft
		a.Undo(page)
		return
	}
	a.Perform("设置已保存", func() error { return a.Engine.Save(page, draft) }, func() { a.Undo(page) })
}

func (a *State) SetLanguage(value string) {
	if a.ChangeLocale != nil {
		a.ChangeLocale(languageTag(value))
	}
}

// Save just this preference, leaving any unrelated settings edits in progress.
func (a *State) SetFloating(visible bool) {
	draft := maps.Clone(a.Saved.Forms[config.App])
	draft.Flag("floating", visible)
	a.Perform("", func() error { return a.Engine.Save(config.App, draft) }, func() {
		a.Forms[config.App].Flag("floating", visible)
	})
}

func (a *State) InitLanguage(value string) {
	a.ChangeLocale = mygo.App.SetLocale
	a.SetLanguage(value)
	mygo.App.OnLocaleChanged(func(locale string) {
		a.InvalidateIP()
		a.UpdateIP()
		if a.OnMeterTitle != nil {
			a.OnMeterTitle(locales.In(locale).ClashMoonTraffic())
		}
	})
}

// Keep the persisted language choices independent of the displayed labels.
// MyGo resolves an empty override using the OS's preferred languages.
func languageTag(value string) string {
	switch value {
	case "繁體中文", "繁体中文":
		return "zh-Hant"
	case "English":
		return "en"
	case "跟随系统":
		return ""
	default:
		return "zh-Hans"
	}
}
