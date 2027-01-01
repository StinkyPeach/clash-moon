package core

import (
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"clash-moon/internal/config"
	"clash-moon/internal/platform"
)

type Engine struct {
	mu                   sync.Mutex
	dir, exe, work, logs string
	db                   *sql.DB
	totals               usageCounters
	latency              map[string]int
	latencyID            string
	nodeEpoch            uint64
	saved                config.Workspace
	os                   platform.Proxy
	run                  *Process
	tun                  *platform.PreparedCore
	state                config.Status
	pipe                 chan config.Entry
	last, lastNodes      time.Time
	logDay               string
	order                map[string]int
	closed               bool
	retry                int
}

func (e *Engine) Workspace() config.Workspace {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.saved.Copy()
}

func (e *Engine) change(next config.Workspace, kind string) error {
	return e.commit(next, kind, "")
}

func (e *Engine) commit(next config.Workspace, kind, replacedID string) error {
	if e.closed {
		return errors.New("正在退出")
	}
	old := e.saved
	defer e.releaseUnusedTUN()
	if next.Enabled[config.TUN] && (!old.Enabled[config.TUN] || kind == config.Kernel) {
		if next.Forms[config.TUN]["stack"] == "Mips" {
			return errors.New("此 Mihomo 版本不支持 Mips 堆栈，请选择 Mixed、gVisor 或 System")
		}
		if err := e.prepareCore(next); err != nil {
			return err
		}
	}
	// Unix TUN sessions pass capabilities (Linux) or an open utun (macOS)
	// at exec time. A replacement drops that access when TUN is disabled.
	if runtime.GOOS == "linux" && kind == config.TUN && next.Enabled[config.TUN] != old.Enabled[config.TUN] {
		kind = config.Kernel
	}
	if runtime.GOOS == "darwin" && (old.Enabled[config.TUN] || next.Enabled[config.TUN]) {
		// A replacement listener cannot reopen an inherited utun descriptor.
		// Ordinary rule, DNS and subscription changes can still use hot reload.
		switch kind {
		case config.TUN:
			if old.Enabled[config.TUN] != next.Enabled[config.TUN] || !maps.Equal(old.Forms[config.TUN], next.Forms[config.TUN]) {
				kind = config.Kernel
			}
		case config.DNS, config.Subs:
			if tunRange(old) != tunRange(next) {
				kind = config.Kernel
			}
		}
	}
	apply := func(w config.Workspace) error {
		switch kind {
		case "persist":
			return nil
		case config.App:
			if old.Forms[config.App].On("autoStart") != next.Forms[config.App].On("autoStart") {
				return platform.Startup(w.Forms[config.App].On("autoStart"))
			}
			return nil
		case "mode":
			if err := e.run.Set("PATCH", "/configs", map[string]string{"mode": config.Modes[w.Mode]}); err != nil {
				return err
			}
			var actual struct{ Mode string }
			if err := e.run.Get("/configs", &actual); err != nil {
				return err
			}
			if !strings.EqualFold(actual.Mode, config.Modes[w.Mode]) {
				return fmt.Errorf("内核未切换到%s模式", w.Mode)
			}
			b, err := config.Compile(w, e.run.Addr, e.run.Secret)
			if err != nil {
				return err
			}
			return platform.AtomicWrite(filepath.Join(e.work, "config.yaml"), b)
		case config.System:
			if w.Enabled[config.System] && e.run == nil {
				return errors.New("内核尚未启动")
			}
			return e.os.Apply(w.ProxyOptions())
		case config.Kernel, "reset":
			if err := e.os.Release(); err != nil {
				return err
			}
			e.stop()
			return e.boot(w)
		default:
			if e.run == nil {
				return errors.New("内核未运行，请在内核设置中重试")
			}
			if w.Enabled[config.TUN] {
				if err := platform.TunPermission(); err != nil {
					return err
				}
			}
			// On Unix a TUN change can also change DNS or require a new process.
			if runtime.GOOS == "windows" && kind == config.TUN {
				return e.patchTUN(w)
			}
			return e.reload(w)
		}
	}
	if err := apply(next); err != nil {
		if e.run == nil && kind != config.Kernel && kind != "reset" && kind != config.System {
			return err
		}
		return errors.Join(err, apply(old))
	}
	if err := e.store().Save(next, kind == "reset", replacedID); err != nil {
		return errors.Join(err, apply(old))
	}
	if old.Active != next.Active || kind == "reset" || (replacedID != "" && replacedID == next.Active) {
		e.nodeEpoch++
		e.latency = nil
		e.state.Nodes = nil
	}
	e.saved = next
	if kind == config.Kernel || kind == "reset" {
		e.logDay = ""
	}
	return nil
}

func tunRange(w config.Workspace) string {
	cfg, _ := config.Configuration(w, "", "")
	dns, _ := cfg["dns"].(config.Doc)
	if r, _ := dns["fake-ip-range"].(string); r != "" {
		return r
	}
	return "198.18.0.1/16"
}

func (e *Engine) Save(key string, f config.Fields) error {
	if _, msg := config.Validate(key, f); msg != "" {
		return errors.New(msg)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	w := e.saved.Copy()
	w.Forms[key] = maps.Clone(f)
	if key == config.DNS || key == config.Sniff || key == config.TUN {
		if !w.Enabled[key] {
			key = "persist"
		}
	}
	return e.change(w, key)
}

func (e *Engine) Reset() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	prev := e.saved.Forms[config.App].On("autoStart")
	if prev {
		if err := platform.Startup(false); err != nil {
			return err
		}
	}
	err := e.change(config.Defaults(), "reset")
	if err != nil && prev {
		_ = platform.Startup(true)
	}
	return err
}

func (e *Engine) store() config.Store {
	return config.Store{DB: e.db, Dir: e.dir, Work: e.work, Previous: e.saved}
}

func Open(dir, exe string) (*Engine, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	for _, sub := range []string{"", "profiles", "overrides", "work", "cache", "logs", "backup/settings"} {
		if err = os.MkdirAll(filepath.Join(dir, sub), 0700); err != nil {
			return nil, err
		}
	}
	e := &Engine{dir: dir, work: filepath.Join(dir, "work"), logs: filepath.Join(dir, "logs"), exe: exe, pipe: make(chan config.Entry, 2048)}
	if err = e.os.Init(dir); err != nil {
		return nil, fmt.Errorf("恢复系统代理失败 %w", err)
	}
	e.db, err = config.Open(dir)
	if err != nil {
		return nil, err
	}

	if err = e.initialize(); err != nil {
		e.db.Close()
		return nil, fmt.Errorf("打开 Clash Moon 本地数据失败 %w", err)
	}
	e.saved.Forms[config.App].Flag("autoStart", platform.Starts())
	return e, nil
}

func (e *Engine) initialize() error {
	empty, err := e.store().Initialize()
	if err != nil {
		return err
	}
	if empty {
		w, err := e.store().Legacy()
		if err != nil {
			return err
		}
		// A previous migration may have finished writing a profile before
		// its database commit. Never replace local edits with workspace.dat.
		for i := range w.Sources {
			p := &w.Sources[i]
			if data, readErr := os.ReadFile(filepath.Join(e.dir, config.ProfilePath(p.ID))); readErr == nil {
				p.Body = string(data)
			} else if !errors.Is(readErr, os.ErrNotExist) {
				return readErr
			}
		}
		if err = e.store().Save(w, false, ""); err != nil {
			return err
		}
	}
	w, err := e.store().Load()
	if err != nil {
		return err
	}
	if _, exists := w.Forms[config.App]["ipRefreshMinutes"]; !exists {
		w.Forms[config.App]["ipRefreshMinutes"] = config.DefaultIPMinutes
	}
	e.saved = w
	return nil
}
