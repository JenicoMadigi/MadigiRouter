package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
)

// handleDriverUpload serves POST /manager-admin-service/version/driver/upload:
// it validates the package metadata against the file already uploaded with a
// presigned URL, stores the package and republishes the catalog.
func (s *Server) handleDriverUpload(w http.ResponseWriter, r *http.Request) {
	if !s.allowMethod(w, r, http.MethodPost) {
		return
	}
	body, ok := s.readJSONBody(w, r)
	if !ok {
		return
	}
	if code := s.authorize(r, body, protocol.ScopeAdminSvcAPI); code != 0 {
		s.fail(w, r, code)
		return
	}
	var req protocol.UploadRequest
	if err := json.Unmarshal(body, &req); err != nil {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	if errs := req.Validate(); len(errs) > 0 {
		s.appendLog("uploads", map[string]any{
			"kind":       "driver_upload_rejected",
			"receivedAt": s.now().UTC().Format("2006-01-02T15:04:05.000Z07:00"),
			"errors":     errs,
		})
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	full, ok := s.uploadsPath(req.FilePath)
	if !ok {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	info, err := os.Stat(full)
	if err != nil || !info.Mode().IsRegular() || info.Size() != req.FileSize {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	if !fileMatchesSum(full, req.CheckSum) {
		s.fail(w, r, protocol.CodeBadRequest)
		return
	}
	req.CheckSum = strings.ToLower(req.CheckSum)
	if req.HardwareIDs == nil {
		req.HardwareIDs = []string{}
	}
	created, err := s.store.Upsert(req, s.now())
	if err != nil {
		s.fail(w, r, protocol.CodeInternalError)
		return
	}
	s.writeCatalogSnapshot(s.publicBase(r))
	s.appendLog("uploads", map[string]any{
		"kind":            "driver_upload",
		"receivedAt":      s.now().UTC().Format("2006-01-02T15:04:05.000Z07:00"),
		"packageIdentity": req.PackageIdentity,
		"driverVersion":   req.DriverVersion,
		"filePath":        req.FilePath,
		"created":         created,
	})
	s.ok(w, r, nil)
}

// fileMatchesSum compares the SHA-256 of a stored file with want.
func fileMatchesSum(path, want string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, f); err != nil {
		return false
	}
	return strings.EqualFold(hex.EncodeToString(sum.Sum(nil)), strings.TrimSpace(want))
}

// handlePresignedPut serves PUT /presignedUploadUrl?token=..., the target of
// the uploadUrl returned by the presigned upload endpoint. The token is the
// only credential: it names the destination and expires.
func (s *Server) handlePresignedPut(w http.ResponseWriter, r *http.Request) {
	if !s.allowMethod(w, r, http.MethodPut) {
		return
	}
	lang := protocol.NormalizeLanguage(r.Header.Get(protocol.HeaderAcceptLanguage))
	p, ok := s.parsePresignToken(r.URL.Query().Get("token"))
	if !ok || s.now().Unix() > p.ExpiresAt {
		writeEnvelope(w, http.StatusForbidden, protocol.Failure(lang, protocol.CodeInvalidToken, s.now()))
		return
	}
	full, ok := s.uploadsPath(p.FilePath)
	if !ok {
		writeEnvelope(w, http.StatusBadRequest, protocol.Failure(lang, protocol.CodeBadRequest, s.now()))
		return
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		writeEnvelope(w, http.StatusInternalServerError, protocol.Failure(lang, protocol.CodeInternalError, s.now()))
		return
	}
	f, err := os.OpenFile(full, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		writeEnvelope(w, http.StatusInternalServerError, protocol.Failure(lang, protocol.CodeInternalError, s.now()))
		return
	}
	written, copyErr := io.Copy(f, io.LimitReader(r.Body, s.cfg.MaxUploadBytes+1))
	closeErr := f.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(full)
		writeEnvelope(w, http.StatusInternalServerError, protocol.Failure(lang, protocol.CodeInternalError, s.now()))
		return
	}
	if written > s.cfg.MaxUploadBytes {
		_ = os.Remove(full)
		writeEnvelope(w, http.StatusRequestEntityTooLarge, protocol.Failure(lang, protocol.CodeBadRequest, s.now()))
		return
	}
	s.appendLog("uploads", map[string]any{
		"kind":          "presigned_put",
		"receivedAt":    s.now().UTC().Format("2006-01-02T15:04:05.000Z07:00"),
		"filePath":      p.FilePath,
		"directoryCode": p.DirectoryCode,
		"size":          written,
	})
	writeEnvelope(w, http.StatusOK, protocol.Success(lang, nil, s.now()))
}
