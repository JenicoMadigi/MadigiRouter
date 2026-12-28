package client

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// InstallPlan is what the platform runner needs to install a verified
// package: the documented installationMethod, the entryFile inside the
// extracted package and the parsed commandArgs.
type InstallPlan struct {
	Method string
	// EntryFile is the absolute path of the entry inside Dir.
	EntryFile string
	// Dir is the directory the package was extracted to; installers run
	// with it as their working directory.
	Dir         string
	Args        []string
	PackagePath string
	// Manual is true for installationMethod "manual": nothing is executed
	// and EntryFile tells the user what to run.
	Manual bool
}

const (
	maxExtractEntries = 20000
	maxExtractBytes   = int64(8) << 30
)

// PrepareInstall extracts pkgPath into stagingDir (replacing whatever was
// there) and builds the install plan of rel. A zip archive is extracted and
// entryFile is looked up inside it; any other file is copied and entryFile
// names it (an empty entryFile means the package file itself).
func PrepareInstall(pkgPath string, rel UpdateRelease, stagingDir string) (InstallPlan, error) {
	if err := VerifyFile(pkgPath, rel.FileSize, rel.CheckSum); err != nil {
		return InstallPlan{}, &OpError{Code: "checksum", Detail: err.Error()}
	}
	if err := os.RemoveAll(stagingDir); err != nil {
		return InstallPlan{}, &OpError{Code: "prepare", Detail: err.Error()}
	}
	if err := os.MkdirAll(stagingDir, 0o755); err != nil {
		return InstallPlan{}, &OpError{Code: "prepare", Detail: err.Error()}
	}
	var entry string
	if isZip(pkgPath) {
		if err := extractZip(pkgPath, stagingDir); err != nil {
			return InstallPlan{}, &OpError{Code: "prepare", Detail: err.Error()}
		}
	} else {
		name := packageFileName(rel)
		dst := filepath.Join(stagingDir, name)
		if err := copyFile(pkgPath, dst); err != nil {
			return InstallPlan{}, &OpError{Code: "prepare", Detail: err.Error()}
		}
		entry = name
	}
	want := strings.TrimSpace(rel.EntryFile)
	if want != "" {
		resolved, ok := insideDir(stagingDir, want)
		if !ok {
			return InstallPlan{}, &OpError{Code: "prepare", Detail: "entryFile escapes the package directory"}
		}
		if info, err := os.Stat(resolved); err != nil || info.IsDir() {
			return InstallPlan{}, &OpError{Code: "prepare", Detail: fmt.Sprintf("entryFile %q is not in the package", want)}
		}
		entry = resolved
	} else if entry == "" {
		return InstallPlan{}, &OpError{Code: "prepare", Detail: "package names no entryFile and is not a single file"}
	} else {
		entry = filepath.Join(stagingDir, entry)
	}
	plan := InstallPlan{
		Method:      rel.InstallationMethod,
		EntryFile:   entry,
		Dir:         stagingDir,
		Args:        SplitArgs(rel.CommandArgs),
		PackagePath: pkgPath,
		Manual:      rel.InstallationMethod == "manual",
	}
	return plan, nil
}

func packageFileName(rel UpdateRelease) string {
	if u, err := url.Parse(rel.FileURL); err == nil {
		if base := path.Base(u.Path); base != "" && base != "." && base != "/" {
			if safe, ok := insideDir("root", base); ok {
				_ = safe
				return base
			}
		}
	}
	return "package.bin"
}

// insideDir resolves name inside dir and reports whether the result stays in
// dir. Absolute names and names climbing out with ".." are rejected.
func insideDir(dir, name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", false
	}
	slashed := strings.ReplaceAll(name, "\\", "/")
	if strings.HasPrefix(slashed, "/") {
		return "", false
	}
	if len(slashed) >= 2 && slashed[1] == ':' {
		return "", false
	}
	joined := filepath.Join(dir, filepath.FromSlash(slashed))
	rel, err := filepath.Rel(dir, joined)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	if filepath.IsAbs(rel) {
		return "", false
	}
	return joined, true
}

func isZip(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	var magic [4]byte
	if _, err := io.ReadFull(f, magic[:]); err != nil {
		return false
	}
	return bytes.Equal(magic[:], []byte{'P', 'K', 3, 4}) || binary.LittleEndian.Uint32(magic[:]) == 0x08074b50
}

func extractZip(archive, dir string) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer zr.Close()
	if len(zr.File) > maxExtractEntries {
		return fmt.Errorf("archive has %d entries", len(zr.File))
	}
	var total int64
	for _, f := range zr.File {
		target, ok := insideDir(dir, f.Name)
		if !ok {
			return fmt.Errorf("archive entry %q escapes the package directory", f.Name)
		}
		info := f.FileInfo()
		if info.IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			rc.Close()
			return err
		}
		n, copyErr := io.Copy(out, io.LimitReader(rc, maxExtractBytes-total+1))
		closeErr := out.Close()
		rc.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		total += n
		if total > maxExtractBytes {
			return fmt.Errorf("archive expands past %d bytes", maxExtractBytes)
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// SplitArgs splits a documented commandArgs string into arguments, honouring
// double quotes: /S /quiet becomes ["/S", "/quiet"] and
// /D="C:\Program Files\MAR" becomes [/D=C:\Program Files\MAR].
func SplitArgs(command string) []string {
	var args []string
	var cur strings.Builder
	inQuote := false
	has := false
	for _, r := range command {
		switch {
		case r == '"':
			inQuote = !inQuote
			has = true
		case (r == ' ' || r == '\t' || r == '\n' || r == '\r') && !inQuote:
			if has {
				args = append(args, cur.String())
				cur.Reset()
				has = false
			}
		default:
			cur.WriteRune(r)
			has = true
		}
	}
	if has {
		args = append(args, cur.String())
	}
	return args
}
