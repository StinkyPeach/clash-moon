package config

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"clash-moon/internal/platform"
)

const Schema = `
CREATE TABLE IF NOT EXISTS runtime_state (
 id INTEGER PRIMARY KEY CHECK(id=1), version INTEGER NOT NULL,
 mode TEXT NOT NULL, active TEXT NOT NULL, build TEXT NOT NULL, enabled BLOB NOT NULL);
CREATE TABLE IF NOT EXISTS subscriptions (
 id TEXT PRIMARY KEY, position INTEGER, name TEXT, suggested TEXT, url BLOB,
 via_proxy INTEGER, used INTEGER, total INTEGER, expires INTEGER, disabled BLOB, has_profile INTEGER);
CREATE TABLE IF NOT EXISTS proxy_selections (
 subscription TEXT, group_name TEXT, node TEXT, PRIMARY KEY(subscription,group_name));
CREATE TABLE IF NOT EXISTS subscription_history (
 id INTEGER PRIMARY KEY, subscription TEXT, at INTEGER, success INTEGER);
CREATE TABLE IF NOT EXISTS proxy_latency (
 subscription TEXT, node TEXT, delay INTEGER, at INTEGER, PRIMARY KEY(subscription,node));
CREATE TABLE IF NOT EXISTS traffic_usage (
 day TEXT PRIMARY KEY, upload INTEGER, download INTEGER);
CREATE TABLE IF NOT EXISTS profile_hashes (subscription TEXT PRIMARY KEY, digest BLOB NOT NULL);
`

var settingsFiles = map[string]string{
	App: "config.yaml", Kernel: "mihomo.yaml", System: "overrides/system-proxy.yaml",
	TUN: "overrides/tun.yaml", DNS: "overrides/dns.yaml", Sniff: "overrides/sniffer.yaml",
}

var LocalID = regexp.MustCompile("^[a-zA-Z0-9_-]{1,128}$")

// Only application settings have a recovery copy. Subscription files
// must never be recreated by this mechanism, even if a file disappears.
func settingsBackup(path string) string {
	return filepath.Join("backup", "settings", filepath.Base(path))
}

func ValidateWorkspace(w Workspace) error {
	if w.Enabled == nil || Modes[w.Mode] == "" {
		return errors.New("工作区状态损坏，已保留原文件")
	}
	for page := range settingsFiles {
		if w.Forms[page] == nil {
			return fmt.Errorf("工作区缺少 %s 设置，已保留原文件", page)
		}
	}
	seen := map[string]bool{}
	for _, p := range w.Sources {
		key := strings.ToLower(p.ID)
		if !LocalID.MatchString(p.ID) || !filepath.IsLocal(p.ID) || seen[key] {
			return errors.New("订阅标识无效或重复")
		}
		seen[key] = true
	}
	if w.Active != "" && w.Current() == nil {
		return errors.New("当前订阅缺少本地配置")
	}
	return nil
}

func CryptText(s string, encode bool) (string, error) {
	if s == "" {
		return "", nil
	}
	if encode {
		b, err := platform.Secure([]byte(s), true)
		if err != nil {
			return "", err
		}
		return base64.StdEncoding.EncodeToString(b), nil
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return "", err
	}
	raw, err := platform.Secure(b, false)
	return string(raw), err
}

func cryptFields(f Fields, encode bool) error {
	for _, k := range []string{"secret", "users", "pac", "testUrl"} {
		if f[k] == "" {
			continue
		}
		v, err := CryptText(f[k], encode)
		if err != nil {
			return err
		}
		f[k] = v
	}
	return nil
}

// Older workspaces selected a downloaded core. Ignore those settings on
// load and omit them the next time the corresponding document is saved.
func dropCoreSelection(page string, f Fields) {
	switch page {
	case Kernel:
		delete(f, "channel")
		delete(f, "pinned")
	case App:
		delete(f, "github")
		delete(f, "silentUpdate")
	}
}

func (e Store) Load() (Workspace, error) {
	var w Workspace
	var version int
	var flags []byte
	err := e.DB.QueryRow("SELECT version,mode,active,enabled FROM runtime_state WHERE id=1").Scan(&version, &w.Mode, &w.Active, &flags)
	if err != nil {
		return w, err
	}
	if version != 1 && version != 2 {
		return w, errors.New("工作区由其他版本创建，无法读取")
	}
	if version == 1 {
		// Preserve the old database (including its encrypted documents)
		// before materializing files and dropping the documents table.
		dir := filepath.Join(e.Dir, "backup")
		if err := os.MkdirAll(dir, 0700); err != nil {
			return w, err
		}
		dst := filepath.Join(dir, "clash-moon-v1.db")
		if _, err := os.Stat(dst); errors.Is(err, os.ErrNotExist) {
			tmp := dst + "." + platform.RandomID()
			defer os.Remove(tmp)
			if _, err := e.DB.Exec("VACUUM INTO ?", tmp); err != nil {
				return w, err
			}
			if err := os.Rename(tmp, dst); err != nil {
				return w, err
			}
		} else if err != nil {
			return w, err
		}
	}
	if err = json.Unmarshal(flags, &w.Enabled); err != nil {
		return w, err
	}
	w.Forms = map[string]Fields{}
	for page, path := range settingsFiles {
		data, err := e.readDocument(path, version)
		backup := filepath.Join(e.Dir, settingsBackup(path))
		restore := errors.Is(err, os.ErrNotExist)
		if restore {
			data, err = os.ReadFile(backup)
		}
		if err != nil {
			return w, err
		}
		var f Fields
		if err = yaml.Unmarshal(data, &f); err != nil {
			return w, err
		}
		if err = cryptFields(f, false); err != nil {
			return w, err
		}
		if restore {
			if err = platform.AtomicWrite(filepath.Join(e.Dir, path), data); err != nil {
				return w, err
			}
		} else if version == 1 {
			if err = platform.AtomicWrite(backup, data); err != nil {
				return w, err
			}
		}
		dropCoreSelection(page, f)
		w.Forms[page] = f
	}
	rows, err := e.DB.Query("SELECT id,name,suggested,url,via_proxy,used,total,expires,disabled,has_profile FROM subscriptions ORDER BY position")
	if err != nil {
		return w, err
	}
	defer rows.Close()
	var hasProfile []bool
	for rows.Next() {
		var s Source
		var secret string
		var disabled []byte
		var body bool
		if err = rows.Scan(&s.ID, &s.Name, &s.SuggestedName, &secret, &s.Proxy, &s.Used, &s.Total, &s.Expires, &disabled, &body); err != nil {
			return w, err
		}
		if !LocalID.MatchString(s.ID) || !filepath.IsLocal(s.ID) {
			return w, errors.New("订阅标识无效")
		}
		if err = json.Unmarshal(disabled, &s.Disabled); err != nil {
			return w, err
		}
		if s.URL, err = CryptText(secret, false); err != nil {
			return w, err
		}
		hasProfile = append(hasProfile, body)
		w.Sources = append(w.Sources, s)
	}
	if err = rows.Err(); err != nil {
		return w, err
	}
	for i := range w.Sources {
		s := &w.Sources[i]
		data, err := e.readDocument(ProfilePath(s.ID), version)
		if errors.Is(err, os.ErrNotExist) && (version != 1 || !hasProfile[i]) {
			continue
		}
		if err != nil {
			return w, err
		}
		s.Body = string(data)
	}
	selections, err := e.DB.Query("SELECT subscription,group_name,node FROM proxy_selections")
	if err != nil {
		return w, err
	}
	defer selections.Close()
	for selections.Next() {
		var id, group, node string
		if err = selections.Scan(&id, &group, &node); err != nil {
			return w, err
		}
		if p := w.Source(id); p != nil {
			if p.Selected == nil {
				p.Selected = map[string]string{}
			}
			p.Selected[group] = node
		}
	}
	if err = selections.Err(); err != nil {
		return w, err
	}
	if err = ValidateWorkspace(w); err != nil {
		return w, err
	}
	return w, e.syncProfileIndex(w, version, hasProfile)
}

func (e Store) Save(w Workspace, reset bool, replacedID string) (err error) {
	if err = ValidateWorkspace(w); err != nil {
		return err
	}
	tx, err := e.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Commit files by atomic rename. Roll back any renames if SQLite fails.
	files := map[string][]byte{}
	for page, path := range settingsFiles {
		if e.Previous.Forms != nil && maps.Equal(w.Forms[page], e.Previous.Forms[page]) {
			continue
		}
		f := maps.Clone(w.Forms[page])
		dropCoreSelection(page, f)
		if err = cryptFields(f, true); err != nil {
			return err
		}
		if files[path], err = yaml.Marshal(f); err != nil {
			return err
		}
		files[settingsBackup(path)] = files[path]
	}
	flags, err := json.Marshal(w.Enabled)
	if err != nil {
		return err
	}
	// Keep the legacy NOT NULL build column compatible with existing databases.
	if _, err = tx.Exec("INSERT OR REPLACE INTO runtime_state VALUES(1,2,?,?,'',?)", w.Mode, w.Active, flags); err != nil {
		return err
	}
	if reset {
		if _, err = tx.Exec("DELETE FROM subscription_history; DELETE FROM proxy_latency; DELETE FROM traffic_usage"); err != nil {
			return err
		}
	} else if replacedID != "" {
		// Even an unchanged label can now refer to a different endpoint.
		if _, err = tx.Exec("DELETE FROM proxy_latency WHERE subscription=?", replacedID); err != nil {
			return err
		}
	}
	for _, prev := range e.Previous.Sources {
		if w.Source(prev.ID) != nil {
			continue
		}
		for _, stmt := range []string{"DELETE FROM profile_hashes WHERE subscription=?", "DELETE FROM subscriptions WHERE id=?", "DELETE FROM proxy_selections WHERE subscription=?", "DELETE FROM proxy_latency WHERE subscription=?", "DELETE FROM subscription_history WHERE subscription=?"} {
			if _, err = tx.Exec(stmt, prev.ID); err != nil {
				return err
			}
		}
	}
	for i, p := range w.Sources {
		prev := e.Previous.Source(p.ID)
		if p.Body != "" && (prev == nil || prev.Body != p.Body || replacedID == p.ID) {
			rel := ProfilePath(p.ID)
			data := []byte(p.Body)
			files[rel] = data
			digest := sha256.Sum256(data)
			if _, err = tx.Exec("INSERT OR REPLACE INTO profile_hashes VALUES(?,?)", p.ID, digest[:]); err != nil {
				return err
			}
		}
		if prev == nil || prev.Name != p.Name || prev.URL != p.URL || prev.SuggestedName != p.SuggestedName || prev.Proxy != p.Proxy || prev.Used != p.Used || prev.Total != p.Total || prev.Expires != p.Expires || !maps.Equal(prev.Disabled, p.Disabled) || (prev.Body == "") != (p.Body == "") || i >= len(e.Previous.Sources) || e.Previous.Sources[i].ID != p.ID {
			url, err := CryptText(p.URL, true)
			if err != nil {
				return err
			}
			off, err := json.Marshal(p.Disabled)
			if err != nil {
				return err
			}
			if _, err = tx.Exec("INSERT OR REPLACE INTO subscriptions VALUES(?,?,?,?,?,?,?,?,?,?,?)", p.ID, i, p.Name, p.SuggestedName, url, p.Proxy, p.Used, p.Total, p.Expires, off, p.Body != ""); err != nil {
				return err
			}
		}
		if prev == nil || !maps.Equal(prev.Selected, p.Selected) {
			if _, err = tx.Exec("DELETE FROM proxy_selections WHERE subscription=?", p.ID); err != nil {
				return err
			}
			for group, node := range p.Selected {
				if _, err = tx.Exec("INSERT INTO proxy_selections VALUES(?,?,?)", p.ID, group, node); err != nil {
					return err
				}
			}
		}
	}
	undo := map[string][]byte{}
	defer func() {
		if err != nil {
			for path, data := range undo {
				if data == nil {
					_ = os.Remove(path)
				} else {
					err = errors.Join(err, platform.AtomicWrite(path, data))
				}
			}
		}
	}()
	for rel, data := range files {
		path := filepath.Join(e.Dir, rel)
		before, readErr := os.ReadFile(path)
		if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
			return readErr
		}
		if err = platform.AtomicWrite(path, data); err != nil {
			return err
		}
		undo[path] = before
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	for _, p := range e.Previous.Sources {
		if w.Source(p.ID) == nil {
			_ = os.Remove(filepath.Join(e.Dir, ProfilePath(p.ID)))
		}
	}
	return nil
}
