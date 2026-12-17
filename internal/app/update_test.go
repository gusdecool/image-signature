package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gusdecool/image-signature/internal/update"
)

// fakeUpdater avoids network access while exercising update flows.
type fakeUpdater struct {
	release *update.Release
	err     error
	calls   int
}

// Check returns the configured release.
func (f *fakeUpdater) Check(context.Context, string) (*update.Release, error) {
	f.calls++
	return f.release, f.err
}

// Apply reports progress and returns the configured error.
func (f *fakeUpdater) Apply(_ context.Context, _ *update.Release, progress func(string)) error {
	progress("Done")
	return f.err
}

// TestUpdateCheckPolicy covers development builds and the daily throttle.
func TestUpdateCheckPolicy(t *testing.T) {
	ap := newTestApp(t, fakeSign)
	f := &fakeUpdater{}
	ap.updater = f
	ap.currentVersion = "v0.1.0"
	ap.prefs.SetString("lastUpdateCheck", time.Now().Format(time.RFC3339Nano))
	ap.checkUpdates(false)
	if f.calls != 0 {
		t.Fatal("recent check should be skipped")
	}
	ap.currentVersion = "dev"
	ap.checkUpdates(true)
	if f.calls != 0 || ap.updateLabel.Text != "Dev build: updates are off." {
		t.Fatal("development check should be skipped")
	}
}

// TestUpdateBannerStates covers release, installation and failure transitions.
func TestUpdateBannerStates(t *testing.T) {
	ap := newTestApp(t, fakeSign)
	rel := &update.Release{Version: "v0.2.0", URL: "https://example.org/release"}
	ap.currentVersion = "v0.1.0"
	ap.showUpdateAvailable(rel)
	if ap.updateLabel.Text != "Version v0.2.0 is available (you have v0.1.0)." {
		t.Fatal(ap.updateLabel.Text)
	}
	ap.showUpdateReady(rel)
	if ap.updateLabel.Text != "Updated to v0.2.0. Restart to finish." {
		t.Fatal(ap.updateLabel.Text)
	}
	ap.showUpdateError(errors.New("failed"), rel)
	if ap.updateAction.Text != "Open release page" || ap.updateRelease.URL != rel.URL {
		t.Fatal("release link missing")
	}
	ap.showUpdateError(update.ErrNotWritable, rel)
	if ap.updateAction.Text != "Download the new version" {
		t.Fatal(ap.updateAction.Text)
	}
}
