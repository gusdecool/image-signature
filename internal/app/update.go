package app

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"log"
	"net/url"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/gusdecool/image-signature/internal/update"
)

// updateClient supplies release checks and installation without coupling the UI to a source.
type updateClient interface {
	Check(context.Context, string) (*update.Release, error)
	Apply(context.Context, *update.Release, func(string)) error
}

// initUpdateUI builds the banner shared by all screens.
func (ap *App) initUpdateUI() {
	ap.updateLabel = widget.NewLabel("")
	ap.updateAction = widget.NewButton("", nil)
	ap.updateLater = widget.NewButton("Later", func() { ap.hideUpdateBanner() })
	border := canvas.NewRectangle(color.NRGBA{R: 0xe6, G: 0xc8, B: 0x75, A: 0xff})
	background := canvas.NewRectangle(color.NRGBA{R: 0xff, G: 0xf7, B: 0xe0, A: 0xff})
	content := container.NewBorder(nil, nil, nil, container.NewHBox(ap.updateAction, ap.updateLater), ap.updateLabel)
	ap.updateBanner = container.NewStack(
		border, container.NewPadded(container.NewStack(background, container.NewPadded(content))),
	)
	ap.updateBanner.Hide()
}

// banner shows a message and optional actions, replacing any temporary message.
func (ap *App) banner(message string, action string, fn func(), later bool) {
	if ap.updateTimer != nil {
		ap.updateTimer.Stop()
		ap.updateTimer = nil
	}
	ap.updateLabel.SetText(message)
	ap.updateAction.SetText(action)
	ap.updateAction.OnTapped = fn
	if action == "" {
		ap.updateAction.Hide()
	} else {
		ap.updateAction.Enable()
		ap.updateAction.Show()
	}
	if later {
		ap.updateLater.Show()
	} else {
		ap.updateLater.Hide()
	}
	ap.updateBanner.Show()
	if ap.w.Content() != nil {
		ap.w.Content().Refresh()
	}
}

// temporaryUpdateMessage shows a status briefly without hiding a newer banner.
func (ap *App) temporaryUpdateMessage(message string) {
	ap.banner(message, "", nil, false)
	ap.updateTimer = time.AfterFunc(4*time.Second, func() { fyne.Do(func() { ap.hideUpdateBanner() }) })
}

// checkUpdates applies the startup throttle and schedules visible results on the UI thread.
func (ap *App) checkUpdates(manual bool) {
	if ap.currentVersion == "dev" || ap.currentVersion == "" {
		if manual {
			fyne.Do(func() { ap.temporaryUpdateMessage("Dev build: updates are off.") })
		}
		return
	}
	now := time.Now()
	last, err := time.Parse(time.RFC3339Nano, ap.prefs.String("lastUpdateCheck"))
	if err != nil {
		last = time.Time{}
	}
	if !manual && !update.ShouldCheck(last, now) {
		return
	}
	if ap.updater == nil {
		log.Printf("update check: updater unavailable")
		return
	}
	rel, err := ap.updater.Check(context.Background(), ap.currentVersion)
	ap.prefs.SetString("lastUpdateCheck", now.Format(time.RFC3339Nano))
	if err != nil {
		log.Printf("update check: %v", err)
		if manual {
			fyne.Do(func() { ap.showUpdateError(err, rel) })
		}
		return
	}
	fyne.Do(func() {
		if rel != nil {
			ap.showUpdateAvailable(rel)
		} else if manual {
			ap.temporaryUpdateMessage("You have the latest version.")
		}
	})
}

// showUpdateAvailable offers to install or defer a release.
func (ap *App) showUpdateAvailable(rel *update.Release) {
	ap.updateRelease = rel
	message := fmt.Sprintf("Version %s is available (you have %s).", rel.Version, ap.currentVersion)
	ap.banner(message, "Update now", func() { ap.applyUpdate(rel) }, true)
}

// applyUpdate installs a release asynchronously and reports progress on the UI thread.
func (ap *App) applyUpdate(rel *update.Release) {
	ap.banner("Downloading...", "", nil, false)
	go func() {
		err := ap.updater.Apply(context.Background(), rel, func(msg string) {
			fyne.Do(func() { ap.banner(msg, "", nil, false) })
		})
		fyne.Do(func() {
			if err != nil {
				ap.showUpdateError(err, rel)
			} else {
				ap.showUpdateReady(rel)
			}
		})
	}()
}

// showUpdateReady offers to restart after installation.
func (ap *App) showUpdateReady(rel *update.Release) {
	ap.banner(fmt.Sprintf("Updated to %s. Restart to finish.", rel.Version), "Restart now", func() {
		if err := update.Restart(); err != nil {
			ap.showUpdateError(err, rel)
			return
		}
		ap.a.Quit()
	}, false)
}

// showUpdateError displays the failure and offers its release page when available.
func (ap *App) showUpdateError(err error, rel *update.Release) {
	ap.updateRelease = rel
	label := "Open release page"
	if errors.Is(err, update.ErrNotWritable) {
		label = "Download the new version"
	}
	if rel == nil || rel.URL == "" {
		ap.banner(err.Error(), "", nil, false)
		return
	}
	ap.banner(err.Error(), label, func() {
		u, parseErr := url.Parse(rel.URL)
		if parseErr != nil {
			log.Printf("open release page: %v", parseErr)
			return
		}
		if openErr := ap.a.OpenURL(u); openErr != nil {
			log.Printf("open release page: %v", openErr)
		}
	}, false)
}

// hideUpdateBanner hides the strip and refreshes the surrounding layout.
func (ap *App) hideUpdateBanner() {
	ap.updateBanner.Hide()
	if ap.w.Content() != nil {
		ap.w.Content().Refresh()
	}
}
