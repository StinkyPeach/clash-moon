package config

import (
	"cmp"
	"errors"
	"maps"
	"net"
	"slices"
	"strings"
	"time"

	"clash-moon/internal/platform"
)

const DefaultIPMinutes = "5"

func (w Workspace) IPRefreshInterval() time.Duration {
	minutes := w.Forms[App].Int("ipRefreshMinutes")
	if minutes < 1 || minutes > 1440 {
		minutes = MustInt(DefaultIPMinutes)
	}
	return time.Duration(minutes) * time.Minute
}

type Workspace struct {
	Mode, Active string
	Enabled      map[string]bool
	Forms        map[string]Fields
	Sources      []Source
}

type Source struct {
	ID, Name, URL, Body  string
	SuggestedName        string
	Proxy                bool
	Used, Total, Expires int64
	Selected             map[string]string
	Disabled             map[int]bool
}

func (w Workspace) Copy() Workspace {
	w.Forms = maps.Clone(w.Forms)
	for k, f := range w.Forms {
		w.Forms[k] = maps.Clone(f)
	}
	w.Enabled = maps.Clone(w.Enabled)
	w.Sources = slices.Clone(w.Sources)
	for i := range w.Sources {
		p := &w.Sources[i]
		p.Selected = maps.Clone(p.Selected)
		p.Disabled = maps.Clone(p.Disabled)
	}
	return w
}

func (w Workspace) Source(id string) *Source {
	for i := range w.Sources {
		if w.Sources[i].ID == id {
			return &w.Sources[i]
		}
	}
	return nil
}

func (w Workspace) Current() *Source { return w.Source(w.Active) }

func (w Workspace) Port() string {
	f := w.Forms[Kernel]
	if !f.On("mixedOn") {
		return "已关闭"
	}
	return f["mixed"]
}

func (w Workspace) ProxyURL() (string, error) {
	if w.Port() == "已关闭" {
		return "", errors.New("请先启用混合端口")
	}
	return "http://" + net.JoinHostPort(strings.Trim(w.Forms[System]["host"], "[]"), w.Port()), nil
}

func (w Workspace) Terminal(shell string) (string, error) {
	addr, e := w.ProxyURL()
	if e != nil {
		return "", e
	}
	var lines []string
	for _, k := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY"} {
		line := "export " + k + "='" + addr + "'"
		switch shell {
		case "PowerShell":
			line = "$env:" + k + " = '" + addr + "'"
		case "CMD":
			line = "set \"" + k + "=" + addr + "\""
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\r\n"), nil
}

func ProfilePath(id string) string { return "profiles/" + id + ".yaml" }

var Modes = map[string]string{"规则": "rule", "直连": "direct", "全局": "global"}

func (w Workspace) CheckSource(s Source) error {
	if strings.TrimSpace(s.Name) == "" || len([]rune(s.Name)) > 40 {
		return errors.New("请输入 1–40 字的订阅名称")
	}
	if s.URL == "" && (s.ID != "" || s.Body != "") {
		return nil
	}
	if !URL(s.URL) {
		return errors.New("请输入不含账号密码的 HTTP 或 HTTPS 地址")
	}
	for _, p := range w.Sources {
		if p.ID != s.ID && p.URL == s.URL {
			return errors.New("此订阅地址已存在")
		}
	}
	return nil
}

type Node struct {
	Name, Type, Now string
	All             []string
	UDP             bool
	Delay           int
	History         []struct{ Delay int }
}

// Published node catalogs are immutable and usually shared across several polls.
func SameNodes(a, b []Node) bool {
	if len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0]) {
		return true
	}
	return slices.EqualFunc(a, b, func(x, y Node) bool {
		return x.Name == y.Name && x.Now == y.Now && x.Delay == y.Delay && x.UDP == y.UDP && x.Type == y.Type && slices.Equal(x.All, y.All)
	})
}

type Rule struct {
	Type, Payload, Proxy string
	Index, Hits, Checks  int
	Off                  bool
}

type Connection struct {
	ID, Rule, RulePayload                string
	Start                                time.Time
	Closed                               time.Time
	Upload, Download, UpSpeed, DownSpeed int64
	Chains                               []string
	Metadata                             struct{ Host, DestinationIP, DestinationPort, SourceIP, Process, Network, Type string }
}

func (v Connection) Target() string { return cmp.Or(v.Metadata.Host, v.Metadata.DestinationIP) }

type Sample struct {
	At       int64
	Up, Down int64
}

type Entry struct {
	Time           time.Time
	Level, Message string
}

type Status struct {
	Version, Fault string
	PortConflict   bool
	Started        time.Time
	Nodes          []Node
	Rules          []Rule
	Live, Past     []Connection
	History        []Sample
	Up, Down       int64
	Events         []Entry
}

func (s Status) Ready() bool { return !s.Started.IsZero() && s.Fault == "" }

func (s Status) Find(name string) Node {
	for _, n := range s.Nodes {
		if n.Name == name {
			return n
		}
	}
	return Node{}
}

func (s Status) Primary(mode string) Node {
	if mode == "全局" {
		if n := s.Find("GLOBAL"); n.Now != "" {
			return n
		}
	}
	for _, n := range s.Nodes {
		if n.Name != "GLOBAL" && len(n.All) > 0 && n.Now != "" {
			return n
		}
	}
	return s.Find("GLOBAL")
}

func (w Workspace) ProxyOptions() platform.ProxyOptions {
	f := w.Forms[System]
	return platform.ProxyOptions{Enabled: w.Enabled[System], Port: w.Port(), Host: f["host"], Mode: f["mode"], PAC: f["pac"], Bypass: f.List("bypass")}
}
