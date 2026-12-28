# MAR OTA module

A standalone OTA subsystem for MAR. It is a separate Go module
(`github.com/JenicoMadigi/MadigiRouter/ota`) with no dependency on the AstrLink
core or on the desktop host: the kernel can change freely, the OTA module keeps
its own settings, state, downloads and HTTP contract. The desktop app only wires
it in (`apps/desktop/commands_ota.go`, `internal/ota`, `src/ota/`).

The HTTP contract follows the computer-manager ("PC Manager") open API: the
paths, query parameters, JSON bodies, response envelope, business codes and
common headers are the documented ones.

## Layout

| Path           | Purpose                                                                                                                                    |
| -------------- | ------------------------------------------------------------------------------------------------------------------------------------------ |
| `protocol/`    | Wire contract: paths, headers, codes, envelope, DTOs, enums, signature, version compare, device matching                                   |
| `client/`      | MAR-side OTA client: settings/state, catalog check, resumable verified download, installer runner, upgrade report, heartbeat, scheduler    |
| `server/`      | OTA service implementing the documented app-service and admin-service endpoints on a local directory, plus the upload console at `/admin/` |
| `cmd/otad/`    | Service binary                                                                                                                             |
| `cmd/mar-ota/` | Release CLI: `publish` (presign → PUT → publish metadata JSON) and `catalog`                                                               |

## Endpoints implemented

App-facing (`/manager-app-service`, `X-Api-Scope: app-service`):

| Method | Path                                                                            | Documented purpose                                                    |
| ------ | ------------------------------------------------------------------------------- | --------------------------------------------------------------------- |
| GET    | `/system/time`                                                                  | `data.serverTimeUnixSeconds`                                          |
| GET    | `/config/app?systemManufacturer=`                                               | `params` (including `official_website_<manufacturer>`) and `language` |
| GET    | `/catalog/driver?systemManufacturer=&systemModel=&systemSku=&baseBoardProduct=` | Upgrade catalog JSON: `driverGroupId` → `driverPackageList`           |
| POST   | `/upgrade/app`                                                                  | App update result report (logged to `reports.jsonl`)                  |
| POST   | `/upgrade/driver`                                                               | Driver package update result report                                   |
| POST   | `/device/heartbeat`                                                             | Device heartbeat                                                      |
| POST   | `/feedback/record`                                                              | User feedback                                                         |
| GET    | `/oss/presignedUploadUrl?directoryCode=&fileName=`                              | Temporary upload URL                                                  |
| GET    | `/agent/oss/download/**`                                                        | OSS proxy download of an uploaded file (supports `Range`)             |

Admin-facing (`/manager-admin-service`, `X-Api-Scope: admin-service`):

| Method | Path                                               | Documented purpose                                  |
| ------ | -------------------------------------------------- | --------------------------------------------------- |
| GET    | `/oss/presignedUploadUrl?directoryCode=&fileName=` | Temporary upload URL for a package file             |
| POST   | `/version/driver/upload`                           | Publish package metadata JSON                       |
| PUT    | `/presignedUploadUrl?token=...`                    | The `uploadUrl` returned by either presign endpoint |

Every JSON response is the documented envelope
`{id, code, message, timestamp, error, data}`. `code` is `2000` on success;
failures use the documented table (`4000` bad parameters, `4010`/`4011`/
`4012`/`4013` authorization, `4030`, `4040`, `4290`, `4400`, `4401`, `5000`,
`5030`, `5031`, `5040`). `message` is localized from `Accept-Language` (`zh-CN`
default, `en-US`). `error` stays `null` (the document reserves it for
non-production). API failures are HTTP 200 with the business code; the file
endpoints (`PUT /presignedUploadUrl`, `GET .../agent/oss/download/**`) also use
real HTTP status codes.

## Common headers and signature

Requests send `Accept-Language`, `X-Env` (`NONE|DEV|TEST|PRE|PROD`), `X-App-ID`,
`X-Api-Key` and, when a key is configured, the signature headers
`X-Api-Version: 1`, `X-Api-Scope` and `X-Api-Window` (unix seconds, ±300s):

```
X-Api-Signature = hex(HMAC-SHA256(key,
    METHOD \n escapedPath \n rawQuery \n X-Api-Version \n X-Api-Scope
    \n X-Api-Window \n X-App-ID \n hex(SHA-256(body))))
```

The key is `APIKey` for app-service and `AdminKey` for admin-service (`AdminKey`
defaults to `APIKey`). An empty `APIKey` leaves the app service open for local
development; `-disable-signature` on `otad` accepts the key without the
signature headers (tests only). Presigned upload URLs carry their own HMAC token
and expire after `PresignTTL` (default 300s, `expiresIn`).

## MAR conventions on top of the document

- `packageType` is open in the document (`driver`, `extension` in its examples).
  MAR application updates use `packageType: "app"`;
  `driverGroupId: "software-components"`. The client only installs `app`
  packages.
- `driverVersion` carries the application version (e.g. `1.0.4`); `driverDate`
  is `YYYY-MM-DD`; `installationMethod` is one of `powershell`, `exe`, `msi`,
  `bat`, `inf`, `manual`; `entryFile` is the entry inside the package (a zip is
  extracted safely first) or the package file itself; `commandArgs` is parsed
  like a Windows command line (double quotes group arguments).
- `systemManufacturer`, `systemModel`, `systemSku` and `baseBoardProduct` select
  the machines a package targets. The document has no wildcard, so the OTA
  service treats an empty value or `*` as "any machine" (publish an app update
  with `-manufacturer "*" -model "*" -board "*"`).
- `packageIdentity` is a 64-character lower-case SHA-256. When omitted the CLI
  and the upload console derive it from
  `manufacturer, model, sku, board, group, packageType, displayName`
  (`protocol.PackageIdentity`, `\x1f`-joined, lower-cased). Publishing the same
  identity again replaces the previous version.
- `fileUrl` points at the documented OSS proxy download endpoint
  (`/manager-app-service/agent/oss/download/<filePath>`); `checkSum` is the
  lower-case SHA-256 of the file and `fileSize` its byte size. The admin upload
  endpoint verifies both against the stored file before publishing.
- The service also rewrites `catalog.json` in its data directory after every
  publish: the same JSON the catalog endpoint returns, without a device filter.

## Client behaviour

1. `Check` reads `system/time` (stores the clock skew), then `catalog/driver`
   with the machine identity (Windows: BIOS registry values; elsewhere a
   platform default), sends `device/heartbeat` and picks the newest `app`
   package whose `driverVersion` is newer than the running version.
2. `Download` resumes (`Range`) into `downloads/<checkSum>.pkg.part`, verifies
   size and SHA-256, and only then keeps the verified `.pkg`.
3. `Install` extracts the package into `staging/<checkSum>` (zip-slip safe),
   resolves `entryFile` and runs `installationMethod` (`exe`, `msi` via
   `msiexec /i`, `powershell -File`, `bat` via `cmd /c`, `inf` via `pnputil`,
   `manual` only explains the entry file). Exit code `0` or `3010` is success;
   output goes to `logs/install.log`; a silent install relaunches the app.
4. The result is reported through `POST /upgrade/app` (`appVersion` = the
   installed version). The report is persisted first in `state.json`
   (`pending_report`) and retried at the next start, check or `Report` call
   until the service accepts it, so a failed network never loses the result.
5. `Run` schedules automatic checks every `AutoCheckInterval` (6h) after
   `FirstCheckDelay` (15s), delivers a pending report and sends a heartbeat on
   start, and downloads automatically when `AutoDownload` is on.

Data directory (`<userData>/ota` in the desktop app):

| File                                         | Content                                                                                              |
| -------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `settings.json`                              | `server_url`, `app_id`, `api_key`, `auto_check`, `auto_download`, `language`, `env`, `share_serial`  |
| `state.json`                                 | phase, offered release, progress, last check/skew/heartbeat, pending report, last report, last error |
| `downloads/`, `staging/`, `logs/install.log` | caches and installer output                                                                          |

The API key never appears in a snapshot: the UI only sees `api_key_set` and
`api_key_hint`. `serialNumber` is sent only when `share_serial` is on. Auth
headers are attached to download URLs only when the URL has the same origin as
the OTA service.

Desktop wiring: `commands_ota.go` builds the `client.Manager` from
`mygo.App.Version()`, `mygo.PathUserData()` and the system proxy transport,
publishes every snapshot as the `ota-status` event and binds the service as
`OTA` (`src/mygo.ts`, generated by `bun scripts/mygo.mjs generate`).
`MAR_OTA_SERVER`, `MAR_OTA_APP_ID` and `MAR_OTA_API_KEY` seed `settings.json` on
first run; afterwards the OTA panel in About (Settings) owns it.

## Running the service

```powershell
cd ota
go run ./cmd/otad -addr 127.0.0.1:8090 -data ./ota-data `
  -public-url https://ota.example.com -app-id MAR -api-key <key> `
  -site-url https://superwork.madigi.com/MRA/
```

Flags fall back to `MAR_OTA_ADDR`, `MAR_OTA_DATA`, `MAR_OTA_PUBLIC_URL`,
`MAR_OTA_APP_ID`, `MAR_OTA_API_KEY`, `MAR_OTA_ADMIN_KEY`, `MAR_OTA_SITE_URL`.
`GET /healthz` reports liveness and the package count. `GET /admin/` is a
self-contained upload console: it presigns with WebCrypto-signed admin requests,
PUTs the chosen file, fills `filePath`, `fileSize` and `checkSum` automatically,
publishes the metadata JSON and previews the catalog a client receives.

### Deployment behind a path prefix (superwork.madigi.com/MRA/)

The production service runs as the `jenico` user on 182.16.16.21, loopback
only, and is published through a small PHP proxy because that user cannot edit
the host's nginx configuration:

| Item | Location |
| --- | --- |
| `otad` (linux/amd64) | `/home/jenico/ota/otad`, data `/home/jenico/ota-data` |
| Environment (`MAR_OTA_APP_ID`, `MAR_OTA_API_KEY`, `MAR_OTA_SITE_URL`) | `/home/jenico/ota/otad.env` (0600) |
| Keepalive | `ota/deploy/start-otad.sh` from cron (`@reboot` and every 2 minutes) |
| Proxy | `ota/deploy/superwork-proxy.php` → `/home/jenico/www/MRA/ota/index.php` |

The client's `server_url` is then
`http://superwork.madigi.com/MRA/ota/index.php` (or `https://`), and
`MAR_OTA_PUBLIC_URL` is the same value so download and presigned upload URLs
come back through the proxy. Signatures cover the documented endpoint path,
not the proxy prefix; `client.Client.endpointPath` strips the base path of
`BaseURL` for absolute download URLs.

The desktop app ships this URL as its default OTA service (`commands_ota.go`,
`defaultOTAServerURL` / `defaultOTAAppID` / `defaultOTAApiKey`), so a fresh
install checks the catalog without any setup. That app key only reads the
catalog and posts telemetry; `MAR_OTA_ADMIN_KEY` on the server is a separate
secret required to upload files or publish packages.

## Publishing a release

```powershell
go run ./cmd/mar-ota publish -server https://ota.example.com -app-id MAR -api-key <key> `
  -file mar-setup-1.0.4-amd64.exe -version 1.0.4 -date 2026-12-26 `
  -method exe -entry-file mar-setup-1.0.4-amd64.exe -args /S
go run ./cmd/mar-ota catalog -server https://ota.example.com -app-id MAR -api-key <key> `
  -manufacturer LENOVO -model 82XX
```

`publish` computes the SHA-256 and size itself, presigns, uploads the file,
derives `packageIdentity` when `-identity` is empty and posts the metadata JSON.
Use `-method powershell -entry-file tools/Install.ps1` with a zip archive for
scripted packages.

## Tests

```powershell
cd ota
go vet ./...
go test ./...
```

`protocol` covers codes, envelope, versions, identity, device matching,
signature and upload validation; `server` runs the full uploaded-catalog-
download flow and every documented error code through the real client; `client`
runs check → download → install → report against a live test server, including
zip/powershell packages, checksum tampering, auth failures, persistence,
scheduler, pending-report retry and zip-slip safety.
