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
	"clash-moon/internal/update"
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
	f.Version = u.Version
	u.Check = f.check
	if err := os.MkdirAll(f.dir, 0700); err != nil {
		log.Printf("update cache: %v", err)
		f.dir = ""
	} else {
		u.HistoryPath = filepath.Join(f.dir, "checks.json")
		if b, err := os.ReadFile(u.HistoryPath); err == nil {
			_ = json.Unmarshal(b, &u.History)
		}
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

type releaseManifest struct {
	archiveManifest
	Packages map[string]update.Package `json:"packages"`
}

type fullArchive struct {
	archiveManifest
	feed *releaseFeed
	path string
	kind string
	pkg  update.Package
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

const versionPart = `(0|[1-9][0-9]*)`

var releaseVersion = regexp.MustCompile(`^` + versionPart + `\.` + versionPart + `\.` + versionPart + `(-(alpha|beta|rc)\.` + versionPart + `)?$`)

func eligible(current, candidate string) bool {
	return releaseVersion.MatchString(current) && releaseVersion.MatchString(candidate) &&
		(strings.Contains(current, "-") || !strings.Contains(candidate, "-")) &&
		mygo.CompareUpdateVersions(candidate, current) > 0
}

type githubRelease struct {
	Tag               string `json:"tag_name"`
	Draft, Prerelease bool
	Assets            []struct{ Name string }
}

func (f *releaseFeed) selectVersion(list []githubRelease, best string) string {
	for _, r := range list {
		v, ok := strings.CutPrefix(r.Tag, "v")
		if !ok || r.Draft || (r.Prerelease && !strings.Contains(f.Version, "-")) ||
			!eligible(f.Version, v) || (best != "" && mygo.CompareUpdateVersions(v, best) <= 0) {
			continue
		}
		for _, asset := range r.Assets {
			if asset.Name == "update-"+f.target+".json" {
				best = v
				break
			}
		}
	}
	return best
}

func readReleaseJSON(ctx context.Context, proxy, raw string, limit int64, dst any) error {
	body, err := fetchRelease(ctx, raw, proxy)
	if err != nil {
		return err
	}
	defer body.Close()
	data, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil {
		return err
	}
	if int64(len(data)) > limit {
		return errors.New("oversized GitHub release response")
	}
	return json.Unmarshal(data, dst)
}

func (f *releaseFeed) discover(read func(string, int64, any) error) (*releaseManifest, error) {
	// GitHub orders by date, not SemVer, and /latest omits prereleases.
	var best string
	for page := 1; ; page++ {
		var list []githubRelease
		raw := fmt.Sprintf("https://api.github.com/repos/%s/releases?per_page=50&page=%d", f.Updates.GitHub, page)
		if err := read(raw, 8<<20, &list); err != nil {
			return nil, err
		}
		best = f.selectVersion(list, best)
		if len(list) < 50 {
			break
		}
	}
	if best == "" {
		return nil, nil
	}
	base := f.repo + "/releases/download/v" + best + "/"
	var m releaseManifest
	if err := read(base+"update-"+f.target+".json", 1<<20, &m); err != nil {
		return nil, err
	}
	if m.Version != best {
		return nil, errors.New("release manifest version mismatch")
	}
	return &m, nil
}

func (f *releaseFeed) check(ctx context.Context, proxy string) (*pages.Release, error) {
	m, err := f.discover(func(raw string, limit int64, dst any) error {
		return readReleaseJSON(ctx, proxy, raw, limit, dst)
	})
	if err != nil {
		return nil, err
	}
	if m == nil {
		f.prune("")
		return nil, nil
	}
	best := m.Version
	base := f.repo + "/releases/download/v" + best + "/"
	date, _ := time.Parse(time.RFC3339, m.Date)
	rel := &pages.Release{Version: best, Notes: m.Notes, Date: date}
	if f.dir == "" || mygo.IsDev() {
		return rel, nil
	}
	f.prune(best)
	exe, err := os.Executable()
	if err != nil {
		return rel, nil
	}
	p := &fullArchive{feed: f, archiveManifest: m.archiveManifest}
	if runtime.GOOS == "linux" && exe == packageExe {
		p.kind = packageKind(ctx, exe)
		pkg, ok := m.Packages[p.kind]
		if !ok || p.kind == "" {
			return rel, nil
		}
		if !pkg.Valid(f.Updates.PublicKey, f.Identifier, f.target, best, p.kind) {
			return nil, pages.ErrUpdateSignature
		}
		if info, err := os.Stat(pkexec); err != nil || info.Mode()&0111 == 0 {
			return rel, nil
		}
		p.pkg, p.Size = pkg, pkg.Size
		p.URL = base + update.Filename(best, f.target, p.kind)
		p.path = filepath.Join(f.dir, best, "update."+p.kind)
		rel.SystemPackage = true
		rel.Install = func(*core.Engine) error {
			if err := p.verified(context.Background()); err != nil {
				return errors.Join(pages.ErrUpdateSignature, err)
			}
			return p.installPackage()
		}
	} else {
		if !mygo.Updater.Enabled() {
			return rel, nil
		}
		if p.Size <= 0 || p.Size > 1<<30 || p.URL != base+f.Name+"-"+best+"-"+f.target+".tar.gz" {
			return nil, errors.New("invalid GitHub release manifest")
		}
		p.path = filepath.Join(f.dir, best, "update.tar.gz")
		// Retain MyGo's rollback exclusions and installer for portable builds.
		mygo.Updater.SetSource(p)
		defer mygo.Updater.SetSource(nil)
		up, err := mygo.Updater.Check(ctx)
		if err != nil || up == nil {
			return nil, err
		}
		rel.Install = func(e *core.Engine) error {
			if err := p.verified(context.Background()); err != nil {
				return err
			}
			if !mygo.Updater.Enabled() {
				return mygo.ErrUpdatesDisabled
			}
			if err := platform.CheckSpace(filepath.Dir(filepath.Dir(exe)), p.Size*4); err != nil {
				return err
			}
			return e.InstallUpdate(func() error { return up.Install(context.Background(), nil) })
		}
	}
	rel.Size, rel.Download, rel.Ready = p.Size, p.download, p.verified(ctx) == nil
	return rel, ctx.Err()
}

func (f *releaseFeed) prune(keep string) {
	if f.dir == "" {
		return
	}
	entries, _ := os.ReadDir(f.dir)
	for _, entry := range entries {
		if !entry.IsDir() || !releaseVersion.MatchString(entry.Name()) {
			continue
		}
		dir := filepath.Join(f.dir, entry.Name())
		files, _ := os.ReadDir(dir)
		for _, file := range files {
			name := file.Name()
			cached := name == "update.tar.gz" || name == "update.deb" || name == "update.rpm" || name == "manifest.json"
			if strings.HasPrefix(name, ".part-") || (entry.Name() != keep && cached) {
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
			if len(via) >= 8 || req.URL.Scheme != "https" || req.URL.User != nil || (host != "github.com" && host != "api.github.com" && !strings.HasSuffix(host, ".githubusercontent.com")) {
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
	if p.kind != "" {
		if !p.pkg.Valid(p.feed.Updates.PublicKey, p.feed.Identifier, p.feed.target, p.Version, p.kind) || fmt.Sprintf("%x", digest) != p.pkg.SHA256 {
			return pages.ErrUpdateSignature
		}
		return nil
	}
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
	if p.kind != "" {
		// Package signatures are always fetched afresh with the next check.
		return nil
	}
	data, _ := json.Marshal(p.archiveManifest)
	return platform.AtomicWrite(filepath.Join(dir, "manifest.json"), data)
}
