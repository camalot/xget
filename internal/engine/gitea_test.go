package engine

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/camalot/xget/internal/config"
	"github.com/camalot/xget/internal/options"
)

const giteaReleases = `[
  {"tag_name":"v3.0.0-rc1","prerelease":true,"published_at":"2025-03-01T00:00:00Z","assets":[{"name":"rc.zip","browser_download_url":"https://git.example/rc.zip"}]},
  {"tag_name":"v2.0.0","draft":true,"published_at":"2025-02-01T00:00:00Z","assets":[]},
  {"tag_name":"v1.0.0","published_at":"2025-01-01T00:00:00Z","assets":[
    {"name":"tool_linux_amd64.zip","browser_download_url":"https://git.example/tool_linux_amd64.zip"},
    {"name":"tool_windows_amd64.zip","browser_download_url":"https://git.example/tool_windows_amd64.zip"}]}
]`

func giteaTestSource(url string) config.Source {
	return config.Source{Name: "bit13", Type: "gitea", Host: "git.example", APIURL: url + "/api/v1"}
}

func TestGiteaAssetFinderLatestSkipsDraftAndPrerelease(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/repos/camalot/workflow-test/releases" {
			t.Errorf("path = %q", r.URL.Path)
		}
		_, _ = fmt.Fprint(w, giteaReleases)
	}))
	defer server.Close()

	finder := &GiteaAssetFinder{Repo: "camalot/workflow-test", Source: giteaTestSource(server.URL)}
	assets, err := finder.Find()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"https://git.example/tool_linux_amd64.zip", "https://git.example/tool_windows_amd64.zip"}
	if !reflect.DeepEqual(assets, want) || finder.ReleaseTag != "v1.0.0" {
		t.Fatalf("assets = %#v tag = %q", assets, finder.ReleaseTag)
	}

	finder = &GiteaAssetFinder{Repo: "camalot/workflow-test", Prerelease: true, Source: giteaTestSource(server.URL)}
	if _, err := finder.Find(); err != nil || finder.ReleaseTag != "v3.0.0-rc1" {
		t.Fatalf("prerelease: err = %v tag = %q", err, finder.ReleaseTag)
	}
}

func TestGiteaAssetFinderTaggedAndUpgradeOnly(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/repos/o/r/releases/tags/v1.0.0" {
			t.Errorf("path = %q", r.URL.Path)
		}
		_, _ = fmt.Fprint(w, `{"tag_name":"v1.0.0","published_at":"2025-01-01T00:00:00Z","assets":[{"browser_download_url":"https://git.example/a.zip"}]}`)
	}))
	defer server.Close()

	finder := &GiteaAssetFinder{Repo: "o/r", Tag: "v1.0.0", Source: giteaTestSource(server.URL)}
	if assets, err := finder.Find(); err != nil || len(assets) != 1 {
		t.Fatalf("assets = %#v err = %v", assets, err)
	}
	finder = &GiteaAssetFinder{Repo: "o/r", Tag: "v1.0.0", MinTime: time.Now(), Source: giteaTestSource(server.URL)}
	if _, err := finder.Find(); err != ErrNoUpgrade {
		t.Fatalf("err = %v, want ErrNoUpgrade", err)
	}
}

func TestGiteaAssetFinderReportsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"message":"not found"}`, http.StatusNotFound)
	}))
	defer server.Close()
	finder := &GiteaAssetFinder{Repo: "o/r", Source: giteaTestSource(server.URL)}
	if _, err := finder.Find(); err == nil {
		t.Fatal("expected error")
	}
}

func TestGetFinderGitea(t *testing.T) {
	source := giteaTestSource("https://git.example")
	finder, tool, err := getFinder("camalot/workflow-test", &options.Flags{SourceType: "bit13", SourceConfig: source})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := finder.(*GiteaAssetFinder); !ok || tool != "workflow-test" {
		t.Fatalf("finder = %T tool = %q", finder, tool)
	}
	if _, _, err := getFinder("a/b/c", &options.Flags{SourceType: "bit13", SourceConfig: source}); err == nil {
		t.Fatal("expected error for nested gitea repo")
	}
	finder, _, err = getFinder("camalot/workflow-test", &options.Flags{Source: true, Tag: "v1.0.0", SourceType: "bit13", SourceConfig: source})
	if err != nil {
		t.Fatal(err)
	}
	assets, _ := finder.Find()
	if len(assets) != 1 || assets[0] != "https://git.example/camalot/workflow-test/archive/v1.0.0.tar.gz" {
		t.Fatalf("assets = %#v", assets)
	}
	if got := packageSource(finder, ""); got != "bit13" {
		t.Fatalf("packageSource = %q", got)
	}
}

func TestGiteaAuthHeader(t *testing.T) {
	t.Setenv("BIT13_TOKEN", "secret")
	source := config.Source{Name: "bit13", Type: "gitea", Host: "git.example", APIURL: "https://git.example/api/v1", TokenEnv: []string{"BIT13_TOKEN"}}

	req, _ := http.NewRequest(http.MethodGet, "https://git.example/api/v1/version", nil)
	if got := setSourceAuthHeader(req, source).Header.Get("Authorization"); got != "token secret" {
		t.Fatalf("Authorization = %q", got)
	}
	other, _ := http.NewRequest(http.MethodGet, "https://evil.example/x", nil)
	if got := setSourceAuthHeader(other, source).Header.Get("Authorization"); got != "" {
		t.Fatalf("token leaked to other host: %q", got)
	}
}

func TestValidateSource(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/version" {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, `{"version":"1.22.0"}`)
	}))
	defer server.Close()
	version, err := ValidateSource(giteaTestSource(server.URL))
	if err != nil || version != "1.22.0" {
		t.Fatalf("version = %q err = %v", version, err)
	}
	bad := giteaTestSource(server.URL)
	bad.APIURL = server.URL + "/nope"
	if _, err := ValidateSource(bad); err == nil {
		t.Fatal("expected error")
	}
}

func TestListSourceReleasesGitea(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/repos/o/r/releases" {
			t.Errorf("path = %q", r.URL.Path)
		}
		_, _ = fmt.Fprint(w, giteaReleases)
	}))
	defer server.Close()
	got, err := ListSourceReleases("o/r", false, giteaTestSource(server.URL))
	if err != nil || len(got) != 1 || got[0].Tag != "v1.0.0" {
		t.Fatalf("releases = %#v err = %v", got, err)
	}
	got, _ = ListSourceReleases("o/r", true, giteaTestSource(server.URL))
	if len(got) != 2 || got[0].Tag != "v3.0.0-rc1" {
		t.Fatalf("with prereleases = %#v", got)
	}
	if _, err := ListSourceReleases("bad", false, giteaTestSource(server.URL)); err == nil {
		t.Fatal("expected invalid repo error")
	}
}

func TestListSourceReleasesGitlab(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != "/api/v4/projects/g%2Fsub%2Fp/releases" {
			t.Errorf("path = %q", r.URL.EscapedPath())
		}
		_, _ = fmt.Fprint(w, `[
		  {"name":"future","tag_name":"v9","released_at":"2999-01-01T00:00:00Z","upcoming_release":true},
		  {"name":"two","tag_name":"v2","released_at":"2025-02-01T00:00:00Z"},
		  {"name":"one","tag_name":"v1","created_at":"2025-01-01T00:00:00Z"}]`)
	}))
	defer server.Close()
	source := config.Source{Name: "gitlab", Type: "gitlab", Host: "gitlab.example", APIURL: server.URL + "/api/v4"}
	got, err := ListSourceReleases("g/sub/p", false, source)
	if err != nil || len(got) != 2 || got[0].Tag != "v2" || got[1].Tag != "v1" || got[1].PublishedAt.IsZero() {
		t.Fatalf("releases = %#v err = %v", got, err)
	}
}
