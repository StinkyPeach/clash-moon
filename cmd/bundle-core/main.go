package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"clash-moon/internal/platform"
)

const version = "v1.19.33"

// SHA-256 of the official Windows archives for this tag, not the extracted files.
var archives = map[string]string{
	"amd64-compatible": "7aaf636a4f2172dcd8ec34ac4f52797b059195e5afd6409508c963e545f8864d",
	"arm64":            "a2a26869a14634c49f3fbcecc593b498ed8591fbdd7616b24475b3d60b148da3",
	"386":              "0dd2bed117fe286ba0ba5b82d1ef1dbdff1fd9872c544541bbe01fa03a1a356e",
}

func main() {
	if err := bundle(); err != nil {
		log.Fatal(err)
	}
	log.Println("Mihomo", version)
}

func bundle() error {
	arch := runtime.GOARCH
	if arch == "amd64" {
		arch += "-compatible"
	}
	digest, ok := archives[arch]
	if runtime.GOOS != "windows" || !ok {
		return fmt.Errorf("不支持的内核平台 %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	url := fmt.Sprintf("https://github.com/MetaCubeX/mihomo/releases/download/%s/mihomo-windows-%s-%s.zip", version, arch, version)
	client := &http.Client{Timeout: 2 * time.Minute}
	data, err := download(client, url, 128<<20)
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
		return fmt.Errorf("Mihomo %s SHA-256 校验失败", version)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for _, file := range z.File {
		if !strings.HasSuffix(file.Name, ".exe") {
			continue
		}
		r, err := file.Open()
		if err != nil {
			return err
		}
		defer r.Close()
		binary, err := io.ReadAll(io.LimitReader(r, 160<<20))
		if err != nil || len(binary) == 0 || len(binary) >= 160<<20 {
			return fmt.Errorf("内核解压失败")
		}
		license, err := download(client, "https://raw.githubusercontent.com/MetaCubeX/mihomo/"+version+"/LICENSE", 1<<20)
		if err != nil {
			return err
		}
		out := filepath.Join("resources", "windows-"+runtime.GOARCH, "mihomo")
		if err := os.MkdirAll(out, 0700); err != nil {
			return err
		}
		notice := fmt.Sprintf("Mihomo %s\nSource: https://github.com/MetaCubeX/mihomo/tree/%s\nArchive: %s\nsha256:%s\n", version, version, url, digest)
		if err := platform.AtomicWrite(filepath.Join(out, "mihomo.exe"), binary); err != nil {
			return err
		}
		if err := platform.AtomicWrite(filepath.Join(out, "LICENSE"), license); err != nil {
			return err
		}
		return platform.AtomicWrite(filepath.Join(out, "NOTICE.txt"), []byte(notice))
	}
	return fmt.Errorf("发行包中没有内核可执行文件")
}

func download(client *http.Client, url string, limit int64) ([]byte, error) {
	res, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("下载 %s 失败 %s", url, res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("下载文件过大")
	}
	return data, err
}
