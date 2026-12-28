package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
)

// AdminPresignedUpload asks the admin service for a temporary upload URL.
func (c *Client) AdminPresignedUpload(ctx context.Context, directoryCode, fileName string) (protocol.PresignedUpload, error) {
	var out protocol.PresignedUpload
	q := url.Values{}
	q.Set("directoryCode", directoryCode)
	q.Set("fileName", fileName)
	err := c.do(ctx, http.MethodGet, protocol.PathAdminPresignedUpload, q, nil, &out)
	return out, err
}

// UploadToPresignedURL PUTs body to the uploadUrl returned by a presigned
// upload request. The document uses application/octet-stream for this call.
func (c *Client) UploadToPresignedURL(ctx context.Context, uploadURL string, body io.Reader, size int64) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, body)
	if err != nil {
		return err
	}
	req.ContentLength = size
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := c.http().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var env protocol.Envelope
	if json.Unmarshal(raw, &env) == nil && env.Code != 0 {
		if env.Code == protocol.CodeSuccess && resp.StatusCode == http.StatusOK {
			return nil
		}
		return &APIError{Code: env.Code, Message: env.Message, Status: resp.StatusCode}
	}
	if resp.StatusCode != http.StatusOK {
		return &APIError{Code: protocol.CodeFailed, Message: http.StatusText(resp.StatusCode), Status: resp.StatusCode}
	}
	return nil
}

// AdminPublishPackage publishes package metadata through the admin service.
func (c *Client) AdminPublishPackage(ctx context.Context, req protocol.UploadRequest) error {
	return c.do(ctx, http.MethodPost, protocol.PathAdminDriverUpload, nil, req, nil)
}

// PublishFile runs the complete upload flow of the document: presign, PUT
// the file bytes, then publish the metadata JSON. It returns the upload
// response. checkSum and FileSize are filled in when zero/empty; Identity is
// derived when empty.
func (c *Client) PublishFile(ctx context.Context, req protocol.UploadRequest, directoryCode string, fileName string, open func() (io.ReadCloser, error), size int64, checkSum string) (protocol.PresignedUpload, error) {
	if directoryCode == "" {
		directoryCode = "APP"
	}
	presigned, err := c.AdminPresignedUpload(ctx, directoryCode, fileName)
	if err != nil {
		return presigned, err
	}
	reader, err := open()
	if err != nil {
		return presigned, err
	}
	upErr := c.UploadToPresignedURL(ctx, presigned.UploadURL, reader, size)
	reader.Close()
	if upErr != nil {
		return presigned, fmt.Errorf("upload file: %w", upErr)
	}
	req.FilePath = presigned.FilePath
	req.FileSize = size
	req.CheckSum = strings.ToLower(checkSum)
	if req.DriverGroupID == "" {
		req.DriverGroupID = "software-components"
	}
	if req.PackageType == "" {
		req.PackageType = PackageTypeApp
	}
	if req.DisplayName == "" {
		req.DisplayName = "MAR"
	}
	if req.SystemManufacturer == "" {
		req.SystemManufacturer = "*"
	}
	if req.SystemModel == "" {
		req.SystemModel = "*"
	}
	if req.BaseBoardProduct == "" {
		req.BaseBoardProduct = "*"
	}
	if req.InstallationMethod == "" {
		req.InstallationMethod = "exe"
	}
	if req.EntryFile == "" {
		req.EntryFile = fileName
	}
	if req.PackageIdentity == "" {
		req.PackageIdentity = protocol.PackageIdentity(req.SystemManufacturer, req.SystemModel, req.SystemSku, req.BaseBoardProduct, req.DriverGroupID, req.PackageType, req.DisplayName)
	}
	if errs := req.Validate(); len(errs) > 0 {
		return presigned, errors.New("package metadata is invalid: " + errs[0].Error())
	}
	return presigned, c.AdminPublishPackage(ctx, req)
}
