package client

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
)

// PackageTypeApp is the packageType of an application update published
// through the documented driver catalog. The document leaves packageType
// open (its examples use "driver" and "extension"); MAR OTA packages use
// "app" and are the only ones this client installs.
const PackageTypeApp = "app"

// UpdateRelease is the catalog package offered to this installation, in the form
// the UI and the persisted state use.
type UpdateRelease struct {
	Version            string `json:"version"`
	Date               string `json:"date"`
	DisplayName        string `json:"display_name"`
	DriverGroupID      string `json:"driver_group_id"`
	PackageType        string `json:"package_type"`
	PackageIdentity    string `json:"package_identity"`
	InstallationMethod string `json:"installation_method"`
	EntryFile          string `json:"entry_file"`
	CommandArgs        string `json:"command_args"`
	FileURL            string `json:"file_url"`
	FileSize           int64  `json:"file_size"`
	CheckSum           string `json:"check_sum"`
	SystemModel        string `json:"system_model"`
	SystemSku          string `json:"system_sku"`
	BaseBoardProduct   string `json:"base_board_product"`
}

// NewRelease converts a documented catalog package into an UpdateRelease.
func NewRelease(pkg protocol.Package) UpdateRelease {
	args := ""
	if pkg.CommandArgs != nil {
		args = *pkg.CommandArgs
	}
	return UpdateRelease{
		Version:            pkg.DriverVersion,
		Date:               pkg.DriverDate,
		DisplayName:        pkg.DisplayName,
		DriverGroupID:      "",
		PackageType:        pkg.PackageType,
		PackageIdentity:    pkg.PackageIdentity,
		InstallationMethod: pkg.InstallationMethod,
		EntryFile:          pkg.EntryFile,
		CommandArgs:        args,
		FileURL:            pkg.FileURL,
		FileSize:           pkg.FileSize,
		CheckSum:           strings.ToLower(pkg.CheckSum),
		SystemModel:        pkg.SystemModel,
		SystemSku:          pkg.SystemSku,
		BaseBoardProduct:   pkg.BaseBoardProduct,
	}
}

// Validate checks that the package can be downloaded and installed.
func (r UpdateRelease) Validate() error {
	if strings.TrimSpace(r.Version) == "" {
		return errors.New("package has no driverVersion")
	}
	if r.PackageType != PackageTypeApp {
		return fmt.Errorf("packageType %q is not an application update", r.PackageType)
	}
	if !protocol.ValidCheckSum(strings.ToLower(r.CheckSum)) {
		return errors.New("package checkSum is not a SHA-256 digest")
	}
	if r.FileSize <= 0 {
		return errors.New("package fileSize must be greater than 0")
	}
	u, err := url.Parse(r.FileURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("package fileUrl %q is not an http(s) URL", r.FileURL)
	}
	if !protocol.ValidInstallationMethod(r.InstallationMethod) {
		return fmt.Errorf("installationMethod %q is not documented", r.InstallationMethod)
	}
	if r.PackageIdentity == "" {
		return errors.New("package has no packageIdentity")
	}
	return nil
}

// SelectRelease walks the documented catalog and returns the newest app
// package for the device whose driverVersion is newer than current. It
// returns nil when the installation is up to date.
func SelectRelease(groups []protocol.CatalogGroup, device protocol.DeviceQuery, current string) (*UpdateRelease, error) {
	var best *UpdateRelease
	for _, group := range groups {
		for _, pkg := range group.DriverPackageList {
			if !strings.EqualFold(strings.TrimSpace(pkg.PackageType), PackageTypeApp) {
				continue
			}
			if !protocol.PackageMatches(pkg, device) {
				continue
			}
			rel := NewRelease(pkg)
			rel.DriverGroupID = group.DriverGroupID
			if err := rel.Validate(); err != nil {
				if protocol.IsNewer(rel.Version, current) {
					return nil, fmt.Errorf("invalid update package %s: %w", rel.Version, err)
				}
				continue
			}
			if !protocol.IsNewer(rel.Version, current) {
				continue
			}
			if best == nil || protocol.CompareVersions(rel.Version, best.Version) > 0 {
				copied := rel
				best = &copied
			}
		}
	}
	return best, nil
}
