package client

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
)

// Install starts installing the verified release in the background and
// returns the snapshot (phase "installing"); completion arrives through
// Publish.
func (m *Manager) Install(ctx context.Context) (OTAStatus, error) {
	if !m.tryStart() {
		return m.Status(ctx)
	}
	m.mu.Lock()
	rel := copyRelease(m.state.Release)
	settings := m.settings
	if rel == nil || m.state.Phase != PhaseReady {
		snap := m.viewLocked()
		m.mu.Unlock()
		m.finish()
		return snap, nil
	}
	if !m.cfg.InstallSupported {
		m.state.Phase = PhaseError
		m.state.ErrorCode = "unsupported"
		m.state.ErrorDetail = "installation is not supported on this platform"
		snap := m.bumpLocked()
		m.mu.Unlock()
		m.finish()
		m.notify(snap)
		return snap, nil
	}
	m.state.Phase = PhaseInstalling
	m.state.ErrorCode = ""
	m.state.ErrorDetail = ""
	m.state.Installing = &PendingInstall{Version: rel.Version, CheckSum: rel.CheckSum, StartedAt: m.stamp()}
	snap := m.bumpLocked()
	m.mu.Unlock()
	m.notify(snap)
	go func() {
		defer m.finish()
		m.installRun(context.Background(), *rel, settings)
	}()
	return snap, nil
}

// failInstall records an installation failure.
func (m *Manager) failInstall(code, detail string) {
	m.mu.Lock()
	m.state.Phase = PhaseError
	m.state.ErrorCode = code
	m.state.ErrorDetail = detail
	m.state.Installing = nil
	snap := m.bumpLocked()
	m.mu.Unlock()
	m.notify(snap)
}

// installRun verifies the cached package, prepares it, runs the documented
// installation method and reports the result through upgrade/app.
func (m *Manager) installRun(ctx context.Context, rel UpdateRelease, settings Settings) {
	pkgPath := CachedPath(m.downloadDir(), rel)
	if err := VerifyFile(pkgPath, rel.FileSize, rel.CheckSum); err != nil {
		m.failInstall("checksum", err.Error())
		m.report(ctx, rel, settings, false, "package verification failed: "+err.Error())
		return
	}
	staging := filepath.Join(m.cfg.DataDir, "staging", rel.CheckSum)
	plan, err := PrepareInstall(pkgPath, rel, staging)
	if err != nil {
		code := CodeOf(err)
		m.failInstall(code, err.Error())
		m.report(ctx, rel, settings, false, err.Error())
		return
	}
	if plan.Manual {
		m.failInstall("manual", "manual installation required: "+plan.EntryFile)
		return
	}
	runner := m.cfg.Runner
	if runner == nil {
		runner = PlatformRun
	}
	logPath := filepath.Join(m.cfg.DataDir, "logs", "install.log")
	code, runErr := runner(ctx, plan, logPath)
	success := runErr == nil && (code == 0 || code == 3010)
	if success {
		description := "成功"
		m.mu.Lock()
		m.state.Phase = PhaseInstalled
		m.state.ErrorCode = ""
		m.state.ErrorDetail = ""
		m.state.Installing = nil
		snap := m.bumpLocked()
		m.mu.Unlock()
		m.notify(snap)
		m.report(ctx, rel, settings, true, description)
		if m.cfg.Relaunch != nil {
			relaunch := m.cfg.Relaunch
			time.AfterFunc(800*time.Millisecond, relaunch)
		}
		return
	}
	detail := ""
	failCode := "install_failed"
	if runErr != nil {
		detail = runErr.Error()
		if errors.Is(runErr, ErrManualInstall) {
			failCode = "manual"
		} else if c := CodeOf(runErr); c != "internal" {
			failCode = c
		}
	} else {
		detail = fmt.Sprintf("installer exited with code %d", code)
	}
	m.failInstall(failCode, detail)
	if len(detail) > 200 {
		detail = detail[:200]
	}
	m.report(ctx, rel, settings, false, detail)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// serialFor returns the serial number only when the user allows sharing it.
func (m *Manager) serialFor(settings Settings) string {
	if !settings.ShareSerial {
		return ""
	}
	return m.cfg.Identity.SerialNumber
}

// report queues an upgrade/app report, persists it and tries to deliver it.
func (m *Manager) report(ctx context.Context, rel UpdateRelease, settings Settings, result bool, description string) {
	if settings.GitHub() {
		// GitHub Releases has no report endpoint: the result is kept in the
		// local state so the OTA panel can show it.
		m.mu.Lock()
		m.state.LastReport = &ReportRecord{
			At:          m.stamp(),
			Version:     rel.Version,
			Result:      result,
			Description: description,
			Delivered:   true,
		}
		snap := m.bumpLocked()
		m.mu.Unlock()
		m.notify(snap)
		return
	}
	report := protocol.AppUpgradeReport{
		SystemManufacturer: m.cfg.Identity.SystemManufacturer,
		SystemModel:        m.cfg.Identity.SystemModel,
		SerialNumber:       m.serialFor(settings),
		AppVersion:         rel.Version,
		Result:             result,
		Description:        &description,
	}
	m.mu.Lock()
	m.state.PendingReport = &PendingReport{Report: report, At: m.stamp()}
	snap := m.bumpLocked()
	m.mu.Unlock()
	m.notify(snap)
	m.deliverPending(ctx)
}

// deliverPending sends the queued upgrade/app report. A report that cannot
// be delivered stays queued and is retried at the next start, check or
// explicit Report call.
func (m *Manager) deliverPending(ctx context.Context) {
	m.mu.Lock()
	p := m.state.PendingReport
	settings := m.settings
	m.mu.Unlock()
	if p == nil || !settings.Configured() || settings.GitHub() {
		return
	}
	sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
	defer cancel()
	err := m.clientFor(settings).ReportAppUpgrade(sendCtx, p.Report)
	m.mu.Lock()
	if m.state.PendingReport != nil && m.state.PendingReport.At == p.At {
		if err == nil {
			m.state.PendingReport = nil
		}
		m.state.LastReport = &ReportRecord{
			At:          m.stamp(),
			Version:     p.Report.AppVersion,
			Result:      p.Report.Result,
			Description: deref(p.Report.Description),
			Delivered:   err == nil,
		}
	}
	snap := m.bumpLocked()
	m.mu.Unlock()
	m.notify(snap)
}

// Report retries delivery of a queued upgrade result now.
func (m *Manager) Report(ctx context.Context) (OTAStatus, error) {
	ctx = context.WithoutCancel(ctx)
	m.deliverPending(ctx)
	return m.Status(ctx)
}

// sendHeartbeat posts the documented device heartbeat.
func (m *Manager) sendHeartbeat(ctx context.Context, settings Settings) error {
	if !settings.Configured() {
		return errors.New("ota server url is not configured")
	}
	hb := protocol.Heartbeat{
		SystemManufacturer: m.cfg.Identity.SystemManufacturer,
		SystemModel:        m.cfg.Identity.SystemModel,
		SerialNumber:       m.serialFor(settings),
		AppVersion:         m.cfg.CurrentVersion,
	}
	sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	if err := m.clientFor(settings).Heartbeat(sendCtx, hb); err != nil {
		return err
	}
	m.mu.Lock()
	now := m.stamp()
	m.state.LastHeartbeatAt = &now
	m.mu.Unlock()
	return nil
}

// Heartbeat sends the device heartbeat now and returns the new snapshot.
func (m *Manager) Heartbeat(ctx context.Context) (OTAStatus, error) {
	settings := m.settingsCopy()
	err := m.sendHeartbeat(ctx, settings)
	m.mu.Lock()
	snap := m.bumpLocked()
	m.mu.Unlock()
	m.notify(snap)
	return snap, err
}

// Run is the scheduler: it delivers queued reports, sends a heartbeat and
// runs an automatic check every AutoCheckInterval. It returns when ctx ends.
func (m *Manager) Run(ctx context.Context) {
	if s := m.settingsCopy(); s.Configured() && !s.GitHub() {
		m.deliverPending(ctx)
		_ = m.sendHeartbeat(ctx, s)
		m.mu.Lock()
		snap := m.bumpLocked()
		m.mu.Unlock()
		m.notify(snap)
	}
	timer := time.NewTimer(m.cfg.FirstCheckDelay)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			go m.autoCycle(ctx)
			timer.Reset(m.cfg.AutoCheckInterval)
		case <-m.wake:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(m.cfg.AutoCheckInterval)
			go m.autoCycle(ctx)
		}
	}
}

// autoCycle checks and, when AutoDownload is on, downloads the offered
// release.
func (m *Manager) autoCycle(ctx context.Context) {
	settings := m.settingsCopy()
	if !settings.Configured() || !settings.AutoCheck {
		return
	}
	snap, _ := m.Check(ctx)
	if snap.Phase == PhaseAvailable && settings.AutoDownload {
		snap, _ = m.Download(ctx)
	}
	m.autoInstall(ctx, snap)
}

// downloadDirExists reports whether the download cache directory exists.
func (m *Manager) downloadDirExists() bool {
	_, err := os.Stat(m.downloadDir())
	return err == nil
}
