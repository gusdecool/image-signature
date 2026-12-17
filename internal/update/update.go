// Package update checks for and applies verified releases.
package update

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/Masterminds/semver/v3"
	selfupdate "github.com/creativeprojects/go-selfupdate"
)

// ErrNotWritable indicates that the installation cannot be replaced.
var ErrNotWritable = errors.New("installation is not writable")

// Release describes an available release.
type Release struct {
	Version string
	URL     string
	Notes   string
	release *selfupdate.Release
}

// Updater checks and installs releases from its source.
type Updater struct {
	engine *selfupdate.Updater
	err    error
}

// New creates an updater backed by the supplied source.
func New(src selfupdate.Source) *Updater {
	return newForPlatform(src, runtime.GOOS, runtime.GOARCH)
}

// newForPlatform creates an updater for the requested operating system and architecture.
func newForPlatform(src selfupdate.Source, osName, arch string) *Updater {
	labels := map[string]string{
		"darwin/arm64":  "mac-apple-silicon",
		"darwin/amd64":  "mac-intel",
		"windows/amd64": "windows",
		"linux/amd64":   "linux",
	}
	label, ok := labels[osName+"/"+arch]
	filter := `a^`
	if ok {
		filter = fmt.Sprintf(`^%s-image-signature-.*\.zip$`, label)
	}
	engine, err := selfupdate.NewUpdater(selfupdate.Config{Source: src,
		Validator: &selfupdate.ChecksumValidator{UniqueFilename: "SHA256SUMS"},
		Filters:   []string{filter},
	})
	return &Updater{engine: engine, err: err}
}

// NewGitHub creates an updater for the public GitHub repository.
func NewGitHub() (*Updater, error) {
	source, err := newPublicGitHubSource()
	if err != nil {
		return nil, err
	}
	return New(source), nil
}

// Check returns a newer release with a matching asset, if available.
func (u *Updater) Check(ctx context.Context, current string) (*Release, error) {
	if current == "dev" || current == "" {
		return nil, nil
	}
	v, err := semver.NewVersion(current)
	if err != nil {
		return nil, fmt.Errorf("invalid current version: %w", err)
	}
	if u.err != nil {
		return nil, u.err
	}
	rel, found, err := u.engine.DetectLatest(ctx, selfupdate.NewRepositorySlug("gusdecool", "image-signature"))
	if errors.Is(err, selfupdate.ErrValidationAssetNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, nil
	}
	latest, err := semver.NewVersion(rel.Version())
	if err != nil {
		return nil, err
	}
	if !latest.GreaterThan(v) {
		return nil, nil
	}
	return &Release{Version: "v" + rel.Version(), URL: rel.URL, Notes: rel.ReleaseNotes, release: rel}, nil
}

// Apply validates and installs the release over the running executable.
func (u *Updater) Apply(ctx context.Context, rel *Release, progress func(string)) error {
	path, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find executable: %w", err)
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("resolve executable: %w", err)
	}
	return u.applyTo(ctx, rel, path, progress)
}

// applyTo installs a release at a specified executable path.
func (u *Updater) applyTo(ctx context.Context, rel *Release, path string, progress func(string)) error {
	if u.err != nil {
		return u.err
	}
	if rel == nil || rel.release == nil {
		return errors.New("release was not returned by Check")
	}
	if progress != nil {
		progress("Downloading...")
		progress("Checking the download...")
	}
	err := u.engine.UpdateTo(ctx, rel.release, path)
	if errors.Is(err, os.ErrPermission) {
		return fmt.Errorf("%w: %v", ErrNotWritable, err)
	}
	if err != nil {
		return err
	}
	if progress != nil {
		progress("Done")
	}
	return nil
}

// Restart starts the current executable with its original arguments.
func Restart() error {
	path, err := exec.LookPath(os.Args[0])
	if err != nil {
		return fmt.Errorf("resolve executable: %w", err)
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve executable path: %w", err)
	}
	cmd := exec.Command(path, os.Args[1:]...)
	detach(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("restart: %w", err)
	}
	return cmd.Process.Release()
}

// ShouldCheck reports whether the last check was at least a day ago.
func ShouldCheck(last, now time.Time) bool { return last.IsZero() || now.Sub(last) >= 24*time.Hour }
