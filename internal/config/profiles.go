package config

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
	_ "modernc.org/sqlite"

	"clash-moon/internal/platform"
)

// Only the v1 migration reads the former document store. A plaintext
// profile on disk always wins, even if the user edited it before upgrading.
type ProfileFile struct {
	YAML string `yaml:"protected-yaml"`
}

func (e Store) readDocument(rel string, version int) ([]byte, error) {
	path := filepath.Join(e.Dir, rel)
	data, err := os.ReadFile(path)
	if version != 1 {
		return data, err
	}
	missing := errors.Is(err, os.ErrNotExist)
	if missing {
		if queryErr := e.DB.QueryRow("SELECT content FROM documents WHERE path=?", rel).Scan(&data); queryErr != nil {
			if errors.Is(queryErr, sql.ErrNoRows) {
				return nil, err
			}
			return nil, queryErr
		}
	} else if err != nil {
		return nil, err
	}
	if strings.HasPrefix(rel, "profiles/") {
		if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("protected-yaml:")) {
			if missing {
				return nil, fmt.Errorf("无法恢复订阅文件 %s", rel)
			}
			return data, nil
		}
		var sealed ProfileFile
		if err := yaml.Unmarshal(data, &sealed); err != nil {
			return nil, err
		}
		body, err := CryptText(sealed.YAML, false)
		if err != nil || body == "" {
			return nil, fmt.Errorf("无法解密旧版订阅 %s，已保留原文件", rel)
		}
		data = []byte(body)
	} else if !missing {
		return data, nil
	}
	if err := platform.AtomicWrite(path, data); err != nil {
		return nil, err
	}
	return data, nil
}

// Keep a digest, never YAML, so changes outside the app also invalidate
// delay samples, removed choices and disabled rules indexed by line order.
func (e Store) syncProfileIndex(w Workspace, version int, hasProfile []bool) error {
	tx, err := e.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i := range w.Sources {
		p := &w.Sources[i]
		if hasProfile[i] != (p.Body != "") {
			if _, err = tx.Exec("UPDATE subscriptions SET has_profile=? WHERE id=?", p.Body != "", p.ID); err != nil {
				return err
			}
		}
		if p.Body == "" {
			continue
		}
		var previous []byte
		err = tx.QueryRow("SELECT digest FROM profile_hashes WHERE subscription=?", p.ID).Scan(&previous)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		digest := sha256.Sum256([]byte(p.Body))
		if bytes.Equal(previous, digest[:]) {
			continue
		}
		if len(previous) > 0 {
			preview := *p
			preview.Disabled = nil
			check := w
			check.Active, check.Sources = p.ID, []Source{preview}
			cfg, err := Configuration(check, "127.0.0.1:0", "")
			// Leave invalid edits available to the editor. The core reports
			// its validation error and no old copy is written over the file.
			if err != nil {
				continue
			}
			valid := ValidSelections(cfg, p.Selected, nil)
			for group := range p.Selected {
				if _, ok := valid[group]; !ok {
					if _, err = tx.Exec("DELETE FROM proxy_selections WHERE subscription=? AND group_name=?", p.ID, group); err != nil {
						return err
					}
				}
			}
			p.Selected, p.Disabled = valid, nil
			if _, err = tx.Exec("DELETE FROM proxy_latency WHERE subscription=?", p.ID); err != nil {
				return err
			}
			if _, err = tx.Exec("UPDATE subscriptions SET disabled=? WHERE id=?", []byte("null"), p.ID); err != nil {
				return err
			}
		}
		if _, err = tx.Exec("INSERT OR REPLACE INTO profile_hashes VALUES(?,?)", p.ID, digest[:]); err != nil {
			return err
		}
	}
	if version == 1 {
		// All files have been materialized. Publish the schema change last
		// so interrupted migrations can be retried without losing data.
		if _, err = tx.Exec("DROP TABLE documents; UPDATE runtime_state SET version=2 WHERE id=1"); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type Store struct {
	DB        *sql.DB
	Dir, Work string
	Previous  Workspace
}

// Open retains a single connection for ordered workspace transactions.
func Open(dir string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", filepath.Join(dir, "clash-moon.db"))
	if err == nil {
		db.SetMaxOpenConns(1)
	}
	return db, err
}

// Initialize reports whether this workspace needs its first snapshot.
func (e Store) Initialize() (bool, error) {
	if _, err := e.DB.Exec("PRAGMA busy_timeout=5000; PRAGMA synchronous=FULL;" + Schema); err != nil {
		return false, err
	}
	var count int
	err := e.DB.QueryRow("SELECT COUNT(*) FROM runtime_state").Scan(&count)
	return count == 0, err
}

func (e Store) LoadLatency(id string, latency map[string]int) error {
	rows, err := e.DB.Query("SELECT node,delay FROM proxy_latency WHERE subscription=? AND at>=?", id, time.Now().Add(-24*time.Hour).Unix())
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var delay int
		if rows.Scan(&name, &delay) == nil && delay > 0 {
			latency[name] = delay
		}
	}
	return nil
}

func (e Store) AddUsage(day string, up, down int64) error {
	_, err := e.DB.Exec(`INSERT INTO traffic_usage(day,upload,download) VALUES(?,?,?) ON CONFLICT(day) DO UPDATE SET
 upload=upload+excluded.upload, download=download+excluded.download`, day, up, down)
	return err
}

func (e Store) RecordLatency(id, name string, delay int) error {
	_, err := e.DB.Exec("INSERT OR REPLACE INTO proxy_latency VALUES(?,?,?,?)", id, name, delay, time.Now().Unix())
	return err
}

func (e Store) RecordRefresh(id string, success bool) error {
	_, err := e.DB.Exec("INSERT INTO subscription_history(subscription,at,success) VALUES(?,?,?)", id, time.Now().Unix(), success)
	return err
}

// A committed runtime_state is the one-time migration marker. Leave the old
// encrypted workspace intact, including when the first attempt is interrupted.
func (e Store) Legacy() (Workspace, error) {
	for _, dir := range []string{filepath.Join(e.Dir, "prd-1.1"), e.Dir} {
		data, err := os.ReadFile(filepath.Join(dir, "workspace.dat"))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return Workspace{}, err
		}
		raw, err := platform.Secure(data, false)
		if err != nil {
			return Workspace{}, err
		}
		var w Workspace
		if err = json.Unmarshal(raw, &w); err != nil {
			return w, err
		}
		if err = ValidateWorkspace(w); err != nil {
			return w, err
		}
		if err = platform.AtomicWrite(filepath.Join(e.Dir, "backup", "workspace.dat"), data); err != nil {
			return w, err
		}
		if dir != e.Dir {
			var previous platform.Proxy
			if err = previous.Init(dir); err != nil {
				return w, err
			}
		}
		// The old setting was enabled by default with no explicit opt-in flag.
		w.Forms[App].Flag("updateSubs", false)
		for _, name := range []string{"cache.DB", "geoip.metadb", "geoip.dat", "geosite.dat", "country.mmdb", "ASN.mmdb"} {
			dst := filepath.Join(e.Work, name)
			if _, err = os.Stat(dst); !errors.Is(err, os.ErrNotExist) {
				continue
			}
			b, err := os.ReadFile(filepath.Join(dir, name))
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return w, err
			}
			if err = platform.AtomicWrite(dst, b); err != nil {
				return w, err
			}
		}
		return w, nil
	}
	return Defaults(), nil
}
