package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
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

// fixture creates releases with all supported archives and their checksums.
func fixture(tag string, pre bool) *fakeSource {
	names := []string{"mac-apple-silicon", "mac-intel", "windows", "linux"}
	release := &github.RepositoryRelease{TagName: tag, Prerelease: pre, HTMLURL: "https://example.org/release"}
	files := make(map[int64][]byte)
	var sums bytes.Buffer
	for i, prefix := range names {
		name := fmt.Sprintf("%s-image-signature-%s.zip", prefix, tag)
		var archive bytes.Buffer
		zw := zip.NewWriter(&archive)
		f, err := zw.Create("image-signature")
		if err != nil {
			panic(err)
		}
		if _, err := f.Write([]byte(prefix)); err != nil {
			panic(err)
		}
		if err := zw.Close(); err != nil {
			panic(err)
		}
		id := int64(i + 1)
		files[id] = archive.Bytes()
		sum := sha256.Sum256(files[id])
		fmt.Fprintf(&sums, "%x  %s\n", sum, name)
		release.Assets = append(release.Assets, &github.ReleaseAsset{ID: github.Ptr(id), Name: github.Ptr(name)})
	}
	release.Assets = append(release.Assets, &github.ReleaseAsset{ID: github.Ptr(int64(5)), Name: github.Ptr("SHA256SUMS")})
	files[5] = sums.Bytes()
	return &fakeSource{releases: []selfupdate.SourceRelease{selfupdate.NewGitHubRelease(release)}, files: files}
}

// TestPlatformAssets verifies selection and checksum validation for each target.
func TestPlatformAssets(t *testing.T) {
	for _, tc := range []struct{ os, arch, prefix string }{
		{"darwin", "arm64", "mac-apple-silicon"}, {"darwin", "amd64", "mac-intel"},
		{"windows", "amd64", "windows"}, {"linux", "amd64", "linux"},
	} {
		t.Run(tc.os+"/"+tc.arch, func(t *testing.T) {
			u := newForPlatform(fixture("v2.0.0", false), tc.os, tc.arch)
			rel, err := u.Check(context.Background(), "v1.0.0")
			if err != nil || rel == nil {
				t.Fatalf("check: release=%v err=%v", rel, err)
			}
			want := tc.prefix + "-image-signature-v2.0.0.zip"
			if rel.release.AssetName != want {
				t.Fatalf("asset=%q want=%q", rel.release.AssetName, want)
			}
			path := filepath.Join(t.TempDir(), "image-signature")
			if err := os.WriteFile(path, []byte("original"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := u.applyTo(context.Background(), rel, path, nil); err != nil {
				t.Fatalf("apply: %v", err)
			}
			got, err := os.ReadFile(path)
			if err != nil || string(got) != tc.prefix {
				t.Fatalf("installed=%q err=%v", got, err)
			}
		})
	}
}

// TestOtherPlatformAssetsAreIgnored checks unsupported targets do not select another platform.
func TestOtherPlatformAssetsAreIgnored(t *testing.T) {
	source := fixture("v2.0.0", false)
	source.releases = []selfupdate.SourceRelease{selfupdate.NewGitHubRelease(&github.RepositoryRelease{
		TagName: "v2.0.0", Assets: []*github.ReleaseAsset{
			{ID: github.Ptr(int64(4)), Name: github.Ptr("linux-image-signature-v2.0.0.zip")},
			{ID: github.Ptr(int64(5)), Name: github.Ptr("SHA256SUMS")},
		},
	})}
	u := newForPlatform(source, "darwin", "arm64")
	rel, err := u.Check(context.Background(), "v1.0.0")
	if err != nil || rel != nil {
		t.Fatalf("release=%v err=%v", rel, err)
	}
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

// TestDraftReleaseIsIgnored checks that draft releases are not offered.
func TestDraftReleaseIsIgnored(t *testing.T) {
	source := fixture("v2.0.0", false)
	source.releases = []selfupdate.SourceRelease{selfupdate.NewGitHubRelease(&github.RepositoryRelease{
		TagName: "v2.0.0", Draft: true, Assets: []*github.ReleaseAsset{
			{ID: github.Ptr(int64(4)), Name: github.Ptr("linux-image-signature-v2.0.0.zip")},
		},
	})}
	rel, err := newForPlatform(source, "linux", "amd64").Check(context.Background(), "v1.0.0")
	if err != nil || rel != nil {
		t.Fatalf("release=%v err=%v", rel, err)
	}
}

// TestChecksumFailurePreservesExecutable checks validation happens before replacement.
func TestChecksumFailurePreservesExecutable(t *testing.T) {
	source := fixture("v2.0.0", false)
	source.files[5] = []byte(fmt.Sprintf("%064d  linux-image-signature-v2.0.0.zip\n", 0))
	u := newForPlatform(source, "linux", "amd64")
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
