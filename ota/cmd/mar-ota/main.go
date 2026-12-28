// Command mar-ota publishes MAR releases to an OTA service and inspects the
// catalog. It speaks the documented admin-service and app-service APIs with
// the same signed requests as the client.
//
//	mar-ota publish -server https://ota.example.com -app-id MAR -api-key <key> \
//	    -file mar-setup-1.0.4-amd64.exe -version 1.0.4 -args /S
//	mar-ota catalog -server https://ota.example.com -app-id MAR -api-key <key> -manufacturer LENOVO -model 82xx
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/JenicoMadigi/MadigiRouter/ota/client"
	"github.com/JenicoMadigi/MadigiRouter/ota/protocol"
)

const version = "1.0.0"

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: mar-ota <publish|catalog|version> [flags]")
	fmt.Fprintln(os.Stderr, "  publish  upload a package file and publish its metadata JSON")
	fmt.Fprintln(os.Stderr, "  catalog  fetch GET /manager-app-service/catalog/driver and print it")
	fmt.Fprintln(os.Stderr, "  version  print the tool version")
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "publish":
		runPublish(os.Args[2:])
	case "catalog":
		runCatalog(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Printf("mar-ota %s\n", version)
	default:
		usage()
		os.Exit(2)
	}
}

func runPublish(args []string) {
	fs := flag.NewFlagSet("publish", flag.ExitOnError)
	serverURL := fs.String("server", envOr("MAR_OTA_SERVER", ""), "OTA service base URL")
	appID := fs.String("app-id", envOr("MAR_OTA_APP_ID", "MAR"), "X-App-ID")
	apiKey := fs.String("api-key", envOr("MAR_OTA_API_KEY", ""), "X-Api-Key (admin)")
	file := fs.String("file", "", "package file to upload (required)")
	directoryCode := fs.String("directory-code", "APP", "storage directory code of the presigned upload")
	ver := fs.String("version", "", "driverVersion published to clients, e.g. 1.0.4 (required)")
	date := fs.String("date", "", "driverDate YYYY-MM-DD (default today, UTC)")
	manufacturer := fs.String("manufacturer", "*", "systemManufacturer (* = every machine)")
	model := fs.String("model", "*", "systemModel (* = every model)")
	sku := fs.String("sku", "", "systemSku")
	board := fs.String("board", "*", "baseBoardProduct (* = every board)")
	displayName := fs.String("display-name", "MAR", "displayName")
	packageType := fs.String("package-type", client.PackageTypeApp, "packageType (app = MAR application update)")
	group := fs.String("group", "software-components", "driverGroupId")
	method := fs.String("method", "exe", "installationMethod: powershell, exe, msi, bat, inf, manual")
	entryFile := fs.String("entry-file", "", "entryFile (default: the file name)")
	commandArgs := fs.String("args", "", "commandArgs, e.g. /S")
	identity := fs.String("identity", "", "packageIdentity (default: derived from the target fields)")
	hardware := fs.String("hardware-ids", "", "comma-separated hardwareIds")
	projectCode := fs.String("project-code", "", "projectCode")
	remark := fs.String("remark", "", "remark")
	timeout := fs.Duration("timeout", 30*time.Minute, "upload timeout")
	fs.Parse(args)

	if *serverURL == "" || *file == "" || *ver == "" {
		fs.Usage()
		os.Exit(2)
	}
	if *date == "" {
		*date = time.Now().UTC().Format("2006-01-02")
	}
	f, err := os.Open(*file)
	if err != nil {
		fatal(err)
	}
	sum := sha256.New()
	size, err := io.Copy(sum, f)
	f.Close()
	if err != nil {
		fatal(err)
	}
	checksum := hex.EncodeToString(sum.Sum(nil))
	c := &client.Client{BaseURL: *serverURL, AppID: *appID, APIKey: *apiKey, Language: protocol.LangZhCN, Env: protocol.EnvProd}
	req := protocol.UploadRequest{
		ProjectCode:        *projectCode,
		SystemManufacturer: *manufacturer,
		SystemModel:        *model,
		SystemSku:          *sku,
		BaseBoardProduct:   *board,
		HardwareIDs:        splitList(*hardware),
		DriverGroupID:      *group,
		DisplayName:        *displayName,
		PackageIdentity:    strings.ToLower(strings.TrimSpace(*identity)),
		PackageType:        *packageType,
		DriverDate:         *date,
		DriverVersion:      *ver,
		InstallationMethod: *method,
		EntryFile:          *entryFile,
		FilePath:           "",
		FileSize:           size,
		CheckSum:           checksum,
	}
	if *commandArgs != "" {
		req.CommandArgs = commandArgs
	}
	if *remark != "" {
		req.Remark = remark
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	name := filepath.Base(*file)
	presigned, err := c.PublishFile(ctx, req, *directoryCode, name, func() (io.ReadCloser, error) { return os.Open(*file) }, size, checksum)
	if err != nil {
		fatal(err)
	}
	if req.PackageIdentity == "" {
		req.PackageIdentity = protocol.PackageIdentity(req.SystemManufacturer, req.SystemModel, req.SystemSku, req.BaseBoardProduct, req.DriverGroupID, req.PackageType, req.DisplayName)
	}
	fmt.Printf("uploaded  %s (%d bytes, sha256 %s)\n", presigned.FilePath, size, checksum)
	fmt.Printf("published %s %s packageType=%s identity=%s\n", *displayName, *ver, *packageType, req.PackageIdentity)
}

func runCatalog(args []string) {
	fs := flag.NewFlagSet("catalog", flag.ExitOnError)
	serverURL := fs.String("server", envOr("MAR_OTA_SERVER", ""), "OTA service base URL")
	appID := fs.String("app-id", envOr("MAR_OTA_APP_ID", "MAR"), "X-App-ID")
	apiKey := fs.String("api-key", envOr("MAR_OTA_API_KEY", ""), "X-Api-Key")
	manufacturer := fs.String("manufacturer", "*", "systemManufacturer")
	model := fs.String("model", "", "systemModel")
	sku := fs.String("sku", "", "systemSku")
	board := fs.String("board", "", "baseBoardProduct")
	fs.Parse(args)
	if *serverURL == "" {
		fs.Usage()
		os.Exit(2)
	}
	c := &client.Client{BaseURL: *serverURL, AppID: *appID, APIKey: *apiKey, Language: protocol.LangZhCN, Env: protocol.EnvProd, HTTP: &http.Client{Timeout: 30 * time.Second}}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	groups, err := c.Catalog(ctx, protocol.DeviceQuery{SystemManufacturer: *manufacturer, SystemModel: *model, SystemSku: *sku, BaseBoardProduct: *board})
	if err != nil {
		fatal(err)
	}
	raw, _ := json.MarshalIndent(groups, "", "  ")
	fmt.Println(string(raw))
}

func splitList(value string) []string {
	var out []string
	for _, part := range strings.Split(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "mar-ota:", err)
	os.Exit(1)
}
