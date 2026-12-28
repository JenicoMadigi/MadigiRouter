package client

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Downloader fetches the package file of an UpdateRelease into the download cache.
type Downloader struct {
	// HTTP performs the download; nil means http.DefaultClient.
	HTTP *http.Client
	// Auth is the client whose credentials are sent when the file URL has
	// the same origin as the OTA service. Other hosts (a CDN, object
	// storage) never receive the API key.
	Auth *Client
	// Attempts is how many times one file is tried; default 3.
	Attempts int
	// Progress receives the bytes held so far and the expected size. It is
	// called at most every 100ms.
	Progress func(done, total int64)
}

// VerifyFile checks the size and SHA-256 of a downloaded package.
func VerifyFile(path string, size int64, checksum string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if info.Size() != size {
		return fmt.Errorf("file has %d bytes, want %d", info.Size(), size)
	}
	sum := sha256.New()
	if _, err := io.Copy(sum, f); err != nil {
		return err
	}
	got := hex.EncodeToString(sum.Sum(nil))
	if got != strings.ToLower(checksum) {
		return fmt.Errorf("file sha256 is %s, want %s", got, strings.ToLower(checksum))
	}
	return nil
}

// CachedPath is where the verified package of rel is kept.
func CachedPath(dir string, rel UpdateRelease) string {
	return filepath.Join(dir, strings.ToLower(rel.CheckSum)+".pkg")
}

func sameOrigin(fileURL, baseURL string) bool {
	f, err := url.Parse(fileURL)
	if err != nil {
		return false
	}
	b, err := url.Parse(baseURL)
	if err != nil {
		return false
	}
	return strings.EqualFold(f.Scheme, b.Scheme) && strings.EqualFold(f.Host, b.Host)
}

// Fetch downloads rel into dir with HTTP range resume, verifies its size and
// SHA-256 and returns the verified path. A .part file left by an interrupted
// download is resumed.
func (d Downloader) Fetch(ctx context.Context, rel UpdateRelease, dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	final := CachedPath(dir, rel)
	if VerifyFile(final, rel.FileSize, rel.CheckSum) == nil {
		d.progress(rel.FileSize, rel.FileSize)
		return final, nil
	}
	_ = os.Remove(final)
	part := final + ".part"
	attempts := d.Attempts
	if attempts <= 0 {
		attempts = 3
	}
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		err := d.once(ctx, rel, part)
		if err == nil {
			if err := VerifyFile(part, rel.FileSize, rel.CheckSum); err != nil {
				_ = os.Remove(part)
				lastErr = &OpError{Code: "checksum", Detail: err.Error()}
				continue
			}
			if err := os.Rename(part, final); err != nil {
				return "", err
			}
			d.progress(rel.FileSize, rel.FileSize)
			return final, nil
		}
		lastErr = err
		var opErr *OpError
		if errors.As(err, &opErr) && opErr.Code == "checksum" {
			continue
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
	}
	if lastErr == nil {
		lastErr = &OpError{Code: "network", Detail: "download failed"}
	}
	return "", lastErr
}

func (d Downloader) progress(done, total int64) {
	if d.Progress != nil {
		d.Progress(done, total)
	}
}

func (d Downloader) once(ctx context.Context, rel UpdateRelease, part string) error {
	var offset int64
	if info, err := os.Stat(part); err == nil && info.Size() > 0 && info.Size() < rel.FileSize {
		offset = info.Size()
	} else if err == nil && info.Size() >= rel.FileSize {
		_ = os.Remove(part)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rel.FileURL, nil)
	if err != nil {
		return &OpError{Code: "network", Detail: err.Error()}
	}
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	if d.Auth != nil && sameOrigin(rel.FileURL, d.Auth.BaseURL) {
		body := []byte{}
		d.Auth.authorize(req, d.Auth.endpointPath(req.URL.EscapedPath()), req.URL.RawQuery, body)
	}
	client := d.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return &OpError{Code: "network", Detail: err.Error()}
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusPartialContent:
		if offset == 0 {
			return &OpError{Code: "network", Detail: "unexpected partial content"}
		}
	case http.StatusOK:
		offset = 0
	case http.StatusRequestedRangeNotSatisfiable:
		_ = os.Remove(part)
		return &OpError{Code: "network", Detail: "range not satisfiable, restarting"}
	default:
		return &OpError{Code: "network", Detail: fmt.Sprintf("download http %d", resp.StatusCode)}
	}
	flags := os.O_CREATE | os.O_WRONLY
	if offset > 0 {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}
	f, err := os.OpenFile(part, flags, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	done := offset
	lastReport := time.Now()
	buf := make([]byte, 64<<10)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, err := f.Write(buf[:n]); err != nil {
				return err
			}
			done += int64(n)
			if done > rel.FileSize {
				return &OpError{Code: "size", Detail: "download is larger than fileSize"}
			}
			if time.Since(lastReport) >= 100*time.Millisecond {
				lastReport = time.Now()
				d.progress(done, rel.FileSize)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return &OpError{Code: "network", Detail: readErr.Error()}
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	if done != rel.FileSize {
		return &OpError{Code: "network", Detail: fmt.Sprintf("download ended at %d of %d bytes", done, rel.FileSize)}
	}
	d.progress(done, rel.FileSize)
	return nil
}
