<!-- markdownlint-configure-file { "MD013": { "tables": false }, "MD033": { "allowed_elements": ["p", "img", "br", "sub", "sup"] }, "MD041": false } -->

<p align="center">
  <img src="assets/branding/astrlink-logo.svg" alt="MAR — Madigi Router - AstrLink" width="112" />
</p>

<h1 align="center">MAR · Madigi Router - AstrLink</h1>

<p align="center">
  <strong>A local privacy gateway for AI agents: sensitive content is detected and redacted on your machine before it ever reaches a model provider.</strong><br />
  One gateway for subscriptions and APIs, with model routing, protocol translation, privacy protection, request records and cost estimates.
</p>

<p align="center">
  <a href="docs/PRD.md">Product Requirements (PRD)</a> ·
  <a href="docs/PRODUCT_SPEC.md">Product Specification</a> ·
  <a href="docs/ARCHITECTURE.md">Architecture</a> ·
  <a href="docs/CHANGELOG.md">Changelog</a> ·
  <a href="docs/RELEASE.md">Release Guide</a>
</p>

<!-- AUTO:OVERVIEW:START -->
**Current version: v1.1.2** · Kernel: AstrLink 0.3.20 (e617773) · Latest release: 2027-01-02 · Official platforms: Windows 10/11 x64 · macOS 13.4+ Intel x64 · Linux Ubuntu 22.04+ x64
<!-- AUTO:OVERVIEW:END -->

---

## Table of contents

- [Screenshots](#screenshots)
- [What is MAR?](#what-is-mar)
- [Core capabilities](#core-capabilities)
- [System architecture](#system-architecture)
- [How local privacy protection works](#how-local-privacy-protection-works)
- [Quick start](#quick-start)
- [Build from source](#build-from-source)
- [Repository layout](#repository-layout)
- [Documentation](#documentation)
- [Versioning and releases](#versioning-and-releases)
- [Upstream and brand notice](#upstream-and-brand-notice)
- [License](#license)

## Screenshots

These screenshots are captured from the running MAR desktop application (`MAR.exe`) in **English**, using simulated accounts, usage, costs and request content. Click any image to view it at full size.

| Request records · light theme | Request records · dark theme |
| --- | --- |
| [![Request records in the light theme](assets/screenshots/requests-light.en.jpg)](assets/screenshots/requests-light.en.jpg) | [![Request records in the dark theme](assets/screenshots/requests-dark.en.jpg)](assets/screenshots/requests-dark.en.jpg) |
| **Overview** | **API providers** |
| [![Overview with simulated usage and cost data](assets/screenshots/overview.en.jpg)](assets/screenshots/overview.en.jpg) | [![API providers with connection status, costs and performance](assets/screenshots/providers.en.jpg)](assets/screenshots/providers.en.jpg) |
| **On-device privacy protection** | **Request details** |
| [![Local privacy detection, redaction policies and response restoration settings](assets/screenshots/privacy.en.jpg)](assets/screenshots/privacy.en.jpg) | [![Request details with conversation turns and performance statistics](assets/screenshots/request-detail.en.jpg)](assets/screenshots/request-detail.en.jpg) |

Compact window: [requests-compact.en.jpg](assets/screenshots/requests-compact.en.jpg).

## What is MAR?

**MAR (Madigi Router - AstrLink)** is a desktop local AI privacy gateway by Madigi, built on the open-source [AstrLink](https://github.com/Calcium-Ion/AstrLink) kernel. It runs a loopback-only gateway on your computer (`127.0.0.1:8317`), unifies Codex, Claude and Grok subscriptions, major API providers, Coding Plans and compatible gateways behind one local endpoint, and keeps **sensitive-data detection, policy decisions, redaction and restoration entirely on-device**.

To agents it is a standard OpenAI Responses, OpenAI Chat Completions, Anthropic Messages or Gemini compatible endpoint. To upstream providers it only sends requests that have already been handled according to your policies — the model completes the task without ever seeing your real secrets, email addresses, phone numbers, card numbers or internal IP addresses.

### Product positioning

| Dimension | Description |
| --- | --- |
| Form factor | Windows 10/11 x64 desktop app (`MAR.exe`) + loopback gateway (`127.0.0.1:8317`) |
| Kernel | AstrLink 0.3.20 (`e617773`), retaining its full local privacy protection and unified gateway capabilities |
| Brand and UX | MAR identity, amber `#F08C00` brand icon, deep-space navy `#05080F` visual system and product blue `#2F6BFF` accent |
| Data boundary | Gateway, privacy detection, placeholder derivation and restoration, and SQLite records all run locally; zero cloud detection calls |
| Target users | Individual developers, engineering teams and privacy-sensitive organisations that use AI coding assistants and APIs on real projects |

## Core capabilities

- **Privacy by default**: a rules engine and a local Guard model detect sensitive entities in two channels. Policies support `allow`, `warn`, `block` and `redact`, configurable per entity category, allow-list and confidence threshold, with dry-run previews.
- **Reversible placeholders that survive multi-turn chats**: placeholders are derived from a device audit key via HKDF and HMAC-stable per "category + value", so the same value maps to the same placeholder across turns, sessions and restarts while preserving upstream prefix caches. Responses are restored locally on the way back, and `CarryRestorer` reassembles placeholders split across SSE chunks.
- **No silent failure**: if the local model cannot load or fails to run, the request is rejected and recorded — privacy detection is never silently skipped.
- **Subscriptions and APIs in one place**: connect Codex, Claude and Grok subscriptions, major API providers, Coding Plans and compatible gateways such as New API; manage accounts, credentials and quotas centrally.
- **Model routing and failover**: model-name redirection, provider priority, retries and automatic failover, plus provider stickiness for the same conversation.
- **Four ingress protocols**: OpenAI Responses, OpenAI Chat Completions, Anthropic Messages and Gemini GenerateContent, with capability-based upstream protocol conversion, SSE, WebSocket and outbound proxies.
- **Request records, usage and cost**: SQLite stores requests, session traces, upstream attempts and errors; usage and estimated cost are aggregated by provider, model and access token. Request body capture is off by default.
- **Desktop host and tray**: a MyGo host manages windows, tray states (running / read by CLI / stopped), single instance and launch at login, and keeps the gateway alive when the window is hidden to the tray.

## System architecture

MAR uses a five-layer architecture. Layers communicate through explicit contracts (`contracts/`) and each layer can be tested and replaced independently:

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│ L1 Desktop host   apps/desktop (Go + MyGo 0.9.0)                              │
│    Window / tray / single instance / autostart / system credentials /        │
│    spawn and supervise astrlink-core                                          │
├──────────────────────────────────────────────────────────────────────────────┤
│ L2 Interface      apps/desktop/src (React 19 + TypeScript 7, WebView2)        │
│    Live requests · providers and quotas · privacy policy editor and dry-run · │
│    usage charts · trilingual i18n                                             │
├──────────────────────────────────────────────────────────────────────────────┤
│ L3 Gateway core   core/internal (Go, single astrlink-core process,            │
│                    52 internal packages)                                      │
│    ingress auth · model routing · policy enforcement · protocol conversion ·  │
│    streaming, retries and failover · SQLite records and cost · Control API ·  │
│    plugin host                                                                │
├──────────────────────────────────────────────────────────────────────────────┤
│ L4 Privacy & models  privacy (rules) + privacymodel + privacy-worker /       │
│                      classifier-worker (Rust + ONNX Runtime, Guard model)     │
├──────────────────────────────────────────────────────────────────────────────┤
│ L5 Upstream & protocols  providerapi · subscription · codingplan ·           │
│    accountauth · transport · networkproxy · claudeofficial · relaykitbridge   │
└──────────────────────────────────────────────────────────────────────────────┘
```

Typical request lifecycle:

1. **Ingress and authentication**: `ingress` identifies the protocol on `127.0.0.1:8317` and validates the access token. Each agent can receive its own token, revocable independently.
2. **Route resolution**: model redirection rules are applied and a provider that supports both the target model and the current protocol is selected by priority; the same conversation prefers its previous provider.
3. **On-device privacy detection**: the rules engine and Guard model emit entity category, character span and confidence.
4. **Policy decision**: `allow`, `warn`, `block` or `redact` is applied per entity type, allow-list and threshold.
5. **Placeholder derivation**: a stable reversible placeholder is derived for each category + value pair.
6. **Forwarding and protocol conversion**: `transport.forwarder` converts protocols according to upstream capabilities and streams the response; failures are retried and routed to another provider.
7. **Response restoration**: placeholders in the upstream response are restored to the original values locally; placeholders split across chunks are handled by `CarryRestorer`.
8. **Records and usage**: request records, upstream attempts and error causes are written to SQLite, and usage and estimated cost are aggregated.

> See [Architecture](docs/ARCHITECTURE.md) and [Product Specification](docs/PRODUCT_SPEC.md) for the full design.

## How local privacy protection works

### Two-channel detection

| Channel | Implementation | Sensitive patterns | Model required |
| --- | --- | --- | --- |
| Rules | `core/internal/privacy` (regular expressions + structural checks such as Luhn, GB 11643 check digits, IP ranges and URL shapes) | High-confidence secrets, payment cards, email addresses, mainland mobile numbers, Chinese resident ID numbers and more | No, works out of the box |
| Model | `privacy-worker` (Rust) + ONNX Runtime + Guard local privacy model | Contextual entities such as names, addresses and dates | Yes, downloaded in-app or imported locally |

The Guard local model is embedded by Madigi as `AstrLink Guard` (model repository `QuantumNous/astrlink-guard` `v0.1.3`): a compact Chinese/English privacy model fine-tuned for prompts and code, with about 37.1 MB of INT8 weights (`model_int8.onnx` 331 KB + `.onnx_data` 37.12 MB), 10 contextual entity classes and a confidence threshold of ≥ 0.80 (the desktop app warns below that threshold). Every local-model pass is also paired with the deterministic Chinese resident ID rule, so a model miss cannot forward a checksum-valid identity number.

### Eleven sensitive entity classes

| Category | Identifier | Category | Identifier |
| --- | --- | --- | --- |
| Email | `email` | Phone | `phone` |
| Account | `account` | Payment card | `payment_card` |
| IP address | `ip_address` | URL | `url` |
| Common secret | `common_secret` | Private address | `private_address` |
| Date | `private_date` | Person | `private_person` |
| Chinese resident ID | `cn_id_card` | | |

`cn_id_card` validates the GB 11643-1999 check digit and birth date. It runs in both rule and local-model modes and ships enabled. Mainland mobile numbers (`phone`) and UnionPay `62`-prefix cards (`payment_card`) are also recognized by the built-in rule channel.

### Four policy actions

| Action | Behaviour |
| --- | --- |
| `allow` | Forward the request unchanged |
| `warn` | Warn and record the hit, then continue according to policy |
| `block` | Reject the request; nothing is sent upstream |
| `redact` | Replace hits with reversible placeholders derived from the local device key |

### Illustration: redact → upstream → restore

```text
Agent sends (local only)              Upstream model sees (redacted)        Returned to Agent (restored locally)
Email zhang.san@example.com       →   <EMAIL_a91f3c…>                   →   original value
Card 6222 0212 3456 7890          →   <PAYMENT_CARD_5e7b02…>             →   original value
Server 10.24.8.16                 →   <IP_ADDRESS_19be44…>               →   original value
```

> The placeholders above are illustrative. Real suffixes are computed with an HMAC key derived via HKDF from the device audit data key, and can still be matched and restored after a restart through the stand-in ledger.

### Privacy model management

- **Install on demand**: rule-based detection needs no model download. To enable model detection, choose a model and quantisation in Security Policy and download it, or import a local directory or `.onnx` file with checksum verification.
- **Manageable lifecycle**: downloads can be paused, resumed, cancelled and deleted; a model in use by a policy must be deselected before deletion.
- **Zero silent failure**: if a model fails to load or run, the request is rejected and an error is recorded — detection is never silently skipped.

## Quick start

### System requirements (official builds)

| Platform | Requirement | Package |
| --- | --- | --- |
| Windows 10 / 11 x64 | Microsoft Edge WebView2 Runtime | NSIS `mar-setup-<version>-amd64.exe` (supports `/S` and `/UPDATE`) |
| macOS Intel x64 | macOS 13.4 or newer on an Intel Mac | `MAR-<version>-macOS-x64.dmg` or `MAR-<version>-macOS-x64.app.zip` (ad-hoc signed, not notarized; right-click → Open on first launch) |
| Linux x64 | Ubuntu 22.04 or newer (glibc >= 2.35, GTK 3, WebKitGTK 4.1) | `mar_<version>_amd64.deb` or `mar-<version>-linux-amd64.tar.gz` |
| Disk space | Approximately 400 MB excluding optional privacy models and local records | |
| Default listener | `127.0.0.1:8317` (falls back to a free port when occupied; use the address shown in the app) |

### Install and first run

1. Download the package for your platform from [GitHub Releases](https://github.com/JenicoMadigi/MadigiRouter/releases/latest) or the official website download page. Each release publishes the current version, exact file names, sizes and SHA-256 checksums for Windows, macOS Intel and Linux Ubuntu 22.04+.
2. Launch **MAR** and add API providers or connect subscription accounts (Codex / Claude / Grok), API keys, Coding Plans or compatible gateways.
3. Create an access token. Assigning one token per agent client is recommended for auditing and revocation.
4. Point your client's API Base URL to `http://127.0.0.1:8317`, use the access token as a Bearer token, and choose a compatible protocol:

| Protocol | Endpoint |
| --- | --- |
| OpenAI Responses | `POST /v1/responses` |
| OpenAI Chat Completions | `POST /v1/chat/completions` |
| Anthropic Messages | `POST /v1/messages` |
| Gemini GenerateContent | `POST /v1beta/models/{model}:generateContent` |

5. Configure privacy policies and entity actions in Security Policy, verify hits with a dry run, and download or import the Guard local model when contextual entity detection is needed.

Example request (replace the token and model name with real values):

```bash
curl http://127.0.0.1:8317/v1/chat/completions \
  -H "Authorization: Bearer <YOUR_MAR_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"model":"<MODEL_NAME>","messages":[{"role":"user","content":"Hello"}]}'
```

> Data and keys are stored by default in the local user data directory (`%LOCALAPPDATA%\MAR\...`); subscription authorisations use the system credential store. Request body capture is off by default and can be enabled and cleared separately.

## Build from source

### Requirements

| Tool | Version |
| --- | --- |
| Go | 1.27.5 or newer (`apps/desktop/go.mod` declares 1.27.5) |
| Bun | 1.3.14 or newer |
| Rust | stable, 1.88 or newer (for the privacy and classifier model workers) |
| Node.js | 22+ (only for the documentation sync and release scripts) |
| `make`, Ruby | Optional; needed for contract validation and full checks |

The first build downloads language dependencies, ONNX Runtime and platform runtimes from the network. Model weights are never downloaded by the build; they are installed by users from inside the app.

### Development and build commands

```bash
# Clone the source
git clone https://github.com/JenicoMadigi/MadigiRouter.git
cd MadigiRouter

# Install dependencies, build the gateway and workers, and start an isolated development instance (default port 18318)
make dev

# Run with the regular data directory and port
make start

# Run checks relevant to your change
make desktop-install
make core-check convo-check contracts-check
make desktop-check
make core-race convo-race contracts-race

# Build an installer for the current platform; artifacts land in apps/desktop/build/<os>-<arch>/
cd apps/desktop
bun install --frozen-lockfile
bun run desktop:build
```

On Windows without `make`, run `bun install --frozen-lockfile` in `apps/desktop` and then
`bun run desktop:dev` (same as `make dev`) or `bun run desktop:start` (same as `make start`). For front-end-only work run `bun run dev`.

Tests use simulated upstreams and small synthetic models and do not need real API keys. Never commit access tokens, model weights, application databases or generated installers.

For details see [CONTRIBUTING.md](CONTRIBUTING.md), the [Release Guide](docs/RELEASE.md) and the [Desktop settings guide](apps/desktop/README.md).

## Repository layout

| Path | Purpose |
| --- | --- |
| `apps/desktop` | React 19 + TypeScript desktop UI and Go (MyGo) host, tray, installers and build scripts |
| `apps/desktop/src` | Front-end source: components, i18n (English / Simplified Chinese / Japanese), hooks, native bridge, styles |
| `apps/desktop/internal` | Go host modules: keystore, prefs, updates, host, control, agents and more |
| `ota` | Standalone OTA Go module: documented OTA protocol, client, service (`otad`) and release CLI (`mar-ota`) — see [ota/README.md](ota/README.md) |
| `apps/privacy-worker` | Rust privacy model inference worker (Guard, ONNX Runtime) |
| `apps/classifier-worker` | Rust route-classification model inference worker |
| `core` | Go gateway core `astrlink-core`, CLI `astrlink-cli` and 52 internal packages |
| `convo` | Conversation and user-turn recognition library (Go) |
| `contracts` | Control API OpenAPI contract, protocol capability schema and examples |
| `agent-bundle` | Agent skills: ACP delegate, AstrLink Debug and Redaction Placeholders |
| `docker`, `Dockerfile` | Containerised runtime and ACP deployment support |
| `docs` | Product documents (PRD, Product Specification, Architecture, Release Guide) and user guides / plugin API |
| `scripts` | Documentation sync (`sync-docs.mjs`) and automated GitHub publisher (`publish-github.ps1`) |
| `assets` | Brand marks and English UI screenshots |
| `apps/desktop/icons` | App icons, three-state tray icons and macOS menu bar icon, generated from one brand source |
| `site` | MAR website template (`site/index.template.html`) |
| `.github/workflows` | CI and packaging workflows, including the documentation sync check |

## Documentation

### Product and engineering documents

| Document | Description |
| --- | --- |
| [Product Requirements Document (PRD)](docs/PRD.md) | Background and goals, personas, prioritised functional requirements, non-functional requirements, metrics, roadmap, risks and acceptance criteria |
| [Product Specification](docs/PRODUCT_SPEC.md) | Architecture overview, component specifications, interfaces, privacy engine, routing and records, security, deployment and acceptance matrix |
| [Architecture](docs/ARCHITECTURE.md) | Five-layer architecture, module map, request data flow, privacy engineering and extension points |
| [Changelog](docs/CHANGELOG.md) | Version history, release artifacts and checksums |
| [Release Guide](docs/RELEASE.md) | Versioning, documentation sync, fully automated GitHub publishing and rollback |
| [Security Policy](SECURITY.md) | Vulnerability disclosure, security boundaries and credential handling |
| [Licensing](LICENSING.md) | Apache-2.0 first-party source and AGPL-3.0 RelayKit compliance |

### User guides and developer docs

- [User guides](docs/guides/README.md): connect APIs and Coding Plans, test providers and models, WebSocket Responses, provider stickiness, unpriced calls and privacy reasoning continuation data.
- [Desktop settings](apps/desktop/README.md): gateway and network, appearance and window, privacy models, request records and diagnostics.
- [Core gateway](core/README.md): standalone gateway flags, build and tests.
- [Plugin API](docs/plugins/plugin-api.md): plugin manifest, permissions and API reference.
- [Contributing](CONTRIBUTING.md): development setup, checks and packaging.

<!-- AUTO:STATS:START -->
| Metric | Value |
| --- | ---: |
| Go source (non-test) | 233,807 lines |
| TypeScript / TSX source (non-test) | 165,606 lines |
| Rust model workers | 9,893 lines |
| Go internal packages (`core/internal`) | 52 |
| Automated test code (Go / TS / TSX) | 267,532 lines |
| Markdown documents | 41 |

_Statistics are computed from the current source tree by `scripts/sync-docs.mjs` on every release._
<!-- AUTO:STATS:END -->

## Versioning and releases

<!-- AUTO:RELEASE:START -->
**Current release: v1.1.2 (2027-01-02)**

- Version source of truth: `apps/desktop/package.json`
- Release history: [docs/CHANGELOG.md](docs/CHANGELOG.md)
- Source tag: `v1.1.2`
- Release automation: [scripts/publish-github.ps1](scripts/publish-github.ps1) · [scripts/sync-docs.mjs](scripts/sync-docs.mjs) · [docs/RELEASE.md](docs/RELEASE.md)
- Official downloads: [GitHub Releases](https://github.com/JenicoMadigi/MadigiRouter/releases)
<!-- AUTO:RELEASE:END -->

Every iteration is published with one command that bumps the version, updates the changelog, regenerates documentation, commits, tags, pushes source to GitHub and creates a GitHub Release:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -Bump patch -Notes "Summary of this iteration"
```

`scripts/sync-docs.mjs` regenerates the version overview, source statistics and release information in this README and in the Product Specification; `scripts/publish-github.ps1` prepends the matching entry to `docs/CHANGELOG.md` and runs `node scripts/sync-docs.mjs --check` before committing. See [docs/RELEASE.md](docs/RELEASE.md) for details.

## Upstream and brand notice

- Kernel source: the open-source project [AstrLink](https://github.com/Calcium-Ion/AstrLink); this repository is based on its `0.3.20` release (commit `e617773`).
- MAR is a modified version by Madigi. Brand changes cover the theme palette, logo, icons, tray assets and copy, together with new product documentation and release automation; the existing local privacy protection, unified provider access, routing and protocol conversion modules are unchanged.
- MAR is an independent product and is not affiliated with the AstrLink upstream maintainers. Upstream copyright and third-party licence notices remain in force. See [NOTICE](NOTICE) and [LICENSING.md](LICENSING.md) for the full statements.

## License

- First-party AstrLink / MAR source in this repository is licensed under the **Apache License 2.0** in the root [LICENSE](LICENSE).
- `core` directly links [RelayKit](https://github.com/QuantumNous/new-api/tree/main/relaykit), which is licensed under the **GNU Affero General Public License v3.0** (full text in [LICENSES/AGPL-3.0.txt](LICENSES/AGPL-3.0.txt)). Core with RelayKit is a combined program; when conveying it, the combined program must be licensed as a whole under AGPL-3.0 and the corresponding source obligations must be met. No alternative licence, linking exception or exemption is granted for RelayKit.
- Other third-party components retain their own licences and copyright notices (see `LICENSES/`).

Read [LICENSING.md](LICENSING.md) in full before distributing MAR or operating it as a network service.

---

<p align="center">
  <sub>© 2026 Madigi · MAR — Madigi Router - AstrLink · A local-first AI privacy gateway</sub>
</p>
