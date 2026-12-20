package engine

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/camalot/xget/internal/config"
	"github.com/camalot/xget/internal/lib/constants"
)

// GiteaRelease matches the relevant portion of the Gitea/Forgejo release API json.
type GiteaRelease struct {
	Name        string    `json:"name"`
	Tag         string    `json:"tag_name"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	CreatedAt   time.Time `json:"created_at"`
	PublishedAt time.Time `json:"published_at"`
	Assets      []struct {
		Name        string `json:"name"`
		DownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// GiteaAssetFinder finds release assets for a Gitea or Forgejo repository.
type GiteaAssetFinder struct {
	Repo       string
	Tag        string
	Prerelease bool
	MinTime    time.Time
	ReleaseTag string
	Source     config.Source
}

func giteaRepoPath(repo string) string {
	owner, name, _ := strings.Cut(repo, "/")
	return url.PathEscape(owner) + "/" + url.PathEscape(name)
}

// Find returns the asset URLs for the configured release.
func (f *GiteaAssetFinder) Find() ([]string, error) {
	base := fmt.Sprintf("%s/repos/%s/releases", f.Source.APIURL, giteaRepoPath(f.Repo))
	tagged := f.Tag != "" && f.Tag != constants.TagLatest
	var release GiteaRelease

	if tagged {
		if err := f.get(base+"/tags/"+url.PathEscape(f.Tag), &release); err != nil {
			return nil, err
		}
	} else {
		var releases []GiteaRelease
		if err := f.get(base+"?draft=false&limit=50", &releases); err != nil {
			return nil, err
		}
		for _, candidate := range releases {
			if candidate.Draft || (candidate.Prerelease && !f.Prerelease) {
				continue
			}
			release = candidate
			break
		}
		if release.Tag == "" {
			return nil, fmt.Errorf("no published Gitea releases found for %s", f.Repo)
		}
	}

	publishedAt := release.PublishedAt
	if publishedAt.IsZero() {
		publishedAt = release.CreatedAt
	}
	if publishedAt.Before(f.MinTime) {
		return nil, ErrNoUpgrade
	}
	f.ReleaseTag = release.Tag
	assets := make([]string, 0, len(release.Assets))
	for _, a := range release.Assets {
		if a.DownloadURL != "" {
			assets = append(assets, a.DownloadURL)
		}
	}
	return assets, nil
}

func (f *GiteaAssetFinder) get(endpoint string, out any) error {
	return giteaGetJSON(endpoint, f.Source, out)
}

func giteaGetJSON(endpoint string, source config.Source, out any) error {
	resp, err := GetWithSource(endpoint, source)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("gitea API: %s (URL: %s): %s", resp.Status, endpoint, strings.TrimSpace(string(body)))
	}
	return json.Unmarshal(body, out)
}

const releaseListLimit = 10

func listGiteaReleases(repo string, includePrereleases bool, source config.Source) ([]Release, error) {
	if strings.Count(repo, "/") != 1 || strings.HasPrefix(repo, "/") || strings.HasSuffix(repo, "/") {
		return nil, fmt.Errorf("invalid argument (must be of the form owner/repo)")
	}
	const pageSize = 50
	releases := make([]Release, 0, releaseListLimit)
	for page := 1; ; page++ {
		endpoint := fmt.Sprintf("%s/repos/%s/releases?draft=false&limit=%d&page=%d", source.APIURL, giteaRepoPath(repo), pageSize, page)
		var batch []GiteaRelease
		if err := giteaGetJSON(endpoint, source, &batch); err != nil {
			return nil, err
		}
		for _, r := range batch {
			if r.Draft || (r.Prerelease && !includePrereleases) {
				continue
			}
			published := r.PublishedAt
			if published.IsZero() {
				published = r.CreatedAt
			}
			releases = append(releases, Release{Name: r.Name, Tag: r.Tag, PublishedAt: published})
			if len(releases) == releaseListLimit {
				return releases, nil
			}
		}
		if len(batch) < pageSize {
			return releases, nil
		}
	}
}

// GiteaSourceFinder returns the source archive URL for a Gitea/Forgejo repository tag.
type GiteaSourceFinder struct {
	Tool   string
	Repo   string
	Tag    string
	Source config.Source
}

// Find returns the source archive URL.
func (f *GiteaSourceFinder) Find() ([]string, error) {
	tag := f.Tag
	if tag == constants.TagHead {
		tag = "HEAD"
	}
	return []string{fmt.Sprintf("https://%s/%s/archive/%s.tar.gz", f.Source.Host, giteaRepoPath(f.Repo), url.PathEscape(tag))}, nil
}

// ValidateSource checks that the source's API endpoint is reachable and
// returns the server version string when available.
func ValidateSource(source config.Source) (string, error) {
	var endpoint string
	switch source.Type {
	case constants.ProviderGitea:
		endpoint = source.APIURL + "/version"
	case constants.ProviderGitlab:
		endpoint = source.APIURL + "/version"
	default:
		endpoint = source.APIURL + "/rate_limit"
	}
	resp, err := GetWithSource(endpoint, source)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s returned %s", endpoint, resp.Status)
	}
	var v struct {
		Version string `json:"version"`
	}
	_ = json.Unmarshal(body, &v)
	return v.Version, nil
}
