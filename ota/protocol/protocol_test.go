package protocol

import (
	"strings"
	"testing"
	"time"
)

func TestCodeMessages(t *testing.T) {
	if CodeSuccess.Message(LangZhCN) != "成功" || CodeSuccess.Message(LangEnUS) != "Success" {
		t.Fatalf("unexpected success messages")
	}
	if CodeInvalidSignature.Message(LangZhCN) != "无效API签名" || CodeInvalidSignature.Message("en-US,en;q=0.9") != "Invalid API signature" {
		t.Fatalf("unexpected signature messages")
	}
	if Code(9999).Message(LangZhCN) != "未知错误" {
		t.Fatalf("unknown code must have a fallback message")
	}
	if NormalizeLanguage("en-GB") != LangEnUS || NormalizeLanguage("") != LangZhCN || NormalizeLanguage("zh-CN") != LangZhCN {
		t.Fatalf("language normalization is wrong")
	}
}

func TestEnvelope(t *testing.T) {
	now := time.Unix(1795564800, 0)
	ok := Success(LangZhCN, SystemTime{ServerTimeUnixSeconds: 1795564800}, now)
	if ok.Code != 2000 || ok.Message != "成功" || ok.Error != nil || len(ok.ID) != 32 || ok.Timestamp != now.UnixMilli() {
		t.Fatalf("unexpected success envelope: %+v", ok)
	}
	if !strings.Contains(string(ok.Data), "1795564800") {
		t.Fatalf("data not encoded: %s", ok.Data)
	}
	empty := Success(LangEnUS, nil, now)
	if string(empty.Data) != "null" && len(empty.Data) != 0 {
		t.Fatalf("nil data must encode as null, got %q", empty.Data)
	}
	bad := Failure(LangEnUS, CodeNotFound, now)
	if bad.Code != 4040 || bad.Message != "Request path not found" || bad.Error != nil || bad.Data != nil {
		t.Fatalf("unexpected failure envelope: %+v", bad)
	}
}

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.4", "1.0.3", 1},
		{"1.0.3", "1.0.4", -1},
		{"1.0.3", "1.0.3", 0},
		{"1.2", "1.2.0", 0},
		{"v1.10.0", "1.9.9", 1},
		{"2.0.0-rc1", "2.0.0", -1},
		{"2.0.0-rc2", "2.0.0-rc1", 1},
		{"2.0.0+build7", "2.0.0", 0},
		{"1.0.3.1", "1.0.3", 1},
		{"", "1.0.0", -1},
	}
	for _, c := range cases {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
		if IsNewer(c.a, c.b) != (c.want > 0) {
			t.Errorf("IsNewer(%q, %q) disagrees", c.a, c.b)
		}
	}
}

func TestPackageIdentityAndValidation(t *testing.T) {
	id := PackageIdentity("Madigi", "Model 1", "", "", "software-components", "app", "MAR")
	if !ValidCheckSum(id) || !ValidCheckSum(PackageIdentity("Madigi", "Model 1", "", "", "software-components", "app", "MAR")) {
		t.Fatalf("identity must be a lower-case sha256: %q", id)
	}
	if id == PackageIdentity("Madigi", "Model 2", "", "", "software-components", "app", "MAR") {
		t.Fatalf("different targets must have different identities")
	}
	if !ValidDate("2026-12-26") || ValidDate("2026-13-40") || ValidDate("26-12-26") {
		t.Fatalf("date validation is wrong")
	}
	if ValidCheckSum(strings.ToUpper(id)) {
		t.Fatalf("upper-case checksum must be rejected")
	}
}

func TestPackageMatches(t *testing.T) {
	any := Package{SystemModel: "*", SystemSku: "", BaseBoardProduct: "*"}
	device := DeviceQuery{SystemManufacturer: "LENOVO", SystemModel: "82XX", SystemSku: "LENOVO_MT_82XX", BaseBoardProduct: "LNVNB161216"}
	if !PackageMatches(any, device) {
		t.Fatalf("wildcard package must match")
	}
	if !ManufacturerMatches("*", device.SystemManufacturer) || !ManufacturerMatches("", "anything") {
		t.Fatalf("wildcard manufacturer must match")
	}
	specific := Package{SystemModel: "82XX", SystemSku: "*", BaseBoardProduct: "LNVNB161216"}
	if !PackageMatches(specific, device) || !ManufacturerMatches("lenovo", device.SystemManufacturer) {
		t.Fatalf("specific package must match its device case-insensitively")
	}
	if PackageMatches(specific, DeviceQuery{SystemManufacturer: "DELL", SystemModel: "OTHER"}) {
		t.Fatalf("specific package must not match another device")
	}
	if PackageMatches(Package{SystemModel: "82XX"}, DeviceQuery{SystemModel: ""}) {
		t.Fatalf("specific package must not match an unknown model")
	}
}

func TestSignAndWindow(t *testing.T) {
	body := []byte(`{"appVersion":"1.0.4"}`)
	sig := Sign("secret", "post", "/manager-app-service/upgrade/app", "", "1", ScopeAppService, "1795564800", "MAR", body)
	if len(sig) != 64 {
		t.Fatalf("signature must be hex sha256, got %q", sig)
	}
	if !VerifySignature("secret", sig, "POST", "/manager-app-service/upgrade/app", "", "1", ScopeAppService, "1795564800", "MAR", body) {
		t.Fatalf("signature must verify")
	}
	if VerifySignature("other", sig, "POST", "/manager-app-service/upgrade/app", "", "1", ScopeAppService, "1795564800", "MAR", body) {
		t.Fatalf("signature must bind the secret")
	}
	if VerifySignature("secret", sig, "POST", "/manager-app-service/upgrade/app", "", "2", ScopeAppService, "1795564800", "MAR", body) {
		t.Fatalf("signature must bind the version")
	}
	if VerifySignature("secret", sig, "POST", "/manager-app-service/upgrade/app", "", "1", ScopeAppService, "1795564800", "MAR", []byte(`{"appVersion":"9"}`)) {
		t.Fatalf("signature must bind the body")
	}
	if !WindowFresh("1000", 1100) || WindowFresh("1000", 1301) || WindowFresh("1301", 1000) || WindowFresh("x", 1000) {
		t.Fatalf("window freshness is wrong")
	}
}

func TestUploadValidate(t *testing.T) {
	id := PackageIdentity("*", "*", "", "*", "software-components", "app", "MAR")
	valid := UploadRequest{
		SystemManufacturer: "*", SystemModel: "*", BaseBoardProduct: "*",
		DriverGroupID: "software-components", DisplayName: "MAR",
		PackageIdentity: id, PackageType: "app", DriverDate: "2026-12-26", DriverVersion: "1.0.4",
		InstallationMethod: "exe", EntryFile: "mar-setup-1.0.4-amd64.exe", FilePath: "app/20261226/x/mar-setup.exe",
		FileSize: 10, CheckSum: id,
	}
	if errs := valid.Validate(); len(errs) != 0 {
		t.Fatalf("valid upload rejected: %v", errs)
	}
	bad := valid
	bad.DriverGroupID = "apps"
	bad.InstallationMethod = "zip"
	bad.FileSize = 0
	bad.CheckSum = "abc"
	bad.PackageIdentity = "XYZ"
	bad.DriverDate = "26/12/2026"
	if errs := bad.Validate(); len(errs) < 6 {
		t.Fatalf("expected at least 6 field errors, got %v", errs)
	}
}
