package platform

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const internet = "Software\\Microsoft\\Windows\\CurrentVersion\\Internet Settings"

type proxyState struct{ Before, After map[string]*string }

type Proxy struct {
	path string
	pac  *http.Server
}

func (h *Proxy) Init(dir string) error {
	h.path = filepath.Join(dir, "proxy.restore")
	return h.Release()
}

func readValue(k registry.Key, name string) (*string, error) {
	var s string
	var err error
	if name == "ProxyEnable" {
		var n uint64
		n, _, err = k.GetIntegerValue(name)
		s = fmt.Sprint(n)
	} else {
		s, _, err = k.GetStringValue(name)
	}
	if errors.Is(err, registry.ErrNotExist) {
		return nil, nil
	}
	return &s, err
}

func writeValue(k registry.Key, name string, val *string) error {
	if val == nil {
		e := k.DeleteValue(name)
		if errors.Is(e, registry.ErrNotExist) {
			return nil
		}
		return e
	}
	if name == "ProxyEnable" {
		value, _ := strconv.Atoi(*val)
		return k.SetDWordValue(name, uint32(value))
	}
	return k.SetStringValue(name, *val)
}

func broadcast() {
	p := windows.NewLazySystemDLL("wininet.dll").NewProc("InternetSetOptionW")
	p.Call(0, 39, 0, 0)
	p.Call(0, 37, 0, 0)
}

func (h *Proxy) Release() error {
	raw, e := os.ReadFile(h.path)
	if errors.Is(e, os.ErrNotExist) {
		return nil
	}
	if e != nil {
		return e
	}
	raw, e = Secure(raw, false)
	if e != nil {
		return e
	}
	var j proxyState
	if e = json.Unmarshal(raw, &j); e != nil {
		return e
	}
	k, e := registry.OpenKey(registry.CURRENT_USER, internet, registry.QUERY_VALUE|registry.SET_VALUE)
	if e != nil {
		return e
	}
	defer k.Close()
	for key, expect := range j.After {
		now, err := readValue(k, key)
		if err != nil {
			return err
		}
		if now == nil && expect == nil || now != nil && expect != nil && *now == *expect {
			if err = writeValue(k, key, j.Before[key]); err != nil {
				return err
			}
		}
	}
	broadcast()
	if h.pac != nil {
		h.pac.Close()
		h.pac = nil
	}
	return os.Remove(h.path)
}

func (h *Proxy) Apply(opts ProxyOptions) error {
	if e := h.Release(); e != nil {
		return e
	}
	if !opts.Enabled {
		return nil
	}
	if opts.Port == "已关闭" {
		return errors.New("系统代理需要启用混合端口")
	}

	host := net.JoinHostPort(strings.Trim(opts.Host, "[]"), opts.Port)
	bypass := strings.Join(opts.Bypass, ";")
	enabled := "1"
	values := map[string]*string{"ProxyEnable": &enabled, "AutoConfigURL": nil}
	k, e := registry.OpenKey(registry.CURRENT_USER, internet, registry.QUERY_VALUE|registry.SET_VALUE)
	if e != nil {
		return e
	}
	defer k.Close()
	if opts.Mode == "PAC" {
		enabled = "0"
		l, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			return err
		}
		path := "/" + RandomID() + ".pac"
		addr := "http://" + l.Addr().String() + path
		values["AutoConfigURL"] = &addr
		script := strings.ReplaceAll(opts.PAC, "%mixed-port%", opts.Port)
		h.pac = &http.Server{ReadHeaderTimeout: 3 * time.Second, Handler: http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if r.URL.Path != path {
				http.NotFound(rw, r)
				return
			}
			rw.Header().Set("Content-Type", "application/x-ns-proxy-autoconfig")
			fmt.Fprint(rw, script)
		})}
		go h.pac.Serve(l)
	} else {
		values["ProxyServer"] = &host
		values["ProxyOverride"] = &bypass
	}
	j := proxyState{Before: map[string]*string{}, After: values}
	recorded := false
	defer func() {
		if !recorded && h.pac != nil {
			h.pac.Close()
			h.pac = nil
		}
	}()
	for key := range values {
		j.Before[key], e = readValue(k, key)
		if e != nil {
			return e
		}
	}
	if e = SaveEncrypted(h.path, j); e != nil {
		return e
	}
	recorded = true
	for name, val := range values {
		if e = writeValue(k, name, val); e != nil {
			return errors.Join(e, h.Release())
		}
	}
	broadcast()
	return nil
}

func (h *Proxy) Matches() bool {
	raw, e := os.ReadFile(h.path)
	if e != nil {
		return false
	}
	raw, e = Secure(raw, false)
	if e != nil {
		return false
	}
	var j proxyState
	if json.Unmarshal(raw, &j) != nil {
		return false
	}
	k, e := registry.OpenKey(registry.CURRENT_USER, internet, registry.QUERY_VALUE)
	if e != nil {
		return false
	}
	defer k.Close()
	for key, v := range j.After {
		p, e := readValue(k, key)
		if e != nil || (p == nil) != (v == nil) || p != nil && *p != *v {
			return false
		}
	}
	return true
}
