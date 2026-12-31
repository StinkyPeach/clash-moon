package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"clash-moon/internal/kernel"
)

// One repository per kernel and invocation. Platforms may pin different tags.
type repository struct {
	client   *http.Client
	name     string
	licenses map[string][]byte
}

type release struct {
	Tag        string         `json:"tag_name"`
	Draft      bool           `json:"draft"`
	Prerelease bool           `json:"prerelease"`
	Assets     []releaseAsset `json:"assets"`
}

type releaseAsset struct {
	Name   string `json:"name"`
	Digest string `json:"digest"`
}

var releaseTag = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._+-]*$`)

func (repo *repository) release(kernelVersion string) (release, error) {
	var r release
	if !releaseTag.MatchString(kernelVersion) {
		return r, fmt.Errorf("无效的版本 %q", kernelVersion)
	}
	endpoint := "tags/" + kernelVersion
	if kernelVersion == "latest" {
		endpoint = "latest"
	}
	data, err := repo.download("https://api.github.com/repos/"+repo.name+"/releases/"+endpoint, maxReleaseSize)
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return r, err
	}
	if r.Draft || !releaseTag.MatchString(r.Tag) ||
		(kernelVersion == "latest" && r.Prerelease) || (kernelVersion != "latest" && r.Tag != kernelVersion) {
		return r, fmt.Errorf("%s 发行版本与请求不符 %q", repo.name, r.Tag)
	}
	return r, nil
}

func (r release) checksum(name string) (string, error) {
	i := slices.IndexFunc(r.Assets, func(a releaseAsset) bool { return a.Name == name })
	if i == -1 {
		return "", fmt.Errorf("发行版本 %s 缺少 %s", r.Tag, name)
	}
	hash, ok := strings.CutPrefix(r.Assets[i].Digest, "sha256:")
	if !ok || len(hash) != sha256.Size*2 {
		return "", fmt.Errorf("%s 缺少有效的 SHA-256", name)
	}
	if _, err := hex.DecodeString(hash); err != nil {
		return "", fmt.Errorf("%s 的 SHA-256 无效: %w", name, err)
	}
	return hash, nil
}

func (repo *repository) archive(asset kernel.Asset) ([]byte, error) {
	data, err := repo.download(repo.archiveURL(asset), maxArchiveSize)
	if err != nil {
		return nil, err
	}
	if digest(data) != asset.SHA256 {
		return nil, fmt.Errorf("%s SHA-256 校验失败", asset.Archive)
	}
	return data, nil
}

func (repo *repository) archiveURL(asset kernel.Asset) string {
	return "https://github.com/" + repo.name + "/releases/download/" + asset.Version + "/" + asset.Archive
}

func (repo *repository) license(version string) ([]byte, error) {
	if data, ok := repo.licenses[version]; ok {
		return data, nil
	}
	url := "https://raw.githubusercontent.com/" + repo.name + "/" + version + "/LICENSE"
	data, err := repo.download(url, maxLicenseSize)
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, fmt.Errorf("许可证内容为空 %s", url)
	}
	repo.licenses[version] = data
	return data, nil
}

func (repo *repository) download(url string, limit int64) ([]byte, error) {
	res, err := repo.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("下载 %s 失败 %s", url, res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("读取 %s 失败: %w", url, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("下载文件过大 %s", url)
	}
	return data, nil
}

func digest(data []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(data))
}
