package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"flag"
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

// SHA-256 of the official archives for this tag, keyed by the target, not the build host.
var archives = map[string]string{
	"darwin/amd64":  "eefe967b74312f70b64efa0dfa54929d00c7af8e94416e1b12df09863a40f35b",
	"darwin/arm64":  "060b64b0f2c9a310831db0fe4adb2878de67bfa606c311813c1f13966aa504b6",
	"windows/amd64": "7aaf636a4f2172dcd8ec34ac4f52797b059195e5afd6409508c963e545f8864d",
	"windows/arm64": "a2a26869a14634c49f3fbcecc593b498ed8591fbdd7616b24475b3d60b148da3",
	"windows/386":   "0dd2bed117fe286ba0ba5b82d1ef1dbdff1fd9872c544541bbe01fa03a1a356e",
	"linux/amd64":   "386508bfb1c72c43b6a0eda73708ecdce82546581b0ebcb16366c53757c622b6",
	"linux/arm64":   "ba408b317080ee265c46cb923a50018c1b82cbd708551cdd46a1e3e307396187",
}

func main() {
	target := flag.String("platform", runtime.GOOS+"/"+runtime.GOARCH, "target GOOS/GOARCH")
	flag.Parse()
	if err := bundle(*target); err != nil {
		log.Fatal(err)
	}
	log.Println("Mihomo", version, *target)
}

func bundle(target string) error {
	digest, ok := archives[target]
	if !ok {
		return fmt.Errorf("不支持的内核平台 %s", target)
	}
	goos, arch, _ := strings.Cut(target, "/")
	name, ext := "mihomo", "gz"
	if goos == "windows" {
		name, ext = "mihomo.exe", "zip"
	}
	out := filepath.Join("resources", goos+"-"+arch, "mihomo")
	if arch == "amd64" {
		arch += "-compatible"
	}
	url := fmt.Sprintf("https://github.com/MetaCubeX/mihomo/releases/download/%s/mihomo-%s-%s-%s.%s", version, goos, arch, version, ext)
	client := &http.Client{Timeout: 2 * time.Minute}
	data, err := download(client, url, 128<<20)
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
		return fmt.Errorf("Mihomo %s %s SHA-256 校验失败", version, target)
	}
	binary, err := unpack(data, ext)
	if err != nil {
		return err
	}
	license, err := download(client, "https://raw.githubusercontent.com/MetaCubeX/mihomo/"+version+"/LICENSE", 1<<20)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0755); err != nil {
		return err
	}
	notice := fmt.Sprintf("Mihomo %s\nSource: https://github.com/MetaCubeX/mihomo/tree/%s\nArchive: %s\nsha256:%s\n", version, version, url, digest)
	for file, content := range map[string][]byte{name: binary, "LICENSE": license, "NOTICE.txt": []byte(notice)} {
		path := filepath.Join(out, file)
		if err := platform.AtomicWrite(path, content); err != nil {
			return err
		}
		if goos != "windows" {
			mode := os.FileMode(0644)
			if file == name {
				mode = 0755
			}
			if err := os.Chmod(path, mode); err != nil {
				return err
			}
		}
	}
	return nil
}

func unpack(data []byte, ext string) ([]byte, error) {
	var r io.ReadCloser
	var err error
	if ext == "gz" {
		r, err = gzip.NewReader(bytes.NewReader(data))
	} else {
		z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if e != nil {
			return nil, e
		}
		for _, file := range z.File {
			if strings.HasSuffix(file.Name, ".exe") {
				r, err = file.Open()
				break
			}
		}
	}
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, fmt.Errorf("发行包中没有内核可执行文件")
	}
	defer r.Close()
	binary, err := io.ReadAll(io.LimitReader(r, 160<<20))
	if err != nil || len(binary) == 0 || len(binary) >= 160<<20 {
		return nil, fmt.Errorf("内核解压失败")
	}
	return binary, nil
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
