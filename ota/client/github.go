package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
)

// DefaultGitHubRepo is the public repository whose GitHub Releases carry the
// MAR builds.
const DefaultGitHubRepo = "JenicoMadigi/MadigiRouter"

// GitHubAPIBase is the GitHub REST API root. It is a variable so tests can
// point it at a local server.
var GitHubAPIBase = "https://api.github.com"

// githubRelease is the subset of the GitHub Releases API the OTA client reads.
type githubRelease struct {
	TagName     string        `json:"tag_name"`
	Name        string        `json:"name"`
	HTMLURL     string        `json:"html_url"`
	Draft       bool          `json:"draft"`
	Prerelease  bool          `json:"prerelease"`
	PublishedAt string        `json:"published_at"`
	Assets      []githubAsset `json:"assets"`
}

// githubAsset is one release asset. Digest is "sha256:<hex>" as returned by
// the GitHub REST API for every uploaded asset.
type githubAsset struct {
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	Digest             string `json:"digest"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// ValidGitHubRepo reports whether repo is a plain "owner/name" slug.
func ValidGitHubRepo(repo string) bool {
	owner, name, ok := strings.Cut(strings.TrimSpace(repo), "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
		return false
	}
	valid := func(s string) bool {
		for _, r := range s {
			switch {
			case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			default:
				return false
			}
		}
		return true
	}
	return valid(owner) && valid(name)
}

// githubGet performs one GitHub REST request and decodes the JSON body.
func githubGet(ctx context.Context, hc *http.Client, target string, out any) error {
	if hc == nil {
		hc = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return &OpError{Code: "network", Detail: err.Error()}
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "MAR-OTA")
	if token := strings.TrimSpace(os.Getenv("MAR_GITHUB_TOKEN")); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := hc.Do(req)
	if err != nil {
		return &OpError{Code: "network", Detail: err.Error()}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return &OpError{Code: "network", Detail: err.Error()}
	}
	if resp.StatusCode != http.StatusOK {
		detail := fmt.Sprintf("github http %d", resp.StatusCode)
		if msg := strings.TrimSpace(string(raw)); msg != "" {
			if len(msg) > 160 {
				msg = msg[:160]
			}
			detail += ": " + msg
		}
		if resp.StatusCode == http.StatusNotFound {
			return &OpError{Code: "not_found", Detail: detail}
		}
		return &OpError{Code: "server", Detail: detail}
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return &OpError{Code: "server", Detail: "invalid github response: " + err.Error()}
	}
	return nil
}

// latestGitHubRelease returns the latest published release of repo. A
// repository without any published release (HTTP 404) returns (nil, nil).
func latestGitHubRelease(ctx context.Context, hc *http.Client, repo string) (*githubRelease, error) {
	var rel githubRelease
	target := strings.TrimRight(GitHubAPIBase, "/") + "/repos/" + repo + "/releases/latest"
	if err := githubGet(ctx, hc, target, &rel); err != nil {
		var opErr *OpError
		if errors.As(err, &opErr) && opErr.Code == "not_found" {
			return nil, nil
		}
		return nil, err
	}
	return &rel, nil
}

// githubAssetName returns the release asset name of version for platform/arch
// and how it is installed. ok is false for platforms GitHub OTA does not
// handle: only the Windows installer is verified and run automatically.
//
// The installer is started as `/UPDATE /R`: /UPDATE installs without any
// question (it implies silent mode) and /R starts the freshly installed app
// again once the files are in place. The installer ends the running app to
// replace its files, so the upgrade result is recorded through the install
// intent in state.json rather than by this process returning.
func githubAssetName(version, platform, arch string) (asset, method, args string, ok bool) {
	if platform == "windows" && (arch == "amd64" || arch == "x86_64") {
		return "mar-setup-" + version + "-amd64.exe", "exe", "/UPDATE /R", true
	}
	return "", "", "", false
}

// releaseFromGitHub turns a GitHub release into the UpdateRelease the manager
// downloads and installs. It returns (nil, nil) when the release is not newer
// than current or has no package for this platform.
func releaseFromGitHub(rel *githubRelease, platform, arch, current string) (*UpdateRelease, error) {
	if rel == nil || rel.Draft || rel.Prerelease {
		return nil, nil
	}
	version := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v"))
	if version == "" {
		return nil, &OpError{Code: "invalid_package", Detail: "github release has no tag"}
	}
	name, method, args, ok := githubAssetName(version, platform, arch)
	if !ok {
		return nil, nil
	}
	if !protocol.IsNewer(version, current) {
		return nil, nil
	}
	var asset *githubAsset
	for i := range rel.Assets {
		if rel.Assets[i].Name == name {
			asset = &rel.Assets[i]
			break
		}
	}
	if asset == nil {
		return nil, &OpError{Code: "invalid_package", Detail: fmt.Sprintf("release %s has no asset %s", rel.TagName, name)}
	}
	sum := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(asset.Digest), "sha256:"))
	if !protocol.ValidCheckSum(sum) {
		return nil, &OpError{Code: "invalid_package", Detail: fmt.Sprintf("asset %s has no sha256 digest", name)}
	}
	date := ""
	if t, err := time.Parse(time.RFC3339, rel.PublishedAt); err == nil {
		date = t.UTC().Format("2006-01-02")
	}
	display := strings.TrimSpace(rel.Name)
	if display == "" {
		display = "MAR " + rel.TagName
	}
	out := &UpdateRelease{
		Version:            version,
		Date:               date,
		DisplayName:        display,
		DriverGroupID:      "github-releases",
		PackageType:        PackageTypeApp,
		PackageIdentity:    sum,
		InstallationMethod: method,
		EntryFile:          name,
		CommandArgs:        args,
		FileURL:            asset.BrowserDownloadURL,
		FileSize:           asset.Size,
		CheckSum:           sum,
		SystemModel:        "*",
		SystemSku:          "*",
		BaseBoardProduct:   "*",
	}
	if err := out.Validate(); err != nil {
		return nil, &OpError{Code: "invalid_package", Detail: err.Error()}
	}
	return out, nil
}

// githubCheck asks GitHub Releases of settings.GitHubRepo for the newest app
// package newer than m.cfg.CurrentVersion. It returns (nil, nil) when the
// installation is up to date.
func (m *Manager) githubCheck(ctx context.Context, settings Settings) (*UpdateRelease, error) {
	rel, err := latestGitHubRelease(ctx, m.cfg.HTTP, settings.GitHubRepo)
	if err != nil {
		return nil, err
	}
	if rel == nil || rel.Draft || rel.Prerelease {
		return nil, nil
	}
	return releaseFromGitHub(rel, m.cfg.Platform, m.cfg.Arch, m.cfg.CurrentVersion)
}
