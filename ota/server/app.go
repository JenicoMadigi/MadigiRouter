package server

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
)

func copyStrings(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// slug keeps the lower-case letters and digits of a value.
func slug(value string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(value) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (s *Server) appParams(systemManufacturer string) map[string]string {
	params := copyStrings(s.cfg.AppParams)
	if s.cfg.SiteURL != "" {
		if key := slug(systemManufacturer); key != "" {
			name := "official_website_" + key
			if _, exists := params[name]; !exists {
				params[name] = s.cfg.SiteURL
			}
		}
	}
	return params
}

func (s *Server) handleSystemTime(w http.ResponseWriter, r *http.Request) {
	if !s.allowMethod(w, r, http.MethodGet) {
		return
	}
	if code := s.authorize(r, nil, protocol.ScopeAppService); code != 0 {
		s.fail(w, r, code)
		return
	}
	s.ok(w, r, protocol.SystemTime{ServerTimeUnixSeconds: s.now().Unix()})
}

func (s *Server) handleConfigApp(w http.ResponseWriter, r *http.Request) {
	if !s.allowMethod(w, r, http.MethodGet) {
		return
	}
	if code := s.authorize(r, nil, protocol.ScopeAppService); code != 0 {
		s.fail(w, r, code)
		return
	}
	manufacturer := r.URL.Query().Get("systemManufacturer")
	if strings.TrimSpace(manufacturer) == "" {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	s.ok(w, r, protocol.AppConfig{
		Params:   s.appParams(manufacturer),
		Language: copyStrings(s.cfg.AppLanguages),
	})
}

func (s *Server) handleCatalogDriver(w http.ResponseWriter, r *http.Request) {
	if !s.allowMethod(w, r, http.MethodGet) {
		return
	}
	if code := s.authorize(r, nil, protocol.ScopeAppService); code != 0 {
		s.fail(w, r, code)
		return
	}
	q := r.URL.Query()
	device := protocol.DeviceQuery{
		SystemManufacturer: q.Get("systemManufacturer"),
		SystemModel:        q.Get("systemModel"),
		SystemSku:          q.Get("systemSku"),
		BaseBoardProduct:   q.Get("baseBoardProduct"),
	}
	if strings.TrimSpace(device.SystemManufacturer) == "" {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	groups := s.store.Catalog(device, s.publicBase(r))
	if groups == nil {
		groups = []protocol.CatalogGroup{}
	}
	s.ok(w, r, groups)
}

func (s *Server) handleUpgradeApp(w http.ResponseWriter, r *http.Request) {
	if !s.allowMethod(w, r, http.MethodPost) {
		return
	}
	body, ok := s.readJSONBody(w, r)
	if !ok {
		return
	}
	if code := s.authorize(r, body, protocol.ScopeAppService); code != 0 {
		s.fail(w, r, code)
		return
	}
	var report protocol.AppUpgradeReport
	if err := json.Unmarshal(body, &report); err != nil {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	if strings.TrimSpace(report.AppVersion) == "" || strings.TrimSpace(report.SystemManufacturer) == "" || strings.TrimSpace(report.SystemModel) == "" {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	s.recordReport("upgrade_app", report)
	s.ok(w, r, nil)
}

func (s *Server) handleUpgradeDriver(w http.ResponseWriter, r *http.Request) {
	if !s.allowMethod(w, r, http.MethodPost) {
		return
	}
	body, ok := s.readJSONBody(w, r)
	if !ok {
		return
	}
	if code := s.authorize(r, body, protocol.ScopeAppService); code != 0 {
		s.fail(w, r, code)
		return
	}
	var report protocol.DriverUpgradeReport
	if err := json.Unmarshal(body, &report); err != nil {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	if strings.TrimSpace(report.PackageIdentity) == "" || strings.TrimSpace(report.DriverVersion) == "" ||
		strings.TrimSpace(report.SystemManufacturer) == "" || strings.TrimSpace(report.SystemModel) == "" ||
		strings.TrimSpace(report.DisplayName) == "" {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	s.recordReport("upgrade_driver", report)
	s.ok(w, r, nil)
}

func (s *Server) recordReport(kind string, report any) {
	s.appendLog("reports", map[string]any{
		"kind":       kind,
		"receivedAt": s.now().UTC().Format("2006-01-02T15:04:05.000Z07:00"),
		"data":       report,
	})
}

func (s *Server) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	if !s.allowMethod(w, r, http.MethodPost) {
		return
	}
	body, ok := s.readJSONBody(w, r)
	if !ok {
		return
	}
	if code := s.authorize(r, body, protocol.ScopeAppService); code != 0 {
		s.fail(w, r, code)
		return
	}
	var heartbeat protocol.Heartbeat
	if err := json.Unmarshal(body, &heartbeat); err != nil {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	if strings.TrimSpace(heartbeat.SystemManufacturer) == "" || strings.TrimSpace(heartbeat.SystemModel) == "" || strings.TrimSpace(heartbeat.AppVersion) == "" {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	s.appendLog("heartbeats", map[string]any{
		"receivedAt": s.now().UTC().Format("2006-01-02T15:04:05.000Z07:00"),
		"data":       heartbeat,
	})
	s.ok(w, r, nil)
}

func (s *Server) handleFeedback(w http.ResponseWriter, r *http.Request) {
	if !s.allowMethod(w, r, http.MethodPost) {
		return
	}
	body, ok := s.readJSONBody(w, r)
	if !ok {
		return
	}
	if code := s.authorize(r, body, protocol.ScopeAppService); code != 0 {
		s.fail(w, r, code)
		return
	}
	var feedback protocol.Feedback
	if err := json.Unmarshal(body, &feedback); err != nil {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	if strings.TrimSpace(feedback.FeedbackType) == "" || strings.TrimSpace(feedback.SystemManufacturer) == "" || strings.TrimSpace(feedback.SystemModel) == "" {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	if feedback.LogType < 0 || feedback.LogType > 2 {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	s.appendLog("feedbacks", map[string]any{
		"receivedAt": s.now().UTC().Format("2006-01-02T15:04:05.000Z07:00"),
		"data":       feedback,
	})
	s.ok(w, r, nil)
}

// handlePresignedUpload serves GET .../oss/presignedUploadUrl for the app
// service (admin=false) and the admin service (admin=true).
func (s *Server) handlePresignedUpload(w http.ResponseWriter, r *http.Request, admin bool) {
	if !s.allowMethod(w, r, http.MethodGet) {
		return
	}
	scope := protocol.ScopeAppService
	if admin {
		scope = protocol.ScopeAdminSvcAPI
	}
	if code := s.authorize(r, nil, scope); code != 0 {
		s.fail(w, r, code)
		return
	}
	directoryCode := r.URL.Query().Get("directoryCode")
	fileName := r.URL.Query().Get("fileName")
	if !validDirectoryCode(directoryCode) || !validFileName(fileName) {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	now := s.now().UTC()
	filePath := strings.ToLower(directoryCode) + "/" + now.Format("20060102") + "/" + protocol.NewTraceID() + "/" + fileName
	payload := presignPayload{
		FilePath:      filePath,
		DirectoryCode: directoryCode,
		ExpiresAt:     s.now().Add(s.cfg.PresignTTL).Unix(),
		Scope:         scope,
	}
	s.ok(w, r, protocol.PresignedUpload{
		DirectoryCode: directoryCode,
		FilePath:      filePath,
		UploadURL:     s.presignedURL(r, payload),
		ExpiresIn:     int(s.cfg.PresignTTL.Seconds()),
	})
}

// handleOSSDownload serves GET /manager-app-service/agent/oss/download/**
// from the uploads directory.
func (s *Server) handleOSSDownload(w http.ResponseWriter, r *http.Request) {
	if !s.allowMethod(w, r, http.MethodGet, http.MethodHead) {
		return
	}
	if code := s.authorize(r, nil, protocol.ScopeAppService); code != 0 {
		s.fail(w, r, code)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, protocol.PathOSSDownload)
	full, ok := s.uploadsPath(rest)
	if !ok {
		s.notFound(w, r)
		return
	}
	info, err := os.Stat(full)
	if err != nil || !info.Mode().IsRegular() {
		s.notFound(w, r)
		return
	}
	http.ServeFile(w, r, full)
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	lang := protocol.NormalizeLanguage(r.Header.Get(protocol.HeaderAcceptLanguage))
	writeEnvelope(w, http.StatusNotFound, protocol.Failure(lang, protocol.CodeNotFound, s.now()))
}
