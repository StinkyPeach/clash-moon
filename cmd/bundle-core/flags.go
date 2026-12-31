package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"runtime"
	"slices"
	"strings"

	"clash-moon/internal/kernel"
)

type options struct {
	kernel        string
	platform      string
	kernelVersion string
}

func parseFlags(args []string) (options, error) {
	var opts options
	flags := flag.NewFlagSet("bundle-core", flag.ContinueOnError)
	// main reports parse errors. Only an explicit help request prints usage.
	flags.SetOutput(io.Discard)
	flags.StringVar(&opts.kernel, "kernel", kernel.Mihomo, "kernel to bundle")
	flags.StringVar(&opts.platform, "platform", runtime.GOOS, "GOOS (amd64 and arm64), GOOS/GOARCH or all")
	flags.Func("kernel-version", "install and pin a `tag` or latest for the selected platforms (default: pinned versions)", func(value string) error {
		if value == "" {
			return errors.New("内核版本不能为空")
		}
		opts.kernelVersion = value
		return nil
	})

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			flags.SetOutput(os.Stderr)
			flags.Usage()
		}
		return opts, err
	}
	if flags.NArg() != 0 {
		return opts, fmt.Errorf("无法识别的参数 %q", flags.Arg(0))
	}
	if _, ok := kernels[opts.kernel]; !ok {
		return opts, fmt.Errorf("不支持的内核 %q", opts.kernel)
	}
	return opts, nil
}

// A bare OS selects the release architectures. Other targets such as
// windows/386 require an explicit GOOS/GOARCH or -platform all.
func targetsFor(platform string, m kernel.Manifest) ([]string, error) {
	var targets []string
	switch {
	case platform == "" || len(m.Platforms) == 0:
		return nil, fmt.Errorf("不支持的内核平台 %q", platform)
	case platform == "all":
		return slices.Sorted(maps.Keys(m.Platforms)), nil
	case strings.Contains(platform, "/"):
		targets = []string{platform}
	default:
		targets = []string{platform + "/amd64", platform + "/arm64"}
	}
	for _, target := range targets {
		if _, ok := m.Platforms[target]; !ok {
			return nil, fmt.Errorf("不支持的内核平台 %q，清单中缺少 %s", platform, target)
		}
	}
	return targets, nil
}
