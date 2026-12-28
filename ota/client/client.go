package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
)

// APIError is a non-2000 response envelope, or a non-200 HTTP status.
type APIError struct {
	Code    protocol.Code
	Message string
	Status  int
}

func (e *APIError) Error() string {
	if e.Status != 0 && e.Message == "" {
		return fmt.Sprintf("ota http %d", e.Status)
	}
	return fmt.Sprintf("ota code %d: %s", e.Code, e.Message)
}

// IsCode reports whether err is an APIError with the given business code.
func IsCode(err error, code protocol.Code) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Code == code
}

// Client speaks the documented app-service API.
type Client struct {
	BaseURL  string
	AppID    string
	APIKey   string
	Language string
	Env      string
	// HTTP is used for API calls; nil means http.DefaultClient.
	HTTP *http.Client
	Now  func() time.Time
}

// New builds a client from settings.
func New(s Settings) *Client {
	s = s.Normalized()
	return &Client{
		BaseURL:  s.ServerURL,
		AppID:    s.AppID,
		APIKey:   s.APIKey,
		Language: s.Language,
		Env:      s.Env,
	}
}

func (c *Client) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c *Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

func (c *Client) language() string {
	return protocol.NormalizeLanguage(c.Language)
}

// scopeFor selects the signature scope of a documented endpoint.
func scopeFor(path string) string {
	if strings.HasPrefix(path, protocol.AdminServicePrefix) {
		return protocol.ScopeAdminSvcAPI
	}
	return protocol.ScopeAppService
}

// endpointPath strips the path prefix of BaseURL from an absolute request
// path. The service may live under a prefix (a reverse proxy such as
// https://host/MRA/ota/index.php), while signatures always cover the
// documented endpoint path the service itself sees.
func (c *Client) endpointPath(requestPath string) string {
	base, err := url.Parse(c.BaseURL)
	if err != nil {
		return requestPath
	}
	prefix := strings.TrimRight(base.EscapedPath(), "/")
	if prefix != "" && strings.HasPrefix(requestPath, prefix+"/") {
		return strings.TrimPrefix(requestPath, prefix)
	}
	return requestPath
}

// authorize writes the documented common headers and, when an API key is set,
// the signature headers. body is the exact request body.
func (c *Client) authorize(req *http.Request, path, rawQuery string, body []byte) {
	req.Header.Set(protocol.HeaderAcceptLanguage, c.language())
	if c.Env != "" {
		req.Header.Set(protocol.HeaderEnv, c.Env)
	}
	if c.AppID != "" {
		req.Header.Set(protocol.HeaderAppID, c.AppID)
	}
	if c.APIKey != "" {
		window := strconv.FormatInt(c.now().Unix(), 10)
		scope := scopeFor(path)
		req.Header.Set(protocol.HeaderAPIKey, c.APIKey)
		req.Header.Set(protocol.HeaderAPIVersion, protocol.SignVersion)
		req.Header.Set(protocol.HeaderAPIScope, scope)
		req.Header.Set(protocol.HeaderAPIWindow, window)
		req.Header.Set(protocol.HeaderAPISignature, protocol.Sign(c.APIKey, req.Method, path, rawQuery, protocol.SignVersion, scope, window, c.AppID, body))
	}
}

// do sends one documented request and unwraps the response envelope.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	if c.BaseURL == "" {
		return errors.New("ota server url is not configured")
	}
	rawQuery := ""
	if query != nil {
		rawQuery = query.Encode()
	}
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}
	target := strings.TrimRight(c.BaseURL, "/") + path
	if rawQuery != "" {
		target += "?" + rawQuery
	}
	var reader io.Reader
	if payload != nil {
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	c.authorize(req, path, rawQuery, payload)
	resp, err := c.http().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	var env protocol.Envelope
	decoded := json.Unmarshal(raw, &env) == nil
	if resp.StatusCode != http.StatusOK {
		if decoded && env.Code != 0 {
			return &APIError{Code: env.Code, Message: env.Message, Status: resp.StatusCode}
		}
		return &APIError{Code: protocol.CodeFailed, Message: http.StatusText(resp.StatusCode), Status: resp.StatusCode}
	}
	if !decoded {
		return errors.New("ota: server returned an invalid response")
	}
	if env.Code != protocol.CodeSuccess {
		return &APIError{Code: env.Code, Message: env.Message, Status: resp.StatusCode}
	}
	if out != nil && len(env.Data) > 0 && string(env.Data) != "null" {
		if err := json.Unmarshal(env.Data, out); err != nil {
			return fmt.Errorf("ota: invalid response data: %w", err)
		}
	}
	return nil
}

// SystemTime reads the server clock.
func (c *Client) SystemTime(ctx context.Context) (protocol.SystemTime, error) {
	var out protocol.SystemTime
	err := c.do(ctx, http.MethodGet, protocol.PathSystemTime, nil, nil, &out)
	return out, err
}

// AppConfig reads the app configuration for a system manufacturer.
func (c *Client) AppConfig(ctx context.Context, systemManufacturer string) (protocol.AppConfig, error) {
	var out protocol.AppConfig
	q := url.Values{}
	q.Set("systemManufacturer", systemManufacturer)
	err := c.do(ctx, http.MethodGet, protocol.PathConfigApp, q, nil, &out)
	return out, err
}

// Catalog reads the upgrade catalog of the machine.
func (c *Client) Catalog(ctx context.Context, device protocol.DeviceQuery) ([]protocol.CatalogGroup, error) {
	q := url.Values{}
	q.Set("systemManufacturer", device.SystemManufacturer)
	if device.SystemModel != "" {
		q.Set("systemModel", device.SystemModel)
	}
	if device.SystemSku != "" {
		q.Set("systemSku", device.SystemSku)
	}
	if device.BaseBoardProduct != "" {
		q.Set("baseBoardProduct", device.BaseBoardProduct)
	}
	var out []protocol.CatalogGroup
	err := c.do(ctx, http.MethodGet, protocol.PathCatalogDriver, q, nil, &out)
	return out, err
}

// ReportAppUpgrade reports the result of an app update.
func (c *Client) ReportAppUpgrade(ctx context.Context, report protocol.AppUpgradeReport) error {
	return c.do(ctx, http.MethodPost, protocol.PathUpgradeApp, nil, report, nil)
}

// ReportDriverUpgrade reports the result of a driver package update.
func (c *Client) ReportDriverUpgrade(ctx context.Context, report protocol.DriverUpgradeReport) error {
	return c.do(ctx, http.MethodPost, protocol.PathUpgradeDriver, nil, report, nil)
}

// Heartbeat reports that the device runs appVersion.
func (c *Client) Heartbeat(ctx context.Context, heartbeat protocol.Heartbeat) error {
	return c.do(ctx, http.MethodPost, protocol.PathHeartbeat, nil, heartbeat, nil)
}

// SubmitFeedback sends user feedback.
func (c *Client) SubmitFeedback(ctx context.Context, feedback protocol.Feedback) error {
	return c.do(ctx, http.MethodPost, protocol.PathFeedback, nil, feedback, nil)
}

// PresignedUpload asks for a temporary upload URL.
func (c *Client) PresignedUpload(ctx context.Context, directoryCode, fileName string) (protocol.PresignedUpload, error) {
	var out protocol.PresignedUpload
	q := url.Values{}
	q.Set("directoryCode", directoryCode)
	q.Set("fileName", fileName)
	err := c.do(ctx, http.MethodGet, protocol.PathPresignedUpload, q, nil, &out)
	return out, err
}
