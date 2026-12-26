package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"runtime"
	"sync"
	"syscall"
	"time"

	"clash-moon/internal/config"
)

type Process struct {
	Addr, Secret string
	Cmd          *exec.Cmd // nil when the authorized TUN session owns the child
	Release      func()
	Done         chan struct{}
}

var private = regexp.MustCompile(`(?i)(?:https?|ss|vmess|vless|trojan)://[^\s"]+|(?:password|secret|token|authorization|uuid|passwd|authentication)["'\s=:]+(?:bearer\s+)?(?:"[^"]*"|[^\s,]+)`)

func Scrub(s string) string { return private.ReplaceAllString(s, "[已隐藏]") }

func (p *Process) Request(method, path string, in, out any, timeout time.Duration) error {
	return p.request(context.Background(), method, path, in, out, timeout)
}

func (p *Process) request(ctx context.Context, method, path string, in, out any, timeout time.Duration) error {
	if p == nil {
		return errors.New("内核未就绪，请重启内核")
	}
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, "http://"+p.Addr+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+p.Secret)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		var fault struct{ Message string }
		json.NewDecoder(res.Body).Decode(&fault)
		return fmt.Errorf("Mihomo %s %s", res.Status, Scrub(fault.Message))
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(res.Body, 48<<20)).Decode(out)
}

func (p *Process) Get(path string, out any) error {
	return p.get(context.Background(), path, out)
}

func (p *Process) get(ctx context.Context, path string, out any) error {
	return p.request(ctx, "GET", path, nil, out, 2500*time.Millisecond)
}

func (p *Process) Set(method, path string, in any) error {
	return p.Request(method, path, in, nil, 12*time.Second)
}

func (p *Process) Stop() {
	if p == nil {
		return
	}
	if p.Cmd == nil {
		p.Release()
		<-p.Done
		return
	}
	if (runtime.GOOS == "linux" || runtime.GOOS == "darwin") && p.Cmd.Process.Signal(syscall.SIGTERM) == nil {
		select {
		case <-p.Done:
			p.Release()
			return
		case <-time.After(3 * time.Second):
		}
	}
	_ = p.Cmd.Process.Kill()
	<-p.Done
	p.Release()
}

func (p *Process) verify(ctx context.Context, w config.Workspace) error {
	var cfg struct {
		Tun  struct{ Enable bool }
		Mode string
	}
	if err := p.get(ctx, "/configs", &cfg); err != nil {
		return err
	}
	if cfg.Tun.Enable != w.Enabled[config.TUN] {
		return errors.New("虚拟网卡状态与设置不一致，请检查权限")
	}
	if runtime.GOOS == "linux" && cfg.Tun.Enable {
		if _, err := net.InterfaceByName(w.Forms[config.TUN]["name"]); err != nil {
			return errors.New("虚拟网卡状态与设置不一致，请检查权限")
		}
	}
	dialer := net.Dialer{Timeout: time.Second}
	for _, name := range []string{"mixed", "socks", "http"} {
		k := w.Forms[config.Kernel]
		if k.On(name + "On") {
			conn, err := dialer.DialContext(ctx, "tcp", "127.0.0.1:"+k[name])
			if err != nil {
				return fmt.Errorf("端口 %s 启动失败", k[name])
			}
			conn.Close()
		}
	}
	return nil
}

func (p *Process) Restore(w config.Workspace) error {
	if src := w.Current(); src != nil && w.Forms[config.Kernel].On("rememberNode") {
		for group, node := range src.Selected {
			_ = p.Set("PUT", "/proxies/"+url.PathEscape(group), map[string]string{"name": node})
		}
	}
	return nil
}

type ConnectionRef struct{ ID string }

func (p *Process) ClosePrevious(connections []ConnectionRef) error {
	// Bound both concurrency and total waiting time if the core stops responding.
	deadline := time.Now().Add(2500 * time.Millisecond)
	var wg sync.WaitGroup
	var once sync.Once
	var first error
	workers := min(8, len(connections))
	for i := range workers {
		wg.Go(func() {
			for j := i; j < len(connections); j += workers {
				id := connections[j].ID
				if id == "" {
					continue
				}
				left := time.Until(deadline)
				if left <= 0 {
					once.Do(func() { first = context.DeadlineExceeded })
					return
				}
				err := p.Request("DELETE", "/connections/"+url.PathEscape(id), nil, nil, left)
				if err != nil {
					once.Do(func() { first = err })
				}
			}
		})
	}
	wg.Wait()
	return first
}

type Exit struct {
	IP, Country, City   string
	Code                string `json:"country_code"`
	Latitude, Longitude float64
	Connection          struct {
		ASN      int
		ISP, Org string
	}
	Timezone struct{ ID string }
	Success  bool
}

const LookupURL = "https://ipwho.is/?lang=zh-CN"

func Lookup(w config.Workspace, ctx context.Context, locale string) (Exit, error) {
	var x Exit
	if w.Mode == "直连" || w.Current() == nil {
		return x, errors.New("无代理出口")
	}
	client, err := config.HTTPClient(w, true, 8*time.Second)
	if err != nil {
		return x, err
	}
	endpoint := LookupURL
	if locale == "en" {
		endpoint = "https://ipwho.is/?lang=en"
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	res, err := client.Do(req)
	if err != nil {
		return x, errors.New("出口查询不可用")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&x) != nil || !x.Success || x.IP == "" {
		return Exit{}, errors.New("出口查询不可用")
	}
	return x, nil
}
