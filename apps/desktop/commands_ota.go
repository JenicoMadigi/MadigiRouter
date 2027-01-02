package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/netproxy"

	"github.com/JenicoMadigi/MadigiRouter/ota/client"

	"github.com/QuantumNous/astrlink/desktop/internal/host"
	"github.com/QuantumNous/astrlink/desktop/internal/ota"
)

// registerOTACommands binds the standalone MAR OTA service
// (src/native-host/commands-ota.ts). The service is separate from the MyGo
// app updater in commands_release.go: it speaks the computer-manager OTA API
// and keeps all of its state under <userData>/ota.
func registerOTACommands(h *host.Host) {
	manager := newOTAManager(h)
	h.OnStarted(func() {
		go manager.Run(context.Background())
	})
	mygo.Bind(ota.New(manager))
}

// Update source defaults. MAR upgrades itself from the GitHub Releases of the
// public repository: the latest release tag is the offered version and its
// installer asset is verified against the SHA-256 digest GitHub reports.
// The documented OTA service (superwork.madigi.com/MRA/ota/) stays available
// through the OTA panel or MAR_OTA_SERVER.
const (
	defaultOTAGitHubRepo = client.DefaultGitHubRepo
	defaultOTAServerURL  = "http://superwork.madigi.com/MRA/ota/index.php"
	defaultOTAAppID      = "MAR"
	defaultOTAApiKey     = "860aef00286a085b962dcd20e3988d0e"
)

// newOTAManager builds the OTA manager once the host has its paths. The
// defaults point at GitHub Releases; the MAR_OTA_REPO, MAR_OTA_SERVER,
// MAR_OTA_APP_ID and MAR_OTA_API_KEY environment variables override them and
// seed settings.json on first run; afterwards the OTA panel owns them.
func newOTAManager(h *host.Host) *client.Manager {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Printf("astrlink: unable to resolve the OTA data directory: %v", err)
	}
	transport := netproxy.Transport().Clone()
	settings := client.DefaultSettings()
	settings.Source = client.SourceGitHub
	settings.GitHubRepo = defaultOTAGitHubRepo
	settings.AutoInstall = true
	settings.ServerURL = defaultOTAServerURL
	settings.AppID = defaultOTAAppID
	settings.APIKey = defaultOTAApiKey
	if v := strings.TrimSpace(os.Getenv("MAR_OTA_REPO")); v != "" {
		settings.GitHubRepo = v
	}
	if v := strings.TrimSpace(os.Getenv("MAR_OTA_SERVER")); v != "" {
		settings.Source = client.SourceServer
		settings.ServerURL = v
	}
	if v := strings.TrimSpace(os.Getenv("MAR_OTA_APP_ID")); v != "" {
		settings.AppID = v
	}
	if v := strings.TrimSpace(os.Getenv("MAR_OTA_API_KEY")); v != "" {
		settings.APIKey = v
	}
	return client.NewManager(client.Config{
		AppName:        "MAR",
		CurrentVersion: mygo.App.Version(),
		Platform:       host.PlatformName(),
		Arch:           runtime.GOARCH,
		DataDir:        filepath.Join(dir, "ota"),
		Settings:       settings,
		HTTP:           &http.Client{Transport: transport, Timeout: 45 * time.Second},
		DownloadHTTP:   &http.Client{Transport: transport},
		// Only Windows can run the documented installation methods
		// (exe, msi, powershell, bat, inf); elsewhere manual stays available.
		InstallSupported: runtime.GOOS == "windows",
		Relaunch:         func() { mygo.App.Relaunch() },
		Publish: func(snapshot client.OTAStatus) {
			if main := h.MainWindow(); main != nil {
				if err := host.OtaStatus.Emit(main, snapshot); err != nil {
					log.Printf("astrlink: unable to publish the OTA state: %v", err)
				}
			}
		},
	})
}
