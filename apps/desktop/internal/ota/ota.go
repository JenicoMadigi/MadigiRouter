// Package ota wires the standalone MAR OTA module
// (github.com/JenicoMadigi/MadigiRouter/ota) to the desktop host.
//
// Nothing here imports the AstrLink core: the OTA module keeps its own
// settings.json, state.json and download cache under <userData>/ota and talks
// to the OTA service only through the documented HTTP API. When the kernel
// changes, only commands_ota.go (which builds the Manager) needs a look; the
// OTA module itself stays as it is.
package ota

import (
	"context"
	"encoding/json"

	"github.com/JenicoMadigi/MadigiRouter/ota/client"
)

// OTA is the service bound by mygo (`OTA` in src/mygo.ts).
type OTA struct {
	manager *client.Manager
}

// New wraps a manager for the frontend.
func New(m *client.Manager) *OTA { return &OTA{manager: m} }

// Status is the current OTA state.
func (o *OTA) Status(ctx context.Context) (client.OTAStatus, error) {
	return o.manager.Status(ctx)
}

// Check asks the OTA service for an update now.
func (o *OTA) Check(ctx context.Context) (client.OTAStatus, error) {
	return o.manager.Check(ctx)
}

// Download fetches and verifies the offered update.
func (o *OTA) Download(ctx context.Context) (client.OTAStatus, error) {
	return o.manager.Download(ctx)
}

// Install runs the installer of the verified update in the background.
func (o *OTA) Install(ctx context.Context) (client.OTAStatus, error) {
	return o.manager.Install(ctx)
}

// Report retries delivery of an upgrade result that is still queued.
func (o *OTA) Report(ctx context.Context) (client.OTAStatus, error) {
	return o.manager.Report(ctx)
}

// Heartbeat sends the device heartbeat now.
func (o *OTA) Heartbeat(ctx context.Context) (client.OTAStatus, error) {
	return o.manager.Heartbeat(ctx)
}

// SaveSettings stores the OTA panel's settings.
func (o *OTA) SaveSettings(ctx context.Context, input json.RawMessage) (client.OTAStatus, error) {
	return o.manager.SaveSettings(ctx, input)
}
