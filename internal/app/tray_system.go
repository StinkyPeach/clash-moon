package app

import (
	"github.com/egoist/mygo"

	"clash-moon/internal/config"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

// Linux panels read the whole menu over D-Bus. Keep its item IDs stable
// across traffic samples, and never retain profile YAML in menu callbacks.
type systemTray struct {
	a        *Host
	state    systemMenuState
	locale   string
	dirty    bool
	profiles []trayProfile
}

type systemMenuState struct {
	mode, active                             string
	ready, fault, proxy, tun, floating, busy bool
}

type trayProfile struct {
	id, name string
}

func (m *systemTray) unchanged(v systemMenuState, locale string) bool {
	if m.dirty || m.locale != locale || m.state != v || len(m.profiles) != len(m.a.Saved.Sources) {
		return false
	}
	for i, p := range m.a.Saved.Sources {
		if m.profiles[i] != (trayProfile{p.ID, p.Name}) {
			return false
		}
	}
	return true
}

func (m *systemTray) sync() {
	a := m.a
	w := a.Saved
	v := systemMenuState{
		mode: w.Mode, active: w.Active, ready: a.Status.Ready(), fault: a.Status.Fault != "",
		proxy: w.Enabled[config.System], tun: w.Enabled[config.TUN],
		floating: w.Forms[config.App].On("floating"), busy: a.Busy,
	}
	locale := mygo.App.Locale()
	if m.unchanged(v, locale) {
		return
	}
	a.Tray.SetMenu(mygo.NewMenu(m.items(v, locale)))
}

func (m *systemTray) items(v systemMenuState, locale string) []*mygo.MenuItem {
	a := m.a
	m.state, m.locale, m.dirty = v, locale, false
	m.profiles = make([]trayProfile, len(a.Saved.Sources))
	for i, p := range a.Saved.Sources {
		m.profiles[i] = trayProfile{p.ID, p.Name}
	}
	tr := locales.In(locale)
	show := trayItem(tr.ShowMainWindow(), a.Show)
	if v.fault && !v.ready {
		show.Subtitle = tr.CoreUnavailable()
	}
	var modes []*mygo.MenuItem
	for _, mode := range []string{"规则", "全局", "直连"} {
		it := m.command(widgets.OptionLabel(locale, mode), func() { a.Mode(mode) })
		it.Type, it.Checked = mygo.MenuItemRadio, mode == v.mode
		modes = append(modes, it)
	}
	toggle := func(label string, on bool, change func(bool)) *mygo.MenuItem {
		it := m.command(label, func() { change(!on) })
		it.Type, it.Checked = mygo.MenuItemCheckbox, on
		return it
	}
	items := []*mygo.MenuItem{show, mygo.Separator(),
		{Label: tr.TrayProxyMode(widgets.OptionLabel(locale, v.mode)), Submenu: modes},
		mygo.Separator(),
		toggle(tr.SystemProxy(), v.proxy, func(on bool) { a.Toggle(config.System, on) }),
		toggle(tr.Tun(), v.tun, func(on bool) { a.Toggle(config.TUN, on) }),
		mygo.Separator(),
	}
	if len(m.profiles) == 0 {
		items = append(items, m.link(tr.TrayImportProfile(), config.Subs))
	} else {
		items = append(items, &mygo.MenuItem{Label: tr.Subscription(), Submenu: m.subscriptions()})
	}
	return append(items, mygo.Separator(),
		toggle(tr.ShowFloatingWidget(), v.floating, a.SetFloating),
		m.link(tr.SettingsLabel(), config.App),
		m.command(tr.RestartCore(), a.Restart),
		mygo.Separator(),
		trayItem(tr.TrayQuit(), func() { m.present(a.ConfirmQuit) }),
	)
}

func trayItem(label string, run func()) *mygo.MenuItem {
	return &mygo.MenuItem{Label: label, Click: func(*mygo.MenuItem, *mygo.Window) { run() }}
}

func (m *systemTray) present(fn func()) {
	a := m.a
	a.Show()
	a.TrayAction(func() {
		if !a.Modal.Open {
			fn()
		}
	})
}

func (m *systemTray) link(label, page string) *mygo.MenuItem {
	return trayItem(label, func() { m.present(func() { m.a.Navigate(page) }) })
}

func (m *systemTray) command(label string, fn func()) *mygo.MenuItem {
	a := m.a
	it := trayItem(label, func() {
		a.TrayAction(func() {
			if a.nativeMenu != m {
				return
			}
			a.OnTrayRefresh = m.afterAction
			if !a.Busy && !a.Modal.Open {
				fn()
			}
			// MyGo toggles checks before calling us. Restore the real state
			// even if a dialog or validation prevented the operation.
			m.dirty = !a.Busy
		})
	})
	it.Disabled = m.state.busy
	return it
}

// Keep confirmations and errors visible without holding the flyout-open
// callback (which also defers update prompts) between operations.
func (m *systemTray) afterAction(needsWindow bool) {
	a := m.a
	if !a.Busy && len(a.Subscriptions.Refreshing) == 0 {
		a.OnTrayRefresh = nil
	}
	if a.nativeMenu == m {
		m.sync()
	}
	if needsWindow {
		a.Show()
	}
}

func (m *systemTray) subscriptions() []*mygo.MenuItem {
	items := make([]*mygo.MenuItem, 0, len(m.profiles))
	for _, p := range m.profiles {
		it := m.command(p.name, func() { m.a.ActivateProfile(p.id) })
		it.Type, it.Checked = mygo.MenuItemRadio, p.id == m.state.active
		items = append(items, it)
	}
	return items
}
