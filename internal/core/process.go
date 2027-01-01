package core

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"clash-moon/internal/config"
	"clash-moon/internal/platform"
)

func (e *Engine) stop() {
	e.flushUsage()
	e.run.Stop()
	if e.run != nil {
		_ = os.Remove(filepath.Join(e.work, "config.yaml"))
	}
	e.run = nil
	e.totals = usageCounters{}
	e.last = time.Time{}
	e.state = config.Status{Events: e.state.Events, Past: e.state.Past}
}

func (e *Engine) Shutdown() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil
	}
	e.closed = true
	defer e.releaseUnusedTUN()
	err := e.os.Release()
	e.stop()
	return errors.Join(err, e.db.Close())
}

// InstallUpdate is only called with a verified local archive. Keep polling
// and other engine operations out of the brief network interruption.
func (e *Engine) InstallUpdate(install func() error) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return errors.New("应用已退出")
	}
	if err := e.os.Release(); err != nil {
		return err
	}
	defer e.releaseUnusedTUN()
	running := e.run != nil
	e.stop()
	err := install()
	if err != nil && running {
		return errors.Join(err, e.boot(e.saved))
	}
	return err
}

func (e *Engine) Restart() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return errors.New("应用已退出")
	}
	defer e.releaseUnusedTUN()
	permissionErr := e.prepareCore(e.saved)
	if permissionErr != nil && e.run != nil {
		return permissionErr
	}
	if err := e.os.Release(); err != nil {
		return err
	}
	e.stop()
	e.retry = 0
	if permissionErr != nil {
		w := e.saved.Copy()
		w.Enabled[config.TUN] = false
		if err := e.boot(w); err != nil {
			return err
		}
		err := e.store().Save(w, false, "")
		e.saved = w
		if err != nil {
			return err
		}
		return permissionErr
	}
	return e.bootPrepared(e.saved)
}

// Keep available ports intact and hold all candidates until the whole set is known.
func (e *Engine) RecoverPorts() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.run != nil || !e.state.PortConflict {
		return errors.New("端口状态已变化，请重试")
	}
	w := e.saved.Copy()
	if err := allocatePorts(w.Forms[config.Kernel]); err != nil {
		return err
	}
	return e.change(w, config.Kernel)
}

func allocatePorts(k config.Fields) error {
	var held []net.Listener
	defer func() {
		for _, l := range held {
			l.Close()
		}
	}()
	var conflicts []string
	for _, name := range []string{"mixed", "socks", "http"} {
		if !k.On(name + "On") {
			continue
		}
		l, err := net.Listen("tcp4", "127.0.0.1:"+k[name])
		if err != nil {
			conflicts = append(conflicts, name)
			continue
		}
		held = append(held, l)
	}
	for _, name := range conflicts {
		l, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			return err
		}
		held = append(held, l)
		k[name] = strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
	}
	return nil
}

func (e *Engine) releaseUnusedTUN() {
	if e.tun != nil && (e.run == nil || e.run.Cmd != nil) {
		e.tun.Close()
		e.tun = nil
	}
}

func (e *Engine) prepareCore(w config.Workspace) error {
	if !w.Enabled[config.TUN] || e.tun != nil {
		return nil
	}
	var err error
	e.tun, err = platform.PrepareTUN(e.exe, e.work)
	return err
}

func (e *Engine) boot(w config.Workspace) error {
	if err := e.prepareCore(w); err != nil {
		e.state.Fault = Scrub(err.Error())
		return err
	}
	return e.bootPrepared(w)
}

func (e *Engine) syncDNS(w config.Workspace) error {
	if e.tun == nil || !w.Enabled[config.TUN] {
		return nil
	}
	return e.tun.SyncDNS(config.RouteTUNDNS(w.Forms[config.TUN]))
}

func (e *Engine) bootPrepared(w config.Workspace) (err error) {
	conflict := false
	defer func() {
		if err != nil {
			e.stop()
			e.state.PortConflict = conflict
			e.state.Fault = Scrub(err.Error())
			e.emit("ERROR", e.state.Fault)
		}
	}()
	if _, err = os.Stat(e.exe); err != nil {
		return errors.New("未找到 Mihomo，请检查随包内核")
	}
	k := w.Forms[config.Kernel]
	for _, p := range []string{"mixed", "socks", "http"} {
		if k.On(p + "On") {
			l, er := net.Listen("tcp4", "127.0.0.1:"+k[p])
			if er != nil {
				conflict = true
				return fmt.Errorf("端口 %s 不可用，请修改端口后重试", k[p])
			}
			l.Close()
		}
	}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	addr := l.Addr().String()
	l.Close()
	secret := cmp.Or(k["secret"], platform.RandomID()+platform.RandomID())
	b, err := config.Compile(w, addr, secret)
	if err != nil {
		return err
	}
	file := filepath.Join(e.work, "config.yaml")
	if err = platform.AtomicWrite(file, b); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(file)
		}
	}()
	var cmd *exec.Cmd
	var stream io.ReadCloser
	var release func()
	if e.tun != nil && w.Enabled[config.TUN] {
		stream, err = e.tun.Start(b)
		if err != nil {
			return err
		}
		release = e.tun.Stop
	} else {
		cmd = exec.Command(e.exe, "-d", e.work, "-f", file)
		platform.Hidden(cmd)
		stream, err = cmd.StdoutPipe()
		if err != nil {
			return err
		}
		cmd.Stderr = cmd.Stdout
		if err = cmd.Start(); err != nil {
			return err
		}
		release, err = platform.BindProcess(cmd.Process.Pid)
		if err != nil {
			cmd.Process.Kill()
			cmd.Wait()
			return err
		}
	}
	p := &Process{Cmd: cmd, Secret: secret, Addr: addr, Release: release, Done: make(chan struct{})}
	e.run = p
	go func() {
		defer close(p.Done)
		scan := bufio.NewScanner(stream)
		scan.Buffer(make([]byte, 16384), 2<<20)
		for scan.Scan() {
			line := scan.Text()
			level := "INFO"
			if _, rest, ok := strings.Cut(line, "level="); ok {
				level = strings.ToUpper(strings.SplitN(rest, " ", 2)[0])
			}
			if level == "WARNING" {
				level = "WARN"
			}
			if _, msg, ok := strings.Cut(line, "msg="); ok {
				line = strings.Trim(msg, "\"")
			}
			e.emit(level, line)
		}
		if cmd != nil {
			cmd.Wait()
		} else {
			stream.Close()
		}
	}()
	version, err := p.waitReady(w, 12*time.Second)
	if err != nil {
		e.drain()
		return err
	}
	if err = e.syncDNS(w); err != nil {
		return err
	}
	if err = p.Restore(w); err != nil {
		return err
	}
	if w.Enabled[config.System] {
		if err = e.os.Apply(w.ProxyOptions()); err != nil {
			return err
		}
	}
	e.state.Started = time.Now()
	e.state.Version = version
	e.state.Fault = ""
	e.updateRouting(w)
	e.emit("INFO", "Mihomo "+version+" 已启动")
	return nil
}

// The controller can answer before TUN and the proxy ports are ready,
// including on Windows when relaunching immediately after an update.
func (p *Process) waitReady(w config.Workspace, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	probe := time.NewTimer(0)
	defer probe.Stop()
	lastErr := errors.New("内核未响应，请检查配置后重试")
	for {
		select {
		case <-p.Done:
			return "", errors.New("内核启动失败，请查看实时日志")
		case <-ctx.Done():
			return "", lastErr
		case <-probe.C:
		}
		var version struct{ Version string }
		if p.get(ctx, "/version", &version) == nil && version.Version != "" {
			err := p.verify(ctx, w)
			if err == nil {
				return version.Version, nil
			}
			if ctx.Err() == nil {
				lastErr = err
			}
		}
		probe.Reset(70 * time.Millisecond)
	}
}

// PATCH keeps the active rules, providers and proxy selections intact. Use the
// same TUN fields for the live listener and the next start, including empty lists.
func (e *Engine) patchTUN(w config.Workspace) error {
	cfg, err := config.Configuration(w, e.run.Addr, e.run.Secret)
	if err != nil {
		return err
	}
	b, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	tun := cfg["tun"]
	if !w.Enabled[config.TUN] {
		tun = config.Doc{"enable": false}
	}
	if err = e.run.Set("PATCH", "/configs", config.Doc{"tun": tun}); err != nil {
		return err
	}
	return e.verifyAndWrite(w, b)
}

func (e *Engine) reload(w config.Workspace) error {
	b, err := config.Compile(w, e.run.Addr, e.run.Secret)
	if err != nil {
		return err
	}
	if err = e.run.Set("PUT", "/configs?force=true", map[string]string{"payload": string(b)}); err != nil {
		return err
	}
	if err = e.verifyAndWrite(w, b); err != nil {
		return err
	}
	e.updateRouting(w)
	return e.run.Restore(w)
}

func (e *Engine) verifyAndWrite(w config.Workspace, b []byte) error {
	if err := e.run.verify(context.Background(), w); err != nil {
		return err
	}
	if err := e.syncDNS(w); err != nil {
		return err
	}
	return platform.AtomicWrite(filepath.Join(e.work, "config.yaml"), b)
}

func validateMihomo(cfg config.Doc, exe, dir, work string) error {
	b, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Join(dir, "cache"), "check-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(b)
	file.Close()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-t", "-d", work, "-f", file.Name())
	platform.Hidden(cmd)
	if cmd.Run() != nil {
		return errors.New("Mihomo 校验失败，请检查订阅配置，原有配置已保留")
	}
	return nil
}
