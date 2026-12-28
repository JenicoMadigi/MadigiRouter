<!-- markdownlint-configure-file { "MD013": { "tables": false }, "MD033": { "allowed_elements": ["p", "img", "br", "sub", "sup"] }, "MD041": false } -->

<p align="center">
  <img src="assets/branding/astrlink-logo.svg" alt="MAR — Madigi Router - AstrLink" width="112" />
</p>

<h1 align="center">MAR · Madigi Router - AstrLink</h1>

<p align="center">
  <strong>A local privacy gateway for AI agents — sensitive content is detected and redacted on your machine before it reaches any model provider.</strong><br />
  One gateway for subscriptions and APIs, model routing, protocol translation, privacy protection, request records and cost estimates.
</p>

<p align="center">
  <a href="README.md">简体中文</a> · <strong>English</strong> ·
  <a href="docs/PRD.md">PRD</a> ·
  <a href="docs/PRODUCT_SPEC.md">Product Spec</a> ·
  <a href="docs/ARCHITECTURE.md">Architecture</a> ·
  <a href="docs/CHANGELOG.md">Changelog</a>
</p>

<!-- AUTO:OVERVIEW:START -->
**Current version: v1.0.2** · Kernel: AstrLink 0.3.20 (e617773) · Latest release: 2026-12-24 · Official platform: Windows 10/11 x64

[![Version](https://img.shields.io/badge/version-v1.0.2-2F6BFF.svg)](docs/CHANGELOG.md) [![License](https://img.shields.io/badge/license-Apache--2.0%20%7C%20AGPL--3.0-F08C00.svg)](LICENSING.md) [![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-05080F.svg)](#quick-start-official-windows-build)
<!-- AUTO:OVERVIEW:END -->

---

## What is MAR?

**MAR (Madigi Router - AstrLink)** is a desktop local AI privacy gateway by Madigi, built on the
open-source [AstrLink](https://github.com/Calcium-Ion/AstrLink) kernel. It runs a loopback-only
gateway on your computer (`127.0.0.1:8317`), unifies Codex, Claude and Grok subscriptions, major
API providers, Coding Plans and compatible gateways behind one local endpoint, and keeps
**sensitive-data detection, policy decisions, redaction and restoration entirely on-device**.

To agents it is a standard OpenAI Responses, Chat Completions, Anthropic Messages or Gemini
compatible endpoint. To upstream providers it only sends requests that have already been handled
according to your policies — the model completes the task without ever seeing your real secrets,
email addresses, phone numbers, card numbers or internal IP addresses.

## Highlights

- **Privacy by default**: a local rules engine plus the local Guard model detect sensitive entities
  in two channels. Policies support `allow`, `warn`, `block` and `redact`, configurable per entity
  category, allow-list and confidence threshold, with dry-run previews.
- **Reversible placeholders that survive multi-turn chats**: placeholders are derived from a
  device audit key via HKDF and HMAC-stable per "category + value", so the same value maps to the
  same placeholder across turns, sessions and restarts, preserving upstream prefix caches.
  Responses are restored locally, with `CarryRestorer` reassembling placeholders split across SSE
  chunks.
- **No silent failure**: if the local model cannot load or fails to run, the request is rejected
  and recorded — privacy detection is never silently skipped.
- **Subscriptions and APIs in one place**: connect Codex, Claude and Grok subscriptions, major API
  providers, Coding Plans and compatible gateways such as New API; manage accounts, credentials
  and quotas centrally.
- **Model routing and failover**: model-name redirection, provider priority, retries and automatic
  failover, plus provider stickiness for the same conversation.
- **Four ingress protocols**: OpenAI Responses, OpenAI Chat Completions, Anthropic Messages and
  Gemini GenerateContent, with capability-based upstream protocol conversion, SSE, WebSocket and
  outbound proxies.
- **Request records, usage and cost**: SQLite stores requests, session traces, upstream attempts
  and errors; usage and estimated cost are aggregated by provider, model and access token.
  Request body capture is off by default.
- **Desktop host and tray**: a MyGo host manages windows, tray states (running / read by CLI /
  stopped), single instance and launch at login, and keeps the gateway alive when the window is
  hidden to the tray.

## Architecture at a glance

| Layer | Component | Responsibility |
| --- | --- | --- |
| L1 Host | `apps/desktop` (Go + MyGo 0.9.0) | Window, tray, single instance, autostart, system credentials, spawn and supervise `astrlink-core` |
| L2 UI | `apps/desktop/src` (React 19.2.8 + TypeScript 7.0.2, WebView2) | Live requests, providers and quotas, privacy policy editor and dry-run, usage charts, trilingual i18n |
| L3 Gateway core | `core/internal` (Go, single `astrlink-core` process, 52 internal packages) | Ingress auth, model routing, policy enforcement, protocol conversion and streaming, retries/failover, SQLite records and cost, Control API, plugin host |
| L4 Privacy and models | `core/internal/privacy`, `privacymodel`, Rust `privacy-worker` / `classifier-worker` + ONNX Runtime | Rules and Guard model inference, policy actions, verifiable placeholder derivation and restoration |
| L5 Upstream and protocols | `providerapi`, `subscription`, `codingplan`, `accountauth`, `transport`, `networkproxy`, `claudeofficial`, `relaykitbridge` | Provider accounts, transports, outbound proxies and upstream protocol adapters |

Ingress endpoints:

| Protocol | Endpoint |
| --- | --- |
| OpenAI Responses | `POST /v1/responses` |
| OpenAI Chat Completions | `POST /v1/chat/completions` |
| Anthropic Messages | `POST /v1/messages` |
| Gemini GenerateContent | `POST /v1beta/models/{model}:generateContent` |

The Guard local model (`QuantumNous/astrlink-guard` `v0.1.3`) is a compact Chinese/English privacy
model: about 37.1 MB INT8 weights, 10 entity classes (email, phone, account, payment card, IP
address, URL, common secret, private address, private date, private person) and a confidence
threshold of ≥ 0.80. Models are downloaded on demand or imported locally; weights are never
bundled in the repository.

## Quick start (official Windows build)

Requirements: Windows 10/11 x64, WebView2 Runtime, about 400 MB disk space.

1. Download `mar-setup-<version>-amd64.exe` from <https://v1.pc.madigi.com/MRA/>. The current
   official installer is `mar-setup-1.0.2-amd64.exe` (108,656,357 bytes, SHA-256
   `36ae7a5d709c00c5e3ed9d25c29043187cce52455e86861602aa385e634a510b`).
2. Launch **MAR** and add API providers or connect subscription accounts (Codex / Claude / Grok),
   API keys, Coding Plans or compatible gateways.
3. Create an access token — one per agent client is recommended for auditing and revocation.
4. Point your client to `http://127.0.0.1:8317` with the access token as a Bearer token and choose
   one of the compatible protocols above.
5. Configure privacy policies under Security Policy and preview hits with dry-run before enabling
   them for daily traffic; download or import the Guard model when contextual detection is needed.

```bash
curl http://127.0.0.1:8317/v1/chat/completions \
  -H "Authorization: Bearer <YOUR_MAR_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"model":"<MODEL_NAME>","messages":[{"role":"user","content":"Hello"}]}'
```

Data and keys stay in the local user data directory (`%LOCALAPPDATA%\MAR\...`); subscription
credentials use the system credential store. Request body capture is off by default.

## Build from source

Requirements: Go 1.27.5+, Bun 1.3.14+, Rust stable 1.88+, Node.js 22+ (for documentation and release
scripts); `make` and Ruby are optional for full checks.

```bash
git clone https://github.com/JenicoMadigi/MadigiRouter.git
cd MadigiRouter

make dev                      # install deps, build gateway and workers, start an isolated dev instance on port 18318
make start                    # run with regular data directory and port

make desktop-install
make core-check convo-check contracts-check
make desktop-check

# package for the current platform (artifacts under apps/desktop/build/<os>-<arch>/)
cd apps/desktop
bun install --frozen-lockfile
bun run desktop:build
```

On Windows without `make`, run `bun install --frozen-lockfile` in `apps/desktop` followed by
`bun run desktop:dev` (same as `make dev`) or `bun run desktop:start` (same as `make start`).

## Repository layout

| Path | Purpose |
| --- | --- |
| `apps/desktop` | React UI, Go desktop host, tray, installers and build scripts |
| `apps/privacy-worker`, `apps/classifier-worker` | Rust model inference workers (Guard and route classifier) |
| `core` | Go gateway core, CLI and 52 internal packages |
| `convo` | Conversation and user-turn recognition library (Go) |
| `contracts` | Control API OpenAPI contract and protocol capability schemas |
| `agent-bundle` | Agent skills: ACP delegate, AstrLink debug, redaction placeholders |
| `docs` | PRD, Product Spec, Architecture, Changelog, Release guide, user guides and plugin API |
| `scripts` | Documentation sync (`sync-docs.mjs`) and automated GitHub publisher (`publish-github.ps1`) |
| `assets` | Brand marks and screenshots |
| `site` | MAR website template |

## Documentation

| Document | Description |
| --- | --- |
| [README.md](README.md) | 中文主文档（完整介绍） |
| [docs/PRD.md](docs/PRD.md) | Product Requirements Document (Chinese) |
| [docs/PRODUCT_SPEC.md](docs/PRODUCT_SPEC.md) | Product Specification (Chinese) |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | Architecture design (Chinese) |
| [docs/CHANGELOG.md](docs/CHANGELOG.md) | Version history and release artifacts |
| [docs/RELEASE.md](docs/RELEASE.md) | Versioning and fully automated GitHub publishing |
| [SECURITY.md](SECURITY.md) | Security policy and credential handling |
| [LICENSING.md](LICENSING.md) | Apache-2.0 first-party source and AGPL-3.0 RelayKit compliance |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Development environment, checks and packaging |

<!-- AUTO:STATS:START -->
| Metric | Value |
| --- | ---: |
| Go source (non-test) | 233,353 lines |
| TypeScript / TSX source (non-test) | 164,471 lines |
| Rust model workers | 9,893 lines |
| Go internal packages (`core/internal`) | 52 |
| Automated test code (Go / TS / TSX) | 266,933 lines |
| Markdown documents | 41 |

_Statistics are computed from the current source tree by `scripts/sync-docs.mjs` on every release._
<!-- AUTO:STATS:END -->

## Versioning and releases

<!-- AUTO:RELEASE:START -->
**Current release: v1.0.2 (2026-12-24)**

- Version source of truth: `apps/desktop/package.json`
- Release history: [docs/CHANGELOG.md](docs/CHANGELOG.md)
- Source tag: `v1.0.2`
- Release automation: [scripts/publish-github.ps1](scripts/publish-github.ps1) · [scripts/sync-docs.mjs](scripts/sync-docs.mjs) · [docs/RELEASE.md](docs/RELEASE.md)
- Official downloads: <https://v1.pc.madigi.com/MRA/>
<!-- AUTO:RELEASE:END -->

Every iteration is published with one command that bumps the version, regenerates documentation,
commits, tags, pushes source to GitHub and creates a GitHub Release:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -Bump patch -Notes "Summary of this iteration"
```

See [docs/RELEASE.md](docs/RELEASE.md) for details.

## Upstream and brand notice

MAR is a modified version of [AstrLink](https://github.com/Calcium-Ion/AstrLink) `0.3.20`
(commit `e617773`) by Madigi. The fork changes the brand palette, logo, icons, tray assets and
copy, and adds product documentation and release automation; the local privacy protection,
unified provider access, routing and protocol conversion modules are unchanged. MAR is an
independent product and is not affiliated with the AstrLink upstream maintainers. See
[NOTICE](NOTICE) and [LICENSING.md](LICENSING.md).

## License

- First-party AstrLink / MAR source is licensed under the **Apache License 2.0** in the root
  [LICENSE](LICENSE).
- `core` links [RelayKit](https://github.com/QuantumNous/new-api/tree/main/relaykit), licensed
  under **GNU AGPL v3.0** ([LICENSES/AGPL-3.0.txt](LICENSES/AGPL-3.0.txt)). Core with RelayKit is
  a combined program and must be conveyed as a whole under AGPL-3.0 with the corresponding source
  obligations; no alternative license, linking exception or exemption is granted for RelayKit.
- Other third-party components retain their own licenses in `LICENSES/`.

Read [LICENSING.md](LICENSING.md) before distributing MAR or operating it as a network service.

---

<p align="center">
  <sub>© 2026 Madigi · MAR — Madigi Router - AstrLink · A local-first AI privacy gateway</sub>
</p>
