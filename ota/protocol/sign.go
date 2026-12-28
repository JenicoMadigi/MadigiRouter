package protocol

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
)

// SignatureWindow is how far X-Api-Window may be from the server clock, in
// seconds, for a signature to be accepted.
const SignatureWindow = 300

// CanonicalString builds the string signed by X-Api-Signature:
//
//	METHOD \n path \n rawQuery \n X-Api-Version \n X-Api-Scope \n X-Api-Window \n X-App-ID \n sha256(body)
//
// where sha256(body) is the lower-case hex digest of the request body (the
// digest of an empty body for GET).
func CanonicalString(method, path, rawQuery, version, scope, window, appID string, body []byte) string {
	sum := sha256.Sum256(body)
	return strings.Join([]string{
		strings.ToUpper(method), path, rawQuery, version, scope, window, appID, hex.EncodeToString(sum[:]),
	}, "\n")
}

// Sign returns the lower-case hex HMAC-SHA256 of the canonical string.
func Sign(secret, method, path, rawQuery, version, scope, window, appID string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(CanonicalString(method, path, rawQuery, version, scope, window, appID, body)))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifySignature checks a signature in constant time.
func VerifySignature(secret, signature, method, path, rawQuery, version, scope, window, appID string, body []byte) bool {
	want := Sign(secret, method, path, rawQuery, version, scope, window, appID, body)
	return hmac.Equal([]byte(want), []byte(strings.ToLower(strings.TrimSpace(signature))))
}

// WindowFresh reports whether window (unix seconds) is within SignatureWindow
// of now.
func WindowFresh(window string, nowUnix int64) bool {
	n, err := strconv.ParseInt(strings.TrimSpace(window), 10, 64)
	if err != nil {
		return false
	}
	diff := nowUnix - n
	if diff < 0 {
		diff = -diff
	}
	return diff <= SignatureWindow
}
