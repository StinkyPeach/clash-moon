package core

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"sync"
	"time"

	"clash-moon/internal/config"
)

func (e *Engine) updateRouting(w config.Workspace) {
	e.state.Rules = config.RulesView(w)
	e.order = map[string]int{}
	data, _ := config.Base(w)
	groups, _ := data["proxy-groups"].([]any)
	for i, g := range groups {
		group, _ := g.(config.Doc)
		if name, ok := group["name"].(string); ok {
			e.order[name] = i + 1
		}
	}
}

func (e *Engine) Toggle(key string, on bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	w := e.saved.Copy()
	w.Enabled[key] = on
	return e.change(w, key)
}

func (e *Engine) Mode(mode string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if config.Modes[mode] == "" {
		return errors.New("无效的代理模式")
	}
	if mode == e.saved.Mode {
		return nil
	}
	// Browsers can send new requests over existing HTTP/2 or QUIC sessions.
	// Snapshot the core, not the last UI poll. Never delete a new session
	// created while the new mode was being persisted.
	var old struct{ Connections []ConnectionRef }
	snapshotErr := e.run.Get("/connections", &old)
	w := e.saved.Copy()
	w.Mode = mode
	if err := e.change(w, "mode"); err != nil {
		return err
	}
	if snapshotErr != nil {
		return fmt.Errorf("已切换到%s模式，但无法获取旧连接：%w", mode, snapshotErr)
	}
	if err := e.run.ClosePrevious(old.Connections); err != nil {
		return fmt.Errorf("已切换到%s模式，但部分旧连接未能断开：%w", mode, err)
	}
	return nil
}

func (e *Engine) Select(group, name string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	w := e.saved.Copy()
	src := w.Current()
	if src == nil {
		return errors.New("等待订阅")
	}
	current := e.state.Find(group).Now
	if err := e.run.Set("PUT", "/proxies/"+url.PathEscape(group), map[string]string{"name": name}); err != nil {
		return err
	}
	if src.Selected == nil {
		src.Selected = map[string]string{}
	}
	src.Selected[group] = name
	if err := e.change(w, "persist"); err != nil {
		_ = e.run.Set("PUT", "/proxies/"+url.PathEscape(group), map[string]string{"name": current})
		return err
	}
	return nil
}

func (e *Engine) Rule(index int, enabled bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	w := e.saved.Copy()
	p := w.Current()
	if p == nil {
		return errors.New("请先导入订阅")
	}
	if p.Disabled == nil {
		p.Disabled = map[int]bool{}
	}
	p.Disabled[index] = !enabled
	return e.change(w, config.Rules)
}

func (e *Engine) Insert(kind, val, target, pos string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	w := e.saved.Copy()
	if err := config.AddRule(&w, kind, val, target, pos); err != nil {
		return err
	}
	return e.change(w, config.Rules)
}

func (e *Engine) Disconnect(id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	path := "/connections"
	if id != "" {
		path += "/" + url.PathEscape(id)
	}
	return e.run.Set("DELETE", path, nil)
}

func (e *Engine) Test(names []string) error {
	e.mu.Lock()
	p, f, source, epoch := e.run, e.saved.Forms[config.App], e.saved.Active, e.nodeEpoch
	e.mu.Unlock()
	if p == nil {
		return errors.New("内核未就绪")
	}
	var wg sync.WaitGroup
	jobs := make(chan string)
	ms := f.Int("timeout")
	for range min(f.Int("concurrency"), len(names)) {
		wg.Go(func() {
			for name := range jobs {
				var result struct{ Delay int }
				err := p.Request("GET", "/proxies/"+url.PathEscape(name)+"/delay?url="+url.QueryEscape(f["testUrl"])+"&timeout="+strconv.Itoa(ms), nil, &result, time.Duration(ms+1500)*time.Millisecond)
				if err != nil {
					e.emit("WARN", name+" 延迟测试超时")
					result.Delay = -1
				}
				e.recordLatency(p, source, epoch, name, result.Delay)
			}
		})
	}
	for _, n := range names {
		jobs <- n
	}
	close(jobs)
	wg.Wait()
	return nil
}
