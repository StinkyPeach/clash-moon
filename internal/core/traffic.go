package core

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"clash-moon/internal/config"
)

func (e *Engine) sampleNodes() error {
	var payload struct{ Proxies map[string]config.Node }
	if err := e.run.Get("/proxies", &payload); err != nil {
		return err
	}
	e.loadLatency()
	nodes := make([]config.Node, 0, len(payload.Proxies))
	for name, n := range payload.Proxies {
		n.Name = name
		n.Delay = e.latency[name]
		if len(n.History) > 0 {
			n.Delay = n.History[len(n.History)-1].Delay
			n.History = nil // Only the latest delay is displayed.
			if n.Delay == 0 {
				n.Delay = -1
			}
		}
		nodes = append(nodes, n)
	}
	slices.SortFunc(nodes, func(a, b config.Node) int {
		x, y := e.order[a.Name], e.order[b.Name]
		return cmp.Or(cmp.Compare(cmp.Or(x, len(e.order)+1), cmp.Or(y, len(e.order)+1)), cmp.Compare(a.Name, b.Name))
	})
	e.state.Nodes = nodes
	return nil
}

func (e *Engine) sample(now time.Time, nodeInterval time.Duration) error {
	var report struct {
		Connections                []config.Connection
		DownloadTotal, UploadTotal int64
	}
	if err := e.run.Get("/connections", &report); err != nil {
		return err
	}
	if len(e.state.Nodes) == 0 || now.Sub(e.lastNodes) >= nodeInterval {
		if err := e.sampleNodes(); err != nil {
			return err
		}
		e.lastNodes = now
	}
	s := &e.state
	e.trackUsage(now, report.UploadTotal, report.DownloadTotal)
	period := now.Sub(e.last).Seconds()
	if e.last.IsZero() || period >= 0.8 {
		up, down := int64(0), int64(0)
		if !e.last.IsZero() {
			up = max(0, int64(float64(report.UploadTotal-s.Up)/period))
			down = max(0, int64(float64(report.DownloadTotal-s.Down)/period))
		}
		s.Up = report.UploadTotal
		s.Down = report.DownloadTotal
		e.last = now
		s.History = append(s.History, config.Sample{At: now.Unix(), Up: up, Down: down})
		for len(s.History) > 0 && s.History[0].At < now.Unix()-3600 {
			s.History = s.History[1:]
		}
	}
	s.Live, s.Past = Reconcile(s.Live, report.Connections, s.Past, now, max(period, 0.1))
	return nil
}

func Reconcile(before, next, past []config.Connection, now time.Time, seconds float64) ([]config.Connection, []config.Connection) {
	prev := make(map[string]int, len(before))
	for i := range before {
		prev[before[i].ID] = i
	}
	for i, v := range next {
		if idx, ok := prev[v.ID]; ok {
			old := &before[idx]
			next[i].UpSpeed = max(0, int64(float64(v.Upload-old.Upload)/seconds))
			next[i].DownSpeed = max(0, int64(float64(v.Download-old.Download)/seconds))
			delete(prev, v.ID)
		}
	}
	for _, idx := range prev {
		v := before[idx]
		v.Closed = now
		past = append(past, v)
	}
	if len(past) > 2000 {
		past = past[len(past)-2000:]
	}
	return next, past
}

// Poll returns a read-only status snapshot. History buffers are append-only:
// discard old entries by reslicing, never overwrite a published element.
func (e *Engine) Poll() (config.Workspace, config.Status) {
	return e.poll(0, true)
}

// PollPage keeps traffic and connection history at full resolution. The
// node catalog is needed less often outside the group picker. User actions
// still call Poll, which refreshes everything immediately.
func (e *Engine) PollPage(page string, background bool) (config.Workspace, config.Status) {
	interval := 5 * time.Second
	if background {
		interval = 15 * time.Second
	} else if page == config.Groups {
		interval = 0
	}
	return e.poll(interval, !background && page == config.Rules)
}

func (e *Engine) poll(nodeInterval time.Duration, evaluateRules bool) (config.Workspace, config.Status) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.closed && e.run != nil {
		select {
		case <-e.run.Done:
			_ = e.os.Release()
			e.stop()
			e.retry++
			e.state.Fault = "内核意外退出"
			if e.retry <= 2 {
				_ = e.boot(e.saved)
			}
			e.releaseUnusedTUN()
		default:
			if err := e.sample(time.Now(), nodeInterval); err != nil {
				e.state.Fault = "内核未响应，请重试"
				e.state.Nodes = nil
				e.state.Live = nil
				e.state.History = nil
				e.state.Up, e.state.Down = 0, 0
				e.last = time.Time{}
				_ = e.os.Release()
			} else {
				e.state.Fault = ""
			}
		}
	}
	e.drain()
	s := e.state
	s.History = slices.Clip(s.History)
	s.Past = slices.Clip(s.Past)
	s.Events = slices.Clip(s.Events)
	if evaluateRules {
		s.Rules = config.Evaluate(s.Rules, s.Live, e.saved.Mode)
	}
	w := e.saved.Copy()
	if w.Enabled[config.System] && !e.os.Matches() {
		w.Enabled[config.System] = false
	}
	if !s.Ready() {
		w.Enabled[config.TUN] = false
	}
	return w, s
}

func (e *Engine) emit(level, message string) {
	select {
	case e.pipe <- config.Entry{Time: time.Now(), Level: level, Message: Scrub(message)}:
	default:
	}
}

func (e *Engine) drain() {
	k := e.saved.Forms[config.Kernel]
	for {
		select {
		case v := <-e.pipe:
			e.state.Events = append(e.state.Events, v)
			if len(e.state.Events) > 2000 {
				e.state.Events = e.state.Events[len(e.state.Events)-2000:]
			}
			if !k.On("noFile") {
				e.writeLog(v, k)
			}
		default:
			return
		}
	}
}

func (e *Engine) writeLog(v config.Entry, k config.Fields) {
	day := v.Time.Format(time.DateOnly)
	if e.logDay != day {
		e.logDay = day
		cutoff := v.Time.AddDate(0, 0, 1-k.Int("days")).Format(time.DateOnly)
		files, _ := os.ReadDir(e.logs)
		for _, f := range files {
			name := f.Name()
			date := strings.TrimSuffix(strings.TrimPrefix(name, "mihomo-"), ".log")
			if _, err := time.Parse(time.DateOnly, date); err == nil && name == "mihomo-"+date+".log" && date < cutoff && !f.IsDir() {
				_ = os.Remove(filepath.Join(e.logs, name))
			}
		}
	}
	file := filepath.Join(e.logs, "mihomo-"+day+".log")
	if info, err := os.Stat(file); err == nil && info.Size() >= int64(k.Int("size"))<<20 {
		_ = os.Remove(file)
	}
	out, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err == nil {
		fmt.Fprintf(out, "%s [%s] %s\n", v.Time.Format(time.RFC3339), v.Level, v.Message)
		out.Close()
	}
}

func (e *Engine) Clear(history bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if history {
		e.state.Past = nil
	} else {
		e.drain()
		e.state.Events = nil
	}
	return nil
}

// Flush deltas at most once per minute and on a normal stop. A kernel
// restart resets its counters, but not the daily totals stored in SQLite.
type usageCounters struct {
	day                              string
	last                             time.Time
	up, down, pendingUp, pendingDown int64
}

func (e *Engine) trackUsage(now time.Time, up, down int64) {
	t := &e.totals
	day := now.Format(time.DateOnly)
	if t.day != day {
		e.flushUsage()
		t.day = day
		t.last = now
	}
	t.pendingUp += max(0, up-t.up)
	t.pendingDown += max(0, down-t.down)
	t.up, t.down = up, down
	if now.Sub(t.last) >= time.Minute {
		e.flushUsage()
		t.last = now
	}
}

func (e *Engine) flushUsage() {
	t := &e.totals
	if t.pendingUp == 0 && t.pendingDown == 0 {
		return
	}
	err := e.store().AddUsage(t.day, t.pendingUp, t.pendingDown)
	if err != nil {
		e.emit("WARN", "流量统计保存失败")
		return
	}
	t.pendingUp, t.pendingDown = 0, 0
}

func (e *Engine) loadLatency() {
	if e.latency != nil && e.latencyID == e.saved.Active {
		return
	}
	e.latencyID = e.saved.Active
	e.latency = map[string]int{}
	if e.latencyID == "" {
		return
	}
	if err := e.store().LoadLatency(e.latencyID, e.latency); err != nil {
		e.emit("WARN", "读取测速记录失败")
	}
}

func (e *Engine) recordLatency(p *Process, id string, epoch uint64, name string, delay int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed || p != e.run || id == "" || id != e.saved.Active || epoch != e.nodeEpoch {
		return
	}
	if err := e.store().RecordLatency(id, name, delay); err != nil {
		e.emit("WARN", "保存测速记录失败")
		return
	}
	if e.latency != nil && e.latencyID == id {
		e.latency[name] = delay
	}
}

func (e *Engine) recordRefresh(id string, success bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed || e.saved.Source(id) == nil {
		return
	}
	if err := e.store().RecordRefresh(id, success); err != nil {
		e.emit("WARN", "订阅历史写入失败")
	}
}
