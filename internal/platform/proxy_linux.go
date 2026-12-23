package platform

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const proxySchema = "org.gnome.system.proxy"

var errDesktopProxy = errors.New("无法读写 GNOME 系统代理，请检查桌面会话和 GSettings")

type proxySetting struct {
	Key, Before, After string
}

type Proxy struct {
	path    string
	pac     *http.Server
	active  []proxySetting
	checked time.Time
	matches bool
}

func (h *Proxy) Init(dir string) error {
	h.path = filepath.Join(dir, "proxy.restore")
	return h.Release()
}

func gsettings(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "gsettings", args...).Output()
	if err != nil {
		return "", errDesktopProxy
	}
	return string(out), nil
}

// Keep only settings we own. In particular, never journal proxy credentials.
func desktopProxy() (map[string]string, error) {
	raw, err := gsettings("list-recursively", proxySchema)
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	for line := range strings.SplitSeq(raw, "\n") {
		schema, rest, _ := strings.Cut(line, " ")
		key, value, ok := strings.Cut(rest, " ")
		if !ok {
			continue
		}
		full := strings.TrimPrefix(schema+"."+key, proxySchema+".")
		switch full {
		case "mode", "autoconfig-url", "ignore-hosts", "use-same-proxy", "http.use-authentication",
			"http.host", "http.port", "https.host", "https.port", "socks.host", "socks.port":
			values[full] = value
		}
	}
	if values["mode"] == "" {
		return nil, errDesktopProxy
	}
	return values, nil
}

func writeDesktop(key, value string) error {
	schema, name := proxySchema, key
	if prefix, k, ok := strings.Cut(key, "."); ok {
		schema += "." + prefix
		name = k
	}
	_, err := gsettings("set", schema, name, value)
	return err
}

// GSettings uses network prefixes instead of WinINet's trailing IPv4 wildcard.
func ignoreHosts(entries []string) (string, error) {
	result := []string{}
	for _, entry := range entries {
		v := strings.TrimSpace(entry)
		if v == "" || strings.ContainsAny(v, "'\"\\\n\r\t") {
			return "", errors.New("绕过地址无效或重复")
		}
		if prefix, ok := strings.CutSuffix(v, ".*"); ok {
			n := strings.Count(prefix, ".") + 1
			if n < 4 {
				if addr, err := netip.ParseAddr(prefix + strings.Repeat(".0", 4-n)); err == nil && addr.Is4() {
					v = netip.PrefixFrom(addr, n*8).String()
				}
			}
		}
		result = append(result, "'"+v+"'")
	}
	if len(result) == 0 {
		return "@as []", nil
	}
	return "[" + strings.Join(result, ", ") + "]", nil
}

func (h *Proxy) Apply(opts ProxyOptions) (err error) {
	if err = h.Release(); err != nil || !opts.Enabled {
		return err
	}
	if opts.Port == "已关闭" {
		return errors.New("系统代理需要启用混合端口")
	}
	desktop := strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP"))
	if desktop != "" && !strings.Contains(desktop, "gnome") && !strings.Contains(desktop, "unity") {
		return errDesktopProxy
	}
	current, err := desktopProxy()
	if err != nil {
		return err
	}
	var changes []proxySetting
	add := func(k, v string) { changes = append(changes, proxySetting{k, current[k], v}) }
	// Set the mode last so a new proxy cannot be selected before it is ready.
	if opts.Mode == "PAC" {
		srv, url, e := servePAC(opts)
		if e != nil {
			return e
		}
		h.pac = srv
		defer func() {
			if err != nil {
				srv.Close()
				h.pac = nil
			}
		}()
		add("autoconfig-url", "'"+url+"'")
		add("mode", "'auto'")
	} else {
		bypass, e := ignoreHosts(opts.Bypass)
		if e != nil {
			return e
		}
		add("http.use-authentication", "false")
		for _, scheme := range []string{"http", "https", "socks"} {
			add(scheme+".host", "'"+strings.Trim(opts.Host, "[]")+"'")
			add(scheme+".port", opts.Port)
		}
		add("use-same-proxy", "false")
		add("ignore-hosts", bypass)
		add("mode", "'manual'")
	}
	for _, change := range changes {
		if change.Before == "" {
			return errDesktopProxy
		}
	}
	if err = SaveEncrypted(h.path, changes); err != nil {
		return err
	}
	for _, change := range changes {
		if change.Before != change.After {
			if err = writeDesktop(change.Key, change.After); err != nil {
				return errors.Join(err, h.Release())
			}
		}
	}
	h.active = changes
	if !h.Matches() {
		return errors.Join(errDesktopProxy, h.Release())
	}
	return nil
}

func (h *Proxy) Release() error {
	if h.pac != nil {
		h.pac.Close()
		h.pac = nil
	}
	h.active = nil
	h.checked = time.Time{}
	raw, err := os.ReadFile(h.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var changes []proxySetting
	if err = json.Unmarshal(raw, &changes); err != nil {
		return err
	}
	current, err := desktopProxy()
	if err != nil {
		return err
	}
	// Restore only values still owned by this instance, even after a crash.
	for i := len(changes) - 1; i >= 0; i-- {
		c := changes[i]
		if now, ok := current[c.Key]; ok && now == c.After && now != c.Before {
			if err = writeDesktop(c.Key, c.Before); err != nil {
				return err
			}
		}
	}
	return os.Remove(h.path)
}

func (h *Proxy) Matches() bool {
	if len(h.active) == 0 {
		return false
	}
	if time.Since(h.checked) < 5*time.Second {
		return h.matches
	}
	current, err := desktopProxy()
	h.checked = time.Now()
	h.matches = err == nil
	for _, c := range h.active {
		if current[c.Key] != c.After {
			h.matches = false
			break
		}
	}
	return h.matches
}
