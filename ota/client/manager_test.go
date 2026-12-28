package client_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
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
	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
	"github.com/JenicoMadigi/MadigiRouter/ota/server"
)

const (
	key    = "test-api-key-0123456789"
	appID  = "MAR"
	device = "LENOVO 82XX"
)

type env struct {
	t      *testing.T
	dir    string
	ts     *httptest.Server
	admin  *client.Client
	fail   atomic.Bool
	mu     sync.Mutex
	plans  []client.InstallPlan
	code   int
	runErr error
	launch atomic.Int32
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{t: t, dir: t.TempDir(), code: 0}
	handler, err := server.New(server.Config{DataDir: e.dir, AppID: appID, APIKey: key, SiteURL: "https://example.com/"})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	flaky := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if e.fail.Load() && r.URL.Path == protocol.PathUpgradeApp {
			http.Error(w, "temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		handler.ServeHTTP(w, r)
	})
	e.ts = httptest.NewServer(flaky)
	t.Cleanup(e.ts.Close)
	adminTS := httptest.NewServer(handler)
	t.Cleanup(adminTS.Close)
	e.admin = &client.Client{BaseURL: adminTS.URL, AppID: appID, APIKey: key, Language: protocol.LangZhCN, Env: protocol.EnvProd}
	return e
}

type publishOpts struct {
	version, manufacturer, model, method, entryFile, commandArgs, packageType string
	body                                                                      []byte
}

func (e *env) publish(o publishOpts) {
	e.t.Helper()
	if o.body == nil {
		o.body = []byte("MAR installer " + o.version)
	}
	if o.manufacturer == "" {
		o.manufacturer = "*"
	}
	if o.model == "" {
		o.model = "*"
	}
	if o.packageType == "" {
		o.packageType = client.PackageTypeApp
	}
	filename := "mar-setup-" + o.version + "-amd64.exe"
	if strings.HasSuffix(o.entryFile, ".ps1") {
		filename = "mar-update-" + o.version + ".zip"
	}
	sum := sha256.Sum256(o.body)
	req := protocol.UploadRequest{
		SystemManufacturer: o.manufacturer,
		SystemModel:        o.model,
		SystemSku:          "*",
		BaseBoardProduct:   "*",
		DriverGroupID:      "software-components",
		DisplayName:        "MAR",
		PackageType:        o.packageType,
		DriverDate:         "2026-12-26",
		DriverVersion:      o.version,
		InstallationMethod: o.method,
		EntryFile:          o.entryFile,
	}
	if o.method == "" {
		req.InstallationMethod = "exe"
	}
	if o.commandArgs != "" {
		args := o.commandArgs
		req.CommandArgs = &args
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, err := e.admin.PublishFile(ctx, req, "APP", filename, func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(o.body)), nil
	}, int64(len(o.body)), hex.EncodeToString(sum[:])); err != nil {
		e.t.Fatalf("publish: %v", err)
	}
}

func (e *env) manager(t *testing.T, dataDir string, mutate func(*client.Config)) (*client.Manager, func() client.OTAStatus) {
	t.Helper()
	runner := func(ctx context.Context, plan client.InstallPlan, logPath string) (int, error) {
		e.mu.Lock()
		e.plans = append(e.plans, plan)
		e.mu.Unlock()
		if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err == nil {
			_ = os.WriteFile(logPath, []byte("fake installer ran\n"), 0o644)
		}
		return e.code, e.runErr
	}
	cfg := client.Config{
		AppName:           "MAR",
		CurrentVersion:    "1.0.3",
		Platform:          "windows",
		Arch:              "amd64",
		DataDir:           dataDir,
		Identity:          client.Identity{SystemManufacturer: "LENOVO", SystemModel: "82XX", SystemSku: "SKU1", BaseBoardProduct: "BOARD1", SerialNumber: "SN12345"},
		Settings:          client.DefaultSettings(),
		InstallSupported:  true,
		Runner:            runner,
		Relaunch:          func() { e.launch.Add(1) },
		AutoCheckInterval: time.Hour,
		FirstCheckDelay:   time.Hour,
	}
	if mutate != nil {
		mutate(&cfg)
	}
	m := client.NewManager(cfg)
	return m, func() client.OTAStatus {
		s, _ := m.Status(context.Background())
		return s
	}
}

func configure(t *testing.T, m *client.Manager, serverURL string, autoDownload bool) {
	t.Helper()
	patch, _ := json.Marshal(map[string]any{
		"server_url": serverURL, "app_id": appID, "api_key": key,
		"auto_check": true, "auto_download": autoDownload,
	})
	if _, err := m.SaveSettings(context.Background(), patch); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
}

func waitPhase(t *testing.T, m *client.Manager, want string, timeout time.Duration) client.OTAStatus {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var last client.OTAStatus
	for time.Now().Before(deadline) {
		last, _ = m.Status(context.Background())
		if last.Phase == want {
			return last
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("phase did not become %q in %v, last: %+v", want, timeout, last)
	return last
}

func TestSettingsMaskingAndUnconfigured(t *testing.T) {
	e := newEnv(t)
	m, status := e.manager(t, t.TempDir(), nil)
	s := status()
	if s.Phase != client.PhaseUnconfigured || s.Configured {
		t.Fatalf("fresh manager must be unconfigured: %+v", s)
	}
	configure(t, m, e.ts.URL, false)
	s = status()
	if !s.Configured || !s.Settings.APIKeySet || s.Settings.APIKeyHint != "6789" || s.Settings.ServerURL != e.ts.URL {
		t.Fatalf("settings not applied: %+v", s.Settings)
	}
	raw, _ := json.Marshal(s)
	if strings.Contains(string(raw), key) {
		t.Fatalf("snapshot leaks the API key: %s", raw)
	}
	if s.Identity.SystemManufacturer != "LENOVO" || !s.Identity.SerialNumberSet {
		t.Fatalf("identity not exposed: %+v", s.Identity)
	}
	// Invalid patches are rejected and keep the current settings.
	if _, err := m.SaveSettings(context.Background(), json.RawMessage(`{"server_url":"ftp://x"}`)); err == nil {
		t.Fatalf("invalid server url must be rejected")
	}
	if _, err := m.SaveSettings(context.Background(), json.RawMessage(`{"env":"BOGUS"}`)); err == nil {
		t.Fatalf("invalid env must be rejected")
	}
	// Clearing the API key works.
	s, err := m.SaveSettings(context.Background(), json.RawMessage(`{"clear_api_key":true}`))
	if err != nil || s.Settings.APIKeySet {
		t.Fatalf("clear_api_key failed: %+v %v", s.Settings, err)
	}
}

func TestCheckDownloadInstallAndReport(t *testing.T) {
	e := newEnv(t)
	dataDir := t.TempDir()
	m, _ := e.manager(t, dataDir, nil)
	configure(t, m, e.ts.URL, false)

	snap, err := m.Check(context.Background())
	if err != nil || snap.Phase != client.PhaseUpToDate {
		t.Fatalf("empty catalog must be up_to_date: %+v %v", snap, err)
	}
	if snap.LastCheckedAt == nil || snap.LastHeartbeatAt == nil || snap.ServerTimeSkewSeconds == nil {
		t.Fatalf("check must record time sync, last check and heartbeat: %+v", snap)
	}

	e.publish(publishOpts{version: "1.0.4", method: "exe", entryFile: "mar-setup-1.0.4-amd64.exe", commandArgs: "/S /quiet"})
	snap, err = m.Check(context.Background())
	if err != nil || snap.Phase != client.PhaseAvailable {
		t.Fatalf("expected available: %+v %v", snap, err)
	}
	if snap.Release == nil || snap.Release.Version != "1.0.4" || snap.Release.CommandArgs != "/S /quiet" || snap.Release.InstallationMethod != "exe" {
		t.Fatalf("unexpected release: %+v", snap.Release)
	}
	if snap.TotalBytes != snap.Release.FileSize || snap.DownloadedBytes != 0 {
		t.Fatalf("unexpected progress fields: %+v", snap)
	}

	snap, err = m.Download(context.Background())
	if err != nil || snap.Phase != client.PhaseReady || snap.DownloadedBytes != snap.Release.FileSize {
		t.Fatalf("download must reach ready: %+v %v", snap, err)
	}
	cached := filepath.Join(dataDir, "downloads", snap.Release.CheckSum+".pkg")
	got, err := os.ReadFile(cached)
	if err != nil || string(got) != "MAR installer 1.0.4" {
		t.Fatalf("cached package wrong: %v %q", err, got)
	}

	snap, err = m.Install(context.Background())
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	snap = waitPhase(t, m, client.PhaseInstalled, 5*time.Second)
	if snap.LastReport == nil || !snap.LastReport.Delivered || !snap.LastReport.Result || snap.LastReport.Version != "1.0.4" {
		t.Fatalf("report not delivered: %+v", snap.LastReport)
	}
	e.mu.Lock()
	plans := append([]client.InstallPlan(nil), e.plans...)
	e.mu.Unlock()
	if len(plans) != 1 || plans[0].Method != "exe" || strings.Join(plans[0].Args, "|") != "/S|/quiet" {
		t.Fatalf("unexpected install plan: %+v", plans)
	}
	if filepath.Base(plans[0].EntryFile) != "mar-setup-1.0.4-amd64.exe" || plans[0].Dir == "" {
		t.Fatalf("unexpected entry: %+v", plans[0])
	}
	entryBytes, err := os.ReadFile(plans[0].EntryFile)
	if err != nil || string(entryBytes) != "MAR installer 1.0.4" {
		t.Fatalf("entry file not extracted: %v %q", err, entryBytes)
	}
	// Relaunch happens shortly after a silent install succeeds.
	deadline := time.Now().Add(3 * time.Second)
	for e.launch.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if e.launch.Load() != 1 {
		t.Fatalf("Relaunch was called %d times", e.launch.Load())
	}
	// The server logged the upgrade/app report with an empty serialNumber
	// because ShareSerial is off.
	raw, _ := os.ReadFile(filepath.Join(e.dir, "reports.jsonl"))
	if !strings.Contains(string(raw), `"appVersion":"1.0.4"`) || !strings.Contains(string(raw), `"result":true`) || !strings.Contains(string(raw), `"serialNumber":""`) {
		t.Fatalf("server report log unexpected: %s", raw)
	}
	hb, _ := os.ReadFile(filepath.Join(e.dir, "heartbeats.jsonl"))
	if !strings.Contains(string(hb), `"appVersion":"1.0.3"`) {
		t.Fatalf("heartbeat must carry the running version: %s", hb)
	}
}

func TestInstallZipPackageWithPowershell(t *testing.T) {
	e := newEnv(t)
	m, _ := e.manager(t, t.TempDir(), nil)
	configure(t, m, e.ts.URL, false)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("tools/Install.ps1")
	_, _ = w.Write([]byte("Write-Output 'install'\n"))
	w2, _ := zw.Create("readme.txt")
	_, _ = w2.Write([]byte("readme"))
	zw.Close()
	e.publish(publishOpts{version: "2.0.0", method: "powershell", entryFile: "tools/Install.ps1", commandArgs: `-Quiet "/D=C:\Program Files\MAR"`, body: buf.Bytes()})
	if snap, _ := m.Check(context.Background()); snap.Phase != client.PhaseAvailable {
		t.Fatalf("expected available: %+v", snap)
	}
	if snap, _ := m.Download(context.Background()); snap.Phase != client.PhaseReady {
		t.Fatalf("expected ready: %+v", snap)
	}
	if _, err := m.Install(context.Background()); err != nil {
		t.Fatalf("Install: %v", err)
	}
	snap := waitPhase(t, m, client.PhaseInstalled, 5*time.Second)
	e.mu.Lock()
	plan := e.plans[len(e.plans)-1]
	e.mu.Unlock()
	if plan.Method != "powershell" || filepath.Base(plan.EntryFile) != "Install.ps1" {
		t.Fatalf("unexpected plan: %+v", plan)
	}
	if strings.Join(plan.Args, "|") != `-Quiet|/D=C:\Program Files\MAR` {
		t.Fatalf("commandArgs were not parsed like a Windows command line: %#v", plan.Args)
	}
	if !strings.HasSuffix(plan.EntryFile, filepath.Join("tools", "Install.ps1")) {
		t.Fatalf("entryFile must keep its place inside the archive: %s", plan.EntryFile)
	}
	if body, _ := os.ReadFile(plan.EntryFile); !strings.Contains(string(body), "Write-Output") {
		t.Fatalf("entry file content wrong: %q", body)
	}
	if snap.Release == nil || snap.LastReport == nil || !snap.LastReport.Delivered {
		t.Fatalf("report missing: %+v", snap)
	}
}

func TestInstallFailureReportsFalse(t *testing.T) {
	e := newEnv(t)
	m, _ := e.manager(t, t.TempDir(), nil)
	configure(t, m, e.ts.URL, false)
	e.code = 3
	e.publish(publishOpts{version: "1.0.4"})
	if snap, _ := m.Check(context.Background()); snap.Phase != client.PhaseAvailable {
		t.Fatalf("expected available: %+v", snap)
	}
	if snap, _ := m.Download(context.Background()); snap.Phase != client.PhaseReady {
		t.Fatalf("expected ready: %+v", snap)
	}
	if _, err := m.Install(context.Background()); err != nil {
		t.Fatalf("Install: %v", err)
	}
	snap := waitPhase(t, m, client.PhaseError, 5*time.Second)
	if snap.ErrorCode != "install_failed" || !strings.Contains(snap.ErrorDetail, "code 3") {
		t.Fatalf("unexpected failure: %+v", snap)
	}
	raw, _ := os.ReadFile(filepath.Join(e.dir, "reports.jsonl"))
	if !strings.Contains(string(raw), `"appVersion":"1.0.4"`) || !strings.Contains(string(raw), `"result":false`) {
		t.Fatalf("failure must be reported with result=false: %s", raw)
	}
	e.mu.Lock()
	plan := e.plans[len(e.plans)-1]
	e.mu.Unlock()
	logged, _ := os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(plan.Dir)), "logs", "install.log"))
	if !strings.Contains(string(logged), "fake installer ran") {
		t.Fatalf("install log missing: %q", logged)
	}
}

func TestRunnerErrorIsReported(t *testing.T) {
	e := newEnv(t)
	m, _ := e.manager(t, t.TempDir(), nil)
	configure(t, m, e.ts.URL, false)
	e.runErr = errors.New("boom")
	e.publish(publishOpts{version: "1.0.4"})
	m.Check(context.Background())
	m.Download(context.Background())
	m.Install(context.Background())
	snap := waitPhase(t, m, client.PhaseError, 5*time.Second)
	if snap.ErrorCode != "install_failed" || snap.ErrorDetail != "boom" {
		t.Fatalf("unexpected failure: %+v", snap)
	}
	if snap.LastReport == nil || snap.LastReport.Result || !snap.LastReport.Delivered {
		t.Fatalf("failed install must be reported: %+v", snap.LastReport)
	}
}

func TestManualAndUnsupportedInstall(t *testing.T) {
	e := newEnv(t)
	m, _ := e.manager(t, t.TempDir(), nil)
	configure(t, m, e.ts.URL, false)
	e.publish(publishOpts{version: "1.0.4", method: "manual", entryFile: "mar-setup-1.0.4-amd64.exe"})
	m.Check(context.Background())
	m.Download(context.Background())
	m.Install(context.Background())
	snap := waitPhase(t, m, client.PhaseError, 5*time.Second)
	if snap.ErrorCode != "manual" || !strings.Contains(snap.ErrorDetail, "manual installation required") {
		t.Fatalf("manual install must be explained: %+v", snap)
	}
	if e.launch.Load() != 0 {
		t.Fatalf("manual install must not relaunch")
	}
}

func TestDownloadChecksumMismatch(t *testing.T) {
	e := newEnv(t)
	m, _ := e.manager(t, t.TempDir(), nil)
	configure(t, m, e.ts.URL, false)
	e.publish(publishOpts{version: "1.0.4", body: []byte("good package")})
	snap, _ := m.Check(context.Background())
	if snap.Phase != client.PhaseAvailable {
		t.Fatalf("expected available: %+v", snap)
	}
	// Corrupt the stored file after publishing: the client must refuse it.
	matches, _ := filepath.Glob(filepath.Join(e.dir, "uploads", "app", "*", "*", "mar-setup-1.0.4-amd64.exe"))
	if len(matches) != 1 {
		t.Fatalf("uploaded file not found: %v", matches)
	}
	if err := os.WriteFile(matches[0], []byte("evil package"), 0o644); err != nil {
		t.Fatalf("tamper: %v", err)
	}
	snap, _ = m.Download(context.Background())
	if snap.Phase != client.PhaseError || snap.ErrorCode != "size" && snap.ErrorCode != "checksum" {
		t.Fatalf("tampered package must fail verification: %+v", snap)
	}
	if snap.ErrorDetail == "" {
		t.Fatalf("verification failure needs a detail")
	}
}

func TestAuthFailureIsReportedInSnapshot(t *testing.T) {
	e := newEnv(t)
	m, _ := e.manager(t, t.TempDir(), nil)
	patch, _ := json.Marshal(map[string]any{"server_url": e.ts.URL, "app_id": appID, "api_key": "wrong-key", "auto_download": false})
	if _, err := m.SaveSettings(context.Background(), patch); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}
	snap, err := m.Check(context.Background())
	if err != nil {
		t.Fatalf("Check must encode failures in the snapshot: %v", err)
	}
	if snap.Phase != client.PhaseError || snap.ErrorCode != "unauthorized" || !strings.Contains(snap.ErrorDetail, "4012") {
		t.Fatalf("unexpected auth failure: %+v", snap)
	}
	// Fixing the key dismisses the failure and the next check succeeds.
	configure(t, m, e.ts.URL, false)
	snap, _ = m.Check(context.Background())
	if snap.Phase != client.PhaseUpToDate {
		t.Fatalf("expected up_to_date after fixing credentials: %+v", snap)
	}
}

func TestPersistenceRestoresReadyState(t *testing.T) {
	e := newEnv(t)
	dataDir := t.TempDir()
	m, _ := e.manager(t, dataDir, nil)
	configure(t, m, e.ts.URL, false)
	e.publish(publishOpts{version: "1.0.4"})
	m.Check(context.Background())
	m.Download(context.Background())

	// A new manager on the same data directory restores settings and phase.
	m2, status2 := e.manager(t, dataDir, nil)
	s := status2()
	if s.Phase != client.PhaseReady || !s.Configured || s.Release == nil || s.Release.Version != "1.0.4" {
		t.Fatalf("state not restored: %+v", s)
	}
	if s.Settings.ServerURL != e.ts.URL || !s.Settings.APIKeySet {
		t.Fatalf("settings not restored: %+v", s.Settings)
	}
	if snap, _ := m2.Download(context.Background()); snap.Phase != client.PhaseReady || snap.DownloadedBytes != snap.TotalBytes {
		t.Fatalf("verified cache must stay ready: %+v", snap)
	}
	// Removing the cached file downgrades ready to available on restore.
	if err := os.RemoveAll(filepath.Join(dataDir, "downloads")); err != nil {
		t.Fatalf("remove cache: %v", err)
	}
	_, status3 := e.manager(t, dataDir, nil)
	if s := status3(); s.Phase != client.PhaseAvailable {
		t.Fatalf("missing cache must downgrade ready to available: %+v", s)
	}
}

func TestSchedulerAutoCheckAndDownload(t *testing.T) {
	e := newEnv(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m, _ := e.manager(t, t.TempDir(), func(cfg *client.Config) {
		cfg.FirstCheckDelay = 20 * time.Millisecond
	})
	configure(t, m, e.ts.URL, true)
	e.publish(publishOpts{version: "1.0.4"})
	done := make(chan struct{})
	go func() {
		m.Run(ctx)
		close(done)
	}()
	waitPhase(t, m, client.PhaseReady, 5*time.Second)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("Run did not return after cancel")
	}
}

func TestPendingReportRetriedByReport(t *testing.T) {
	e := newEnv(t)
	dataDir := t.TempDir()
	m, _ := e.manager(t, dataDir, nil)
	configure(t, m, e.ts.URL, false)
	e.publish(publishOpts{version: "1.0.4"})
	m.Check(context.Background())
	m.Download(context.Background())
	e.fail.Store(true)
	m.Install(context.Background())
	snap := waitPhase(t, m, client.PhaseInstalled, 5*time.Second)
	if snap.LastReport == nil || snap.LastReport.Delivered || !snap.LastReport.Result {
		t.Fatalf("report must stay queued while the server fails: %+v", snap.LastReport)
	}
	// state.json keeps the pending report.
	rawState, _ := os.ReadFile(filepath.Join(dataDir, "state.json"))
	if !strings.Contains(string(rawState), "pending_report") {
		t.Fatalf("pending report not persisted: %s", rawState)
	}
	e.fail.Store(false)
	snap, err := m.Report(context.Background())
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	if snap.LastReport == nil || !snap.LastReport.Delivered {
		t.Fatalf("report must be delivered on retry: %+v", snap.LastReport)
	}
	rawState, _ = os.ReadFile(filepath.Join(dataDir, "state.json"))
	if strings.Contains(string(rawState), "pending_report") {
		t.Fatalf("pending report must be cleared after delivery: %s", rawState)
	}
}

func TestPrepareInstallSafetyAndArgs(t *testing.T) {
	if got := client.SplitArgs(`/S /quiet`); len(got) != 2 || got[0] != "/S" {
		t.Fatalf("SplitArgs simple: %#v", got)
	}
	if got := client.SplitArgs(`/D="C:\Program Files\MAR" -x`); len(got) != 2 || got[0] != `/D=C:\Program Files\MAR` || got[1] != "-x" {
		t.Fatalf("SplitArgs quoted: %#v", got)
	}
	// A zip archive with an entry escaping the staging directory is refused.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("../evil.txt")
	_, _ = w.Write([]byte("evil"))
	zw.Close()
	dir := t.TempDir()
	pkgPath := filepath.Join(dir, "pkg.zip")
	if err := os.WriteFile(pkgPath, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(buf.Bytes())
	rel := client.UpdateRelease{Version: "1.0.4", PackageType: "app", CheckSum: hex.EncodeToString(sum[:]), FileSize: int64(buf.Len()), InstallationMethod: "powershell", EntryFile: "evil.txt", FileURL: "https://x/pkg.zip", PackageIdentity: strings.Repeat("a", 64)}
	staging := filepath.Join(dir, "staging")
	if _, err := client.PrepareInstall(pkgPath, rel, staging); err == nil || client.CodeOf(err) != "prepare" {
		t.Fatalf("zip slip must be rejected at prepare time: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "evil.txt")); !os.IsNotExist(err) {
		t.Fatalf("zip slip wrote outside the staging directory")
	}
	// A plain installer package uses the file itself when entryFile is empty.
	plain := []byte("MZ fake installer")
	pkg2 := filepath.Join(dir, "mar-setup-1.0.4-amd64.exe")
	if err := os.WriteFile(pkg2, plain, 0o644); err != nil {
		t.Fatal(err)
	}
	sum2 := sha256.Sum256(plain)
	rel2 := client.UpdateRelease{Version: "1.0.4", PackageType: "app", CheckSum: hex.EncodeToString(sum2[:]), FileSize: int64(len(plain)), InstallationMethod: "exe", FileURL: "https://x/mar-setup-1.0.4-amd64.exe", PackageIdentity: strings.Repeat("a", 64)}
	plan, err := client.PrepareInstall(pkg2, rel2, filepath.Join(dir, "staging2"))
	if err != nil {
		t.Fatalf("PrepareInstall: %v", err)
	}
	if filepath.Base(plan.EntryFile) != "mar-setup-1.0.4-amd64.exe" || plan.Manual {
		t.Fatalf("unexpected plan: %+v", plan)
	}
	if got, _ := os.ReadFile(plan.EntryFile); !bytes.Equal(got, plain) {
		t.Fatalf("entry copy differs")
	}
	// A missing entryFile inside an archive is a clear prepare error.
	rel.EntryFile = "missing.ps1"
	if _, err := client.PrepareInstall(pkgPath, rel, staging); client.CodeOf(err) != "prepare" {
		t.Fatalf("missing entryFile: %v", err)
	}
}

// TestServiceBehindPathPrefixProxy covers a deployment where the OTA service
// sits behind a reverse proxy under a path prefix (for example
// https://host/MRA/ota/index.php/manager-app-service/...): signatures cover
// the documented endpoint path only, so presigned uploads, checks, downloads
// and reports must all keep working through the prefix.
func TestServiceBehindPathPrefixProxy(t *testing.T) {
	const prefix = "/MRA/ota/index.php"
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	base := "http://" + ln.Addr().String() + prefix
	handler, err := server.New(server.Config{DataDir: t.TempDir(), AppID: appID, APIKey: key, PublicURL: base})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	proxy := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, prefix+"/") {
			http.NotFound(w, r)
			return
		}
		next := r.Clone(r.Context())
		next.URL.Path = strings.TrimPrefix(r.URL.Path, prefix)
		next.URL.RawPath = ""
		handler.ServeHTTP(w, next)
	})
	ts := &httptest.Server{Listener: ln, Config: &http.Server{Handler: proxy}}
	ts.Start()
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	body := []byte("MAR installer behind proxy")
	sum := sha256.Sum256(body)
	admin := &client.Client{BaseURL: base, AppID: appID, APIKey: key, Language: protocol.LangZhCN, Env: protocol.EnvProd}
	req := protocol.UploadRequest{
		SystemManufacturer: "*", SystemModel: "*", SystemSku: "*", BaseBoardProduct: "*",
		DriverGroupID: "software-components", DisplayName: "MAR", PackageType: client.PackageTypeApp,
		DriverDate: "2026-12-26", DriverVersion: "1.0.4", InstallationMethod: "exe", EntryFile: "mar-setup-1.0.4-amd64.exe",
	}
	if _, err := admin.PublishFile(ctx, req, "APP", "mar-setup-1.0.4-amd64.exe", func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(body)), nil
	}, int64(len(body)), hex.EncodeToString(sum[:])); err != nil {
		t.Fatalf("publish through prefix: %v", err)
	}

	m := client.NewManager(client.Config{
		AppName: "MAR", CurrentVersion: "1.0.3", Platform: "windows", Arch: "amd64",
		DataDir:  t.TempDir(),
		Identity: client.Identity{SystemManufacturer: "LENOVO", SystemModel: "82XX"},
		Settings: client.DefaultSettings(), InstallSupported: true,
		Runner:            func(context.Context, client.InstallPlan, string) (int, error) { return 0, nil },
		FirstCheckDelay:   time.Hour,
		AutoCheckInterval: time.Hour,
	})
	configure(t, m, base, false)
	snap, err := m.Check(ctx)
	if err != nil || snap.Phase != client.PhaseAvailable || snap.Release == nil {
		t.Fatalf("check through prefix: %+v %v", snap, err)
	}
	wantURL := base + "/manager-app-service/agent/oss/download/"
	if !strings.HasPrefix(snap.Release.FileURL, wantURL) {
		t.Fatalf("fileUrl %q must stay on the proxied base %q", snap.Release.FileURL, wantURL)
	}
	if snap, _ = m.Download(ctx); snap.Phase != client.PhaseReady {
		t.Fatalf("download through prefix: %+v", snap)
	}
	if _, err := m.Install(ctx); err != nil {
		t.Fatalf("install: %v", err)
	}
	snap = waitPhase(t, m, client.PhaseInstalled, 5*time.Second)
	if snap.LastReport == nil || !snap.LastReport.Delivered {
		t.Fatalf("report through prefix: %+v", snap.LastReport)
	}
}
