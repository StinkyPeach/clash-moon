package core

import (
	"errors"
	"maps"
	"slices"

	"clash-moon/internal/config"
	"clash-moon/internal/platform"
)

// Register a pending record before downloading. No network calls under the lock.
func (e *Engine) Register(s config.Source) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	w := e.saved.Copy()
	if err := w.CheckSource(s); err != nil {
		return "", err
	}
	if s.ID != "" {
		p := w.Source(s.ID)
		if p == nil {
			return "", errors.New("订阅不存在")
		}
		p.Name, p.URL, p.Proxy = s.Name, s.URL, s.Proxy
	} else {
		s.ID = platform.RandomID()
		s.Body = ""
		w.Sources = append(w.Sources, s)
	}
	return s.ID, e.change(w, "persist")
}

// ImportFile copies the profile into the workspace. The original path is
// never used as a subscription URL or a destination for edits.
func (e *Engine) ImportFile(path string) error {
	src, err := config.ReadFile(path)
	if err != nil {
		return err
	}
	return e.Import(src)
}

func (e *Engine) Import(s config.Source) error {
	if s.ID == "" && s.URL == "" && s.Body != "" {
		// Local files have no URL to retry. Only insert after validation.
		s.ID = platform.RandomID()
		return e.replace(config.Source{}, s, false)
	}
	id, err := e.Register(s)
	if err != nil || s.ID != "" {
		return err
	}
	if s.Body != "" {
		return e.Edit(id, s.Body)
	}
	return e.Refresh(id)
}

func (e *Engine) Refresh(id string) (err error) {
	defer func() { e.recordRefresh(id, err == nil) }()
	w := e.Workspace()
	p := w.Source(id)
	if p == nil || !config.URL(p.URL) {
		return errors.New("请先编辑订阅地址")
	}
	original := *p
	if err := config.Download(w, p); err != nil {
		return err
	}
	return e.replace(original, *p, true)
}

func (e *Engine) Edit(id, body string) error {
	p := e.Workspace().Source(id)
	if p == nil {
		return errors.New("订阅不存在")
	}
	original := *p
	p.Body = body
	return e.replace(original, *p, false)
}

func (e *Engine) replace(original, p config.Source, downloaded bool) error {
	var renamed map[string]string
	if downloaded {
		var err error
		p.Body, renamed, err = config.NormalizeDownload(p.Body)
		if err != nil {
			return err
		}
	}
	w := e.Workspace()
	creating := original.ID == ""
	if original.Body != p.Body {
		p.Disabled = nil
	}
	if creating {
		if err := w.CheckSource(p); err != nil {
			return err
		}
		w.Sources = append(w.Sources, p)
	} else if current := w.Source(p.ID); current != nil {
		*current = p
	} else {
		return errors.New("订阅已删除")
	}
	w.Active = p.ID
	cfg, err := config.Configuration(w, "127.0.0.1:0", platform.RandomID())
	if err != nil {
		return err
	}
	if err := validateMihomo(cfg, e.exe, e.dir, e.work); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	// Do not overwrite concurrent edits or a selection made during the download.
	w = e.saved.Copy()
	old := w.Source(p.ID)
	if creating {
		w.Sources = append(w.Sources, p)
	} else {
		if old == nil || old.URL != original.URL || old.Proxy != original.Proxy || old.Name != original.Name || old.Body != original.Body || !maps.Equal(old.Disabled, original.Disabled) {
			return errors.New("订阅已变更，已忽略过期结果")
		}
		p.Selected = config.ValidSelections(cfg, old.Selected, renamed)
		*old = p
	}
	if w.Active == "" {
		w.Active = p.ID
	}
	kind := "persist"
	if w.Active == p.ID && e.run != nil {
		kind = config.Subs
	}
	return e.commit(w, kind, p.ID)
}

func (e *Engine) Activate(id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	w := e.saved.Copy()
	if w.Active == id {
		return nil
	}
	p := w.Source(id)
	if p == nil || p.Body == "" {
		return errors.New("订阅待解析，请先更新")
	}
	w.Active = id
	return e.change(w, config.Subs)
}

func (e *Engine) Delete(id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	w := e.saved.Copy()
	w.Sources = slices.DeleteFunc(w.Sources, func(p config.Source) bool { return p.ID == id })
	if w.Active != id {
		return e.change(w, "persist")
	}
	w.Active = ""
	for _, p := range w.Sources {
		if p.Body != "" {
			w.Active = p.ID
			break
		}
	}
	if e.run == nil {
		return e.change(w, "persist")
	}
	return e.change(w, config.Subs)
}
