package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

func ReadFile(path string) (Source, error) {
	ext := filepath.Ext(path)
	switch strings.ToLower(ext) {
	case ".yaml", ".yml":
	default:
		return Source{}, errors.New("请选择 .yaml 或 .yml 文件")
	}
	info, err := os.Stat(path)
	if err != nil {
		return Source{}, err
	}
	if !info.Mode().IsRegular() {
		return Source{}, errors.New("请选择 .yaml 或 .yml 文件")
	}
	if info.Size() > MaxSourceBytes {
		return Source{}, errors.New("文件超过 16 MB")
	}
	f, err := os.Open(path)
	if err != nil {
		return Source{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxSourceBytes+1))
	if err != nil {
		return Source{}, err
	}
	if len(data) > MaxSourceBytes {
		return Source{}, errors.New("文件超过 16 MB")
	}
	body := strings.TrimPrefix(string(data), "\uFEFF")
	if strings.TrimSpace(body) == "" {
		return Source{}, errors.New("配置内容为空")
	}
	name := []rune(strings.TrimSpace(strings.TrimSuffix(filepath.Base(path), ext)))
	return Source{Name: string(name[:min(len(name), 40)]), Body: body}, nil
}

// Download mutates only the private snapshot supplied by the caller.
func Download(w Workspace, p *Source) error {
	client, err := HTTPClient(w, p.Proxy, time.Duration(w.Forms[App].Int("subTimeout"))*time.Second)
	if err != nil {
		return err
	}
	req, err := http.NewRequest("GET", p.URL, nil)
	if err != nil {
		return errors.New("订阅地址无效")
	}
	req.Header.Set("User-Agent", "clash.meta/Clash-Moon")
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("下载失败，请检查网络和订阅地址")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("下载订阅失败，HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, MaxSourceBytes+1))
	if err != nil || len(b) > MaxSourceBytes {
		return errors.New("订阅不可读取或超过 16 MB")
	}

	p.Body = string(b)
	UpdateName(p, resp.Header)
	if info := resp.Header.Get("Subscription-Userinfo"); info != "" {
		p.Used = 0
		for _, part := range strings.Split(info, ";") {
			k, v, _ := strings.Cut(strings.TrimSpace(part), "=")
			n, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			switch k {
			case "upload", "download":
				p.Used += n
			case "total":
				p.Total = n
			case "expire":
				p.Expires = n
			}
		}
	}
	return nil
}

const MaxSourceBytes = 16 << 20

// Providers publish the profile title either directly or as an RFC 5987
// filename. Never use the remote filename as a path on the local machine.
func subscriptionTitle(h http.Header) string {
	title := strings.TrimSpace(h.Get("Profile-Title"))
	if strings.HasPrefix(strings.ToLower(title), "base64:") {
		raw, err := base64.RawStdEncoding.DecodeString(strings.TrimRight(strings.TrimSpace(title[7:]), "="))
		title = ""
		if err == nil {
			title = string(raw)
		}
	}
	_, params, _ := mime.ParseMediaType(h.Get("Content-Disposition"))
	file := params["filename"]
	switch strings.ToLower(filepath.Ext(file)) {
	case ".yaml", ".yml":
		file = strings.TrimSuffix(file, filepath.Ext(file))
	}
	for _, name := range []string{title, file} {
		name = strings.TrimSpace(name)
		if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 40 || strings.ContainsAny(name, "/\\") || strings.IndexFunc(name, unicode.IsControl) >= 0 {
			continue
		}
		return name
	}
	return ""
}

func UpdateName(p *Source, h http.Header) {
	u, err := url.Parse(p.URL)
	if err != nil {
		return
	}
	// Existing installations used the hostname as the automatic title.
	if p.Name != p.SuggestedName && !strings.EqualFold(p.Name, u.Hostname()) {
		return
	}
	if name := subscriptionTitle(h); name != "" {
		p.Name, p.SuggestedName = name, name
	}
}

func HTTPClient(w Workspace, via bool, timeout time.Duration) (*http.Client, error) {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil
	tr.DisableKeepAlives = true
	if via {
		addr, err := w.ProxyURL()
		if err != nil {
			return nil, err
		}
		u, err := url.Parse(addr)
		if err != nil {
			return nil, err
		}
		tr.Proxy = http.ProxyURL(u)
	}
	return &http.Client{Timeout: timeout, Transport: tr, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 5 || !URL(req.URL.String()) {
			return errors.New("重定向无效")
		}
		return nil
	}}, nil
}
