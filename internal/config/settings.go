package config

import (
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

const (
	Overview    = "overview"
	Groups      = "proxies"
	Subs        = "subscriptions"
	System      = "systemProxy"
	TUN         = "tun"
	DNS         = "dns"
	Sniff       = "sniff"
	Kernel      = "kernel"
	App         = "settings"
	Rules       = "rules"
	Connections = "connections"
	Logs        = "logs"
	Network     = "network"
)

type Fields map[string]string

func (f Fields) On(k string) bool { return f[k] == "1" }

func (f Fields) Int(k string) int { n, _ := strconv.Atoi(f[k]); return n }

func (f Fields) List(k string) []string {
	if f[k] == "" {
		return nil
	}
	return strings.Split(f[k], "\n")
}

func (f Fields) Put(k string, a []string) { f[k] = strings.Join(a, "\n") }

func (f Fields) Flag(k string, b bool) {
	if b {
		f[k] = "1"
	} else {
		delete(f, k)
	}
}

func Flag(b bool) string {
	if b {
		return "1"
	}
	return ""
}

func Standard() []string {
	a := []string{"localhost", "127.*", "192.168.*", "10.*"}
	for i := 16; i < 32; i++ {
		a = append(a, fmt.Sprintf("172.%d.*", i))
	}
	return a
}

func AddDefaults(a []string) []string {
	for _, v := range Standard() {
		if !slices.ContainsFunc(a, func(x string) bool { return strings.EqualFold(strings.TrimSpace(x), v) }) {
			a = append(a, v)
		}
	}
	return a
}

const PAC = "function FindProxyForURL(url, host) {\n  return \"PROXY 127.0.0.1:%mixed-port%; SOCKS5 127.0.0.1:%mixed-port%; DIRECT;\";\n}"

func DefaultTUNName() string {
	if runtime.GOOS == "darwin" {
		return "utun"
	}
	return "Mihomo"
}

func Defaults() Workspace {
	resolvers := "https://doh.pub/dns-query\nhttps://dns.alidns.com/dns-query"
	return Workspace{Mode: "规则", Enabled: map[string]bool{Sniff: true}, Forms: map[string]Fields{
		System: {"host": "127.0.0.1", "mode": "手动", "pac": PAC, "bypass": strings.Join(Standard(), "\n")},
		TUN:    {"stack": "Mixed", "name": DefaultTUNName(), "autoRoute": "1", "autoInterface": "1", "mtu": "1500", "dns": "any:53"},
		DNS:    {"mode": "虚假 IP", "range": "198.18.0.1/16", "filter": "黑名单", "domains": "*\n+.lan\n+.local\ntime.*.com\nntp.*.com\n+.market.xiaomi.com", "bootstrap": "tls://223.5.5.5", "proxy": resolvers, "servers": resolvers, "geo": "1", "country": "CN", "cidrs": "240.0.0.0/4\n0.0.0.0/32", "fallbackDomains": "+.google.com\n+.facebook.com\n+.youtube.com"},
		Sniff:  {"mapped": "1", "unmapped": "1", "http": "80,443", "tls": "443", "skip": "+.push.apple.com", "skipDest": "91.105.192.0/23\n91.108.4.0/22\n91.108.8.0/21\n91.108.16.0/21\n91.108.56.0/22\n95.161.64.0/20\n149.154.160.0/20\n185.76.151.0/24\n2001:67c:4e8::/48\n2001:b28:f23c::/47\n2001:b28:f23f::/48\n2a0a:f280:203::/48"},
		Kernel: {"mixedOn": "1", "socksOn": "1", "httpOn": "1", "mixed": "7890", "socks": "7891", "http": "7892", "ipv6": "1", "allow": "0.0.0.0/0\n::/0", "skip": "127.0.0.1/32\n::1/128", "rtt": "1", "rememberNode": "1", "fakeIP": "1", "days": "7", "size": "10", "level": "信息", "process": "自动"},
		App:    {"language": "简体中文", "autoCheck": "1", "shell": "PowerShell", "spin": "1", "ipRefreshMinutes": DefaultIPMinutes, "subTimeout": "30", "aliases": "100", "testUrl": "https://www.gstatic.com/generate_204", "concurrency": "50", "timeout": "1000"},
	}}
}

func URL(raw string) bool {
	u, e := url.Parse(raw)
	return e == nil && u.User == nil && u.Hostname() != "" && (u.Scheme == "http" || u.Scheme == "https")
}

func ValidHost(host string) bool {
	if net.ParseIP(strings.Trim(host, "[]")) != nil {
		return true
	}
	if len(host) > 253 || strings.Trim(host, "0123456789.") == "" {
		return false
	}
	for _, p := range strings.Split(host, ".") {
		if !hostPart.MatchString(p) {
			return false
		}
	}
	return true
}

var hostPart = regexp.MustCompile("^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$")

func Split(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(",，; \t\r\n", r) })
}

func number(s string, lo, hi int) bool {
	n, e := strconv.Atoi(s)
	return e == nil && n >= lo && n <= hi && !strings.HasPrefix(s, "+")
}

func validatePrefixes(f Fields, keys ...string) (string, string) {
	for _, k := range keys {
		for _, p := range f.List(k) {
			if _, e := netip.ParsePrefix(p); e != nil {
				return k, "请填写有效的 IP 网段和前缀长度"
			}
		}
	}
	return "", ""
}

func Validate(page string, f Fields) (string, string) {
	switch page {
	case System:
		if !ValidHost(f["host"]) {
			return "host", "请输入有效的代理主机"
		}
		if f["mode"] == "PAC" {
			if !strings.Contains(f["pac"], "FindProxyForURL") {
				return "pac", "请定义 FindProxyForURL 函数"
			}
		} else {
			seen := map[string]bool{}
			for _, s := range f.List("bypass") {
				v := strings.ToLower(strings.TrimSpace(s))
				if v == "" || strings.ContainsAny(v, ";\r\n ") || seen[v] {
					return "bypass", "绕过地址无效或重复"
				}
				seen[v] = true
			}
		}
	case TUN:
		if runtime.GOOS == "darwin" && f["name"] != "Mihomo" && f["name"] != "utun" {
			index, err := strconv.ParseUint(strings.TrimPrefix(f["name"], "utun"), 10, 16)
			if err != nil || f["name"] != fmt.Sprintf("utun%d", index) {
				return "name", "请填写有效的网卡名称"
			}
		}
		if strings.TrimSpace(f["name"]) == "" || len([]rune(f["name"])) > 128 || strings.ContainsAny(f["name"], "\\/:*?\"<>|") {
			return "name", "请填写有效的网卡名称"
		}
		if !number(f["mtu"], 1, 65535) {
			return "mtu", "MTU 请填写 1 到 65535 的整数"
		}
		for _, v := range Split(f["dns"]) {
			host, port, e := net.SplitHostPort(strings.TrimPrefix(strings.TrimPrefix(v, "tcp://"), "udp://"))
			if e != nil || !number(port, 1, 65535) || (host != "any" && net.ParseIP(host) == nil) {
				return "dns", "请填写地址和端口，例如 any:53"
			}
		}
		for _, v := range Split(f["exclude"]) {
			if _, e := netip.ParsePrefix(v); e != nil {
				return "exclude", "请检查网段及前缀长度"
			}
		}
	case DNS:
		if f["mode"] == "虚假 IP" {
			if _, e := netip.ParsePrefix(f["range"]); e != nil {
				return "range", "请填写有效的响应范围"
			}
		}
		if f.On("geo") && !regexp.MustCompile("^[A-Za-z]{2}$").MatchString(f["country"]) {
			return "country", "请填写两位国家代码"
		}
		for _, key := range []string{"policies", "entries"} {
			if (key == "policies" && f.On("policy")) || (key == "entries" && f.On("hosts")) {
				for _, s := range f.List(key) {
					name, address := SplitMapping(s)
					if name == "" || address == "" {
						return key, "请同时填写域名和地址"
					}
				}
			}
		}
		for _, k := range []string{"servers", "direct", "proxy", "bootstrap", "fallback"} {
			for _, x := range f.List(k) {
				if !strings.Contains(x, "://") {
					x = "udp://" + x
				}
				u, err := url.Parse(x)
				if err != nil || u.Hostname() == "" || strings.ContainsAny(x, " \t") {
					return k, "请检查解析服务器地址"
				}
			}
		}
		return validatePrefixes(f, "cidrs")
	case Sniff:
		for _, k := range []string{"http", "tls", "quic"} {
			for _, x := range Split(f[k]) {
				a, b, ok := strings.Cut(x, "-")
				if !number(a, 1, 65535) || ok && !number(b, MustInt(a), 65535) {
					return k, "请填写有效端口或端口范围"
				}
			}
		}
		return validatePrefixes(f, "skipDest", "skipSource")
	case Kernel:
		seen := map[int]bool{}
		for _, k := range []string{"mixed", "socks", "http"} {
			if f.On(k + "On") {
				if !number(f[k], 1, 65535) {
					return k, "端口范围为 1–65535"
				}
				if seen[f.Int(k)] {
					return k, "启用的端口不能重复"
				}
				seen[f.Int(k)] = true
			}
		}
		if s := f["listen"]; s != "" && s != "*" && !ValidHost(s) {
			return "listen", "请输入有效的监听地址"
		}
		if !number(f["days"], 1, 36500) {
			return "days", "请填写有效的保留天数"
		}
		if !number(f["size"], 1, 1048576) {
			return "size", "请填写有效的文件上限"
		}
		for _, user := range f.List("users") {
			a, b, ok := strings.Cut(user, ":")
			if !ok || a == "" || b == "" {
				return "users", "请同时填写用户名和密码"
			}
		}
		return validatePrefixes(f, "allow", "deny", "skip")
	case App:
		for _, v := range []struct {
			k, label string
			lo, hi   int
		}{{"ipRefreshMinutes", "IP 信息刷新间隔", 1, 1440}, {"subTimeout", "订阅超时时间", 1, 3600}, {"aliases", "YAML 别名解析上限", 0, 100000}, {"testUrl", "", 0, 0}, {"concurrency", "延迟测试并发数", 1, 1000}, {"timeout", "延迟测试超时", 1, 600000}} {
			if v.k == "testUrl" {
				if !URL(f[v.k]) {
					return v.k, "请使用不含账号密码的 HTTP 或 HTTPS 地址"
				}
				continue
			}
			if !number(f[v.k], v.lo, v.hi) {
				return v.k, fmt.Sprintf("%s需为 %d 到 %d 的整数", v.label, v.lo, v.hi)
			}
		}
	}
	return "", ""
}

func MustInt(s string) int { v, _ := strconv.Atoi(s); return v }
