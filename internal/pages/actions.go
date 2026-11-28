package pages

import (
	"errors"
	"maps"
	"os"
	"runtime/debug"
	"runtime/metrics"
	"slices"
	"time"

	"github.com/egoist/mygo"

	"clash-moon/internal/config"
	"clash-moon/internal/platform"
	widgets "clash-moon/internal/ui"
)

func (a *State) Toggle(page string, b bool) {
	e := a.Engine
	a.Perform("", func() error { return e.Toggle(page, b) }, nil)
}

func (a *State) Mode(m string) {
	if m == a.Saved.Mode {
		return
	}
	e := a.Engine
	a.Perform("", func() error { return e.Mode(m) }, nil)
}

func (a *State) Restart() {
	a.Perform("内核已重启", func() error { return a.Engine.Restart() }, nil)
}

func (a *State) File(title string, apply func(string, []byte)) {
	win := a.Win
	title = widgets.OptionLabel(mygo.App.Locale(), title)
	var path string
	var data []byte
	a.Perform("", func() error {
		files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Title: title})
		if err != nil || len(files) == 0 {
			return err
		}
		path = files[0]
		st, err := os.Stat(path)
		if err != nil {
			return err
		}
		if st.Size() > 16<<20 {
			return errors.New("文件超过 16 MB")
		}
		data, err = os.ReadFile(path)
		return err
	}, func() {
		if path != "" {
			apply(path, data)
		}
	})
}

func (a *State) Current() config.Node {
	return currentNode(a.Saved, a.Status)
}

func currentNode(w config.Workspace, status config.Status) config.Node {
	if w.Current() == nil {
		return config.Node{}
	}
	g := status.Primary(w.Mode)
	n := status.Find(g.Now)
	for range 6 {
		if n.Now == "" {
			break
		}
		n = status.Find(n.Now)
	}
	return n
}

func (a *State) Publish(w config.Workspace, s config.Status) {
	if old, next := a.Saved.Current(), w.Current(); old != nil && next != nil && old.Body != next.Body {
		a.InvalidateIP()
	}
	// Polling should not remount form inputs or an editor on every sample.
	rebuild := a.Status.Fault != s.Fault || a.Status.PortConflict != s.PortConflict ||
		a.Status.Version != s.Version || a.Status.Ready() != s.Ready() ||
		a.Saved.Active != w.Active || a.Saved.Mode != w.Mode || !maps.Equal(a.Saved.Enabled, w.Enabled) ||
		!slices.EqualFunc(a.Saved.Sources, w.Sources, func(x, y config.Source) bool {
			return x.ID == y.ID && x.Name == y.Name && x.URL == y.URL && x.Body == y.Body && x.Proxy == y.Proxy && x.Used == y.Used && x.Total == y.Total && x.Expires == y.Expires
		}) || len(a.Status.Nodes) != len(s.Nodes) || len(a.Status.Rules) != len(s.Rules)
	if a.Page == config.Overview && !rebuild {
		old := a.Current()
		next := currentNode(w, s)
		rebuild = old.Name != next.Name || old.Type != next.Type
	}
	a.pendingRefresh = a.pendingRefresh || rebuild
	if !a.pendingRefresh && !a.pendingRows {
		a.pendingRows = a.rowsChanged(s)
	}
	a.Saved = w
	a.Status = s
	defer a.tick()
	if !a.Busy && s.Ready() {
		up, down := a.Speeds()
		if a.IdleMemory.Due(time.Now(), len(s.Live) > 0 || up > 0 || down > 0) {
			go releaseIdleHeap()
		}
	}
	if a.OnDesktopSync != nil {
		a.OnDesktopSync()
	}
	a.UpdateIP()
}

// Published slices are immutable. Histories may roll over at their length
// limit, so a length comparison alone would miss new entries.
func (a *State) rowsChanged(s config.Status) bool {
	switch a.Page {
	case config.Groups:
		return !config.SameNodes(a.Status.Nodes, s.Nodes)
	case config.Rules:
		return !slices.Equal(a.Status.Rules, s.Rules)
	case config.Logs:
		return !sameHistory(a.Status.Events, s.Events)
	case config.Connections:
		if a.Connections.Paused {
			return false
		}
		if a.Connections.Closed {
			return !sameHistory(a.Status.Past, s.Past)
		}
		return !slices.EqualFunc(a.Status.Live, s.Live, func(x, y config.Connection) bool {
			return x.ID == y.ID && x.Start == y.Start && x.Metadata == y.Metadata &&
				x.Upload == y.Upload && x.Download == y.Download && x.UpSpeed == y.UpSpeed && x.DownSpeed == y.DownSpeed &&
				x.Rule == y.Rule && x.RulePayload == y.RulePayload && slices.Equal(x.Chains, y.Chains)
		})
	}
	return false
}

func sameHistory[T any](a, b []T) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

func (a *State) Poll() {
	if a.Closing || a.Loading || a.Engine == nil {
		return
	}
	a.Loading = true
	id, e, win := a.Epoch, a.Engine, a.Win
	page, background := a.Page, a.background()
	go func() {
		w, s := e.PollPage(page, background)
		win.Update(func() {
			a.Loading = false
			if id == a.Epoch && !a.Closing {
				a.Publish(w, s)
			} else if !a.Closing && !a.Busy {
				a.Poll()
			}
		})
	}()
}

func (a *State) Perform(msg string, fn func() error, success func()) {
	if a.Busy {
		a.Notify("请等待当前操作完成")
		return
	}
	if a.Engine == nil {
		return
	}
	a.Epoch++
	a.Busy = true
	win, e := a.Win, a.Engine
	go func() {
		err := fn()
		w, s := e.Poll()
		win.Update(func() {
			defer a.refresh()
			if a.Closing {
				return
			}
			a.Busy = false
			// A short delay test can finish between two connection samples.
			if a.Proxies.TestingGroup != "" {
				a.IdleMemory.lastTraffic = time.Now()
			}
			a.Proxies.TestingGroup = ""
			a.Epoch++
			a.Publish(w, s)
			if err != nil {
				a.OperationError(err)
				return
			}
			if success != nil {
				success()
			}
			if msg != "" {
				a.Success(msg)
			}
		})
	}()
}

// Each busy period can schedule at most one check. Short gaps between
// video segments are not a reason to interrupt the next download.
type IdleMemory struct {
	lastTraffic, lastCheck time.Time
}

func (m *IdleMemory) Due(now time.Time, active bool) bool {
	if active {
		m.lastTraffic = now
		return false
	}
	if m.lastTraffic.IsZero() || now.Sub(m.lastTraffic) < 10*time.Second || now.Sub(m.lastCheck) < 2*time.Minute {
		return false
	}
	m.lastTraffic = time.Time{}
	m.lastCheck = now
	return true
}

// A burst can leave both free spans and allocations awaiting the next GC.
// Growth since the last collection is a pressure estimate, not a claim
// that all new objects are dead. Due limits this to one check per burst.
func releaseIdleHeap() {
	samples := []metrics.Sample{
		{Name: "/memory/classes/heap/free:bytes"},
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/gc/heap/live:bytes"},
	}
	metrics.Read(samples)
	free, objects, live := samples[0].Value.Uint64(), samples[1].Value.Uint64(), samples[2].Value.Uint64()
	if free+objects-min(objects, live) >= 8<<20 {
		debug.FreeOSMemory()
	}
}

func (a *State) Speeds() (int64, int64) {
	if n := len(a.Status.History); n > 0 {
		sample := a.Status.History[n-1]
		return sample.Up, sample.Down
	}
	return 0, 0
}

func (a *State) RestartAsAdmin(root, bin string) {
	if a.Busy || a.Closing {
		return
	}
	a.Busy = true
	win := a.Win
	owner := win.NativeHandle()
	go func() {
		err := platform.LaunchAdmin(owner, root, bin)
		win.Update(func() {
			defer a.refresh()
			if !a.Closing {
				a.FinishRestart(err, mygo.App.Quit)
			}
		})
	}()
}

// Keep the existing window, kernel and system proxy alive until the new
// process has confirmed it is elevated and can use this workspace.
func (a *State) FinishRestart(err error, quit func()) {
	if err == nil {
		quit()
		return
	}
	a.Busy = false
	if errors.Is(err, platform.ErrAdminCanceled) {
		a.Notify(platform.ErrAdminCanceled.Error())
		return
	}
	a.Failure("无法以管理员身份重启。" + err.Error())
}
