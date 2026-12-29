package pages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"

	"clash-moon/internal/assets"
	"clash-moon/internal/config"
	"clash-moon/internal/core"
	"clash-moon/internal/platform"
	widgets "clash-moon/internal/ui"
	"clash-moon/locales"
)

var ErrUpdateSignature = errors.New("invalid update signature")
var ErrUpdateCanceled = errors.New("package installation canceled")

type Release struct {
	Version, Notes string
	Date           time.Time
	Size           int64
	Ready          bool
	SystemPackage  bool
	Download       func(context.Context, string, func(int64)) error
	Install        func(*core.Engine) error
}

type Updates struct {
	Version, Repo, HistoryPath string
	Check                      func(context.Context, string) (*Release, error)
	History                    struct {
		Last time.Time
		Skip string
	}
	next                                       time.Time
	release                                    *Release
	checking, downloading, installing, pending bool
	cancel                                     context.CancelFunc
	progress                                   *ui.Signal[downloadProgress]
	current                                    downloadProgress
	failure                                    error
}

type downloadProgress struct{ done, speed int64 }

func (a *State) InstallingUpdate() bool { return a.Updates.installing }
func (a *State) CancelUpdate() {
	if cancel := a.Updates.cancel; cancel != nil {
		cancel()
	}
}

func (a *State) UpdateTick(now time.Time) {
	u := &a.Updates
	if a.Closing || u.Check == nil || a.Busy {
		return
	}
	if u.pending {
		a.PresentUpdate()
	}
	if !a.Saved.Forms[config.App].On("autoCheck") || u.checking || u.downloading || a.Modal.Open {
		return
	}
	if u.next.IsZero() {
		u.next = now.Add(15 * time.Second)
		return
	}
	if !now.Before(u.next) {
		a.CheckUpdates(true)
	}
}

func (u *Updates) remember() {
	if u.HistoryPath == "" {
		return
	}
	b, _ := json.Marshal(u.History)
	if err := platform.AtomicWrite(u.HistoryPath, b); err != nil {
		log.Print(err)
	}
}

func (a *State) updateProxy() string {
	if !a.Status.Ready() || a.Saved.Port() == "已关闭" {
		return ""
	}
	return "http://127.0.0.1:" + a.Saved.Port()
}

func (a *State) CheckUpdates(auto bool) {
	u := &a.Updates
	if a.Closing || u.installing || u.checking || (a.Modal.Open && a.Modal.actions != nil) {
		return
	}
	if u.downloading || (!auto && u.release != nil) {
		if !auto {
			u.pending = true
			a.PresentUpdate()
		}
		return
	}
	if u.Check == nil {
		if !auto {
			a.Notify(locales.In(ui.Current().Locale()).ManualUpdate())
		}
		return
	}
	u.next = time.Now().Add(12 * time.Hour)
	u.checking = true
	win, check, proxy := a.Win, u.Check, a.updateProxy()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	u.cancel = cancel
	go func() {
		defer cancel()
		rel, err := check(ctx, proxy)
		win.Update(func() {
			if a.Closing {
				return
			}
			u.checking = false
			u.cancel = nil
			tr := locales.In(mygo.App.Locale())
			if err != nil {
				log.Printf("checking for updates: %v", err)
				if !auto {
					a.Failure(tr.CheckFailed())
				}
				if !auto || a.Page == config.App {
					a.refresh()
				}
				return
			}
			u.History.Last = time.Now()
			u.remember()
			if auto && !a.Saved.Forms[config.App].On("autoCheck") {
				if a.Page == config.App {
					a.refresh()
				}
				return
			}
			u.release, u.failure, u.pending = rel, nil, false
			if rel == nil || (auto && rel.Version == u.History.Skip) {
				u.release = nil
				if !auto {
					a.Success(tr.YouReUpToDate())
				}
				if !auto || a.Page == config.App {
					a.refresh()
				}
				return
			}
			if auto && !rel.Ready && rel.Download != nil && a.Saved.Forms[config.App].On("autoDownload") {
				a.downloadRelease()
				if a.Page == config.App {
					a.refresh()
				}
				return
			}
			a.announceRelease()
		})
	}()
}

func (a *State) announceRelease() {
	u := &a.Updates
	u.pending = true
	if a.background() {
		tr := locales.In(mygo.App.Locale())
		text := tr.NewRelease()
		if u.release.Ready {
			text = tr.ReleaseReady()
		}
		if u.failure != nil {
			text = tr.ReleaseFailed()
		}
		n := mygo.NewNotification(mygo.NotificationOptions{ID: "moon-update", Title: "Clash Moon v" + u.release.Version, Body: text, Silent: true})
		go func() { _ = n.Show() }()
		a.pendingRefresh = true
		return
	}
	a.PresentUpdate()
}

// Defer an automatic prompt while the user is editing a subscription,
// responding to another dialog, or using the tray.
func (a *State) PresentUpdate() {
	u := &a.Updates
	if !u.pending || u.release == nil || a.Closing || a.background() || a.Busy || a.OnTrayRefresh != nil || a.Modal.Open || u.checking {
		return
	}
	u.pending = false
	a.ShowDialog("应用更新", "", 476, a.updateBody, nil)
	a.Modal.actions = a.updateActions
	a.refresh()
}

func (a *State) downloadRelease() {
	u := &a.Updates
	if u.downloading || u.release == nil || u.release.Download == nil || u.installing {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	u.cancel, u.downloading, u.failure, u.current = cancel, true, nil, downloadProgress{}
	win, rel, proxy := a.Win, u.release, a.updateProxy()
	go func() {
		defer cancel()
		last, previous := time.Now(), int64(0)
		err := rel.Download(ctx, proxy, func(n int64) {
			elapsed := time.Since(last)
			if elapsed <= 0 || (elapsed < 200*time.Millisecond && n != rel.Size) {
				return
			}
			point := downloadProgress{n, int64(float64(n-previous) / elapsed.Seconds())}
			last, previous = time.Now(), n
			win.Update(func() {
				if !a.Closing && u.downloading {
					u.current = point
					if u.progress != nil {
						u.progress.Set(point)
					}
				}
			})
		})
		win.Update(func() {
			if a.Closing {
				return
			}
			u.downloading, u.cancel = false, nil
			if errors.Is(err, context.Canceled) {
				if a.Modal.actions != nil {
					a.Modal.Open = false
				}
				a.refresh()
				return
			}
			rel.Ready = err == nil
			u.failure = err
			if err != nil {
				log.Printf("downloading update: %v", err)
			}
			if a.Modal.Open && a.Modal.actions != nil {
				a.refresh()
			} else {
				a.announceRelease()
			}
		})
	}()
}

func (a *State) installRelease() {
	u := &a.Updates
	rel := u.release
	if a.Busy || a.Closing || rel == nil || rel.Install == nil || !rel.Ready || u.installing {
		return
	}
	a.Busy, u.installing, u.failure = true, true, nil
	a.Epoch++
	win, engine := a.Win, a.Engine
	go func() {
		err := rel.Install(engine)
		win.Update(func() {
			u.installing = false
			if a.Closing {
				return
			}
			if err == nil {
				// Never replay one-time elevation tokens passed by the TUN handoff.
				mygo.App.Relaunch("--after-update")
				return
			}
			a.Busy = false
			if !errors.Is(err, ErrUpdateCanceled) {
				log.Printf("installing update: %v", err)
				rel.Ready = rel.SystemPackage && !errors.Is(err, ErrUpdateSignature)
				u.failure = err
			}
			a.Poll()
			if a.Modal.Open && a.Modal.actions != nil {
				a.refresh()
			} else {
				a.announceRelease()
			}
		})
	}()
}

func (a *State) updateButton(tr locales.Messages) {
	u := &a.Updates
	label := tr.CheckForUpdates()
	if u.release != nil {
		label = tr.NewRelease()
	}
	if u.downloading {
		label = tr.DownloadingRelease()
	}
	if u.release != nil && u.release.Ready {
		label = tr.ReleaseReady()
	}
	widgets.ProgressButton("refresh", label, false, u.checking || u.downloading, func() { a.CheckUpdates(false) }).Disabled(u.checking || u.installing)
}

func (a *State) updateInfo(tr locales.Messages) {
	u := &a.Updates
	if !u.History.Last.IsZero() {
		a.Setting("lastCheck", tr.LastChecked(), func() { widgets.Meta(u.History.Last.Local().Format("2006/01/02 15:04")) })
	}
	a.Setting("github", "GitHub", func() {
		widgets.Link(strings.TrimPrefix(u.Repo, "https://github.com/"), func() { a.openReleaseURL("") })
		widgets.Link(tr.ReleaseNotes(), func() { a.openReleaseURL("/releases") })
	})
}

func (a *State) openReleaseURL(path string) {
	if err := mygo.Shell.OpenExternal(a.Updates.Repo + path); err != nil {
		a.Failure(err.Error())
	}
}

func (a *State) updateBody() {
	tr := locales.In(ui.Current().Locale())
	u := &a.Updates
	rel := u.release
	title := tr.NewRelease()
	switch {
	case u.installing:
		title = tr.InstallingRelease()
	case u.downloading:
		title = tr.DownloadingRelease()
	case rel.Ready:
		title = tr.ReleaseReady()
	}
	widgets.Row(12).Children(func() {
		ui.Image(func() ui.ImageSource { return assets.Cat }).Style(s.Width(40), s.Height(40))
		widgets.Flex(ui.Column()).Style(s.Gap(4)).Children(func() {
			widgets.Title(title)
			widgets.Meta("Clash Moon   v" + u.Version + "  →  v" + rel.Version)
		})
	})
	if u.installing {
		return
	}
	if u.downloading {
		signal := ui.NewSignal(u.current)
		u.progress = signal
		ui.OnCleanup(func() {
			if u.progress == signal {
				u.progress = nil
			}
		})
		percent := func() float32 { return float32(signal.Get().done) * 100 / float32(rel.Size) }
		ui.Box().Style(s.Height(7), s.Radius(4), s.Background(widgets.Mint)).Children(func() {
			ui.Box().Style(s.Height(7), s.Radius(4), s.Background(widgets.Accent), s.Width(func() s.Length { return s.Percent(percent()) }))
		})
		widgets.Row(8).Children(func() {
			widgets.RawText(func() string {
				return fmt.Sprintf("%s / %s   ·   %s/s", widgets.Amount(signal.Get().done), widgets.Amount(rel.Size), widgets.Amount(signal.Get().speed))
			}, 12, widgets.Muted)
			widgets.Space()
			widgets.RawText(func() string { return fmt.Sprintf("%.0f%%", percent()) }, 13, widgets.Accent)
		})
		return
	}
	if u.failure != nil {
		msg := tr.ReleaseFailed()
		if errors.Is(u.failure, ErrUpdateSignature) {
			msg = tr.InvalidSignature()
		}
		if errors.Is(u.failure, platform.ErrUpdateSpace) {
			msg = tr.UpdateSpace()
		}
		widgets.RawText(msg, 13, widgets.Red)
	}
	if rel.Ready {
		widgets.RawText(tr.RestartHint(), 14, widgets.Muted)
		if rel.SystemPackage {
			widgets.RawText(tr.PackageAuthorization(), 13, widgets.Muted)
		}
		for page := range a.Forms {
			if a.Dirty(page) {
				widgets.RawText(tr.Unsaved(), 13, widgets.Red)
				break
			}
		}
		return
	}
	if notes := strings.TrimSpace(rel.Notes); notes != "" {
		ui.ScrollView().Style(s.MaxHeight(158), s.Background(widgets.Soft), s.Radius(8)).Children(func() {
			releaseNotes(notes)
		})
	}
	if rel.Download == nil {
		widgets.RawText(tr.ManualUpdate(), 13, widgets.Muted)
		return
	}
	widgets.Row(8).Children(func() {
		widgets.Meta(widgets.Amount(rel.Size))
		widgets.Space()
		if !rel.Date.IsZero() {
			widgets.Meta(rel.Date.Local().Format("2006/01/02"))
		}
	})
}

func releaseNotes(notes string) {
	// Keep unusually large feeds selectable without creating a view per block.
	if len(notes) > 32<<10 || strings.Count(notes, "\n") > 512 {
		widgets.RawText(notes, 13, widgets.Ink).Selectable().Style(s.Padding(12), s.LineHeight(1.55))
		return
	}
	markdown.View(notes, &markdown.Options{
		Extensions:         parser.ExtTagFilter,
		PreserveLineBreaks: true,
		WrapCode:           true,
		OnLink:             func(string) bool { return true }, // Release notes are display-only.
		Theme: &markdown.Theme{
			Font: assets.Family(), FontSize: 13, LineHeight: 1.55,
			Text: widgets.Ink, Muted: widgets.Muted, Link: widgets.Ink,
			CodeFont: assets.CodeFamily(), Code: widgets.Accent, CodeBackground: widgets.Mint,
			BlockSpacing: .55, ListIndent: 1.2,
			Headings: [6]markdown.HeadingStyle{
				2: {Size: 1.08, Weight: 600, Top: .75, Bottom: .3},
			},
		},
	}).Style(s.Padding(12))
}

func (a *State) updateActions() {
	tr := locales.In(ui.Current().Locale())
	u := &a.Updates
	close := func() { a.Modal.Open = false }
	openRelease := func() { a.openReleaseURL("/releases/tag/v" + u.release.Version) }
	switch {
	case u.installing:
		widgets.Space()
		widgets.ProgressIcon("refresh", 18, widgets.Accent, true)
	case u.downloading:
		widgets.Space()
		widgets.Button("", tr.CancelDownload(), false, a.CancelUpdate)
		widgets.Button("", tr.BackgroundDownload(), true, close)
	case u.release.Ready:
		if u.failure != nil {
			widgets.Link("GitHub", openRelease)
		}
		widgets.Space()
		widgets.Button("", tr.RestartLater(), false, close)
		label := tr.RestartNow()
		if u.release.SystemPackage {
			label = tr.InstallAndRestart()
		}
		widgets.Button("", label, true, a.installRelease).Disabled(a.Busy)
	default:
		label := tr.DownloadRelease()
		if u.failure != nil {
			label = tr.Retry()
			widgets.Link("GitHub", openRelease)
		} else {
			widgets.Link(tr.SkipRelease(), func() { u.History.Skip = u.release.Version; u.remember(); u.release = nil; close() })
		}
		widgets.Space()
		widgets.Button("", tr.RemindLater(), false, close)
		if u.release.Download == nil {
			widgets.Button("", "GitHub", true, openRelease)
		} else {
			widgets.Button("", label, true, a.downloadRelease)
		}
	}
}
