package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"clash-moon/internal/kernel"
)

const (
	maxReleaseSize = 4 << 20
	maxArchiveSize = 128 << 20
	maxLicenseSize = 1 << 20
	maxBinarySize  = 160 << 20
)

// Release naming and extraction are specific to each upstream project.
type kernelFormat struct {
	archive func(target, kernelVersion string) string
	unpack  func(archive string, data []byte) ([]byte, error)
}

var kernels = map[string]kernelFormat{
	kernel.Mihomo: {archive: mihomoArchive, unpack: unpackMihomo},
}

// A bundle is scoped to one kernel, including its pins and license cache.
type bundle struct {
	id       string
	format   kernelFormat
	manifest kernel.Manifest
	repo     repository
}

func bundleKernel(client *http.Client, opts options) error {
	// A prebuilt tool must pick up pins written by previous invocations.
	path := filepath.Join("internal", "kernel", "manifests", opts.kernel+".json")
	original, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	m, err := kernel.Parse(original)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	targets, err := targetsFor(opts.platform, m)
	if err != nil {
		return err
	}

	b := bundle{
		id:       opts.kernel,
		format:   kernels[opts.kernel],
		manifest: m,
		repo:     repository{client: client, name: m.Repository, licenses: make(map[string][]byte)},
	}
	changed, err := b.pin(targets, opts.kernelVersion)
	if err != nil {
		return err
	}

	batch, err := newFileBatch()
	if err != nil {
		return err
	}
	defer batch.cleanup()
	for _, target := range targets {
		if err := b.stageTarget(batch, target); err != nil {
			return fmt.Errorf("%s %s: %w", target, b.manifest.Platforms[target].Version, err)
		}
	}

	// Stage changed pins last, after computing the Linux binary hashes.
	if changed {
		data, err := json.MarshalIndent(b.manifest, "", "  ")
		if err != nil {
			return err
		}
		if err := batch.stage(path, append(data, '\n'), 0644); err != nil {
			return err
		}
	}

	// Preserve edits made while the archives were downloading.
	current, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, original) {
		return fmt.Errorf("%s 已变更，请重新运行", path)
	}
	return batch.commit()
}

// Resolve all requested archives before downloading any of them.
func (b *bundle) pin(targets []string, kernelVersion string) (bool, error) {
	if kernelVersion == "" {
		return false, nil
	}
	r, err := b.repo.release(kernelVersion)
	if err != nil {
		return false, err
	}
	changed := false
	for _, target := range targets {
		name := b.format.archive(target, r.Tag)
		hash, err := r.checksum(name)
		if err != nil {
			return false, err
		}
		old := b.manifest.Platforms[target]
		if old.Version == r.Tag {
			if old.Archive != name || old.SHA256 != hash {
				return false, fmt.Errorf("%s 与同版本的锁定记录不符", name)
			}
			continue // Keep the original Linux binary pin.
		}
		b.manifest.Platforms[target] = kernel.Asset{Version: r.Tag, Archive: name, SHA256: hash}
		changed = true
	}
	return changed, nil
}

func (b *bundle) stageTarget(batch *fileBatch, target string) error {
	asset := b.manifest.Platforms[target]
	if !releaseTag.MatchString(asset.Version) {
		return fmt.Errorf("清单中的版本无效 %q", asset.Version)
	}
	if want := b.format.archive(target, asset.Version); asset.Archive != want {
		return fmt.Errorf("清单中的发行包与目标不符，预期 %s，实际 %s", want, asset.Archive)
	}
	log.Println(b.manifest.Name, asset.Version, target)
	data, err := b.repo.archive(asset)
	if err != nil {
		return err
	}
	binary, err := b.format.unpack(asset.Archive, data)
	if err != nil {
		return fmt.Errorf("解压 %s: %w", asset.Archive, err)
	}

	// Linux TUN verifies the unpacked binary against the embedded pin.
	goos, arch, _ := strings.Cut(target, "/")
	if goos == "linux" {
		hash := digest(binary)
		if asset.BinarySHA256 != "" && asset.BinarySHA256 != hash {
			return fmt.Errorf("可执行文件 SHA-256 校验失败")
		}
		asset.BinarySHA256 = hash
		b.manifest.Platforms[target] = asset
	}
	license, err := b.repo.license(asset.Version)
	if err != nil {
		return err
	}
	notice := fmt.Sprintf("%s %s\nSource: https://github.com/%s/tree/%s\nArchive: %s\nsha256:%s\n",
		b.manifest.Name, asset.Version, b.repo.name, asset.Version, b.repo.archiveURL(asset), asset.SHA256)
	out := filepath.Join("resources", goos+"-"+arch, b.id)
	exe := b.id
	if goos == "windows" {
		exe += ".exe"
	}
	if err := batch.stage(filepath.Join(out, exe), binary, 0755); err != nil {
		return err
	}
	if err := batch.stage(filepath.Join(out, "LICENSE"), license, 0644); err != nil {
		return err
	}
	return batch.stage(filepath.Join(out, "NOTICE.txt"), []byte(notice), 0644)
}
