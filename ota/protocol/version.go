package protocol

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

// validHex reports whether s is n lower-case hexadecimal characters.
func validHex(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

// ValidCheckSum reports whether s is a lower-case SHA-256 hex digest.
func ValidCheckSum(s string) bool { return validHex(s, 64) }

// ValidDate reports whether s is a YYYY-MM-DD date.
func ValidDate(s string) bool {
	if len(s) != 10 {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// SHA256Hex is the lower-case SHA-256 digest of data.
func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// PackageIdentity derives a stable 64-character lower-case identity for a
// package lineage. Versions are excluded so an upgrade keeps the identity of
// the package it replaces.
func PackageIdentity(manufacturer, model, sku, board, group, packageType, displayName string) string {
	norm := func(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
	parts := []string{
		norm(manufacturer), norm(model), norm(sku), norm(board),
		norm(group), norm(packageType), norm(displayName),
	}
	return SHA256Hex([]byte(strings.Join(parts, "\x1f")))
}

// CompareVersions orders two dotted versions: each dot-separated part is
// compared by its leading integer, a pre-release suffix ("-rc1") sorts before
// the release, and build metadata ("+build") is ignored. Missing parts count
// as zero, so 1.2 == 1.2.0.
func CompareVersions(a, b string) int {
	pa, preA := splitVersion(a)
	pb, preB := splitVersion(b)
	n := len(pa)
	if len(pb) > n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		va, vb := 0, 0
		if i < len(pa) {
			va = pa[i]
		}
		if i < len(pb) {
			vb = pb[i]
		}
		if va != vb {
			if va < vb {
				return -1
			}
			return 1
		}
	}
	if preA == preB {
		return 0
	}
	if preA == "" {
		return 1
	}
	if preB == "" {
		return -1
	}
	if preA < preB {
		return -1
	}
	return 1
}

// splitVersion returns the numeric parts and the pre-release suffix.
func splitVersion(v string) ([]int, string) {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(strings.TrimPrefix(v, "v"), "V")
	if i := strings.IndexByte(v, '+'); i >= 0 {
		v = v[:i]
	}
	pre := ""
	if i := strings.IndexByte(v, '-'); i >= 0 {
		pre = strings.ToLower(v[i+1:])
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		n := 0
		for _, r := range p {
			if r < '0' || r > '9' {
				break
			}
			n = n*10 + int(r-'0')
			if n > 1<<30 {
				break
			}
		}
		out = append(out, n)
	}
	return out, pre
}

// IsNewer reports whether candidate is a newer version than current.
func IsNewer(candidate, current string) bool {
	return CompareVersions(candidate, current) > 0
}

// ParseVersionParts returns up to three leading integers of a version, for
// display; ok is false when the version has no numeric part.
func ParseVersionParts(v string) (major, minor, patch int, ok bool) {
	parts, _ := splitVersion(v)
	if len(parts) == 0 {
		return 0, 0, 0, false
	}
	major = parts[0]
	if len(parts) > 1 {
		minor = parts[1]
	}
	if len(parts) > 2 {
		patch = parts[2]
	}
	return major, minor, patch, true
}

// FormatInt is a small helper for header values.
func FormatInt(n int64) string { return strconv.FormatInt(n, 10) }
