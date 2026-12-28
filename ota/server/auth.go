package server

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
)

// authorize checks the documented common parameters of a request:
// X-App-ID, X-Api-Key and, unless DisableSignature, X-Api-Version,
// X-Api-Scope, X-Api-Window and X-Api-Signature. body must be the exact
// request body. It returns 0 when the request is allowed, else the business
// code of the failure.
func (s *Server) authorize(r *http.Request, body []byte, scope string) protocol.Code {
	key := s.cfg.APIKey
	if scope == protocol.ScopeAdminSvcAPI {
		key = s.cfg.AdminKey
	}
	if key == "" {
		return 0
	}
	gotKey := r.Header.Get(protocol.HeaderAPIKey)
	if gotKey == "" {
		return protocol.CodeUnauthorized
	}
	if subtle.ConstantTimeCompare([]byte(gotKey), []byte(key)) != 1 {
		return protocol.CodeInvalidAPIKey
	}
	appID := r.Header.Get(protocol.HeaderAppID)
	if s.cfg.AppID != "" {
		if appID == "" {
			return protocol.CodeUnauthorized
		}
		if appID != s.cfg.AppID {
			return protocol.CodeForbidden
		}
	}
	if s.cfg.DisableSignature {
		return 0
	}
	version := r.Header.Get(protocol.HeaderAPIVersion)
	scopeHeader := r.Header.Get(protocol.HeaderAPIScope)
	window := r.Header.Get(protocol.HeaderAPIWindow)
	signature := r.Header.Get(protocol.HeaderAPISignature)
	if version != protocol.SignVersion || scopeHeader != scope || signature == "" || !protocol.WindowFresh(window, s.now().Unix()) {
		return protocol.CodeInvalidSignature
	}
	if !protocol.VerifySignature(key, signature, r.Method, r.URL.EscapedPath(), r.URL.RawQuery, version, scopeHeader, window, appID, body) {
		return protocol.CodeInvalidSignature
	}
	return 0
}

// presignPayload is the content of a presigned upload token.
type presignPayload struct {
	FilePath      string `json:"filePath"`
	DirectoryCode string `json:"directoryCode"`
	ExpiresAt     int64  `json:"expiresAt"`
	Scope         string `json:"scope"`
}

func (s *Server) presignToken(p presignPayload) string {
	raw, _ := json.Marshal(p)
	body := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(body))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return body + "." + sig
}

func (s *Server) parsePresignToken(token string) (presignPayload, bool) {
	body, sig, ok := strings.Cut(token, ".")
	if !ok || body == "" || sig == "" {
		return presignPayload{}, false
	}
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(body))
	want := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(want), []byte(sig)) != 1 {
		return presignPayload{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil {
		return presignPayload{}, false
	}
	var p presignPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return presignPayload{}, false
	}
	return p, true
}

// presignedURL builds the presigned PUT URL for p.
func (s *Server) presignedURL(r *http.Request, p presignPayload) string {
	return s.publicBase(r) + protocol.PathPresignedPut + "?token=" + url.QueryEscape(s.presignToken(p))
}
