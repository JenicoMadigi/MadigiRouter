package client

import "errors"

// OpError is a failure of a local OTA operation (download, verification,
// installation). Code is a stable identifier the UI shows next to the
// localized detail: network, checksum, size, prepare, install, install_failed,
// manual, unsupported, internal.
type OpError struct {
	Code   string
	Detail string
}

func (e *OpError) Error() string { return e.Detail }

// ErrManualInstall is returned when the package asks for manual installation.
var ErrManualInstall = errors.New("manual installation required")

// CodeOf returns the stable error code of err.
func CodeOf(err error) string {
	var opErr *OpError
	if errors.As(err, &opErr) {
		return opErr.Code
	}
	if errors.Is(err, ErrManualInstall) {
		return "manual"
	}
	return "internal"
}
