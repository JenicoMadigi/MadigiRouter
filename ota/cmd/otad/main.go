// Command otad runs the MAR OTA service: the computer-manager API
// (app-service and admin-service) backed by a local directory.
//
//	otad -addr 127.0.0.1:8090 -data ./ota-data -public-url https://ota.example.com \
//	     -app-id MAR -api-key <key> -site-url https://superwork.madigi.com/MRA/
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
	"github.com/JenicoMadigi/MadigiRouter/ota/server"
)

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func main() {
	addr := flag.String("addr", envOr("MAR_OTA_ADDR", "127.0.0.1:8090"), "listen address")
	data := flag.String("data", envOr("MAR_OTA_DATA", "./ota-data"), "data directory (packages.json, uploads, logs)")
	publicURL := flag.String("public-url", envOr("MAR_OTA_PUBLIC_URL", ""), "external base URL used in download and upload URLs")
	siteURL := flag.String("site-url", envOr("MAR_OTA_SITE_URL", ""), "official website URL returned by config/app")
	appID := flag.String("app-id", envOr("MAR_OTA_APP_ID", ""), "X-App-ID clients must send")
	apiKey := flag.String("api-key", envOr("MAR_OTA_API_KEY", ""), "X-Api-Key of app-service requests (empty = open)")
	adminKey := flag.String("admin-key", envOr("MAR_OTA_ADMIN_KEY", ""), "X-Api-Key of admin-service requests (default: api-key)")
	disableSignature := flag.Bool("disable-signature", false, "accept X-Api-Key without the signature headers (testing only)")
	ttl := flag.Duration("presign-ttl", 300*time.Second, "presigned upload URL lifetime")
	maxUpload := flag.Int64("max-upload", 2<<30, "largest accepted upload in bytes")
	flag.Parse()

	srv, err := server.New(server.Config{
		DataDir:          *data,
		PublicURL:        *publicURL,
		SiteURL:          *siteURL,
		AppID:            *appID,
		APIKey:           *apiKey,
		AdminKey:         *adminKey,
		DisableSignature: *disableSignature,
		PresignTTL:       *ttl,
		MaxUploadBytes:   *maxUpload,
	})
	if err != nil {
		log.Fatalf("otad: %v", err)
	}
	httpServer := &http.Server{Addr: *addr, Handler: srv, ReadHeaderTimeout: 15 * time.Second}
	log.Printf("otad: listening on %s (data %s)", *addr, *data)
	log.Printf("otad: app-service %s, admin-service %s, admin UI /admin/", protocol.AppServicePrefix, protocol.AdminServicePrefix)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdown)
	}()
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("otad: %v", err)
	}
}
