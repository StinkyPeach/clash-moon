// Package pages owns window-scoped page state, actions and rendering.
package pages

import (
	"context"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"clash-moon/internal/config"
	"clash-moon/internal/core"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

// State is mutated on the UI thread. Workers publish snapshots via Window.Update.
type State struct {
	Win                          *mygo.Window
	OnDesktopSync                func()
	OnTrayRefresh                func(needsWindow bool)
	OnMeterTitle                 func(string)
	Engine                       *core.Engine
	Saved                        config.Workspace
	Status                       config.Status
	Page                         string
	Slim, Busy, Loading, Closing bool
	width                        *ui.Memo[float32]
	Epoch                        int
	IdleMemory                   IdleMemory
	pendingRefresh, pendingRows  bool

	ChangeLocale                   func(string)
	RequestAdmin                   func()
	Notice                         notification
	Modal                          dialog
	Forms                          map[string]config.Fields
	Extra                          map[string]string
	ErrKey, ErrMsg                 string
	revision, live, edits, filters *ui.Signal[int]
	scrolls                        map[string]*ui.ScrollState
	WantFocus                      bool

	Overview      Overview
	Proxies       Proxies
	Subscriptions Subscriptions
	Connections   Connections
	Rules         Rules
	Logs          Logs
	Settings      Settings
	Updates       Updates
}

func New(w config.Workspace) *State {
	return &State{
		Saved: w, Page: config.Overview, Forms: w.Copy().Forms, Extra: map[string]string{},
		Overview:      Overview{AutoIP: true, Cursor: -1},
		Proxies:       Proxies{Sort: "延迟升序", Region: "全部地区", Folded: map[string]bool{}, Filters: map[string]bool{}},
		Subscriptions: Subscriptions{Refreshing: map[string]bool{}},
		Settings:      Settings{Icons: map[string]ui.ImageSource{}},
		Rules:         Rules{RuleType: "全部类型"},
		Connections:   Connections{Order: "下载速度"},
		Logs:          Logs{Level: "调试"},
	}
}

var pageNames = map[string]func(locales.Messages) string{
	config.Overview:    locales.Messages.Overview,
	config.System:      locales.Messages.SystemProxy,
	config.TUN:         locales.Messages.Tun,
	config.DNS:         locales.Messages.DnsOverride,
	config.Sniff:       locales.Messages.SnifferOverride,
	config.Groups:      locales.Messages.ProxyGroups,
	config.Rules:       locales.Messages.RoutingRules,
	config.Connections: locales.Messages.Connections,
	config.Logs:        locales.Messages.LiveLogs,
	config.Subs:        locales.Messages.Subscriptions,
	config.App:         locales.Messages.Settings,
	config.Kernel:      locales.Messages.CoreSettings,
	config.Network:     locales.Messages.NetworkAccess,
}

func (a *State) Navigate(page string) {
	if a.Page == page {
		return
	}
	a.Overview.Reveal = false
	a.Overview.Cursor = -1

	a.Page = page

	if a.Win != nil && (page == config.Groups || page == config.Rules) {
		a.Poll()
	}
	if page == config.Logs {
		delete(a.scrolls, config.Logs)
	}
	a.ErrKey = ""
	a.ErrMsg = ""
	a.Modal.Open = false
	a.Notice = notification{dismiss: true}
	// Hide the address on navigation, but keep a fresh result for the same route.
	a.CancelIPLookup()
	a.UpdateIP()
}

func (a *State) Limit(key string) int {
	v, _ := strconv.Atoi(a.Extra["limit."+key])
	return max(v, 150)
}

func (a *State) More(key string) {
	c := ui.Current()
	widgets.Button("", locales.In(c.Locale()).ShowMore(), false, func() { a.Extra["limit."+key] = strconv.Itoa(a.Limit(key) + 150) }).Style(s.AlignSelf(s.Center))
}

type ipRoute struct {
	source, mode, selected, node string
	started                      time.Time
}

type Overview struct {
	RangeIndex int
	Cursor     int

	AutoIP      bool
	Reveal      bool
	Checking    bool
	Exit        core.Exit
	IPMessage   string
	route       ipRoute
	LastIPCheck time.Time
	Cancel      context.CancelFunc
	Generation  int
	ChartPath   ui.Path
}

type Proxies struct {
	Sort         string
	Query        string
	Region       string
	Folded       map[string]bool
	Filters      map[string]bool
	Locate       string
	Refocus      bool
	TestingGroup string
}

type Subscriptions struct {
	Refreshing    map[string]bool
	RefreshingAll bool
	Address       string
	Via           bool
}

type Rules struct {
	RuleType   string
	RuleSearch string
}

type Connections struct {
	ConnSearch string
	Order      string
	Closed     bool
	Table      bool
	Paused     bool
	Ascending  bool
	Frozen     []config.Connection
}

type Logs struct {
	LogSearch string
	Level     string
	LogList   *ui.ListElement[int, int]
}

type Settings struct {
	Tab          int
	IconState    int
	Icons        map[string]ui.ImageSource
	ShowSecret   bool
	FoldFallback bool
}

// PageName resolves titles at render time so language changes need no state reset.
func PageName(locale, page string) string {
	if name := pageNames[page]; name != nil {
		return name(locales.In(locale))
	}
	return ""
}

func bump(sig *ui.Signal[int]) {
	if sig != nil {
		sig.Set(sig.Peek() + 1)
	}
}

func (a *State) refresh() {
	if a.OnTrayRefresh != nil {
		a.OnTrayRefresh(a.Modal.Open || a.Notice.kind == "error")
		if a.background() {
			a.pendingRefresh = true
			return
		}
	}
	bump(a.revision)
}

// Tray actions use the same window context and completion path as page actions.
func (a *State) TrayAction(fn func()) {
	a.Win.Update(func() {
		if !a.Closing {
			fn()
			a.refresh()
		}
	})
}

func (a *State) background() bool {
	return a.Win != nil && (a.Win.IsMinimized() || !a.Win.IsVisible())
}

// Keep only the latest snapshot while the main window is hidden. The tray
// and floating window have their own updates and never wait on this signal.
func (a *State) tick() {
	if a.background() {
		return
	}
	refresh, rows := a.pendingRefresh, a.pendingRows
	a.pendingRefresh, a.pendingRows = false, false
	if refresh {
		a.refresh()
		return
	}
	if rows {
		bump(a.filters)
	}
	bump(a.live)
}

func (a *State) Resume() {
	if !a.Closing {
		a.tick()
		a.Poll()
		a.PresentUpdate()
	}
}

func (a *State) scroll(key string) *ui.ScrollState {
	if a.scrolls == nil {
		a.scrolls = make(map[string]*ui.ScrollState)
	}
	if a.scrolls[key] == nil {
		a.scrolls[key] = ui.NewScrollState()
	}
	return a.scrolls[key]
}
