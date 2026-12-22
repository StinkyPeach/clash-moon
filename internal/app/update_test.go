package app

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"

	"clash-moon/internal/update"
)

func TestReleasePolicy(t *testing.T) {
	for _, tc := range []struct {
		current, candidate string
		want               bool
	}{
		{"1.0.0", "1.0.1", true},
		{"1.0.0", "1.1.0-beta.1", false},
		{"1.0.0", "1.1.0", true},
		{"1.1.0-beta.1", "1.1.0-beta.2", true},
		{"1.1.0-beta.2", "1.1.0-rc.1", true},
		{"1.1.0-beta.2", "1.1.0", true},
		{"1.1.0-beta.2", "1.0.9", false},
		{"1.1.0-rc.1", "1.1.0", true},
		{"1.1.0-beta.2", "1.2.0-beta.1", true},
		{"1.1.0", "1.2.0-beta.1", false},
		{"1.1.0-alpha.1", "1.1.0-beta.1", true},
		{"1.1.0-beta.2", "1.1.0-beta.10", true},
		{"1.1.0-beta.2", "1.1.0-beta.2", false},
		{"1.1.0-rc.1", "1.1.0-beta.10", false},
		{"1.1.0-beta.2", "1.1.0-beta.03", false},
		{"1.1.0-beta.2", "1.1.0-nightly.3", false},
		{"1.1.0", "1.2.0-alpha.1", false},
	} {
		if got := eligible(tc.current, tc.candidate); got != tc.want {
			t.Errorf("%s -> %s: got %t", tc.current, tc.candidate, got)
		}
	}
}

func TestPublishedReleaseSelection(t *testing.T) {
	f := releaseFeed{Version: "1.0.0", target: "linux-arm64"}
	asset := []struct{ Name string }{{"update-linux-arm64.json"}}
	list := []githubRelease{
		{Tag: "v2.1.0", Draft: true, Assets: asset},
		{Tag: "v2.0.0"},
		{Tag: "v1.1.0", Assets: asset},
		{Tag: "v1.0.9", Assets: asset},
		{Tag: "v1.2.0-beta.2", Prerelease: true, Assets: asset},
	}
	if got := f.selectVersion(list, ""); got != "1.1.0" {
		t.Fatal(got)
	}
	f.Version = "1.0.0-rc.1"
	best := f.selectVersion(list[3:], "")
	if got := f.selectVersion(list[:3], best); got != "1.2.0-beta.2" {
		t.Fatal(got)
	}
}

func TestDiscoverAcrossPages(t *testing.T) {
	f := releaseFeed{Version: "1.1.0-beta.2", target: "linux-amd64", repo: "https://github.com/example/moon"}
	f.Updates.GitHub = "example/moon"
	const asset = `"assets":[{"name":"update-linux-amd64.json"}]`
	second := `[{"tag_name":"v1.1.0",` + asset + `},{"tag_name":"v1.2.0-alpha.1","draft":true,` + asset + `}]`
	manifest := `{"version":"1.1.0","notes":"Release notes","packages":{"deb":{"size":123}}}`
	read := func(raw string, _ int64, dst any) error {
		switch raw {
		case "https://api.github.com/repos/example/moon/releases?per_page=50&page=1":
			return json.Unmarshal([]byte("["+strings.Repeat("{},", 49)+`{"tag_name":"v1.1.0-rc.1","prerelease":true,`+asset+`}]`), dst)
		case "https://api.github.com/repos/example/moon/releases?per_page=50&page=2":
			return json.Unmarshal([]byte(second), dst)
		case "https://github.com/example/moon/releases/download/v1.1.0/update-linux-amd64.json":
			return json.Unmarshal([]byte(manifest), dst)
		default:
			return fmt.Errorf("unexpected URL %s", raw)
		}
	}
	m, err := f.discover(read)
	if err != nil || m == nil || m.Version != "1.1.0" || m.Packages["deb"].Size != 123 || m.Notes != "Release notes" {
		t.Fatalf("unexpected release: %+v, %v", m, err)
	}
	manifest = `{"version":"1.0.9"}`
	if _, err := f.discover(read); err == nil {
		t.Fatal("accepted wrong manifest")
	}
}

func TestPackageVerification(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	f := &releaseFeed{Identifier: "com.clashmoon.app", target: "linux-amd64"}
	f.Updates.PublicKey = pub
	for _, kind := range []string{"deb", "rpm"} {
		p := fullArchive{feed: f, kind: kind}
		p.Version = "1.1.0-beta.3"
		data := []byte("package data")
		p.Size = int64(len(data))
		p.pkg = update.Package{Size: p.Size, SHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
		p.pkg.Signature = base64.StdEncoding.EncodeToString(ed25519.Sign(key, p.pkg.Statement(f.Identifier, f.target, p.Version, kind)))
		var dst bytes.Buffer
		if err := p.copyVerified(context.Background(), bytes.NewReader(data), &dst, nil); err != nil || !bytes.Equal(dst.Bytes(), data) {
			t.Fatalf("%s: %v", kind, err)
		}
		for _, s := range []string{"Package data", "package", "package data+"} {
			if err := p.copyVerified(context.Background(), strings.NewReader(s), io.Discard, nil); err == nil {
				t.Fatal("accepted changed package")
			}
		}
		if p.pkg.Valid(pub, f.Identifier, "linux-arm64", p.Version, kind) || p.pkg.Valid(pub, f.Identifier, f.target, "2.0.0", kind) ||
			p.pkg.Valid(pub, f.Identifier, f.target, p.Version, "archive") {
			t.Fatal("accepted mismatched metadata")
		}
	}
}
