package client

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
)

// Update sources.
const (
	// SourceServer is the documented OTA service API (catalog/driver).
	SourceServer = "server"
	// SourceGitHub reads the GitHub Releases of GitHubRepo directly.
	SourceGitHub = "github"
)

// Settings are the OTA settings of this installation. They live in
// <data>/settings.json, outside the AstrLink configuration, so the kernel
// never has to know about them.
type Settings struct {
	// ServerURL is the base URL of the OTA service, e.g.
	// https://ota.example.com (without a trailing slash).
	ServerURL string `json:"server_url"`
	AppID     string `json:"app_id"`
	APIKey    string `json:"api_key"`
	// AutoCheck and AutoDownload run the OTA cycle without user action.
	AutoCheck    bool `json:"auto_check"`
	AutoDownload bool `json:"auto_download"`
	// Source selects where updates come from: SourceServer (the documented
	// OTA service, default) or SourceGitHub (GitHub Releases of GitHubRepo).
	Source string `json:"source"`
	// GitHubRepo is the "owner/name" GitHub repository whose Releases carry
	// the MAR installer when Source is SourceGitHub.
	GitHubRepo string `json:"github_repo"`
	// AutoInstall runs the verified installer right after an automatic
	// download, without waiting for a click.
	AutoInstall bool `json:"auto_install"`
	// Language is sent as Accept-Language: zh-CN or en-US.
	Language string `json:"language"`
	// Env is sent as X-Env: NONE, DEV, TEST, PRE or PROD.
	Env string `json:"env"`
	// ShareSerial allows sending the device serial number in reports and
	// heartbeats. Without it serialNumber is always empty.
	ShareSerial bool `json:"share_serial"`
}

// DefaultSettings returns the settings of a fresh installation.
func DefaultSettings() Settings {
	return Settings{
		AutoCheck:    true,
		AutoDownload: true,
		Source:       SourceServer,
		Language:     protocol.LangZhCN,
		Env:          protocol.EnvProd,
	}
}

// Normalized trims and lowercases the free-form fields.
func (s Settings) Normalized() Settings {
	s.ServerURL = strings.TrimRight(strings.TrimSpace(s.ServerURL), "/")
	s.AppID = strings.TrimSpace(s.AppID)
	s.APIKey = strings.TrimSpace(s.APIKey)
	s.Source = strings.ToLower(strings.TrimSpace(s.Source))
	if s.Source == "" {
		s.Source = SourceServer
	}
	s.GitHubRepo = strings.Trim(strings.TrimSpace(s.GitHubRepo), "/")
	if s.Language != protocol.LangEnUS {
		s.Language = protocol.LangZhCN
	}
	if s.Env == "" {
		s.Env = protocol.EnvProd
	}
	s.Env = strings.ToUpper(s.Env)
	return s
}

// GitHub reports whether updates come from GitHub Releases.
func (s Settings) GitHub() bool {
	return s.Source == SourceGitHub && strings.TrimSpace(s.GitHubRepo) != ""
}

// Configured reports whether an update source is set.
func (s Settings) Configured() bool {
	return strings.TrimSpace(s.ServerURL) != "" || s.GitHub()
}

// Validate checks the fields the user can edit.
func (s Settings) Validate() error {
	if url := s.ServerURL; url != "" && !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return errors.New("server url must start with http:// or https://")
	}
	if s.Source != SourceServer && s.Source != SourceGitHub {
		return errors.New("source must be server or github")
	}
	if s.Source == SourceGitHub && s.GitHubRepo != "" && !ValidGitHubRepo(s.GitHubRepo) {
		return errors.New("github repo must be owner/name")
	}
	if s.Language != protocol.LangZhCN && s.Language != protocol.LangEnUS {
		return errors.New("language must be zh-CN or en-US")
	}
	if !protocol.ValidEnv(s.Env) {
		return errors.New("env must be NONE, DEV, TEST, PRE or PROD")
	}
	return nil
}

// SettingsView is the snapshot form of Settings: the API key never leaves
// the host, only whether it is set and its last characters.
type SettingsView struct {
	ServerURL    string `json:"server_url"`
	AppID        string `json:"app_id"`
	APIKeySet    bool   `json:"api_key_set"`
	APIKeyHint   string `json:"api_key_hint"`
	AutoCheck    bool   `json:"auto_check"`
	AutoDownload bool   `json:"auto_download"`
	AutoInstall  bool   `json:"auto_install"`
	Source       string `json:"source"`
	GitHubRepo   string `json:"github_repo"`
	Language     string `json:"language"`
	Env          string `json:"env"`
	ShareSerial  bool   `json:"share_serial"`
}

// View masks the settings for the UI.
func (s Settings) View() SettingsView {
	hint := ""
	if n := len(s.APIKey); n > 0 {
		if n > 4 {
			hint = s.APIKey[n-4:]
		} else {
			hint = s.APIKey
		}
	}
	return SettingsView{
		ServerURL:    s.ServerURL,
		AppID:        s.AppID,
		APIKeySet:    s.APIKey != "",
		APIKeyHint:   hint,
		AutoCheck:    s.AutoCheck,
		AutoDownload: s.AutoDownload,
		AutoInstall:  s.AutoInstall,
		Source:       s.Source,
		GitHubRepo:   s.GitHubRepo,
		Language:     s.Language,
		Env:          s.Env,
		ShareSerial:  s.ShareSerial,
	}
}

// settingsPatch is the JSON a settings dialog sends: only the present fields
// change. Sending api_key sets a new key; clear_api_key removes it.
type settingsPatch struct {
	ServerURL    *string `json:"server_url"`
	AppID        *string `json:"app_id"`
	APIKey       *string `json:"api_key"`
	ClearAPIKey  *bool   `json:"clear_api_key"`
	AutoCheck    *bool   `json:"auto_check"`
	AutoDownload *bool   `json:"auto_download"`
	AutoInstall  *bool   `json:"auto_install"`
	Source       *string `json:"source"`
	GitHubRepo   *string `json:"github_repo"`
	Language     *string `json:"language"`
	Env          *string `json:"env"`
	ShareSerial  *bool   `json:"share_serial"`
}

// ParseSettingsPatch applies a JSON patch to current and normalizes the
// result.
func ParseSettingsPatch(raw json.RawMessage, current Settings) (Settings, error) {
	if len(raw) == 0 {
		return current.Normalized(), nil
	}
	var p settingsPatch
	if err := json.Unmarshal(raw, &p); err != nil {
		return current, errors.New("invalid ota settings")
	}
	next := current
	if p.ServerURL != nil {
		next.ServerURL = *p.ServerURL
	}
	if p.AppID != nil {
		next.AppID = *p.AppID
	}
	if p.APIKey != nil && strings.TrimSpace(*p.APIKey) != "" {
		next.APIKey = *p.APIKey
	}
	if p.ClearAPIKey != nil && *p.ClearAPIKey {
		next.APIKey = ""
	}
	if p.AutoCheck != nil {
		next.AutoCheck = *p.AutoCheck
	}
	if p.AutoDownload != nil {
		next.AutoDownload = *p.AutoDownload
	}
	if p.AutoInstall != nil {
		next.AutoInstall = *p.AutoInstall
	}
	if p.Source != nil {
		next.Source = *p.Source
	}
	if p.GitHubRepo != nil {
		next.GitHubRepo = *p.GitHubRepo
	}
	if p.Language != nil {
		next.Language = *p.Language
	}
	if p.Env != nil {
		next.Env = *p.Env
	}
	if p.ShareSerial != nil {
		next.ShareSerial = *p.ShareSerial
	}
	next = next.Normalized()
	if err := next.Validate(); err != nil {
		return current, err
	}
	return next, nil
}
