package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
)

// Phases of the OTA state machine.
const (
	PhaseIdle         = "idle"
	PhaseUnconfigured = "unconfigured"
	PhaseChecking     = "checking"
	PhaseUpToDate     = "up_to_date"
	PhaseAvailable    = "available"
	PhaseDownloading  = "downloading"
	PhaseReady        = "ready"
	PhaseInstalling   = "installing"
	PhaseInstalled    = "installed"
	PhaseError        = "error"
)

// Runner executes an install plan and returns the process exit code.
type Runner func(ctx context.Context, plan InstallPlan, logPath string) (int, error)

// Config configures a Manager. Only CurrentVersion and DataDir are required.
type Config struct {
	AppName        string
	CurrentVersion string
	Platform       string
	Arch           string
	// DataDir holds settings.json, state.json, downloads, staging and logs.
	DataDir string
	// Identity is the machine identity; zero means DetectIdentity().
	Identity Identity
	// Settings seeds settings.json when it does not exist yet.
	Settings Settings
	// HTTP performs API calls; nil means a 45s-timeout default client.
	HTTP *http.Client
	// DownloadHTTP fetches packages; defaults to HTTP without a total timeout.
	DownloadHTTP *http.Client
	Now          func() time.Time
	// Publish receives every snapshot after a state change.
	Publish          func(OTAStatus)
	InstallSupported bool
	// Relaunch is called once a silent installation has succeeded.
	Relaunch          func()
	Runner            Runner
	AutoCheckInterval time.Duration
	FirstCheckDelay   time.Duration
}

// PendingReport is an upgrade result that still has to reach the server.
type PendingReport struct {
	Report protocol.AppUpgradeReport `json:"report"`
	At     string                    `json:"at"`
}

// PendingInstall records the installation in progress. A silent installer
// ends the running app to replace its files, so it never returns a code to
// this process: the next start reads this record to know which version was
// being installed and records the result.
type PendingInstall struct {
	Version   string `json:"version"`
	CheckSum  string `json:"check_sum"`
	StartedAt string `json:"started_at"`
}

// ReportRecord is the last upgrade report and whether it was delivered.
type ReportRecord struct {
	At          string `json:"at"`
	Version     string `json:"version"`
	Result      bool   `json:"result"`
	Description string `json:"description"`
	Delivered   bool   `json:"delivered"`
}

// OTAStatus is the complete OTA state the UI renders.
type OTAStatus struct {
	Revision              uint64         `json:"revision"`
	AppName               string         `json:"app_name"`
	CurrentVersion        string         `json:"current_version"`
	Platform              string         `json:"platform"`
	Arch                  string         `json:"arch"`
	InstallSupported      bool           `json:"install_supported"`
	Configured            bool           `json:"configured"`
	Settings              SettingsView   `json:"settings"`
	Identity              IdentityView   `json:"identity"`
	Phase                 string         `json:"phase"`
	Release               *UpdateRelease `json:"release"`
	DownloadedBytes       int64          `json:"downloaded_bytes"`
	TotalBytes            int64          `json:"total_bytes"`
	LastCheckedAt         *string        `json:"last_checked_at"`
	ServerTimeSkewSeconds *int64         `json:"server_time_skew_seconds"`
	LastHeartbeatAt       *string        `json:"last_heartbeat_at"`
	LastReport            *ReportRecord  `json:"last_report"`
	ErrorCode             string         `json:"error_code"`
	ErrorDetail           string         `json:"error_detail"`
	UpdatedAt             string         `json:"updated_at"`
}

// persistedState is state.json.
type persistedState struct {
	Phase                 string          `json:"phase,omitempty"`
	Release               *UpdateRelease  `json:"release,omitempty"`
	DownloadedBytes       int64           `json:"downloaded_bytes,omitempty"`
	TotalBytes            int64           `json:"total_bytes,omitempty"`
	LastCheckedAt         *string         `json:"last_checked_at,omitempty"`
	ServerTimeSkewSeconds *int64          `json:"server_time_skew_seconds,omitempty"`
	LastHeartbeatAt       *string         `json:"last_heartbeat_at,omitempty"`
	PendingReport         *PendingReport  `json:"pending_report,omitempty"`
	Installing            *PendingInstall `json:"installing,omitempty"`
	LastReport            *ReportRecord   `json:"last_report,omitempty"`
	ErrorCode             string          `json:"error_code,omitempty"`
	ErrorDetail           string          `json:"error_detail,omitempty"`
}

// Manager runs the OTA state machine of one installation. Every exported
// method is safe for concurrent use.
type Manager struct {
	cfg      Config
	mu       sync.Mutex
	rev      uint64
	settings Settings
	state    persistedState
	op       chan struct{}
	wake     chan struct{}
}

// NewManager builds a manager, reading settings.json and state.json from
// cfg.DataDir when they exist.
func NewManager(cfg Config) *Manager {
	if cfg.AppName == "" {
		cfg.AppName = "MAR"
	}
	if cfg.Platform == "" {
		cfg.Platform = runtime.GOOS
	}
	if cfg.Arch == "" {
		cfg.Arch = runtime.GOARCH
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.AutoCheckInterval <= 0 {
		cfg.AutoCheckInterval = 6 * time.Hour
	}
	if cfg.FirstCheckDelay <= 0 {
		cfg.FirstCheckDelay = 15 * time.Second
	}
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{Timeout: 45 * time.Second}
	}
	if cfg.DownloadHTTP == nil {
		dl := *cfg.HTTP
		dl.Timeout = 0
		cfg.DownloadHTTP = &dl
	}
	if cfg.Identity == (Identity{}) {
		cfg.Identity = DetectIdentity()
	}
	if cfg.Settings == (Settings{}) {
		cfg.Settings = DefaultSettings()
	}
	m := &Manager{
		cfg:      cfg,
		settings: cfg.Settings.Normalized(),
		op:       make(chan struct{}, 1),
		wake:     make(chan struct{}, 1),
	}
	if cfg.DataDir != "" {
		_ = os.MkdirAll(cfg.DataDir, 0o755)
		if raw, err := os.ReadFile(m.settingsPath()); err == nil {
			var s Settings
			if json.Unmarshal(raw, &s) == nil {
				m.settings = s.Normalized()
			}
		}
		if raw, err := os.ReadFile(m.statePath()); err == nil {
			var st persistedState
			if json.Unmarshal(raw, &st) == nil {
				m.state = st
			}
		}
	}
	m.restorePhase()
	return m
}

// restorePhase makes the persisted phase agree with the files on disk.
func (m *Manager) restorePhase() {
	if !m.settings.Configured() {
		m.state.Phase = PhaseUnconfigured
		return
	}
	switch m.state.Phase {
	case PhaseChecking, PhaseDownloading:
		if m.state.Release != nil && VerifyFile(CachedPath(m.downloadDir(), *m.state.Release), m.state.Release.FileSize, m.state.Release.CheckSum) == nil {
			m.state.Phase = PhaseReady
			m.state.DownloadedBytes = m.state.Release.FileSize
		} else {
			m.state.Phase = PhaseAvailable
			m.state.DownloadedBytes = 0
		}
	case PhaseInstalling:
		intent := m.state.Installing
		m.state.Installing = nil
		if intent != nil && protocol.CompareVersions(m.cfg.CurrentVersion, intent.Version) == 0 {
			// The installer replaced this build and started it again; the
			// previous process was ended before it could record the result.
			m.state.Phase = PhaseInstalled
			m.state.ErrorCode = ""
			m.state.ErrorDetail = ""
			description := "成功"
			if m.settings.GitHub() {
				m.state.LastReport = &ReportRecord{
					At:          m.stamp(),
					Version:     intent.Version,
					Result:      true,
					Description: description,
					Delivered:   true,
				}
			} else {
				report := protocol.AppUpgradeReport{
					SystemManufacturer: m.cfg.Identity.SystemManufacturer,
					SystemModel:        m.cfg.Identity.SystemModel,
					SerialNumber:       m.serialFor(m.settings),
					AppVersion:         intent.Version,
					Result:             true,
					Description:        &description,
				}
				m.state.PendingReport = &PendingReport{Report: report, At: m.stamp()}
			}
		} else {
			// The previous run ended mid-installation without a new build.
			m.state.Phase = PhaseError
			m.state.ErrorCode = "interrupted"
			m.state.ErrorDetail = "the previous installation did not finish"
		}
		m.persistLocked()
	case PhaseReady:
		if m.state.Release != nil && VerifyFile(CachedPath(m.downloadDir(), *m.state.Release), m.state.Release.FileSize, m.state.Release.CheckSum) != nil {
			m.state.Phase = PhaseAvailable
			m.state.DownloadedBytes = 0
		}
	case PhaseAvailable:
		if m.state.Release != nil && VerifyFile(CachedPath(m.downloadDir(), *m.state.Release), m.state.Release.FileSize, m.state.Release.CheckSum) == nil {
			m.state.Phase = PhaseReady
			m.state.DownloadedBytes = m.state.Release.FileSize
		}
	case "":
		m.state.Phase = PhaseIdle
	}
}

func (m *Manager) settingsPath() string { return filepath.Join(m.cfg.DataDir, "settings.json") }
func (m *Manager) statePath() string    { return filepath.Join(m.cfg.DataDir, "state.json") }
func (m *Manager) downloadDir() string  { return filepath.Join(m.cfg.DataDir, "downloads") }

func writeJSONAtomic(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (m *Manager) persistLocked() {
	if m.cfg.DataDir == "" {
		return
	}
	_ = writeJSONAtomic(m.statePath(), m.state)
}

func copyRelease(r *UpdateRelease) *UpdateRelease {
	if r == nil {
		return nil
	}
	copied := *r
	return &copied
}

func copyRecord(r *ReportRecord) *ReportRecord {
	if r == nil {
		return nil
	}
	copied := *r
	return &copied
}

func (m *Manager) viewLocked() OTAStatus {
	s := OTAStatus{
		Revision:              m.rev,
		AppName:               m.cfg.AppName,
		CurrentVersion:        m.cfg.CurrentVersion,
		Platform:              m.cfg.Platform,
		Arch:                  m.cfg.Arch,
		InstallSupported:      m.cfg.InstallSupported,
		Configured:            m.settings.Configured(),
		Settings:              m.settings.View(),
		Identity:              m.cfg.Identity.View(),
		Phase:                 m.state.Phase,
		Release:               copyRelease(m.state.Release),
		DownloadedBytes:       m.state.DownloadedBytes,
		TotalBytes:            m.state.TotalBytes,
		LastCheckedAt:         m.state.LastCheckedAt,
		ServerTimeSkewSeconds: m.state.ServerTimeSkewSeconds,
		LastHeartbeatAt:       m.state.LastHeartbeatAt,
		LastReport:            copyRecord(m.state.LastReport),
		ErrorCode:             m.state.ErrorCode,
		ErrorDetail:           m.state.ErrorDetail,
		UpdatedAt:             m.cfg.Now().UTC().Format(time.RFC3339),
	}
	if s.Phase == "" {
		if s.Configured {
			s.Phase = PhaseIdle
		} else {
			s.Phase = PhaseUnconfigured
		}
	}
	if s.TotalBytes == 0 && s.Release != nil {
		s.TotalBytes = s.Release.FileSize
	}
	return s
}

// bumpLocked advances the revision and persists the state.
func (m *Manager) bumpLocked() OTAStatus {
	m.rev++
	m.persistLocked()
	return m.viewLocked()
}

func (m *Manager) notify(s OTAStatus) {
	if m.cfg.Publish != nil {
		m.cfg.Publish(s)
	}
}

func (m *Manager) clientFor(s Settings) *Client {
	return &Client{
		BaseURL:  s.ServerURL,
		AppID:    s.AppID,
		APIKey:   s.APIKey,
		Language: s.Language,
		Env:      s.Env,
		HTTP:     m.cfg.HTTP,
		Now:      m.cfg.Now,
	}
}

func (m *Manager) tryStart() bool {
	select {
	case m.op <- struct{}{}:
		return true
	default:
		return false
	}
}

func (m *Manager) finish() { <-m.op }

func (m *Manager) stamp() string { return m.cfg.Now().UTC().Format(time.RFC3339) }

// Status returns the current snapshot.
func (m *Manager) Status(ctx context.Context) (OTAStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.viewLocked(), nil
}

// SaveSettings applies a settings patch, persists it and returns the new
// snapshot. Changing the server, credentials or language dismisses the
// offered release so the next check runs against the new service.
func (m *Manager) SaveSettings(ctx context.Context, input json.RawMessage) (OTAStatus, error) {
	next, err := ParseSettingsPatch(input, m.settingsCopy())
	if err != nil {
		return OTAStatus{}, err
	}
	m.mu.Lock()
	if err := writeJSONAtomic(m.settingsPath(), next); err != nil {
		m.mu.Unlock()
		return OTAStatus{}, err
	}
	prev := m.settings
	m.settings = next
	if prev.ServerURL != next.ServerURL || prev.AppID != next.AppID || prev.APIKey != next.APIKey || prev.Language != next.Language || prev.Env != next.Env || prev.Source != next.Source || prev.GitHubRepo != next.GitHubRepo {
		m.state.Release = nil
		m.state.DownloadedBytes = 0
		m.state.TotalBytes = 0
		m.state.ErrorCode = ""
		m.state.ErrorDetail = ""
		m.state.LastCheckedAt = nil
		m.state.ServerTimeSkewSeconds = nil
		if next.Configured() {
			m.state.Phase = PhaseIdle
		} else {
			m.state.Phase = PhaseUnconfigured
		}
	}
	snap := m.bumpLocked()
	m.mu.Unlock()
	m.notify(snap)
	m.Wake()
	return snap, nil
}

func (m *Manager) settingsCopy() Settings {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.settings
}

// Wake asks the scheduler to reschedule its next automatic check.
func (m *Manager) Wake() {
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

// Check asks the documented system time and catalog endpoints for an update.
// Failures are reported in the snapshot (phase "error" with error_code and
// error_detail), not as a returned error.
func (m *Manager) Check(ctx context.Context) (OTAStatus, error) {
	ctx = context.WithoutCancel(ctx)
	if !m.tryStart() {
		return m.Status(ctx)
	}
	defer m.finish()
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	m.mu.Lock()
	settings := m.settings
	if m.state.Phase == PhaseInstalling {
		snap := m.viewLocked()
		m.mu.Unlock()
		return snap, nil
	}
	if !settings.Configured() {
		m.state.Phase = PhaseUnconfigured
		snap := m.bumpLocked()
		m.mu.Unlock()
		m.notify(snap)
		return snap, nil
	}
	m.state.Phase = PhaseChecking
	m.state.ErrorCode = ""
	m.state.ErrorDetail = ""
	snap := m.bumpLocked()
	m.mu.Unlock()
	m.notify(snap)

	fail := func(code, detail string) (OTAStatus, error) {
		m.mu.Lock()
		m.state.Phase = PhaseError
		m.state.ErrorCode = code
		m.state.ErrorDetail = detail
		snap := m.bumpLocked()
		m.mu.Unlock()
		m.notify(snap)
		return snap, nil
	}

	var rel *UpdateRelease
	if settings.GitHub() {
		var err error
		rel, err = m.githubCheck(ctx, settings)
		if err != nil {
			code := CodeOf(err)
			if code == "internal" {
				code = "network"
			}
			return fail(code, err.Error())
		}
	} else {
		c := m.clientFor(settings)
		if st, err := c.SystemTime(ctx); err == nil {
			skew := st.ServerTimeUnixSeconds - m.cfg.Now().Unix()
			m.mu.Lock()
			m.state.ServerTimeSkewSeconds = &skew
			m.mu.Unlock()
		}
		groups, err := c.Catalog(ctx, m.cfg.Identity.Query())
		if err != nil {
			return m.failError(err)
		}
		rel, err = SelectRelease(groups, m.cfg.Identity.Query(), m.cfg.CurrentVersion)
		if err != nil {
			return fail("invalid_package", err.Error())
		}
		_ = m.sendHeartbeat(ctx, settings)
	}

	m.mu.Lock()
	now := m.stamp()
	m.state.LastCheckedAt = &now
	m.state.ErrorCode = ""
	m.state.ErrorDetail = ""
	if rel != nil {
		m.state.Release = rel
		m.state.DownloadedBytes = 0
		m.state.TotalBytes = rel.FileSize
		m.state.Phase = PhaseAvailable
		if VerifyFile(CachedPath(m.downloadDir(), *rel), rel.FileSize, rel.CheckSum) == nil {
			m.state.Phase = PhaseReady
			m.state.DownloadedBytes = rel.FileSize
		}
	} else {
		m.state.Release = nil
		m.state.DownloadedBytes = 0
		m.state.TotalBytes = 0
		m.state.Phase = PhaseUpToDate
	}
	snap = m.bumpLocked()
	m.mu.Unlock()
	m.notify(snap)

	if rel != nil && m.settingsCopy().AutoDownload {
		go func() {
			cur, _ := m.Status(context.Background())
			if cur.Phase == PhaseAvailable {
				cur, _ = m.Download(context.Background())
			}
			m.autoInstall(context.Background(), cur)
		}()
	}
	return snap, nil
}

// autoInstall runs Install when the settings ask for a fully automatic
// upgrade and the verified package is ready.
func (m *Manager) autoInstall(ctx context.Context, snap OTAStatus) {
	settings := m.settingsCopy()
	if !settings.AutoInstall || !settings.AutoDownload || snap.Phase != PhaseReady {
		return
	}
	_, _ = m.Install(ctx)
}

// failError maps an API or transport error into snapshot fields.
func (m *Manager) failError(err error) (OTAStatus, error) {
	code := "network"
	detail := err.Error()
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		if apiErr.Code == protocol.CodeInvalidSignature || apiErr.Code == protocol.CodeInvalidAPIKey || apiErr.Code == protocol.CodeUnauthorized {
			code = "unauthorized"
		} else if apiErr.Code == protocol.CodeBadRequest {
			code = "bad_request"
		} else {
			code = "server"
		}
		detail = fmt.Sprintf("code %d: %s", apiErr.Code, apiErr.Message)
	} else if errors.Is(err, context.DeadlineExceeded) {
		code = "timeout"
	}
	m.mu.Lock()
	m.state.Phase = PhaseError
	m.state.ErrorCode = code
	m.state.ErrorDetail = detail
	snap := m.bumpLocked()
	m.mu.Unlock()
	m.notify(snap)
	return snap, nil
}

// Download fetches and verifies the offered release.
func (m *Manager) Download(ctx context.Context) (OTAStatus, error) {
	ctx = context.WithoutCancel(ctx)
	if !m.tryStart() {
		return m.Status(ctx)
	}
	defer m.finish()

	m.mu.Lock()
	rel := copyRelease(m.state.Release)
	settings := m.settings
	switch m.state.Phase {
	case PhaseInstalling, PhaseChecking:
		snap := m.viewLocked()
		m.mu.Unlock()
		return snap, nil
	case PhaseReady:
		if rel != nil && VerifyFile(CachedPath(m.downloadDir(), *rel), rel.FileSize, rel.CheckSum) == nil {
			snap := m.viewLocked()
			m.mu.Unlock()
			return snap, nil
		}
	}
	if rel == nil || !settings.Configured() {
		snap := m.viewLocked()
		m.mu.Unlock()
		return snap, nil
	}
	m.state.Phase = PhaseDownloading
	m.state.ErrorCode = ""
	m.state.ErrorDetail = ""
	m.state.DownloadedBytes = 0
	m.state.TotalBytes = rel.FileSize
	if info, err := os.Stat(CachedPath(m.downloadDir(), *rel) + ".part"); err == nil && info.Size() < rel.FileSize {
		m.state.DownloadedBytes = info.Size()
	}
	snap := m.bumpLocked()
	m.mu.Unlock()
	m.notify(snap)

	checksum := rel.CheckSum
	downloader := Downloader{
		HTTP: m.cfg.DownloadHTTP,
		Auth: m.clientFor(settings),
		Progress: func(done, total int64) {
			m.mu.Lock()
			if m.state.Phase == PhaseDownloading && m.state.Release != nil && m.state.Release.CheckSum == checksum {
				m.state.DownloadedBytes = done
				m.state.TotalBytes = total
				snap := m.bumpLocked()
				m.mu.Unlock()
				m.notify(snap)
				return
			}
			m.mu.Unlock()
		},
	}
	_, err := downloader.Fetch(ctx, *rel, m.downloadDir())
	m.mu.Lock()
	if err != nil {
		m.state.Phase = PhaseError
		m.state.ErrorCode = CodeOf(err)
		m.state.ErrorDetail = err.Error()
	} else {
		m.state.Phase = PhaseReady
		m.state.DownloadedBytes = rel.FileSize
		m.state.TotalBytes = rel.FileSize
		m.state.ErrorCode = ""
		m.state.ErrorDetail = ""
	}
	snap = m.bumpLocked()
	m.mu.Unlock()
	m.notify(snap)
	return snap, nil
}
