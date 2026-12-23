package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"clash-moon/internal/pages"
	"clash-moon/internal/platform"
)

const (
	packageInstallFlag = "--install-system-package"
	packageExe         = "/opt/clash-moon/clash-moon"
	pkexec             = "/usr/bin/pkexec"
)

// Query ownership of this executable, not the distribution or just the
// presence of a package manager. A portable copy must never upgrade /opt.
func packageKind(ctx context.Context, exe string) string {
	if runtime.GOOS != "linux" || exe != packageExe {
		return ""
	}
	out, err := exec.CommandContext(ctx, "/usr/bin/dpkg-query", "-S", packageExe).Output()
	if err == nil && strings.TrimSpace(string(out)) == "clash-moon: "+packageExe {
		return "deb"
	}
	out, err = exec.CommandContext(ctx, "/usr/bin/rpm", "-qf", "--qf", "%{NAME}", packageExe).Output()
	if err == nil && string(out) == "clash-moon" {
		return "rpm"
	}
	return ""
}

func (p *fullArchive) installPackage() error {
	if err := platform.CheckSpace("/opt", p.Size*4); err != nil {
		return err
	}
	src, err := os.Open(p.path)
	if err != nil {
		return err
	}
	defer src.Close()
	meta, err := json.Marshal(p.pkg)
	if err != nil {
		return err
	}
	// Keep Mihomo running while the user decides. Only the regular desktop
	// process relaunches the GUI, after the package manager has succeeded.
	cmd := exec.Command(pkexec, "--disable-internal-agent", packageExe, packageInstallFlag, p.kind, p.Version, string(meta))
	cmd.Stdin = src
	out, err := cmd.CombinedOutput()
	if err != nil {
		if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 126 {
			return pages.ErrUpdateCanceled
		}
		return fmt.Errorf("package upgrade: %w: %s", err, out)
	}
	return nil
}

// This entry point runs under Polkit. Treat every argument and stdin as
// untrusted. Only use the installed application's own key and version.
func installSystemPackage(manifest []byte, args []string) error {
	exe, err := os.Executable()
	if err != nil || exe != packageExe || os.Geteuid() != 0 || len(args) != 3 {
		return errors.New("invalid system update invocation")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	kind, version := args[0], args[1]
	if (kind != "deb" && kind != "rpm") || packageKind(ctx, exe) != kind {
		return errors.New("package owner mismatch")
	}
	f := &releaseFeed{target: "linux-" + runtime.GOARCH}
	if err := json.Unmarshal(manifest, f); err != nil {
		return err
	}
	p := &fullArchive{feed: f, kind: kind}
	p.Version = version
	if !eligible(f.Version, version) || json.Unmarshal([]byte(args[2]), &p.pkg) != nil ||
		!p.pkg.Valid(f.Updates.PublicKey, f.Identifier, f.target, version, kind) {
		return pages.ErrUpdateSignature
	}
	p.Size = p.pkg.Size
	// Never give a privileged package manager a path in the user's cache.
	// Reverify the exact copy it will open, inside a root-only directory.
	dir, err := os.MkdirTemp("/var/tmp", "clash-moon-update-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "clash-moon."+kind)
	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	err = p.copyVerified(ctx, os.Stdin, dst, nil)
	if err = errors.Join(err, dst.Close()); err != nil {
		return err
	}
	return upgradePackage(ctx, kind, version, path)
}

func upgradePackage(ctx context.Context, kind, version, path string) error {
	arch := runtime.GOARCH
	v := strings.ReplaceAll(version, "-", "~")
	var query, install *exec.Cmd
	switch kind {
	case "deb":
		query = exec.CommandContext(ctx, "/usr/bin/dpkg-deb", "--show", "--showformat=${Package} ${Version} ${Architecture}", path)
		install = exec.Command("/usr/bin/dpkg", "--refuse-downgrade", "--install", path)
	case "rpm":
		arch = map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[arch]
		query = exec.CommandContext(ctx, "/usr/bin/rpm", "-qp", "--qf", "%{NAME} %{VERSION} %{ARCH}", path)
		install = exec.Command("/usr/bin/rpm", "-U", path)
	default:
		return errors.New("unsupported package format")
	}
	out, err := query.Output()
	if err != nil || string(out) != "clash-moon "+v+" "+arch {
		return errors.New("unexpected package name, version or architecture")
	}
	// Do not interrupt a package transaction on a network or UI timeout.
	install.Stdout, install.Stderr = os.Stdout, os.Stderr
	return install.Run()
}
