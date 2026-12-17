package update

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	selfupdate "github.com/creativeprojects/go-selfupdate"
	"github.com/google/go-github/v93/github"
)

// fakeSource serves release data without network access.
type fakeSource struct {
	releases []selfupdate.SourceRelease
	files    map[int64][]byte
}

// ListReleases returns the configured releases.
func (f *fakeSource) ListReleases(context.Context, selfupdate.Repository) ([]selfupdate.SourceRelease, error) {
	return f.releases, nil
}

// DownloadReleaseAsset returns an in-memory asset.
func (f *fakeSource) DownloadReleaseAsset(_ context.Context, _ *selfupdate.Release, id int64) (io.ReadCloser, error) {
	data, ok := f.files[id]
	if !ok {
		return nil, fmt.Errorf("missing asset %d", id)
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

// fixture creates a release with an archive and checksum asset.
func fixture(tag string, pre bool) *fakeSource {
	name := fmt.Sprintf("image-signature-%s-%s-%s.zip", tag, runtime.GOOS, runtime.GOARCH)
	release := &github.RepositoryRelease{TagName: tag, Prerelease: pre,
		HTMLURL: "https://example.org/release",
		Assets: []*github.ReleaseAsset{
			{ID: github.Ptr(int64(1)), Name: github.Ptr(name)},
			{ID: github.Ptr(int64(2)), Name: github.Ptr("SHA256SUMS")},
		},
	}
	return &fakeSource{releases: []selfupdate.SourceRelease{selfupdate.NewGitHubRelease(release)},
		files: map[int64][]byte{1: []byte("archive"), 2: []byte(fmt.Sprintf("%064d  %s\n", 0, name))}}
}

// TestCheck covers version and release filtering without a network.
func TestCheck(t *testing.T) {
	for _, tc := range []struct {
		name, current string
		pre, want     bool
	}{
		{"newer", "v1.0.0", false, true}, {"same", "v2.0.0", false, false},
		{"development", "dev", false, false}, {"prerelease", "v1.0.0", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rel, err := New(fixture("v2.0.0", tc.pre)).Check(context.Background(), tc.current)
			if err != nil || (rel != nil) != tc.want {
				t.Fatalf("release=%v err=%v", rel, err)
			}
		})
	}
}

// TestChecksumFailurePreservesExecutable checks validation happens before replacement.
func TestChecksumFailurePreservesExecutable(t *testing.T) {
	u := New(fixture("v2.0.0", false))
	rel, err := u.Check(context.Background(), "v1.0.0")
	if err != nil || rel == nil {
		t.Fatalf("check: %v", err)
	}
	path := filepath.Join(t.TempDir(), "image-signature")
	if err := os.WriteFile(path, []byte("original"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := u.applyTo(context.Background(), rel, path, nil); err == nil {
		t.Fatal("expected checksum error")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "original" {
		t.Fatalf("executable=%q err=%v", data, err)
	}
}

// TestShouldCheck covers the daily interval and a future timestamp.
func TestShouldCheck(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		last time.Time
		want bool
	}{
		{time.Time{}, true}, {now.Add(-24 * time.Hour), true}, {now.Add(-time.Hour), false}, {now.Add(time.Hour), false},
	} {
		if got := ShouldCheck(tc.last, now); got != tc.want {
			t.Errorf("ShouldCheck(%v)=%v", tc.last, got)
		}
	}
}
