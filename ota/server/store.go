package server

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
)

// PackageRecord is one published package: the uploaded metadata plus when it
// was first and last published.
type PackageRecord struct {
	protocol.UploadRequest
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// catalogFile is packages.json on disk.
type catalogFile struct {
	UpdatedAt string          `json:"updatedAt"`
	Packages  []PackageRecord `json:"packages"`
}

// Store keeps the published packages in <DataDir>/packages.json. Uploaded
// files live in <DataDir>/uploads and are addressed by UploadRequest.FilePath.
type Store struct {
	mu       sync.Mutex
	path     string
	updated  string
	packages []PackageRecord
}

// NewStore loads packages.json from dir when it exists.
func NewStore(dir string) (*Store, error) {
	if err := os.MkdirAll(filepath.Join(dir, "uploads"), 0o755); err != nil {
		return nil, err
	}
	s := &Store{path: filepath.Join(dir, "packages.json")}
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	var cf catalogFile
	if err := json.Unmarshal(raw, &cf); err != nil {
		return nil, err
	}
	s.packages = cf.Packages
	s.updated = cf.UpdatedAt
	return s, nil
}

// Packages returns a copy of every published package.
func (s *Store) Packages() []PackageRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]PackageRecord, len(s.packages))
	copy(out, s.packages)
	return out
}

// Upsert publishes req: a package with the same packageIdentity is replaced
// in place, so republishing a version updates it.
func (s *Store) Upsert(req protocol.UploadRequest, now time.Time) (created bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	stamp := now.UTC().Format(time.RFC3339)
	created = true
	for i := range s.packages {
		if s.packages[i].PackageIdentity == req.PackageIdentity {
			rec := s.packages[i]
			rec.UploadRequest = req
			rec.UpdatedAt = stamp
			s.packages[i] = rec
			created = false
			break
		}
	}
	if created {
		s.packages = append(s.packages, PackageRecord{UploadRequest: req, CreatedAt: stamp, UpdatedAt: stamp})
	}
	s.updated = stamp
	raw, err := json.MarshalIndent(catalogFile{UpdatedAt: s.updated, Packages: s.packages}, "", "  ")
	if err != nil {
		return created, err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return created, err
	}
	return created, os.Rename(tmp, s.path)
}

// Catalog builds the documented catalog response: packages grouped by
// driverGroupId (in the documented enum order), filtered to the device.
// Packages whose manufacturer, model, sku or board are empty or "*" apply to
// every device.
func (s *Store) Catalog(device protocol.DeviceQuery, baseURL string) []protocol.CatalogGroup {
	byGroup := map[string][]protocol.Package{}
	for _, rec := range s.Packages() {
		if !protocol.ManufacturerMatches(rec.SystemManufacturer, device.SystemManufacturer) {
			continue
		}
		pkg := packageOf(rec, baseURL)
		if !protocol.PackageMatches(pkg, device) {
			continue
		}
		byGroup[rec.DriverGroupID] = append(byGroup[rec.DriverGroupID], pkg)
	}
	groups := make([]protocol.CatalogGroup, 0, len(byGroup))
	for _, id := range protocol.DriverGroupIDs {
		pkgs := byGroup[id]
		if len(pkgs) == 0 {
			continue
		}
		sort.SliceStable(pkgs, func(i, j int) bool {
			if pkgs[i].DisplayName != pkgs[j].DisplayName {
				return pkgs[i].DisplayName < pkgs[j].DisplayName
			}
			return protocol.CompareVersions(pkgs[i].DriverVersion, pkgs[j].DriverVersion) > 0
		})
		groups = append(groups, protocol.CatalogGroup{DriverGroupID: id, DriverPackageList: pkgs})
	}
	return groups
}

// packageOf turns a stored record into the documented catalog package.
func packageOf(rec PackageRecord, baseURL string) protocol.Package {
	hardware := rec.HardwareIDs
	if hardware == nil {
		hardware = []string{}
	}
	return protocol.Package{
		SystemModel:        rec.SystemModel,
		SystemSku:          rec.SystemSku,
		BaseBoardProduct:   rec.BaseBoardProduct,
		HardwareIDs:        hardware,
		DisplayName:        rec.DisplayName,
		PackageIdentity:    rec.PackageIdentity,
		PackageType:        rec.PackageType,
		ExtensionID:        rec.ExtensionID,
		DriverDate:         rec.DriverDate,
		DriverVersion:      rec.DriverVersion,
		InstallationMethod: rec.InstallationMethod,
		EntryFile:          rec.EntryFile,
		CommandArgs:        rec.CommandArgs,
		FileURL:            downloadURL(baseURL, rec.FilePath),
		FileSize:           rec.FileSize,
		CheckSum:           strings.ToLower(rec.CheckSum),
	}
}

// downloadURL is the documented OSS proxy download URL of a stored file.
func downloadURL(baseURL, filePath string) string {
	base := strings.TrimRight(baseURL, "/")
	segments := strings.Split(strings.TrimPrefix(filePath, "/"), "/")
	for i, seg := range segments {
		segments[i] = escapePathSegment(seg)
	}
	return base + protocol.PathOSSDownload + strings.Join(segments, "/")
}

// escapePathSegment percent-encodes a path segment, keeping unreserved
// characters and the sub-delims browsers leave alone.
func escapePathSegment(seg string) string {
	const hexDigits = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(seg); i++ {
		c := seg[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hexDigits[c>>4])
		b.WriteByte(hexDigits[c&0x0f])
	}
	return b.String()
}
