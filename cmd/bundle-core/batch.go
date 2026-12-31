package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// Files are replaced in staging order and restored in reverse order.
type fileBatch struct {
	dir   string
	files []stagedFile
}

type stagedFile struct {
	path, temp string
	backup     string
	installed  bool
}

func newFileBatch() (*fileBatch, error) {
	// Keep renames on the repository filesystem and outside resources/.
	dir, err := os.MkdirTemp(".", ".bundle-core-*")
	if err != nil {
		return nil, err
	}
	return &fileBatch{dir: dir}, nil
}

func (b *fileBatch) cleanup() {
	if b.dir != "" {
		os.RemoveAll(b.dir)
	}
}

func (b *fileBatch) stage(path string, data []byte, mode os.FileMode) error {
	temp := filepath.Join(b.dir, strconv.Itoa(len(b.files)))
	if err := os.WriteFile(temp, data, mode); err != nil {
		return err
	}
	b.files = append(b.files, stagedFile{path: path, temp: temp})
	return nil
}

func (b *fileBatch) commit() error {
	for i := range b.files {
		if err := b.files[i].replace(); err != nil {
			return b.rollback(err)
		}
	}
	return nil
}

func (f *stagedFile) replace() error {
	if err := os.MkdirAll(filepath.Dir(f.path), 0755); err != nil {
		return err
	}
	info, err := os.Lstat(f.path)
	switch {
	case os.IsNotExist(err):
	case err != nil:
		return err
	case !info.Mode().IsRegular():
		return fmt.Errorf("无法替换非普通文件 %s", f.path)
	default:
		backup := f.temp + ".old"
		if err := os.Rename(f.path, backup); err != nil {
			return err
		}
		f.backup = backup
	}
	if err := os.Rename(f.temp, f.path); err != nil {
		return err
	}
	f.installed = true
	return nil
}

func (b *fileBatch) rollback(cause error) error {
	var failed error
	for i := len(b.files) - 1; i >= 0; i-- {
		f := b.files[i]
		// The old file may have been moved even if the new one failed to install.
		switch {
		case f.backup != "":
			failed = errors.Join(failed, os.Rename(f.backup, f.path))
		case f.installed:
			failed = errors.Join(failed, os.Remove(f.path))
		}
	}
	if failed != nil {
		dir := b.dir
		b.dir = "" // Keep any backups that could not be restored.
		return errors.Join(cause, fmt.Errorf("回滚失败，备份保留在 %s: %w", dir, failed))
	}
	return cause
}
