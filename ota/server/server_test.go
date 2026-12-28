package server_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JenicoMadigi/MadigiRouter/ota/client"
	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
	"github.com/JenicoMadigi/MadigiRouter/ota/server"
)

const (
	testAppID  = "MAR"
	testAPIKey = "test-api-key-0123456789"
	testSite   = "https://superwork.madigi.com/MRA/"
)

type env struct {
	t    *testing.T
	dir  string
	ts   *httptest.Server
	c    *client.Client
	base string
}

func newEnv(t *testing.T, mutate func(*server.Config)) *env {
	t.Helper()
	dir := t.TempDir()
	cfg := server.Config{
		DataDir:      dir,
		AppID:        testAppID,
		APIKey:       testAPIKey,
		SiteURL:      testSite,
		AppLanguages: map[string]string{protocol.LangZhCN: "https://cdn.example.com/lang/zh-CN.ts"},
	}
	if mutate != nil {
		mutate(&cfg)
	}
	handler, err := server.New(cfg)
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)
	c := &client.Client{BaseURL: ts.URL, AppID: testAppID, APIKey: testAPIKey, Language: protocol.LangZhCN, Env: protocol.EnvProd}
	return &env{t: t, dir: dir, ts: ts, c: c, base: ts.URL}
}

func (e *env) ctx() context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	e.t.Cleanup(cancel)
	return ctx
}

// publish uploads body as a package file and publishes its metadata.
func (e *env) publish(version, manufacturer, model string, body []byte) (protocol.PresignedUpload, error) {
	e.t.Helper()
	sum := sha256.Sum256(body)
	checksum := hex.EncodeToString(sum[:])
	req := protocol.UploadRequest{
		SystemManufacturer: manufacturer,
		SystemModel:        model,
		SystemSku:          "*",
		BaseBoardProduct:   "*",
		DriverGroupID:      "software-components",
		DisplayName:        "MAR",
		PackageType:        client.PackageTypeApp,
		DriverDate:         "2026-12-26",
		DriverVersion:      version,
		InstallationMethod: "exe",
		EntryFile:          "mar-setup-" + version + "-amd64.exe",
	}
	presigned, err := e.c.PublishFile(e.ctx(), req, "APP", "mar-setup-"+version+"-amd64.exe",
		func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(body)), nil }, int64(len(body)), checksum)
	return presigned, err
}

func authHeaders(method, pathAndQuery string, body []byte, appID, apiKey, scope string, window int64) map[string]string {
	path, query, _ := strings.Cut(pathAndQuery, "?")
	w := strconv.FormatInt(window, 10)
	return map[string]string{
		"X-App-ID":        appID,
		"X-Api-Key":       apiKey,
		"X-Api-Version":   "1",
		"X-Api-Scope":     scope,
		"X-Api-Window":    w,
		"X-Api-Signature": protocol.Sign(apiKey, method, path, query, "1", scope, w, appID, body),
		"Content-Type":    "application/json",
		"Accept-Language": "zh-CN",
	}
}

func (e *env) raw(method, pathAndQuery string, body []byte, headers map[string]string) (*http.Response, protocol.Envelope) {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, e.base+pathAndQuery, reader)
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, pathAndQuery, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var envelope protocol.Envelope
	_ = json.Unmarshal(raw, &envelope)
	return resp, envelope
}

func TestUploadCatalogDownload(t *testing.T) {
	e := newEnv(t, nil)
	body := []byte("MAR installer bytes 1.0.4")
	presigned, err := e.publish("1.0.4", "*", "*", body)
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if !strings.HasPrefix(presigned.FilePath, "app/") || presigned.ExpiresIn != 300 {
		t.Fatalf("unexpected presigned response: %+v", presigned)
	}
	device := protocol.DeviceQuery{SystemManufacturer: "LENOVO", SystemModel: "82XX", SystemSku: "LENOVO_MT_82XX", BaseBoardProduct: "LNVNB161216"}
	groups, err := e.c.Catalog(e.ctx(), device)
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	if len(groups) != 1 || groups[0].DriverGroupID != "software-components" || len(groups[0].DriverPackageList) != 1 {
		t.Fatalf("unexpected catalog: %+v", groups)
	}
	pkg := groups[0].DriverPackageList[0]
	wantSum := sha256.Sum256(body)
	if pkg.DriverVersion != "1.0.4" || pkg.PackageType != "app" || pkg.FileSize != int64(len(body)) ||
		pkg.CheckSum != hex.EncodeToString(wantSum[:]) || pkg.InstallationMethod != "exe" ||
		pkg.EntryFile != "mar-setup-1.0.4-amd64.exe" || pkg.DisplayName != "MAR" {
		t.Fatalf("unexpected package: %+v", pkg)
	}
	if pkg.CommandArgs != nil || pkg.ExtensionID != nil {
		t.Fatalf("nullable fields must stay null: %+v", pkg)
	}
	if pkg.HardwareIDs == nil || len(pkg.HardwareIDs) != 0 {
		t.Fatalf("hardwareIds must be an empty array, got %#v", pkg.HardwareIDs)
	}
	wantPrefix := e.base + protocol.PathOSSDownload + "app/"
	if !strings.HasPrefix(pkg.FileURL, wantPrefix) {
		t.Fatalf("fileUrl %q must point at the OSS proxy download endpoint", pkg.FileURL)
	}
	// The documented JSON field names must be exact.
	rawPkg, _ := json.Marshal(pkg)
	for _, field := range []string{`"systemModel"`, `"systemSku"`, `"baseBoardProduct"`, `"hardwareIds"`, `"displayName"`, `"packageIdentity"`, `"packageType"`, `"extensionId"`, `"driverDate"`, `"driverVersion"`, `"installationMethod"`, `"entryFile"`, `"commandArgs"`, `"fileUrl"`, `"fileSize"`, `"checkSum"`} {
		if !strings.Contains(string(rawPkg), field) {
			t.Errorf("package JSON lacks %s: %s", field, rawPkg)
		}
	}
	rawGroup, _ := json.Marshal(groups[0])
	for _, field := range []string{`"driverGroupId"`, `"driverPackageList"`} {
		if !strings.Contains(string(rawGroup), field) {
			t.Errorf("group JSON lacks %s: %s", field, rawGroup)
		}
	}
	// Download through the OSS proxy with resume support and verify the bytes.
	dl := client.Downloader{Auth: e.c}
	rel := client.NewRelease(pkg)
	path, err := dl.Fetch(e.ctx(), rel, t.TempDir())
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	got, _ := os.ReadFile(path)
	if !bytes.Equal(got, body) {
		t.Fatalf("downloaded bytes differ")
	}
	// catalog.json snapshot is refreshed for static readers.
	raw, err := os.ReadFile(filepath.Join(e.dir, "catalog.json"))
	if err != nil || !strings.Contains(string(raw), `"1.0.4"`) {
		t.Fatalf("catalog.json missing or stale: %v %s", err, raw)
	}
	// Republishing the same package identity replaces it instead of adding.
	if _, err := e.publish("1.0.5", "*", "*", []byte("MAR installer bytes 1.0.5")); err != nil {
		t.Fatalf("republish: %v", err)
	}
	groups, err = e.c.Catalog(e.ctx(), device)
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	list := groups[0].DriverPackageList
	if len(list) != 1 || list[0].DriverVersion != "1.0.5" {
		t.Fatalf("packageIdentity must be an upsert key: %+v", list)
	}
}

func TestCatalogFiltersByDevice(t *testing.T) {
	e := newEnv(t, nil)
	if _, err := e.publish("1.0.4", "*", "*", []byte("any machine")); err != nil {
		t.Fatalf("publish wildcard: %v", err)
	}
	if _, err := e.publish("1.0.4", "LENOVO", "82XX", []byte("lenovo only")); err != nil {
		t.Fatalf("publish specific: %v", err)
	}
	lenovo := protocol.DeviceQuery{SystemManufacturer: "LENOVO", SystemModel: "82XX"}
	groups, err := e.c.Catalog(e.ctx(), lenovo)
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	if len(groups) != 1 || len(groups[0].DriverPackageList) != 2 {
		t.Fatalf("LENOVO 82XX must see both packages: %+v", groups)
	}
	dell, err := e.c.Catalog(e.ctx(), protocol.DeviceQuery{SystemManufacturer: "DELL", SystemModel: "XPS"})
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	if len(dell) != 1 || len(dell[0].DriverPackageList) != 1 || dell[0].DriverPackageList[0].SystemModel != "*" {
		t.Fatalf("DELL must see only the wildcard package: %+v", dell)
	}
	unknownModel, err := e.c.Catalog(e.ctx(), protocol.DeviceQuery{SystemManufacturer: "LENOVO"})
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	if len(unknownModel) != 1 || len(unknownModel[0].DriverPackageList) != 1 {
		t.Fatalf("an unknown model must not match a model-specific package: %+v", unknownModel)
	}
}

func TestConfigTimeReportsAndFeedback(t *testing.T) {
	e := newEnv(t, nil)
	ctx := e.ctx()
	cfg, err := e.c.AppConfig(ctx, "Geekom")
	if err != nil {
		t.Fatalf("config/app: %v", err)
	}
	if cfg.Params["official_website_geekom"] != testSite {
		t.Fatalf("params must expose the official website: %+v", cfg.Params)
	}
	if cfg.Language[protocol.LangZhCN] == "" {
		t.Fatalf("language map missing: %+v", cfg.Language)
	}
	now, err := e.c.SystemTime(ctx)
	if err != nil || now.ServerTimeUnixSeconds < 1700000000 {
		t.Fatalf("system/time: %+v %v", now, err)
	}
	if err := e.c.Heartbeat(ctx, protocol.Heartbeat{SystemManufacturer: "LENOVO", SystemModel: "82XX", AppVersion: "1.0.3"}); err != nil {
		t.Fatalf("heartbeat: %v", err)
	}
	desc := "成功"
	if err := e.c.ReportAppUpgrade(ctx, protocol.AppUpgradeReport{SystemManufacturer: "LENOVO", SystemModel: "82XX", AppVersion: "1.0.4", Result: true, Description: &desc}); err != nil {
		t.Fatalf("upgrade/app: %v", err)
	}
	if err := e.c.ReportDriverUpgrade(ctx, protocol.DriverUpgradeReport{SystemManufacturer: "LENOVO", SystemModel: "82XX", DisplayName: "MAR", PackageIdentity: strings.Repeat("a", 64), DriverVersion: "1.0.4", Result: false}); err != nil {
		t.Fatalf("upgrade/driver: %v", err)
	}
	if err := e.c.SubmitFeedback(ctx, protocol.Feedback{SystemManufacturer: "LENOVO", SystemModel: "82XX", FeedbackType: "功能建议", FeedbackDesc: "OTA", LogType: 2}); err != nil {
		t.Fatalf("feedback: %v", err)
	}
	for file, want := range map[string]string{
		"heartbeats.jsonl": `"appVersion":"1.0.3"`,
		"reports.jsonl":    `"kind":"upgrade_app"`,
		"feedbacks.jsonl":  `"feedbackType":"功能建议"`,
	} {
		raw, err := os.ReadFile(filepath.Join(e.dir, file))
		if err != nil || !strings.Contains(string(raw), want) {
			t.Errorf("%s lacks %s: %v %s", file, want, err, raw)
		}
	}
	raw, _ := os.ReadFile(filepath.Join(e.dir, "reports.jsonl"))
	if !strings.Contains(string(raw), `"kind":"upgrade_driver"`) {
		t.Errorf("reports.jsonl lacks the driver report: %s", raw)
	}
	// Feedback attachments use the app-service presigned upload.
	presigned, err := e.c.PresignedUpload(ctx, "FEEDBACK_APP", "shot 1.png")
	if err != nil {
		t.Fatalf("presign: %v", err)
	}
	if !strings.HasPrefix(presigned.FilePath, "feedback_app/") || presigned.ExpiresIn != 300 {
		t.Fatalf("unexpected presigned upload: %+v", presigned)
	}
	if err := e.c.UploadToPresignedURL(ctx, presigned.UploadURL, bytes.NewReader([]byte("png")), 3); err != nil {
		t.Fatalf("presigned put: %v", err)
	}
	// The download proxy is an app-service endpoint and needs signed headers.
	escaped := strings.ReplaceAll(presigned.FilePath, " ", "%20")
	downloadPath := protocol.PathOSSDownload + escaped
	headers := authHeaders(http.MethodGet, downloadPath, nil, testAppID, testAPIKey, protocol.ScopeAppService, time.Now().Unix())
	resp, env := e.raw(http.MethodGet, downloadPath, nil, headers)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("feedback file download: http %d code %d", resp.StatusCode, env.Code)
	}
}

func TestDocumentedErrorCodes(t *testing.T) {
	e := newEnv(t, nil)
	now := time.Now().Unix()
	sign := func(method, pathAndQuery string, body []byte) map[string]string {
		return authHeaders(method, pathAndQuery, body, testAppID, testAPIKey, protocol.ScopeAppService, now)
	}
	cases := []struct {
		name    string
		method  string
		path    string
		body    []byte
		headers map[string]string
		want    protocol.Code
	}{
		{"missing credentials", http.MethodGet, protocol.PathSystemTime, nil, nil, protocol.CodeUnauthorized},
		{"unknown path", http.MethodGet, "/manager-app-service/nope", nil, sign(http.MethodGet, "/manager-app-service/nope", nil), protocol.CodeNotFound},
		{"wrong method", http.MethodPost, protocol.PathSystemTime, []byte("{}"), map[string]string{"Content-Type": "application/json"}, protocol.CodeMethodNotAllowed},
		{"catalog without manufacturer", http.MethodGet, protocol.PathCatalogDriver, nil, sign(http.MethodGet, protocol.PathCatalogDriver, nil), protocol.CodeBadRequest},
		{"config without manufacturer", http.MethodGet, protocol.PathConfigApp, nil, sign(http.MethodGet, protocol.PathConfigApp, nil), protocol.CodeBadRequest},
		{"unsupported content type", http.MethodPost, protocol.PathUpgradeApp, []byte("appVersion=1"), map[string]string{"Content-Type": "text/plain"}, protocol.CodeUnsupportedMediaType},
		{"upgrade app missing fields", http.MethodPost, protocol.PathUpgradeApp, []byte(`{"appVersion":"1.0.4"}`), sign(http.MethodPost, protocol.PathUpgradeApp, []byte(`{"appVersion":"1.0.4"}`)), protocol.CodeBadRequest},
		{"heartbeat missing fields", http.MethodPost, protocol.PathHeartbeat, []byte(`{}`), sign(http.MethodPost, protocol.PathHeartbeat, []byte(`{}`)), protocol.CodeBadRequest},
		{"feedback bad logType", http.MethodPost, protocol.PathFeedback, []byte(`{"feedbackType":"x","systemManufacturer":"m","systemModel":"n","logType":9}`), sign(http.MethodPost, protocol.PathFeedback, []byte(`{"feedbackType":"x","systemManufacturer":"m","systemModel":"n","logType":9}`)), protocol.CodeBadRequest},
	}
	for _, c := range cases {
		resp, env := e.raw(c.method, c.path, c.body, c.headers)
		if resp.StatusCode != http.StatusOK || env.Code != c.want {
			t.Errorf("%s: http %d code %d message %q, want code %d", c.name, resp.StatusCode, env.Code, env.Message, c.want)
		}
	}

	// Wrong API key: 4012.
	bad := *e.c
	bad.APIKey = "not-the-key"
	if _, err := bad.SystemTime(e.ctx()); !client.IsCode(err, protocol.CodeInvalidAPIKey) {
		t.Errorf("wrong API key: %v", err)
	}
	// Wrong App ID with the right key: 4030.
	badApp := authHeaders(http.MethodGet, protocol.PathSystemTime, nil, "OTHER", testAPIKey, protocol.ScopeAppService, now)
	if _, env := e.raw(http.MethodGet, protocol.PathSystemTime, nil, badApp); env.Code != protocol.CodeForbidden {
		t.Errorf("wrong app id: code %d", env.Code)
	}
	// Right key but no signature headers: 4013.
	if _, env := e.raw(http.MethodGet, protocol.PathSystemTime, nil, map[string]string{"X-App-ID": testAppID, "X-Api-Key": testAPIKey}); env.Code != protocol.CodeInvalidSignature {
		t.Errorf("missing signature: code %d", env.Code)
	}
	// Stale window: 4013.
	stale := authHeaders(http.MethodGet, protocol.PathSystemTime, nil, testAppID, testAPIKey, protocol.ScopeAppService, now-3600)
	if _, env := e.raw(http.MethodGet, protocol.PathSystemTime, nil, stale); env.Code != protocol.CodeInvalidSignature {
		t.Errorf("stale window: code %d", env.Code)
	}
	// Wrong scope: 4013.
	wrongScope := authHeaders(http.MethodGet, protocol.PathSystemTime, nil, testAppID, testAPIKey, protocol.ScopeAdminSvcAPI, now)
	if _, env := e.raw(http.MethodGet, protocol.PathSystemTime, nil, wrongScope); env.Code != protocol.CodeInvalidSignature {
		t.Errorf("wrong scope: code %d", env.Code)
	}
	// English messages follow Accept-Language.
	headers := sign(http.MethodGet, "/manager-app-service/nope", nil)
	headers["Accept-Language"] = "en-US"
	if _, env := e.raw(http.MethodGet, "/manager-app-service/nope", nil, headers); env.Message != "Request path not found" {
		t.Errorf("Accept-Language ignored: %q", env.Message)
	}
}

func TestUploadValidationAndPresignedPut(t *testing.T) {
	e := newEnv(t, func(cfg *server.Config) { cfg.MaxUploadBytes = 16 })
	ctx := e.ctx()
	body := []byte("1234567890")
	sum := sha256.Sum256(body)
	checksum := hex.EncodeToString(sum[:])

	// Invalid or expired presigned tokens are rejected with 4011.
	resp, env := e.raw(http.MethodPut, protocol.PathPresignedPut+"?token=bogus.token", []byte("x"), nil)
	if resp.StatusCode != http.StatusForbidden || env.Code != protocol.CodeInvalidToken {
		t.Fatalf("bogus token: http %d code %d", resp.StatusCode, env.Code)
	}

	presigned, err := e.c.AdminPresignedUpload(ctx, "APP", "mar-setup.exe")
	if err != nil {
		t.Fatalf("presign: %v", err)
	}
	// Oversized uploads are refused and leave no file behind.
	if err := e.c.UploadToPresignedURL(ctx, presigned.UploadURL, bytes.NewReader(bytes.Repeat([]byte("x"), 32)), 32); err == nil {
		t.Fatalf("oversized upload must fail")
	}
	if _, err := os.Stat(filepath.Join(e.dir, "uploads", filepath.FromSlash(presigned.FilePath))); !os.IsNotExist(err) {
		t.Fatalf("oversized upload left a file behind")
	}
	if err := e.c.UploadToPresignedURL(ctx, presigned.UploadURL, bytes.NewReader(body), int64(len(body))); err != nil {
		t.Fatalf("upload: %v", err)
	}
	base := protocol.UploadRequest{
		SystemManufacturer: "*", SystemModel: "*", SystemSku: "*", BaseBoardProduct: "*",
		DriverGroupID: "software-components", DisplayName: "MAR", PackageType: "app",
		PackageIdentity: protocol.PackageIdentity("*", "*", "*", "*", "software-components", "app", "MAR"),
		DriverDate:      "2026-12-26", DriverVersion: "1.0.4", InstallationMethod: "exe", EntryFile: "mar-setup.exe",
		FilePath: presigned.FilePath, FileSize: int64(len(body)), CheckSum: checksum,
	}
	bad := []struct {
		name   string
		mutate func(*protocol.UploadRequest)
	}{
		{"missing version", func(r *protocol.UploadRequest) { r.DriverVersion = "" }},
		{"missing filePath", func(r *protocol.UploadRequest) { r.FilePath = "" }},
		{"bad group", func(r *protocol.UploadRequest) { r.DriverGroupID = "apps" }},
		{"bad method", func(r *protocol.UploadRequest) { r.InstallationMethod = "zip" }},
		{"bad date", func(r *protocol.UploadRequest) { r.DriverDate = "26/12/2026" }},
		{"bad identity", func(r *protocol.UploadRequest) { r.PackageIdentity = "short" }},
		{"checksum mismatch", func(r *protocol.UploadRequest) { r.CheckSum = strings.Repeat("0", 64) }},
		{"size mismatch", func(r *protocol.UploadRequest) { r.FileSize = 99 }},
		{"missing file", func(r *protocol.UploadRequest) { r.FilePath = "app/20261226/none/mar-setup.exe" }},
		{"path traversal", func(r *protocol.UploadRequest) { r.FilePath = "../packages.json" }},
		{"absolute path", func(r *protocol.UploadRequest) { r.FilePath = "/etc/passwd" }},
	}
	for _, tc := range bad {
		req := base
		tc.mutate(&req)
		if err := e.c.AdminPublishPackage(ctx, req); !client.IsCode(err, protocol.CodeBadRequest) {
			t.Errorf("%s: want 4000, got %v", tc.name, err)
		}
	}
	if err := e.c.AdminPublishPackage(ctx, base); err != nil {
		t.Fatalf("valid publish: %v", err)
	}
	// The app presign endpoint validates its query parameters.
	headers := authHeaders(http.MethodGet, protocol.PathPresignedUpload+"?directoryCode=bad&fileName=a.exe", nil, testAppID, testAPIKey, protocol.ScopeAppService, time.Now().Unix())
	if _, env := e.raw(http.MethodGet, protocol.PathPresignedUpload+"?directoryCode=bad&fileName=a.exe", nil, headers); env.Code != protocol.CodeBadRequest {
		t.Errorf("invalid directory code: code %d", env.Code)
	}
	// Admin endpoints need the admin key.
	other := *e.c
	other.APIKey = "wrong"
	if _, err := other.AdminPresignedUpload(ctx, "APP", "a.exe"); !client.IsCode(err, protocol.CodeInvalidAPIKey) {
		t.Errorf("admin presign with wrong key: %v", err)
	}
}

func TestPresignedUploadExpires(t *testing.T) {
	clock := time.Now()
	e := newEnv(t, func(cfg *server.Config) { cfg.Now = func() time.Time { return clock } })
	e.c.Now = func() time.Time { return clock }
	presigned, err := e.c.AdminPresignedUpload(e.ctx(), "APP", "late.exe")
	if err != nil {
		t.Fatalf("presign: %v", err)
	}
	if presigned.ExpiresIn != 300 {
		t.Fatalf("expiresIn = %d, want 300", presigned.ExpiresIn)
	}
	clock = clock.Add(301 * time.Second)
	resp, env := e.raw(http.MethodPut, strings.TrimPrefix(presigned.UploadURL, e.base), []byte("x"), nil)
	if resp.StatusCode != http.StatusForbidden || env.Code != protocol.CodeInvalidToken {
		t.Fatalf("expired token: http %d code %d", resp.StatusCode, env.Code)
	}
}

func TestDisableSignatureAndAdminUI(t *testing.T) {
	e := newEnv(t, func(cfg *server.Config) { cfg.DisableSignature = true })
	_, env := e.raw(http.MethodGet, protocol.PathSystemTime, nil, map[string]string{"X-App-ID": testAppID, "X-Api-Key": testAPIKey})
	if env.Code != protocol.CodeSuccess {
		t.Fatalf("DisableSignature must accept the key alone, got code %d", env.Code)
	}
	resp, err := http.Get(e.base + "/admin/")
	if err != nil {
		t.Fatalf("admin ui: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "MAR OTA") || !strings.Contains(string(raw), "crypto.subtle") {
		t.Fatalf("admin ui not served: %d", resp.StatusCode)
	}
	post, err := http.Post(e.base+"/admin/", "text/plain", nil)
	if err != nil {
		t.Fatalf("admin ui post: %v", err)
	}
	post.Body.Close()
	if post.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("admin ui must be GET only, got %d", post.StatusCode)
	}
	health, err := http.Get(e.base + "/healthz")
	if err != nil {
		t.Fatalf("healthz: %v", err)
	}
	health.Body.Close()
	if health.StatusCode != http.StatusOK {
		t.Fatalf("healthz: %d", health.StatusCode)
	}
	root, err := http.Get(e.base + "/")
	if err != nil {
		t.Fatalf("root: %v", err)
	}
	defer root.Body.Close()
	rootBody, _ := io.ReadAll(root.Body)
	if root.StatusCode != http.StatusOK || !strings.Contains(string(rootBody), `"service":"mar-ota"`) ||
		!strings.Contains(string(rootBody), protocol.AppServicePrefix) {
		t.Fatalf("root must describe the service: %d %s", root.StatusCode, rootBody)
	}
}
