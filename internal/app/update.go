package app

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/netproxy"

	"clash-moon/internal/core"
	"clash-moon/internal/pages"
	"clash-moon/internal/platform"
)

type releaseFeed struct {
	Name, Identifier, Version string
	Updates                   struct {
		GitHub    string
		PublicKey []byte
	}
	dir, target, repo string
}

func (a *Host) configureUpdates(root string, manifest []byte) {
	f := &releaseFeed{dir: filepath.Join(root, "cache", "updates"), target: runtime.GOOS + "-" + runtime.GOARCH}
	if err := json.Unmarshal(manifest, f); err != nil {
		log.Fatal(err)
	}
	f.repo = "https://github.com/" + f.Updates.GitHub
	u := &a.Updates
	u.Version, u.Repo = f.Version, f.repo
	if mygo.App.IsPackaged() {
		u.Version = mygo.App.Version()
	}
	if !mygo.Updater.Enabled() {
		return
	}
	if err := os.MkdirAll(f.dir, 0700); err != nil {
		log.Printf("update cache: %v", err)
		return
	}
	u.Check = f.check
	u.HistoryPath = filepath.Join(f.dir, "checks.json")
	if b, err := os.ReadFile(u.HistoryPath); err == nil {
		_ = json.Unmarshal(b, &u.History)
	}
	mygo.App.OnNotificationClick(func(id string) {
		if id == "moon-update" && !a.Closing && a.Win != nil {
			a.Show()
			a.CheckUpdates(false)
		}
	})
}

// Only these fields are forwarded to MyGo. Even if a release contains
// patches, Install can only open the exact, locally staged full archive.
type archiveManifest struct {
	Version   string `json:"version"`
	Notes     string `json:"notes"`
	Date      string `json:"date"`
	URL       string `json:"url"`
	Size      int64  `json:"size"`
	Signature string `json:"signature2"`
}

type fullArchive struct {
	archiveManifest
	feed *releaseFeed
	path string
}

func (p *fullArchive) Manifest(context.Context, bool) (io.ReadCloser, error) {
	b, err := json.Marshal(p.archiveManifest)
	return io.NopCloser(bytes.NewReader(b)), err
}

func (p *fullArchive) Open(_ context.Context, raw string) (io.ReadCloser, error) {
	if raw != p.URL {
		return nil, errors.New("unexpected update URL")
	}
	return os.Open(p.path)
}

var stableVersion = regexp.MustCompile(`^[0-9]{1,9}\.[0-9]{1,9}\.[0-9]{1,9}$`)

func (f *releaseFeed) check(ctx context.Context, proxy string) (*pages.Release, error) {
	body, err := fetchRelease(ctx, f.repo+"/releases/latest/download/update-"+f.target+".json", proxy)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	const limit = 1 << 20
	data, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil {
		return nil, err
	}
	p := &fullArchive{feed: f}
	if len(data) > limit || json.Unmarshal(data, &p.archiveManifest) != nil || !stableVersion.MatchString(p.Version) ||
		p.Size <= 0 || p.Size > 1<<30 || p.URL != fmt.Sprintf("%s/releases/download/v%s/%s-%s-%s.tar.gz", f.repo, p.Version, f.Name, p.Version, f.target) {
		return nil, errors.New("invalid GitHub release manifest")
	}
	p.path = filepath.Join(f.dir, p.Version, "update.tar.gz")
	// Only one check can be in flight. Check retains its source for Install.
	mygo.Updater.SetSource(p)
	defer mygo.Updater.SetSource(nil)
	up, err := mygo.Updater.Check(ctx)
	if err != nil {
		return nil, err
	}
	keep := ""
	if up != nil {
		keep = p.Version
	}
	f.prune(keep)
	if up == nil {
		return nil, nil
	}
	cached := p.verified(ctx) == nil
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &pages.Release{Version: up.Version, Date: up.Date, Notes: up.Notes, Size: p.Size, Ready: cached,
		Download: p.download,
		Install: func(e *core.Engine) error {
			// Recheck the cache before disrupting connections. MyGo independently
			// verifies its own copy again before replacing any application files.
			if err := p.verified(context.Background()); err != nil {
				return err
			}
			if !mygo.Updater.Enabled() {
				return mygo.ErrUpdatesDisabled
			}
			exe, err := os.Executable()
			if err != nil {
				return err
			}
			if err := platform.CheckSpace(filepath.Dir(filepath.Dir(exe)), p.Size*4); err != nil {
				return err
			}
			return e.InstallUpdate(func() error { return up.Install(context.Background(), nil) })
		}}, nil
}

func (f *releaseFeed) prune(keep string) {
	entries, _ := os.ReadDir(f.dir)
	for _, entry := range entries {
		if !entry.IsDir() || !stableVersion.MatchString(entry.Name()) {
			continue
		}
		dir := filepath.Join(f.dir, entry.Name())
		files, _ := os.ReadDir(dir)
		for _, file := range files {
			if strings.HasPrefix(file.Name(), ".part-") || (entry.Name() != keep && (file.Name() == "update.tar.gz" || file.Name() == "manifest.json")) {
				_ = os.Remove(filepath.Join(dir, file.Name()))
			}
		}
		if entry.Name() != keep {
			_ = os.Remove(dir)
		}
	}
}

func fetchRelease(ctx context.Context, raw, proxy string) (io.ReadCloser, error) {
	// Use the active local mixed port even if the OS proxy switch is off.
	// Fall back to the system's transport if the local route is unavailable.
	var last error
	for _, route := range []string{proxy, ""} {
		transport := netproxy.Transport().Clone()
		transport.ResponseHeaderTimeout = 12 * time.Second
		transport.DisableKeepAlives = true
		if route != "" {
			u, err := url.Parse(route)
			if err != nil {
				return nil, err
			}
			transport.Proxy = http.ProxyURL(u)
		}
		client := http.Client{Transport: transport, CheckRedirect: func(req *http.Request, via []*http.Request) error {
			host := req.URL.Hostname()
			if len(via) >= 8 || req.URL.Scheme != "https" || req.URL.User != nil || (host != "github.com" && !strings.HasSuffix(host, ".githubusercontent.com")) {
				return errors.New("unexpected GitHub redirect")
			}
			return nil
		}}
		req, err := http.NewRequestWithContext(ctx, "GET", raw, nil)
		if err != nil {
			return nil, err
		}
		res, err := client.Do(req)
		if err == nil {
			if res.StatusCode == http.StatusOK {
				return res.Body, nil
			}
			res.Body.Close()
			err = fmt.Errorf("GitHub HTTP %d", res.StatusCode)
		}
		last = err
		if route == "" || ctx.Err() != nil {
			break
		}
	}
	return nil, last
}

// MyGo beta.13 signature2 binds the digest to the app, platform and version.
// Check it before offering a restart, not just when Install reads the file.
func (p *fullArchive) verify(digest []byte) error {
	sig, err := base64.StdEncoding.DecodeString(p.Signature)
	msg := fmt.Appendf(nil, "mygo-update-file-2\napp %s\nkind archive\ntarget %s\nversion %s\nfrom \nsha256 %x\n", p.feed.Identifier, p.feed.target, p.Version, digest)
	key := p.feed.Updates.PublicKey
	if err != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, msg, sig) {
		return pages.ErrUpdateSignature
	}
	return nil
}

func (p *fullArchive) verified(ctx context.Context) error {
	f, err := os.Open(p.path)
	if err != nil {
		return err
	}
	defer f.Close()
	return p.copyVerified(ctx, f, io.Discard, nil)
}

func (p *fullArchive) copyVerified(ctx context.Context, r io.Reader, dst io.Writer, progress func(int64)) error {
	h := sha256.New()
	out := io.MultiWriter(dst, h)
	buf := make([]byte, 64<<10)
	var done int64
	for done < p.Size {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := io.CopyBuffer(out, io.LimitReader(r, min(256<<10, p.Size-done)), buf)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrUnexpectedEOF
		}
		done += n
		if progress != nil {
			progress(done)
		}
	}
	if n, err := r.Read(buf[:1]); n != 0 || err != io.EOF {
		return pages.ErrUpdateSignature
	}
	return p.verify(h.Sum(nil))
}

func (p *fullArchive) download(ctx context.Context, proxy string, progress func(int64)) error {
	dir := filepath.Dir(p.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if err := platform.CheckSpace(dir, p.Size); err != nil {
		return err
	}
	body, err := fetchRelease(ctx, p.URL, proxy)
	if err != nil {
		return err
	}
	defer body.Close()
	tmp, err := os.CreateTemp(dir, ".part-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = p.copyVerified(ctx, body, tmp, progress)
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), p.path); err != nil {
		return err
	}
	data, _ := json.Marshal(p.archiveManifest)
	return platform.AtomicWrite(filepath.Join(dir, "manifest.json"), data)
}
