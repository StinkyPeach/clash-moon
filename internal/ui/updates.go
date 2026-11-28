package ui

import "github.com/egoist/mygo/ui"

// Window-scoped invalidations. Text edits keep inputs mounted; actions may change the page structure.
type Updates struct{ Action, Edit, Search func() }

var windows = map[*ui.Context]Updates{}

func BindUpdates(u Updates) {
	c := ui.Current()
	windows[c] = u
	ui.OnCleanup(func() { delete(windows, c) })
}

func Action(fn func()) func() {
	update := windows[ui.Current()].Action
	return func() {
		if fn != nil {
			fn()
		}
		if update != nil {
			update()
		}
	}
}

func Edited() {
	if fn := windows[ui.Current()].Edit; fn != nil {
		fn()
	}
}

func Filtered() {
	if fn := windows[ui.Current()].Search; fn != nil {
		fn()
	}
}
