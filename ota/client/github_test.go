package client_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JenicoMadigi/MadigiRouter/ota/client"
)

const ghRepo = "JenicoMadigi/MadigiRouter"

// fakeGitHub serves the two GitHub endpoints the OTA client reads:
// GET /repos/<repo>/releases/latest (JSON) and the browser_download_url of
// each asset.
type fakeGitHub struct {
	t      *testing.T
	mx     sync.Mutex
	server *httptest.Server
	rel    map[string]any
	status int
	assets map[string][]byte
	paths  []string
}

func newFakeGitHub(t *testing.T) *fakeGitHub {
	t.Helper()
	g := &fakeGitHub{t: t, assets: map[string][]byte{}}
	g.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		g.mx.Lock()
		g.paths = append(g.paths, r.URL.Path)
		status := g.status
		rel := g.rel
		body, isAsset := g.assets[r.URL.Path]
		g.mx.Unlock()
		if isAsset {
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(body)
			return
		}
		if r.URL.Path != "/repos/"+ghRepo+"/releases/latest" {
			http.NotFound(w, r)
			return
		}
		if status != 0 {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"message":"boom"}`))
			return
		}
		if rel == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(rel)
	}))
	t.Cleanup(g.server.Close)
	old := client.GitHubAPIBase
	client.GitHubAPIBase = g.server.URL
	t.Cleanup(func() { client.GitHubAPIBase = old })
	return g
}

// publish sets the latest release to tag v<version> with one Windows
// installer asset named mar-setup-<version>-amd64.exe carrying payload.
func (g *fakeGitHub) publish(version, tag string, prerelease bool, payload []byte, mutate func(asset map[string]any, rel map[string]any)) {
	g.t.Helper()
	if tag == "" {
		tag = "v" + version
	}
	name := "mar-setup-" + version + "-amd64.exe"
	sum := sha256.Sum256(payload)
	assetURL := g.server.URL + "/dl/" + tag + "/" + name
	asset := map[string]any{
		"name":                 name,
		"size":                 len(payload),
		"digest":               "sha256:" + hex.EncodeToString(sum[:]),
		"browser_download_url": assetURL,
	}
	rel := map[string]any{
		"tag_name":     tag,
		"name":         "MAR " + tag,
		"html_url":     "https://github.com/" + ghRepo + "/releases/tag/" + tag,
		"draft":        false,
		"prerelease":   prerelease,
		"published_at": "2026-12-30T09:00:00Z",
		"assets":       []any{asset},
	}
	if mutate != nil {
		mutate(asset, rel)
	}
	g.mx.Lock()
	g.rel = rel
	g.status = 0
	g.assets["/dl/"+tag+"/"+name] = payload
	g.mx.Unlock()
}

func (g *fakeGitHub) setStatus(code int) {
	g.mx.Lock()
	g.status = code
	g.mx.Unlock()
}

func (g *fakeGitHub) requests() []string {
	g.mx.Lock()
	defer g.mx.Unlock()
	return append([]string(nil), g.paths...)
}

func gitHubSettings(repo string) client.Settings {
	s := client.DefaultSettings()
	s.Source = client.SourceGitHub
	s.GitHubRepo = repo
	s.AutoInstall = true
	return s
}

// gitHubSettingsManual is the GitHub source with the automatic download
// switched off, for tests that only exercise Check.
func gitHubSettingsManual(repo string) client.Settings {
	s := gitHubSettings(repo)
	s.AutoDownload = false
	s.AutoInstall = false
	return s
}

// TestGitHubAutoUpgradeLoop is the closed loop of the GitHub channel: the
// scheduler checks GitHub Releases, downloads and verifies the installer
// against the asset digest, runs it silently, records the result and
// relaunches the app — all without any user action.
func TestGitHubAutoUpgradeLoop(t *testing.T) {
	gh := newFakeGitHub(t)
	payload := []byte("MAR installer 1.0.4 from GitHub Releases")
	gh.publish("1.0.4", "", false, payload, nil)

	dataDir := t.TempDir()
	var launch atomic.Int32
	var mx sync.Mutex
	var plans []client.InstallPlan
	runner := func(ctx context.Context, plan client.InstallPlan, logPath string) (int, error) {
		mx.Lock()
		plans = append(plans, plan)
		mx.Unlock()
		if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err == nil {
			_ = os.WriteFile(logPath, []byte("fake installer ran\n"), 0o644)
		}
		return 0, nil
	}
	m := client.NewManager(client.Config{
		AppName:           "MAR",
		CurrentVersion:    "1.0.3",
		Platform:          "windows",
		Arch:              "amd64",
		DataDir:           dataDir,
		Settings:          gitHubSettings(ghRepo),
		InstallSupported:  true,
		Runner:            runner,
		Relaunch:          func() { launch.Add(1) },
		AutoCheckInterval: time.Hour,
		FirstCheckDelay:   20 * time.Millisecond,
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		m.Run(ctx)
		close(done)
	}()

	snap := waitPhase(t, m, client.PhaseInstalled, 10*time.Second)
	if snap.Release == nil {
		t.Fatalf("installed snapshot has no release: %+v", snap)
	}
	sum := sha256.Sum256(payload)
	wantSum := hex.EncodeToString(sum[:])
	rel := snap.Release
	if rel.Version != "1.0.4" || rel.CheckSum != wantSum || rel.FileSize != int64(len(payload)) ||
		rel.InstallationMethod != "exe" || rel.EntryFile != "mar-setup-1.0.4-amd64.exe" || rel.CommandArgs != "/UPDATE /R" {
		t.Fatalf("unexpected release: %+v", rel)
	}
	if snap.LastReport == nil || !snap.LastReport.Delivered || !snap.LastReport.Result || snap.LastReport.Version != "1.0.4" {
		t.Fatalf("upgrade result not recorded: %+v", snap.LastReport)
	}
	if snap.LastHeartbeatAt != nil || snap.ServerTimeSkewSeconds != nil {
		t.Fatalf("github source must not call the documented OTA service: %+v", snap)
	}
	mx.Lock()
	gotPlans := append([]client.InstallPlan(nil), plans...)
	mx.Unlock()
	if len(gotPlans) != 1 || gotPlans[0].Method != "exe" || strings.Join(gotPlans[0].Args, "|") != "/UPDATE|/R" {
		t.Fatalf("unexpected install plans: %+v", gotPlans)
	}
	if filepath.Base(gotPlans[0].EntryFile) != "mar-setup-1.0.4-amd64.exe" {
		t.Fatalf("unexpected entry: %+v", gotPlans[0])
	}
	if raw, err := os.ReadFile(gotPlans[0].EntryFile); err != nil || string(raw) != string(payload) {
		t.Fatalf("verified installer not staged: %v %q", err, raw)
	}
	deadline := time.Now().Add(3 * time.Second)
	for launch.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if launch.Load() != 1 {
		t.Fatalf("Relaunch was called %d times", launch.Load())
	}
	state, _ := os.ReadFile(filepath.Join(dataDir, "state.json"))
	if strings.Contains(string(state), "pending_report") {
		t.Fatalf("github mode must not queue a server report: %s", state)
	}
	if !strings.Contains(string(state), `"last_report"`) || !strings.Contains(string(state), `"version": "1.0.4"`) {
		t.Fatalf("last report not persisted: %s", state)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("Run did not return after cancel")
	}
	reqs := gh.requests()
	joined := strings.Join(reqs, " ")
	if !strings.Contains(joined, "/repos/"+ghRepo+"/releases/latest") || !strings.Contains(joined, "/dl/v1.0.4/mar-setup-1.0.4-amd64.exe") {
		t.Fatalf("unexpected GitHub requests: %v", reqs)
	}
}

func TestGitHubCheckUpToDate(t *testing.T) {
	gh := newFakeGitHub(t)
	e := newEnv(t)
	// No release published yet (HTTP 404) is up to date.
	m, _ := e.manager(t, t.TempDir(), func(cfg *client.Config) {
		cfg.CurrentVersion = "1.0.4"
		cfg.Settings = gitHubSettingsManual(ghRepo)
	})
	if snap, _ := m.Check(context.Background()); snap.Phase != client.PhaseUpToDate || snap.Release != nil {
		t.Fatalf("repository without a release must be up to date: %+v", snap)
	}
	// Same version is up to date.
	gh.publish("1.0.4", "", false, []byte("installer 1.0.4"), nil)
	if snap, _ := m.Check(context.Background()); snap.Phase != client.PhaseUpToDate {
		t.Fatalf("same version must be up to date: %+v", snap)
	}
	// A release candidate is never offered.
	gh.publish("1.0.5-rc1", "", true, []byte("rc"), nil)
	if snap, _ := m.Check(context.Background()); snap.Phase != client.PhaseUpToDate {
		t.Fatalf("prerelease must not be offered: %+v", snap)
	}
	// A newer stable release is offered with its digest as checksum.
	payload := []byte("installer 1.0.5")
	gh.publish("1.0.5", "v1.0.5", false, payload, nil)
	snap, _ := m.Check(context.Background())
	if snap.Phase != client.PhaseAvailable || snap.Release == nil || snap.Release.Version != "1.0.5" {
		t.Fatalf("newer release must be offered: %+v", snap)
	}
	sum := sha256.Sum256(payload)
	if snap.Release.CheckSum != hex.EncodeToString(sum[:]) {
		t.Fatalf("release checksum must be the asset digest: %+v", snap.Release)
	}
	// A stale tag v1.0.4 with a newer-looking name is still older than 1.0.5.
	m2, _ := e.manager(t, t.TempDir(), func(cfg *client.Config) {
		cfg.CurrentVersion = "1.0.5"
		cfg.Settings = gitHubSettingsManual(ghRepo)
	})
	if snap, _ := m2.Check(context.Background()); snap.Phase != client.PhaseUpToDate {
		t.Fatalf("installed version must be up to date: %+v", snap)
	}
}

func TestGitHubCheckErrors(t *testing.T) {
	gh := newFakeGitHub(t)
	e := newEnv(t)
	newManager := func() *client.Manager {
		m, _ := e.manager(t, t.TempDir(), func(cfg *client.Config) {
			cfg.CurrentVersion = "1.0.3"
			cfg.Settings = gitHubSettingsManual(ghRepo)
		})
		return m
	}

	// The release has no installer asset.
	gh.publish("1.0.4", "", false, []byte("x"), func(asset, rel map[string]any) {
		asset["name"] = "something-else.zip"
	})
	if snap, _ := newManager().Check(context.Background()); snap.Phase != client.PhaseError || snap.ErrorCode != "invalid_package" {
		t.Fatalf("missing asset must be invalid_package: %+v", snap)
	}
	// The asset has no sha256 digest.
	gh.publish("1.0.4", "", false, []byte("x"), func(asset, rel map[string]any) {
		asset["digest"] = ""
	})
	if snap, _ := newManager().Check(context.Background()); snap.Phase != client.PhaseError || snap.ErrorCode != "invalid_package" {
		t.Fatalf("missing digest must be invalid_package: %+v", snap)
	}
	// GitHub answers with an error.
	gh.setStatus(http.StatusInternalServerError)
	if snap, _ := newManager().Check(context.Background()); snap.Phase != client.PhaseError || snap.ErrorCode != "server" {
		t.Fatalf("github failure must be reported: %+v", snap)
	}
	// GitHub is unreachable.
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	old := client.GitHubAPIBase
	client.GitHubAPIBase = closed.URL
	t.Cleanup(func() { client.GitHubAPIBase = old })
	if snap, _ := newManager().Check(context.Background()); snap.Phase != client.PhaseError || snap.ErrorCode != "network" {
		t.Fatalf("unreachable GitHub must be a network error: %+v", snap)
	}
	client.GitHubAPIBase = gh.server.URL
}

func TestGitHubSettingsAndPatch(t *testing.T) {
	s := gitHubSettings(ghRepo)
	if !s.GitHub() || !s.Configured() {
		t.Fatalf("github settings must be configured: %+v", s)
	}
	if (client.Settings{Source: "carrier-pigeon"}).Normalized().Validate() == nil {
		t.Fatalf("unknown source must be rejected")
	}
	bad := client.Settings{Source: client.SourceGitHub, GitHubRepo: "not a repo"}
	if bad.Normalized().Validate() == nil {
		t.Fatalf("invalid github repo must be rejected")
	}
	empty := client.Settings{Source: client.SourceGitHub, GitHubRepo: "  "}.Normalized()
	if empty.Configured() {
		t.Fatalf("github source without a repo is not configured: %+v", empty)
	}
	cur := client.DefaultSettings()
	if cur.Source != client.SourceServer || cur.GitHub() || cur.Configured() {
		t.Fatalf("defaults must stay on the documented service: %+v", cur)
	}
	next, err := client.ParseSettingsPatch(json.RawMessage(`{"source":"github","github_repo":" owner/repo ","auto_install":true}`), cur)
	if err != nil || next.Source != client.SourceGitHub || next.GitHubRepo != "owner/repo" || !next.AutoInstall || !next.Configured() {
		t.Fatalf("patch not applied: %+v %v", next, err)
	}
	if _, err := client.ParseSettingsPatch(json.RawMessage(`{"github_repo":"bad repo!"}`), next); err == nil {
		t.Fatalf("invalid github repo patch must be rejected")
	}
	if _, err := client.ParseSettingsPatch(json.RawMessage(`{"source":"ftp"}`), next); err == nil {
		t.Fatalf("unknown source patch must be rejected")
	}
	view := next.View()
	if view.Source != client.SourceGitHub || view.GitHubRepo != "owner/repo" || !view.AutoInstall {
		t.Fatalf("view misses the github fields: %+v", view)
	}
}

// TestRestoreAfterInstallerRelaunch covers the real silent upgrade path: the
// installer ends the running app while it is in phase "installing", then
// starts the new build. The next start must recognise the installed version
// from the persisted install intent, record the successful result instead of
// an "interrupted" error, and only report "interrupted" when the version did
// not change.
func TestRestoreAfterInstallerRelaunch(t *testing.T) {
	gh := newFakeGitHub(t)
	_ = gh
	e := newEnv(t)
	payload := []byte("MAR installer 1.0.4")
	sum := sha256.Sum256(payload)
	checksum := hex.EncodeToString(sum[:])
	dataDir := t.TempDir()
	writeState := func() {
		st := map[string]any{
			"phase": "installing",
			"installing": map[string]any{
				"version":    "1.0.4",
				"check_sum":  checksum,
				"started_at": "2027-01-02T00:00:00Z",
			},
			"release": map[string]any{
				"version":             "1.0.4",
				"package_type":        "app",
				"package_identity":    checksum,
				"check_sum":           checksum,
				"file_size":           len(payload),
				"file_url":            "https://github.com/" + ghRepo + "/releases/download/v1.0.4/mar-setup-1.0.4-amd64.exe",
				"entry_file":          "mar-setup-1.0.4-amd64.exe",
				"installation_method": "exe",
				"command_args":        "/UPDATE /R",
			},
		}
		raw, _ := json.Marshal(st)
		if err := os.WriteFile(filepath.Join(dataDir, "state.json"), raw, 0o644); err != nil {
			t.Fatalf("write state: %v", err)
		}
	}

	// The installer started 1.0.4 and the new build is what runs now.
	writeState()
	restarted, _ := e.manager(t, dataDir, func(cfg *client.Config) {
		cfg.CurrentVersion = "1.0.4"
		cfg.Settings = gitHubSettingsManual(ghRepo)
	})
	snap, _ := restarted.Status(context.Background())
	if snap.Phase != client.PhaseInstalled {
		t.Fatalf("relaunched build must restore as installed: %+v", snap)
	}
	if snap.LastReport == nil || !snap.LastReport.Result || !snap.LastReport.Delivered || snap.LastReport.Version != "1.0.4" {
		t.Fatalf("relaunch must record the successful upgrade: %+v", snap.LastReport)
	}
	if snap.ErrorCode != "" || snap.LastReport.Description != "成功" {
		t.Fatalf("relaunch must not leave an interrupted error: %+v", snap)
	}
	rawState, _ := os.ReadFile(filepath.Join(dataDir, "state.json"))
	if strings.Contains(string(rawState), `"installing"`) || strings.Contains(string(rawState), "pending_report") {
		t.Fatalf("install intent must be consumed after the relaunch: %s", rawState)
	}
	if !strings.Contains(string(rawState), `"last_report"`) || !strings.Contains(string(rawState), `"phase": "installed"`) {
		t.Fatalf("restored result not persisted: %s", rawState)
	}

	// Same records but the old version still runs: the install was interrupted.
	writeState()
	stuck, _ := e.manager(t, dataDir, func(cfg *client.Config) {
		cfg.CurrentVersion = "1.0.3"
		cfg.Settings = gitHubSettingsManual(ghRepo)
	})
	snap, _ = stuck.Status(context.Background())
	if snap.Phase != client.PhaseError || snap.ErrorCode != "interrupted" {
		t.Fatalf("unchanged version after installing must be interrupted: %+v", snap)
	}
	if snap.LastReport != nil {
		t.Fatalf("interrupted install must not report success: %+v", snap.LastReport)
	}
}
