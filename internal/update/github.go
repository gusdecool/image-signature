package update

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	selfupdate "github.com/creativeprojects/go-selfupdate"
	"github.com/google/go-github/v93/github"
)

// publicGitHubSource reads public releases without using environment credentials.
type publicGitHubSource struct{ client *github.Client }

// newPublicGitHubSource creates an unauthenticated GitHub release source.
func newPublicGitHubSource() (*publicGitHubSource, error) {
	client, err := github.NewClient()
	if err != nil {
		return nil, err
	}
	return &publicGitHubSource{client: client}, nil
}

// ListReleases returns the latest stable public release, if one exists.
func (s *publicGitHubSource) ListReleases(
	ctx context.Context, repo selfupdate.Repository,
) ([]selfupdate.SourceRelease, error) {
	owner, name, err := repo.GetSlug()
	if err != nil {
		return nil, err
	}
	release, response, err := s.client.Repositories.GetLatestRelease(ctx, owner, name)
	if err != nil {
		if response != nil && response.StatusCode == http.StatusNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("fetch latest release: %w", err)
	}
	return []selfupdate.SourceRelease{selfupdate.NewGitHubRelease(release)}, nil
}

// DownloadReleaseAsset downloads a public release asset.
func (s *publicGitHubSource) DownloadReleaseAsset(
	ctx context.Context, rel *selfupdate.Release, id int64,
) (io.ReadCloser, error) {
	if rel == nil {
		return nil, errors.New("missing release")
	}
	data, _, err := s.client.Repositories.DownloadReleaseAsset(ctx, "gusdecool", "image-signature", id, http.DefaultClient)
	if err != nil {
		return nil, fmt.Errorf("download release asset: %w", err)
	}
	return data, nil
}
