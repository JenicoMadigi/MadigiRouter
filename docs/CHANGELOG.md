# Changelog

This document records changes to each official version of MAR. The format follows Keep a Changelog, and the version number follows Semantic Versioning.

> The publishing process will automatically write a new version entry at the top of this document; please do not delete the history manually. Each version of the official Windows installation package, SHA-256 and source code tags must correspond one-to-one.

## [Unreleased]

### Plan

- Deepening of release automation: Release automatically attaches installation packages and verification files, and verifies that the official website and warehouse versions are consistent.
- Privacy policy scene templates and import and export.
- Views of usage and cost trends, breakdown of latency and failure rates.

## [1.1.5] - 2027-01-02

### Description

- OTA verification release: MAR 1.1.5 is the target build offered on GitHub Releases for the full closed-loop OTA test of an installed 1.1.4 (automatic check, verified download, silent `/UPDATE /R` install, relaunch and restored upgrade report).

## [1.1.4] - 2027-01-02

### Description

- OTA: the GitHub Releases channel now installs with the installer protocol `/UPDATE /R`: the setup replaces the running files without questions and starts the freshly installed app again by itself.
- OTA: the installation in progress is persisted as an install intent before the installer runs. When the relaunched build starts, it recognises the installed version, records the upgrade as successful (report shown in the OTA panel) instead of an interrupted error, and only reports `interrupted` when the running version did not change.
- Tests: ota module go test ./... adds TestRestoreAfterInstallerRelaunch and updates the GitHub loop test for `/UPDATE /R`.

## [1.1.3] - 2027-01-02

### Description

- OTA verification release: MAR 1.1.3 is the target build for the end-to-end GitHub Releases OTA closed-loop test (installed 1.1.2 auto-checks GitHub, downloads and verifies the 1.1.3 installer, installs it silently and relaunches as 1.1.3).

## [1.1.2] - 2027-01-02

### Description

- OTA: MAR now upgrades itself directly from GitHub Releases. The OTA client reads the latest release of JenicoMadigi/MadigiRouter, compares its tag with the running version and picks the Windows installer asset.
- OTA: the installer is downloaded with resumable HTTP range requests and verified against the SHA-256 digest GitHub reports for the asset; it is then installed silently (/S), the result is recorded and the app relaunches into the new version without any click (auto_install).
- OTA: new settings source (github|server), github_repo and auto_install; the documented OTA service stays available from the panel; the OTA panel shows the active update source and repository, with zh-CN, en and ja translations.
- Tests: ota module go test ./... covers the GitHub closed loop (check -> download -> verify -> silent install -> result -> relaunch); desktop tsc and OTA vitest 10/10 pass.

## [1.1.1] - 2026-12-29

### Description

- Privacy protection hardening: added the built-in cn_id_card kind (GB 11643-1999 check digit and birth date), enabled by default and auto-filled into existing policies on load, with token-only restoration markers. Local-model mode now pairs the Guard model with the deterministic identity-card rule so a model miss cannot forward a valid ID in plaintext. Built-in regex now covers mainland 11-digit mobile numbers, UnionPay 62-prefix 16-19 digit cards, and IPv4-mapped IPv6. Desktop UI, i18n, audit summaries, OpenAPI and docs were updated.

## [1.1.0] - 2026-12-29

### Description

- Official releases now cover three platforms: Windows 10/11 x64, macOS 13.4+ Intel x64 and Linux Ubuntu 22.04+ x64
- Added `.github/workflows/fork-unix-package.yml`, which builds native macOS Intel (`x86_64`) DMG and `.app.zip` packages on an Intel macOS runner and Ubuntu 22.04 `.deb` and `.tar.gz` packages on an Ubuntu 22.04 runner, and verifies architectures, package dependencies and the glibc 2.35 baseline
- Linux Debian package now requires `libc6 (>= 2.35)` so it installs on Ubuntu 22.04 and newer; verified by installing the package and health-checking the packaged Core on Ubuntu 22.04
- macOS Intel packages are ad-hoc signed and not notarized; right-click → Open on first launch
- Official website download page now lists Windows, macOS Intel and Linux packages with sizes and SHA-256 checksums; Windows installer rebuilt as 1.1.0 alongside the new macOS and Linux packages

## [1.0.5] - 2026-12-28

### Description

- Preconfigured default MAR OTA service so OTA works out of the box
- Desktop app now ships with the default MAR OTA service preconfigured with the public MAR app key (catalog read + telemetry only); publishing packages still requires the separate admin key held by the service operator
- OTA client signatures now cover the documented endpoint path only, so the service can live behind a path-prefixing reverse proxy (for example `/MRA/ota/index.php`); covered by a new client test
- Official site template and OTA deployment notes updated for the proxied service and release 1.0.5

## [1.0.4] - 2026-12-28

### Description

- Standalone OTA module for MAR (ota/ Go module, independent of the AstrLink core)
- Documented computer-manager OTA API: app-service catalog/config/time/heartbeat/feedback/upgrade reports, admin presigned upload and package metadata JSON, response envelope, business codes and signed common headers
- OTA client: catalog check, resumable verified download, documented installation methods, upgrade report with persistent retry, heartbeat and scheduler; settings and state under <userData>/ota
- otad service with /admin/ upload console and mar-ota publish CLI; About page OTA panel in English, Simplified Chinese and Japanese
- Website template and OTA module documentation updated; OTA service deployable behind a path prefix of the official site

## [1.0.3] - 2026-12-28

### Publish products

| Artifact | Size (bytes) | SHA-256 |
| --- | ---: | --- |
| `mar-setup-1.0.3-amd64.exe` | 108,692,058 | `35474b3c489ad17e8026bc31e12a7f4d129e5bc73ed2385b85b68ae180845a99` |

### Description

- Fixed deleting a Claude Code subscription failing with `503 account_credential_store_unavailable`: cancelling or timing out an npm-shimmed `claude auth login` left the real CLI child process running in (and locking) the account's config directory. The CLI process tree is now killed on cancel, stop and timeout (Windows job object / Unix process group).
- Delete errors now distinguish a genuinely unavailable secure credential store (`account_credential_store_unavailable`, 503) from other subscription cleanup failures (`service_delete_failed`, 500).

## [1.0.2] - 2026-12-24

### Publish products

| Artifact | Size (bytes) | SHA-256 |
| --- | ---: | --- |
| `mar-setup-1.0.2-amd64.exe` | 108,656,357 | `36ae7a5d709c00c5e3ed9d25c29043187cce52455e86861602aa385e634a510b` |

### Description

- The current official version. The product version of `MAR.exe` is `1.0.2` (the same origin of `version` of `apps/desktop/package.json`).
- Official Windows 10/11 x64 installation package (NSIS), with built-in local privacy protection, unified upstream access, model routing, four-protocol entry, call records and usage statistics.
- This repository contains the complete source code corresponding to this version, and for the first time releases the Product Requirements Document (PRD), product specifications, architecture design, security policy and fully automated GitHub release process.
- Kernel: AstrLink 0.3.20 (`e617773`); Guard local privacy model `v0.1.3` can be downloaded/imported on demand and is not distributed with the source code repository.

## [1.0.1] - 2026-12-24

### Publish products

| Artifact | Size (bytes) | SHA-256 |
| --- | ---: | --- |
| `mar-setup-1.0.1-amd64.exe` | 108,654,444 | `4f1cd6d878170fb2c15ccac2e65761ad27c1232c0c8103002bf5ba931316e7a0` |

### Description

- MAR 1.0.x installation package revision, as a transitional release before 1.0.2; the corresponding source code is not separately labeled, and historical installation packages are retained in the official download directory for verification and traceability.

## [1.0.0] - 2026-12-23

### Description

- The first official release of MAR (Madigi Router - AstrLink): based on the AstrLink 0.3.20 (`e617773`) core, fully retaining local privacy protection, unified subscription and API access, model routing and failover, four-protocol entry, call records and usage statistics.
- Brand system v3: amber orange `#F08C00` icon and unified brand source, application icon, Windows tray three states, macOS menu bar template, installer and official website assets; product blue `#2F6BFF` theme color.
- The SHA-256 checksum of the official download page is consistent with that of the multi-environment download product.

[Unreleased]: https://github.com/JenicoMadigi/MadigiRouter/compare/v1.1.5...HEAD
[1.1.5]: https://github.com/JenicoMadigi/MadigiRouter/releases/tag/v1.1.5
[1.1.4]: https://github.com/JenicoMadigi/MadigiRouter/releases/tag/v1.1.4
[1.1.3]: https://github.com/JenicoMadigi/MadigiRouter/releases/tag/v1.1.3
[1.1.2]: https://github.com/JenicoMadigi/MadigiRouter/releases/tag/v1.1.2
[1.1.1]: https://github.com/JenicoMadigi/MadigiRouter/releases/tag/v1.1.1
[1.1.0]: https://github.com/JenicoMadigi/MadigiRouter/releases/tag/v1.1.0
[1.0.5]: https://github.com/JenicoMadigi/MadigiRouter/releases/tag/v1.0.5
[1.0.4]: https://github.com/JenicoMadigi/MadigiRouter/releases/tag/v1.0.4
[1.0.3]: https://github.com/JenicoMadigi/MadigiRouter/releases/tag/v1.0.3
[1.0.2]: https://github.com/JenicoMadigi/MadigiRouter/releases/tag/v1.0.2
[1.0.1]: https://github.com/JenicoMadigi/MadigiRouter/releases/tag/v1.0.1
[1.0.0]: https://github.com/JenicoMadigi/MadigiRouter/releases/tag/v1.0.0