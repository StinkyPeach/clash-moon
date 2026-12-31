package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"strings"
)

func mihomoArchive(target, kernelVersion string) string {
	goos, arch, _ := strings.Cut(target, "/")
	ext := "gz"
	if goos == "windows" {
		ext = "zip"
	}
	if arch == "amd64" {
		arch += "-compatible"
	}
	return fmt.Sprintf("mihomo-%s-%s-%s.%s", goos, arch, kernelVersion, ext)
}

func unpackMihomo(archive string, data []byte) ([]byte, error) {
	var r io.ReadCloser
	var err error
	switch {
	case strings.HasSuffix(archive, ".gz"):
		r, err = gzip.NewReader(bytes.NewReader(data))
	case strings.HasSuffix(archive, ".zip"):
		r, err = openMihomoEXE(data)
	default:
		return nil, fmt.Errorf("不支持的发行包格式")
	}
	if err != nil {
		return nil, err
	}
	defer r.Close()
	binary, err := io.ReadAll(io.LimitReader(r, maxBinarySize))
	if err != nil {
		return nil, err
	}
	if len(binary) == 0 || len(binary) >= maxBinarySize {
		return nil, fmt.Errorf("内核文件大小异常")
	}
	return binary, nil
}

// Read the single Windows executable directly, without extracting ZIP paths.
func openMihomoEXE(data []byte) (io.ReadCloser, error) {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	var exe *zip.File
	for _, file := range z.File {
		if !strings.HasSuffix(file.Name, ".exe") {
			continue
		}
		if exe != nil {
			return nil, fmt.Errorf("包含多个可执行文件")
		}
		exe = file
	}
	if exe == nil {
		return nil, fmt.Errorf("没有内核可执行文件")
	}
	return exe.Open()
}
