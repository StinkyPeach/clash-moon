// sign-packages adds signed DEB and RPM metadata to the existing Linux feed.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"clash-moon/internal/update"
)

func main() {
	if err := run(os.Getenv("TARGET"), "build/publish"); err != nil {
		log.Fatal(err)
	}
}

func run(target, dir string) error {
	if target != "linux-amd64" && target != "linux-arm64" {
		return fmt.Errorf("invalid Linux target %q", target)
	}
	var app struct {
		Identifier, Version string
		Updates             struct{ PublicKey []byte }
	}
	b, err := os.ReadFile("mygo.json")
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, &app); err != nil {
		return err
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv("MYGO_UPDATER_PRIVATE_KEY")))
	if err != nil || len(key) != ed25519.PrivateKeySize {
		return fmt.Errorf("invalid MyGo signing key")
	}
	feed := filepath.Join(dir, "update-"+target+".json")
	var fields map[string]json.RawMessage
	b, err = os.ReadFile(feed)
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, &fields); err != nil {
		return err
	}
	var version string
	if json.Unmarshal(fields["version"], &version) != nil || version == "" || version != app.Version {
		return fmt.Errorf("unexpected update manifest version")
	}
	packages := make(map[string]update.Package)
	for _, kind := range []string{"deb", "rpm"} {
		file, err := os.Open(filepath.Join(dir, update.Filename(version, target, kind)))
		if err != nil {
			return err
		}
		h := sha256.New()
		size, err := io.Copy(h, file)
		file.Close()
		if err != nil {
			return err
		}
		p := update.Package{Size: size, SHA256: fmt.Sprintf("%x", h.Sum(nil))}
		p.Signature = base64.StdEncoding.EncodeToString(ed25519.Sign(key, p.Statement(app.Identifier, target, version, kind)))
		if !p.Valid(app.Updates.PublicKey, app.Identifier, target, version, kind) {
			return fmt.Errorf("cannot verify %s package signature", kind)
		}
		packages[kind] = p
	}
	fields["packages"], err = json.Marshal(packages)
	if err != nil {
		return err
	}
	b, err = json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(feed, append(b, '\n'), 0644)
}
