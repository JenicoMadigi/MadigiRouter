// Package protocol is the wire contract between the MAR OTA client and the
// MAR OTA service. The service implements the computer-manager ("PC Manager")
// open API: every endpoint path, query parameter, JSON body, response envelope
// and business code below follows that API document.
//
// The package has no dependencies outside the Go standard library, so the
// AstrLink core can change without touching the OTA module.
package protocol

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"
)

// Service prefixes of the documented API.
const (
	AppServicePrefix   = "/manager-app-service"
	AdminServicePrefix = "/manager-admin-service"
)

// Endpoints of the app-facing service.
const (
	PathSystemTime      = AppServicePrefix + "/system/time"
	PathConfigApp       = AppServicePrefix + "/config/app"
	PathCatalogDriver   = AppServicePrefix + "/catalog/driver"
	PathUpgradeDriver   = AppServicePrefix + "/upgrade/driver"
	PathUpgradeApp      = AppServicePrefix + "/upgrade/app"
	PathHeartbeat       = AppServicePrefix + "/device/heartbeat"
	PathFeedback        = AppServicePrefix + "/feedback/record"
	PathPresignedUpload = AppServicePrefix + "/oss/presignedUploadUrl"
	PathOSSDownload     = AppServicePrefix + "/agent/oss/download/"
)

// Endpoints of the admin-facing service, plus the presigned PUT target.
const (
	PathAdminPresignedUpload = AdminServicePrefix + "/oss/presignedUploadUrl"
	PathAdminDriverUpload    = AdminServicePrefix + "/version/driver/upload"
	PathPresignedPut         = "/presignedUploadUrl"
)

// Request headers of the documented common parameters.
const (
	HeaderAcceptLanguage = "Accept-Language"
	HeaderEnv            = "X-Env"
	HeaderAPIVersion     = "X-Api-Version"
	HeaderAPIScope       = "X-Api-Scope"
	HeaderAPIWindow      = "X-Api-Window"
	HeaderAPISignature   = "X-Api-Signature"
	HeaderAppID          = "X-App-ID"
	HeaderAPIKey         = "X-Api-Key"
)

// Supported Accept-Language values.
const (
	LangZhCN = "zh-CN"
	LangEnUS = "en-US"
)

// X-Env values.
const (
	EnvNone = "NONE"
	EnvDev  = "DEV"
	EnvTest = "TEST"
	EnvPre  = "PRE"
	EnvProd = "PROD"
)

// Signing version and scopes.
const (
	SignVersion      = "1"
	ScopeAppService  = "app-service"
	ScopeAdminSvcAPI = "admin-service"
)

// Business codes of the response envelope.
type Code int

const (
	CodeSuccess              Code = 2000
	CodeFailed               Code = 5100
	CodeBadRequest           Code = 4000
	CodeUnauthorized         Code = 4010
	CodeInvalidToken         Code = 4011
	CodeInvalidAPIKey        Code = 4012
	CodeInvalidSignature     Code = 4013
	CodeForbidden            Code = 4030
	CodeNotFound             Code = 4040
	CodeTooManyRequests      Code = 4290
	CodeHotParameterLimit    Code = 4291
	CodeMethodNotAllowed     Code = 4400
	CodeUnsupportedMediaType Code = 4401
	CodeInternalError        Code = 5000
	CodeOverloaded           Code = 5030
	CodeUnavailable          Code = 5031
	CodeTimeout              Code = 5040
)

var messages = map[Code][2]string{
	CodeSuccess:              {"成功", "Success"},
	CodeFailed:               {"失败", "Failed"},
	CodeBadRequest:           {"请求参数错误", "Invalid request parameters"},
	CodeUnauthorized:         {"未授权请求", "Unauthorized request"},
	CodeInvalidToken:         {"无效访问令牌", "Invalid access token"},
	CodeInvalidAPIKey:        {"无效API密钥", "Invalid API key"},
	CodeInvalidSignature:     {"无效API签名", "Invalid API signature"},
	CodeForbidden:            {"请求权限不足", "Insufficient permissions"},
	CodeNotFound:             {"请求路径不存在", "Request path not found"},
	CodeTooManyRequests:      {"请求过于频繁", "Too many requests"},
	CodeHotParameterLimit:    {"热点参数限流", "Hot parameter rate limited"},
	CodeMethodNotAllowed:     {"请求方式不支持", "Request method not supported"},
	CodeUnsupportedMediaType: {"内容类型不支持", "Content type not supported"},
	CodeInternalError:        {"系统内部错误", "Internal server error"},
	CodeOverloaded:           {"系统负载过高", "System overloaded"},
	CodeUnavailable:          {"服务暂不可用", "Service unavailable"},
	CodeTimeout:              {"服务请求超时", "Service request timed out"},
}

// Message is the localized message of the code.
func (c Code) Message(lang string) string {
	m, ok := messages[c]
	if !ok {
		if strings.HasPrefix(strings.ToLower(lang), "en") {
			return "Unknown error"
		}
		return "未知错误"
	}
	if strings.HasPrefix(strings.ToLower(lang), "en") {
		return m[1]
	}
	return m[0]
}

// NormalizeLanguage maps an Accept-Language header to a supported value.
func NormalizeLanguage(header string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(header)), "en") {
		return LangEnUS
	}
	return LangZhCN
}

// ValidEnv reports whether env is one of the X-Env values.
func ValidEnv(env string) bool {
	switch env {
	case EnvNone, EnvDev, EnvTest, EnvPre, EnvProd:
		return true
	}
	return false
}

// Envelope is the documented common response wrapper.
type Envelope struct {
	ID        string          `json:"id"`
	Code      Code            `json:"code"`
	Message   string          `json:"message"`
	Timestamp int64           `json:"timestamp"`
	Error     *string         `json:"error"`
	Data      json.RawMessage `json:"data"`
}

// NewTraceID returns a 32-character lower-case hex trace id.
func NewTraceID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return hex.EncodeToString([]byte(time.Now().UTC().Format("20060102150405.000000")))
	}
	return hex.EncodeToString(b[:])
}

// Success wraps data in a 2000 envelope.
func Success(lang string, data any, now time.Time) Envelope {
	var raw json.RawMessage
	if data != nil {
		if encoded, err := json.Marshal(data); err == nil {
			raw = encoded
		}
	}
	return Envelope{
		ID:        NewTraceID(),
		Code:      CodeSuccess,
		Message:   CodeSuccess.Message(lang),
		Timestamp: now.UnixMilli(),
		Error:     nil,
		Data:      raw,
	}
}

// Failure wraps a business failure in a envelope; error stays null because the
// document reserves it for non-production environments.
func Failure(lang string, code Code, now time.Time) Envelope {
	return Envelope{
		ID:        NewTraceID(),
		Code:      code,
		Message:   code.Message(lang),
		Timestamp: now.UnixMilli(),
		Error:     nil,
		Data:      nil,
	}
}
