// Package server implements the MAR OTA service: the computer-manager API
// (app-facing endpoints and the admin upload endpoints) backed by a local
// directory. It has no dependencies outside the Go standard library and no
// knowledge of the AstrLink core.
package server

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
)

// Config configures a Server. DataDir is required.
type Config struct {
	// DataDir holds packages.json, catalog.json, uploads/, logs.
	DataDir string
	// PublicURL is the externally reachable base URL, used in download URLs
	// and presigned upload URLs. Empty means "derive from the request".
	PublicURL string
	// SiteURL becomes params.official_website_<manufacturer> in config/app.
	SiteURL string
	// AppID and APIKey authenticate app-service requests. An empty APIKey
	// leaves the app service open (development mode). AdminKey
	// authenticates admin-service requests and defaults to APIKey.
	AppID    string
	APIKey   string
	AdminKey string
	// DisableSignature accepts a valid X-Api-Key without the documented
	// signature headers. By default a configured key requires them.
	DisableSignature bool
	// PresignTTL is the lifetime of presigned upload URLs (default 300s).
	PresignTTL time.Duration
	// MaxUploadBytes caps one uploaded file (default 2 GiB).
	MaxUploadBytes int64
	// MaxJSONBytes caps JSON request bodies (default 1 MiB).
	MaxJSONBytes int64
	Now          func() time.Time
	// AppParams and AppLanguages are the data of config/app.
	AppParams    map[string]string
	AppLanguages map[string]string
}

// Server is the HTTP handler of the OTA service.
type Server struct {
	cfg    Config
	store  *Store
	secret []byte
	logMu  sync.Mutex
}

// New prepares the data directory and returns the handler.
func New(cfg Config) (*Server, error) {
	if strings.TrimSpace(cfg.DataDir) == "" {
		return nil, errors.New("ota server: DataDir is required")
	}
	if cfg.PresignTTL <= 0 {
		cfg.PresignTTL = 300 * time.Second
	}
	if cfg.MaxUploadBytes <= 0 {
		cfg.MaxUploadBytes = 2 << 30
	}
	if cfg.MaxJSONBytes <= 0 {
		cfg.MaxJSONBytes = 1 << 20
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	cfg.PublicURL = strings.TrimRight(strings.TrimSpace(cfg.PublicURL), "/")
	if cfg.AdminKey == "" {
		cfg.AdminKey = cfg.APIKey
	}
	store, err := NewStore(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}
	return &Server{cfg: cfg, store: store, secret: secret}, nil
}

func (s *Server) now() time.Time { return s.cfg.Now() }

// ServeHTTP routes every documented endpoint.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("ota server: panic serving %s %s: %v", r.Method, r.URL.Path, recovered)
			s.fail(w, r, protocol.CodeInternalError)
		}
	}()
	p := r.URL.Path
	switch {
	case p == "/":
		s.handleRoot(w, r)
	case p == "/healthz":
		s.handleHealth(w, r)
	case p == "/admin" || p == "/admin/":
		s.handleAdminUI(w, r)
	case p == protocol.PathSystemTime:
		s.handleSystemTime(w, r)
	case p == protocol.PathConfigApp:
		s.handleConfigApp(w, r)
	case p == protocol.PathCatalogDriver:
		s.handleCatalogDriver(w, r)
	case p == protocol.PathUpgradeApp:
		s.handleUpgradeApp(w, r)
	case p == protocol.PathUpgradeDriver:
		s.handleUpgradeDriver(w, r)
	case p == protocol.PathHeartbeat:
		s.handleHeartbeat(w, r)
	case p == protocol.PathFeedback:
		s.handleFeedback(w, r)
	case p == protocol.PathPresignedUpload:
		s.handlePresignedUpload(w, r, false)
	case p == protocol.PathAdminPresignedUpload:
		s.handlePresignedUpload(w, r, true)
	case p == protocol.PathAdminDriverUpload:
		s.handleDriverUpload(w, r)
	case p == protocol.PathPresignedPut:
		s.handlePresignedPut(w, r)
	case strings.HasPrefix(p, protocol.PathOSSDownload):
		s.handleOSSDownload(w, r)
	default:
		s.fail(w, r, protocol.CodeNotFound)
	}
}

// handleRoot answers a browser opening the service base URL (the URL the
// client stores as its server) with what this service is and where its
// endpoints and upload console live, instead of a bare 404.
func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		s.fail(w, r, protocol.CodeMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":       true,
		"service":  "mar-ota",
		"about":    "MAR OTA service: upload a package and its metadata JSON, clients read the catalog and update themselves.",
		"appApi":   protocol.AppServicePrefix,
		"adminApi": protocol.AdminServicePrefix,
		"health":   "/healthz",
		"console":  "/admin/",
		"time":     s.now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":       true,
		"service":  "mar-ota",
		"packages": len(s.store.Packages()),
		"time":     s.now().UTC().Format(time.RFC3339),
	})
}

// fail writes a failure envelope under the request language.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, code protocol.Code) {
	lang := protocol.NormalizeLanguage(r.Header.Get(protocol.HeaderAcceptLanguage))
	writeEnvelope(w, http.StatusOK, protocol.Failure(lang, code, s.now()))
}

// ok writes a 2000 success envelope.
func (s *Server) ok(w http.ResponseWriter, r *http.Request, data any) {
	lang := protocol.NormalizeLanguage(r.Header.Get(protocol.HeaderAcceptLanguage))
	writeEnvelope(w, http.StatusOK, protocol.Success(lang, data, s.now()))
}

func writeEnvelope(w http.ResponseWriter, status int, env protocol.Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(env)
}

// allowMethod reports whether r uses one of methods, writing 4400 otherwise.
func (s *Server) allowMethod(w http.ResponseWriter, r *http.Request, methods ...string) bool {
	for _, m := range methods {
		if r.Method == m {
			return true
		}
	}
	w.Header().Set("Allow", strings.Join(methods, ", "))
	s.fail(w, r, protocol.CodeMethodNotAllowed)
	return false
}

// readJSONBody reads at most MaxJSONBytes and requires a JSON content type.
func (s *Server) readJSONBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	ct := r.Header.Get("Content-Type")
	if ct != "" && !strings.HasPrefix(strings.ToLower(strings.TrimSpace(ct)), "application/json") {
		s.fail(w, r, protocol.CodeUnsupportedMediaType)
		return nil, false
	}
	if r.ContentLength > s.cfg.MaxJSONBytes {
		s.fail(w, r, protocol.CodeBadRequest)
		return nil, false
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, s.cfg.MaxJSONBytes+1))
	if err != nil || int64(len(raw)) > s.cfg.MaxJSONBytes {
		s.fail(w, r, protocol.CodeBadRequest)
		return nil, false
	}
	return raw, true
}

// publicBase is the external base URL for links in responses.
func (s *Server) publicBase(r *http.Request) string {
	if s.cfg.PublicURL != "" {
		return s.cfg.PublicURL
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if proto := r.Header.Get("X-Forwarded-Proto"); proto == "https" || proto == "http" {
		scheme = proto
	}
	host := r.Host
	if host == "" {
		host = "127.0.0.1"
	}
	return scheme + "://" + host
}

// uploadsDir is where uploaded files are stored.
func (s *Server) uploadsDir() string { return filepath.Join(s.cfg.DataDir, "uploads") }

// uploadsPath resolves a stored filePath inside uploadsDir.
func (s *Server) uploadsPath(filePath string) (string, bool) {
	clean, ok := safeRelPath(filePath)
	if !ok {
		return "", false
	}
	full := filepath.Join(s.uploadsDir(), filepath.FromSlash(clean))
	return full, true
}

// safeRelPath accepts a slash-separated relative path without empty, "." or
// ".." segments, backslashes or control characters.
func safeRelPath(p string) (string, bool) {
	if p == "" || len(p) > 1024 || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") {
		return "", false
	}
	for _, r := range p {
		if r < 0x20 || r == 0x7f {
			return "", false
		}
	}
	if path.Clean(p) != p {
		return "", false
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return "", false
		}
	}
	return p, true
}

var directoryCodePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,31}$`)

func validDirectoryCode(code string) bool { return directoryCodePattern.MatchString(code) }

// validFileName accepts a single path segment no longer than 200 bytes.
func validFileName(name string) bool {
	if name == "" || len(name) > 200 || name == "." || name == ".." {
		return false
	}
	if strings.ContainsAny(name, "/\\") {
		return false
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

// appendLog appends one JSON line to DataDir/<name>.jsonl.
func (s *Server) appendLog(name string, entry any) {
	s.logMu.Lock()
	defer s.logMu.Unlock()
	raw, err := json.Marshal(entry)
	if err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(s.cfg.DataDir, name+".jsonl"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(raw, '\n'))
}

// writeCatalogSnapshot refreshes DataDir/catalog.json with every published
// package, the JSON a client or an operator can read without the API.
func (s *Server) writeCatalogSnapshot(baseURL string) {
	groups := s.store.Catalog(protocol.DeviceQuery{}, baseURL)
	if groups == nil {
		groups = []protocol.CatalogGroup{}
	}
	snapshot := struct {
		UpdatedAt string                  `json:"updatedAt"`
		Groups    []protocol.CatalogGroup `json:"groups"`
	}{
		UpdatedAt: s.now().UTC().Format(time.RFC3339),
		Groups:    groups,
	}
	raw, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return
	}
	tmp := filepath.Join(s.cfg.DataDir, "catalog.json.tmp")
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, filepath.Join(s.cfg.DataDir, "catalog.json"))
}
