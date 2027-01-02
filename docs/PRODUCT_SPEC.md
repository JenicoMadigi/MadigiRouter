# MAR Product Specification

| Project | Content |
| --- | --- |
| Product name | MAR (Madigi Router - AstrLink) |
| Document name | Product Specification (SRS) |
| Document version | 1.1 |
| Applicable product version | MAR 1.0.2 |
| Kernel version | AstrLink 0.3.20 (commit `e617773`) |
| Document Status | Official Release |
| Latest update | 2026-12-26 |

<!-- AUTO:OVERVIEW:START -->
**Current version: v1.1.3** · Kernel: AstrLink 0.3.20 (e617773) · Latest release: 2027-01-02 · Official platforms: Windows 10/11 x64 · macOS 13.4+ Intel x64 · Linux Ubuntu 22.04+ x64
<!-- AUTO:OVERVIEW:END -->

> This specification defines MAR's system boundaries, component responsibilities, interface contracts, data and privacy behaviors, performance and security requirements, and acceptance matrix. It is the common baseline for R&D, testing, release, and compliance review. See [Product Requirements Document (PRD)](PRD.md) for the requirement background and priority, and see [Architecture Design](ARCHITECTURE.md) for the implementation map.

---

## 1. Scope and terminology

### 1.1 Document Scope

This specification covers the MAR desktop application (official releases for Windows 10/11 x64, macOS 13.4+ Intel x64 and Linux Ubuntu 22.04+ x64) and its native gateway, local model worker, control plane contract and upstream adaptation.

### 1.2 Normative terms

- **MUST**: Mandatory requirement, if missing, the acceptance will not be passed.
- **Should/SHOULD**: Recommended requirements, reasons for deviation must be recorded.
- **MAY/MAY**: Optional ability.

### 1.3 Terminology

| Terminology | Definition |
| --- | --- |
| Ingress | The client accesses MAR's native HTTP/WebSocket service entrance, default `127.0.0.1:8317` |
| Upstream | The final model service for MAR forwarding requests (vendor API, subscription endpoint, Coding Plan, compatible gateway) |
| Entity | Sensitive fragments identified by local detection, including category, character span and confidence |
| Policy | A collection of entity categories to actions (`allow` / `warn` / `block` / `redact`) and rules such as whitelists and thresholds |
| Placeholder | A reversible marker that replaces the original text during desensitization, such as `<EMAIL_a91f3c…>` |
| Restore | The process of replacing native placeholders back to the original text before the response is returned to the client |
| Control API | Desktop interface/local interface of the host management core, the contract is located at `contracts/control-api.openapi.yaml` |

---

## 2. Product identification and version

| Item | Specifications |
| --- | --- |
| Display name | MAR (Madigi Router - AstrLink); development version displays `MAR Dev` |
| Executable program | `MAR.exe` (desktop host, MyGo packaged) |
| Application Identifier | `com.madigi.mra` |
| URL protocol | `mar://` |
| Shortcut | `MAR.lnk` |
| Product version source | `version` field for `apps/desktop/package.json` (currently `1.0.2`) |
| Kernel Source | AstrLink `0.3.20` (`e617773`) |
| Brand colors | Icon base amber orange `#F08C00`; space blue `#05080F`; product blue `#2F6BFF`; focus ring `#7AA5FF`; periwinkle blue `#6F9BFF` |
| Interface theme | Light color `--primary #2F6BFF`; Dark color `--primary-fill #2F6BFF`; Focus ring `#7AA5FF` |
| Official Release Platforms | Windows 10/11 x64 (NSIS `mar-setup-<version>-amd64.exe`); macOS 13.4+ Intel x64 (`.dmg` / `.app.zip`, ad-hoc signed); Linux Ubuntu 22.04+ x64 (`.deb` / `.tar.gz`) |
| Document language | English (repository documentation); desktop UI supports English / Simplified Chinese / Japanese |

---

## 3. Overall system architecture

### 3.1 Hierarchical model

```text
L1 hosting layer apps/desktop (Go + MyGo 0.9.0)
              Window · Tray tri-state · Single instance · Auto-start at boot · System credentials · Process daemon · Local IPC
        │
L2 interface layer apps/desktop/src (React 19.2.8 + TypeScript 7.0.2 + Rsbuild 2.1.7 + Tailwind CSS 4.3)
              254 root-level TS/TSX modules · 230 component files · Trilingual i18n · WebView2 rendering
        │ contracts/control-api.openapi.yaml (local control plane contract)
L3 gateway core layer core/internal (Go single-process astrlink-core · 52 internal packages)
              ingress · controlapi · pluginhost · plugin · privacy · privacymodel · storage ·
              transport · providerapi · subscription · pricing · accountauth · acprelay ...
        │
L4 privacy and model layer core/internal/privacy (rules) · privacymodel (model management)
              apps/privacy-worker (Rust + ONNX Runtime, Guard) · apps/classifier-worker (Rust, routing classification)
        │
L5 upstream and protocol layer providerapi · subscription · codingplan · accountauth · transport · networkproxy ·
              claudeofficial · relaykitbridge (RelayKit protocol bridge)
```

### 3.2 Runtime process topology

```text
MAR.exe (Desktop Host · MyGo)
 ├─ WebView2 (React interface rendering)
 ├─ astrlink-core.exe Go Gateway · 127.0.0.1:8317 · Single Binary · Pure Go SQLite
 ├─ astrlink-privacy-worker.exe Rust · Guard Privacy Model Inference (ONNX Runtime 1.31.0 DirectML / macOS Core ML)
 ├─ astrlink-classifier-worker.exe Rust · Model routing classification
 ├─ astrlink-cli.exe command line diagnostics (connect to the last started instance)
 └─ astrlink-mcp MCP request diagnostic tool
```

| Process | Language/Runtime | Startup Mode | Responsibilities |
| --- | --- | --- | --- |
| `MAR.exe` | Go + MyGo 0.9.0 / WebView2 | User startup | Window, tray, single instance, self-start, system credentials, sub-process management and daemon |
| `astrlink-core.exe` | Go (`go build -trimpath ./cmd/astrlink-core`) | Pulled up by desktop host | Authentication, routing, privacy policy execution, protocol conversion, streaming forwarding, recording and usage, control API, plug-in host |
| `astrlink-privacy-worker.exe` | Rust 1.88+ / ONNX Runtime | Pull up on demand | Guard model inference, return entity category, span, confidence |
| `astrlink-classifier-worker.exe` | Rust | Pull up on demand | Automatic classification of model routing |
| `astrlink-cli.exe` / `astrlink-mcp` | Go | User or Agent call | Diagnosis, request trace reading, MCP tool |

### 3.3 Code size baseline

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

> Statistics are calculated in real time by `scripts/sync-docs.mjs` from the current source code; the 1.0.0 data disclosed on the historical website (499,322 lines of core source code, 269,628 lines of test code) is consistent with the baseline caliber here.

### 3.4 Core internal package map (`core/internal`, 52 pieces)

| Domain | Representative Package | Specifications |
| --- | --- | --- |
| Entrance and forwarding | `ingress`, `transport`, `endpoint`, `networkproxy`, `relaykitbridge` | Four-protocol access, SSE/WebSocket, protocol conversion, outbound proxy |
| Privacy | `privacy`, `privacymodel`, `privacyworker`, `injection` | Rule detection, model life cycle, policy execution, injection protection |
| Accounts and Credentials | `accesstoken`, `secretstore`, `localkey`, `accountauth`, `claudeofficial`, `vertexauth`, `subscription`, `codingplan`, `providerapi` | Access tokens, credential safes, local keys, subscriptions and upstream adaptation |
| Routing and models | `automodel`, `autoclassifier`, `autotaxonomy`, `autotext`, `modelmeta`, `metadata`, `planner`, `servicemodel`, `servicetest` | Model name resolution, automatic classification and routing, provider selection |
| Logging and Fees | `storage`, `pricing`, `pluginstats` | SQLite Persistence, Pricing and Fee Estimation, Statistics |
| Control surface and plug-ins | `controlapi`, `plugin`, `pluginhost`, `pluginbuild`, `plugininstall`, `plugincli`, `taskplugin`, `coreapp`, `console` | OpenAPI control surface, plug-in life cycle and market |
| Sessions & Systems | `acprelay`, `agentcli`, `claudecli`, `clientcli`, `builtintools`, `imagecompress`, `systemprompt`, `sync`, `jsonedit`, `jsonpatch`, `parentwatch`, `buildinfo`, `testutil` | ACP Relay, client identification, context and configuration handling, observable information |

---

## 4. Component specifications

### 4.1 Desktop host (`apps/desktop`, L1)

| Number | Specifications |
| --- | --- |
| HOST-01 | Single instance operation; activate the original window when starting the running instance again |
| HOST-02 | Manage the display/hide of the main window and the tray panel; when closing the main window, you can choose to hide it in the tray or exit; the gateway continues to run when hidden in the tray |
| HOST-03 | The tray reflects the status of the gateway in real time, including at least three states: running / read by CLI / stopped |
| HOST-04 | Supports automatic startup after logging into the system (can be enabled in settings) |
| HOST-05 | Save sensitive credentials such as subscription authorization through the system credential store; the local data directory saves SQLite, configuration, credential tables and local keys `local.key` |
| HOST-06 | Pull up and guard `astrlink-core`, pull up Rust workers on demand; stop the managed child process when exiting the application |
| HOST-07 | Provide local IPC / typed bridging (`native-host/`) for the interface; the interface is not directly connected to the external network |
| HOST-08 | Supports update checks, update prompts and override upgrades; upgrades retain user data and configurations |
| HOST-09 | The installer is NSIS: supports `/S` silent installation and `/UPDATE` self-update protocol; detects and silently completes the VC++ x64 runtime library; distributes DirectML.dll (about 18.5 MB) and ONNX Runtime license statement with the package |
| HOST-10 | Network: The system proxy is enabled by default, supports manual HTTP/HTTPS and SOCKS5, and does not support PAC/WPAD automatic proxy scripts; after modifying the port or proxy, you need to restart the gateway to take effect |
| HOST-11 | Standalone OTA module (`ota/` Go module): follows the computer-manager OTA API (catalog JSON, verified download, documented `installationMethod`, `upgrade/app` report, heartbeat); keeps its own settings/state/downloads under `<userData>/ota` so AstrLink core changes do not touch it |

### 4.2 Interface layer (`apps/desktop/src`, L2)

| Number | Specifications |
| --- | --- |
| UI-01 | Technology stack: React 19.2.8, TypeScript 7.0.2, Rsbuild 2.1.7, Tailwind CSS 4.3, Radix UI, motion 13, Recharts 3.10, Shiki 4.4, i18next 26 |
| UI-02 | Interface language: Simplified Chinese / English / Japanese, copywriting resources are located at `apps/desktop/src/i18n/locales/` |
| UI-03 | Function modules: real-time requests (request trace/session context/tool call), API provider and quota, access token, model routing and redirection, security policy and trial run, privacy model management, pricing and usage chart, plug-in market, settings center (tray panel/appearance/network proxy) |
| UI-04 | Theme: Follow the system / light / dark, modifications will take effect immediately |
| UI-05 | Brand: The application name, logo, and theme color palette are generated by `app-branding.ts` and unified brand assets; brand replacement does not change the functional module |
| UI-06 | The interface reads and writes the local IPC status of the desktop host through the controlled management interface and is not directly connected to the upstream; closing or hiding the interface does not serve as a gateway stop condition |

### 4.3 Gateway core (`core`, L3)

| Number | Specifications |
| --- | --- |
| CORE-01 | Single Go process `astrlink-core`, containing 52 packages internally; version injected by `-ldflags -X buildinfo.Version` |
| CORE-02 | The default for inference monitoring is `127.0.0.1:8317`, which supports falling back to an idle port (`--inference-port-fallback`) when the port is occupied |
| CORE-03 | Data storage uses pure Go SQLite driver (`modernc.org/sqlite`), free of CGO; the database is located in the data directory |
| CORE-04 | Core Direct Link RelayKit (`relaykitbridge`); distributed subject to AGPL-3.0 obligations in [LICENSING.md](../LICENSING.md) |
| CORE-05 | When running independently (custom host), `--data-dir` and `--control-token-stdin` must be passed in at the same time. The control token is read from the standard input and is prohibited from appearing in the command line parameters |
| CORE-06 | When started independently without parameters, only basic health checks are provided, desktop configuration is not automatically loaded, and cannot be directly used for upstream inference |
| CORE-07 | Support `--max-request-body-mib` (request body upper limit, `0` means no local upper limit) |
| CORE-08 | Logs and error records must not contain access tokens, control tokens, upstream keys, and sensitive text not permitted by policy |

### 4.4 Session identification library (`convo`)

| Number | Specifications |
| --- | --- |
| CONVO-01 | Go library, identifying session and user turns, request summary and user summary (`RequestSummary.UserDigests`), auxiliary calls without changing thread turns, etc. |
| CONVO-02 | Using normalized version `NormalizationVersion = 1` with HMAC fingerprint, HKDF key derivation |
| CONVO-03 | Follow semantic versioning, module labels are in the form of `convo/vX.Y.Z`; see `convo/CHANGELOG.md` for change records |

### 4.5 Contract (`contracts`)

| Number | Specifications |
| --- | --- |
| CTR-01 | `contracts/control-api.openapi.yaml`: The OpenAPI contract of the control plane API, which is followed by the interface and the core |
| CTR-02 | `contracts/protocol-capabilities.schema.json`: Protocol Capability Statement Schema |
| CTR-03 | `contracts/examples/`: Contract example (contains credential reference example, using placeholders instead of real keys) |
| CTR-04 | Contract changes must pass `make contracts-check` and contract verification script |

---

## 5. Interface specifications

### 5.1 Ingress

Listening address: `127.0.0.1:8317` (loopback only; automatic fallback when the port is occupied, the actual address is subject to the interface or log).| Protocol | Methods and Paths | Description |
| --- | --- | --- |
| OpenAI Responses | `POST /v1/responses` | Support SSE streaming and Responses WebSocket connection |
| OpenAI Chat Completions | `POST /v1/chat/completions` | Compatible with mainstream OpenAI clients and SDKs |
| Anthropic Messages | `POST /v1/messages` | Compatible with Anthropic protocol client |
| Gemini GenerateContent | `POST /v1beta/models/{model}:generateContent` | Compatible with Gemini protocol client |

General requirements:

- **Authentication**: The inference request must carry a valid access token (`Authorization: Bearer <token>`), and the token can be revoked independently.
- **Protocol conversion**: Protocol conversion is performed based on upstream capabilities; conversion details and diagnostic information follow `protocol-capabilities.schema.json`.
- **Streaming**: Supports SSE; Responses support WebSocket; placeholder restoration in streaming responses follows §6.5.
- **Request body upper limit**: Reject over-limit requests according to the configured MiB upper limit; `0` means that there is no local upper limit, and the upstream's own limit still applies.
- **Error semantics**: If the upstream fails, retry according to the policy and switch providers; all attempts and the final error cause are recorded; an error response consistent with the protocol is returned to the client.

### 5.2 Control plane interface

- Contract file: `contracts/control-api.openapi.yaml` (OpenAPI).
- Consumed by: Desktop hosts and interfaces (via local IPC / controlled management channel).
- Authentication: Control token (independent of the inference access token), passed from the host to the core via stdin.
- Compatibility: New fields in the control plane follow the principle of backward compatibility; destructive changes must upgrade the contract version and be recorded in the PRD/specification.

### 5.3 Outbound request identity constraints

MAR acts as an API gateway, and requests forwarded to upstream MUST not identify MAR / AstrLink as the forwarding client:

- Brand headers such as `originator`, `User-Agent`, `Via`, `X-Powered-By`, `X-AstrLink-*`, etc., URL parameters, generated request IDs, metadata, system prompts, or request body fields must not be injected upstream.
- The gateway's own headers are retained locally; the reserved `X-AstrLink-*` namespace (including target override scenarios) is stripped before forwarding HTTP and WebSocket handshakes.
- When the upstream requires a client identity, reuse its shared identity policy and keep it consistent: Codex, Claude, and Grok subscription identity policies are enabled by default, and an independent persistence switch is provided in Routing; `originator` or `User-Agent` of AstrLink/MAR must not be introduced in any mode.
- This constraint applies to inference, retry, protocol conversion, model discovery, connection testing, OAuth/device authorization, token refresh and quota/data requests. Acceptance is subject to the final request issued.
- Preserve the prompt words, files and tool schemas written by the caller, and do not rewrite user content due to mention of AstrLink/MAR.

---

## 6. Privacy Engine Specifications (L4)

### 6.1 Processing pipeline

```text
request body
  │
  ├─► Rule channel core/internal/privacy (regular + structure check: Luhn / IP segment / URL form)
  │
  ├─► Model channel privacy-worker (Rust) → ONNX Runtime → Guard model
  │ Output: entity category ∈ 10 categories, character span [start, end), confidence score
  │
  ▼
Policy engine: by category/whitelist/threshold → allow | warn | block | redact
  │
  ├─ block → Reject the request and do not forward it; record the reason
  ├─ warn → record reminder and continue according to policy (without replacement or processing according to configuration)
  ├─ allow → let it go as is
  └─ redact → placeholder derivation → replaced request body → forward to upstream
  ▼
Response flow → RestorePlaceholders / CarryRestorer → Original text returned to client
```

### 6.2 Entity categories (11 categories)

| Serial number | Category | Identifier | Main detection channel |
| --- | --- | --- | --- |
| 1 | Email | `email` | Rules + Model |
| 2 | Phone | `phone` | Rules (including mainland 11-digit mobile numbers) + Model |
| 3 | Account | `account` | Rules + Model |
| 4 | Bank Card | `payment_card` | Rules (Luhn or UnionPay `62`-prefix shape) + Model |
| 5 | IP address | `ip_address` | Rules (IP segment) + model |
| 6 | Link | `url` | Rules (URL form) + model |
| 7 | Common Key | `common_secret` | Rules + Model |
| 8 | Address | `private_address` | Model (Context) |
| 9 | Date | `private_date` | Model (Context) |
| 10 | Name | `private_person` | Model (Context) |
| 11 | Chinese resident ID | `cn_id_card` | Rules (GB 11643-1999 check digit and birth date) + deterministic supplement in local-model mode |

### 6.3 Strategic Actions

| Action | Request Processing | Response Processing | Logging |
| --- | --- | --- | --- |
| `allow` | Forward as-is | Return as-is | General request record |
| `warn` | Do not replace, remind users/record alarms (configured according to policy) | Return as is | Record alarm events |
| `block` | Reject, do not send to upstream | Not applicable | Record the reason for interception |
| `redact` | Replace the hit value with a placeholder and forward | Locally restore the placeholder to the original text | Record desensitization hits (do not write the original text to disk) |

Rules can be configured one by one by entity category, whitelists can be maintained, and confidence thresholds can be set; when the Guard model falls below the 0.80 confidence level, an alarm will be given on the desktop. All strategies support dry-run test runs to verify hit effects.

### 6.4 Guard local model specifications

| Item | Specifications |
| --- | --- |
| Model name | AstrLink Guard |
| Model Warehouse | `QuantumNous/astrlink-guard` · `v0.1.3` |
| Positioning | Compact Chinese and English privacy model, oriented to prompt words and code fine-tuning |
| Entity classes | 10 classes (see §6.2) |
| INT8 weight | `model_int8.onnx` 331 KB + `model_int8.onnx_data` 37.12 MB, total about 37.1 MB (≈ 35.7 MiB) |
| FP16 weight | `model_fp16_static512.onnx` 75.46 MB, fixed length 1×512 |
| Tokenizer | `tokenizer.json` About 1.5 MB, pad id = 1 |
| Inference Engine | `privacy-worker` (Rust) → ONNX Runtime 1.31.0 DirectML (Windows) / 1.23.2 Core ML (macOS) |
| Confidence threshold | ≥ 0.80; desktop alarm when lower than the threshold |
| Installation method | Download on demand within the application, or import from local directory/`.onnx` file and verify the checksum |
| Weight distribution | **Not mandatory distribution with source code repository or installation package**; users choose to install within the application |

### 6.5 Placeholder derivation and restoration specifications

| Number | Specifications |
| --- | --- |
| PRIV-01 | `redact` Replace the hit value with a placeholder of the form `<CATEGORY_suffix>` (examples: `<EMAIL_a91f3c…>`, `<PAYMENT_CARD_5e7b02…>`, `<IP_ADDRESS_19be44…>`) |
| PRIV-02 | The suffix must be derived from HMAC: `suffix = HMAC(K_hmac, category ‖ value)`. The same "category + value" will get the same suffix across rounds, across sessions, and after restarts; random suffixes must not be used to cause prefix cache failure |
| PRIV-03 | `K_hmac` is derived from the device audit data key via HKDF; the use of bare hashes that can be restored by enumeration is prohibited (email/mobile phone numbers are not enumerable) |
| PRIV-04 | The mapping key and application data do not leave the local machine; the upstream only receives placeholders and does not get the reversible mapping key |
| PRIV-05 | The placeholder mapping is persisted locally by the stand-in ledger; historical message return can still be matched and restored after restarting |
| PRIV-06 | Responsive Restore: `RestorePlaceholders` restores full placeholders; `CarryRestorer` caches placeholders split by SSE chunks and restores after subsequent chunks are spliced; state persists between streaming chunks |
| PRIV-07 | Values containing quotes, backslashes, etc. that require JSON escape would rather not be restored or destroy the legitimacy of the response message; when it comes to thinking about signature/encryption resuming data, a special protection path should be taken, and protocol data outside the ordinary text should be processed according to the protection policy |
| PRIV-08 | Requests must be denied and logged when detection or model inference fails, and **privacy detection must not be silently skipped** |### 6.6 Privacy model life cycle| Operations | Behavioral requirements |
| --- | --- |
| Download | Download by model and quantified version; display progress; support breakpoint resume; unfinished tasks can be continued after restarting the application |
| Pause/Resume | Pause and retain downloaded content; resume or retry as much as possible |
| Cancel/Delete | Delete the installation record and download file; the model selected by the policy must be deselected before it can be deleted |
| Local import | Select the prepared model directory or the supported `.onnx` file; the network share needs to be mounted as a local path first; apply verification and copy the required files to your own model directory |
| Enable | Enable after selecting the model and quantized version in "Security Policy"; display resource estimation (memory/disk) before enabling |
| Failure handling | Loading or inference failure → The request is rejected and an error record is written, and the interface gives an actionable error prompt |

---

## 7. Routing, upstream and protocol conversion specifications

### 7.1 Routing Decision

| Number | Specifications |
| --- | --- |
| ROUTE-01 | Model redirection: Map the model name requested by the client to the target model, multiple rules can be configured |
| ROUTE-02 | Provider Selection: Select available providers by priority that support both the target model and the current ingress protocol |
| ROUTE-03 | Session stickiness: The same session preferentially reuses the last selected provider; it can be reselected when the provider is unavailable or the policy is adjusted |
| ROUTE-04 | Retry and failover: upstream failure is retried according to policy; if it still fails, switch to the next available provider; all upstream attempts are recorded in the request record |
| ROUTE-05 | Protocol conversion: Convert requests and responses (OpenAI Responses / Chat Completions / Anthropic Messages / Gemini) according to the protocol capabilities declared by the upstream, and the capability declaration is constrained by `contracts/protocol-capabilities.schema.json` |
| ROUTE-06 | Classification assistance: `classifier-worker` provides local inference support for automatic models/automatic classification |

### 7.2 Upstream account type

| Type | Description | Credentials |
| --- | --- | --- |
| Subscription account | Codex, Claude, Grok, etc. subscriptions (including OAuth/device authorization process) | System credential storage; supports token refresh and identity policy |
| Vendor API Key | Pay-as-you-go compatible or native interfaces for OpenAI, Anthropic, Google, etc. | Native credential storage; supports model discovery and connection testing |
| Coding Plan | Coding plan account billed by plan | Native credential storage |
| Compatible gateway | New API and other third-party gateways compatible with OpenAI protocol | Base URL + API Key; supports custom Header (if needed) |
| Cloud / Self-built compatible endpoint | User-built compatible service | User-configured URL and credentials |

### 7.3 Transmission and Network

| Number | Specifications |
| --- | --- |
| NET-01 | Supports SSE streaming responses; Responses support WebSocket mode (see the usage guide for continuation and concurrency limits) |
| NET-02 | Supports outbound proxy modes: environment proxy / system proxy / direct connection; system proxy supports manual HTTP/HTTPS and SOCKS5, but does not support PAC/WPAD |
| NET-03 | DNS and TLS behavior follows upstream transport implementation; no fallback to sending credentials in clear text due to proxy configuration |
| NET-04 | The upper limit of the request body is configured in MiB. If the upper limit is exceeded, it will be rejected locally and will not be forwarded to the upstream |

---

## 8. Access tokens, credentials and secure storage specifications

| Number | Specifications |
| --- | --- |
| SEC-01 | Access token: creation, naming, activation, revocation; each Agent client can be assigned independently; inference entrance mandatory verification |
| SEC-02 | Control token: Isolated from access token; used only for desktop hosting/control plane; passed into core via stdin |
| SEC-03 | Credential safe: upstream API Key, OAuth token, etc. are saved in local protected storage; the interface only displays the mask/prefix and incomplete echo |
| SEC-04 | Local key: `local.key` saved in data directory; audit data key used to derive HMAC key; does not write logs or export default packages |
| SEC-05 | Request body capture is turned off by default; when enabled, the captured body can be cleaned separately |
| SEC-06 | Before exporting or sharing diagnostic information, you should check whether it may contain private information; the tool itself does not actively upload |
| SEC-07 | The upstream request identity is implemented in accordance with §5.3 and the gateway brand identity must not be injected |
| SEC-08 | The application only monitors the local loopback address and does not open the inference entrance to the LAN/public network |

---

## 9. Records, usage and cost specifications

### 9.1 Data model (logic)

| Entity | Content | Description |
| --- | --- | --- |
| Request / Attempt | Request ID, session ID, client/token, protocol, model, upstream provider, upstream attempt sequence, time consumption, status and error reason | SQLite persistence; used for "real-time request" and playback |
| Session Trace | Session trace, tool invocation, performance statistics, user turn identification (assisted by `convo`) | For reading by interface and diagnostic skills |
| Usage Record | Input/output Token count, cache hits, aggregation by provider/model/access token | Used for usage statistics |
| Cost Estimate | Pricing rules
| Privacy Hit | Hit entity category, action, span/count (original value is not recorded) | For policy verification and auditing |
| Policy / Whitelist / Route / Token / Provider | Configuration data | Local storage, read and written through the control plane |

### 9.2 Behavioral specifications

| Number | Specifications |
| --- | --- |
| REC-01 | Each inference request must be traceable to the actual upstream attempt, model, protocol, time consumption and final state used |
| REC-02 | When text capture is turned off, the prompt word/response text must not be persisted; when it is turned on, it will only be saved locally and supports separate clearing |
| REC-03 | Usage and expenses support statistics based on three dimensions: provider, model, and access token; support time range filtering |
| REC-04 | Privacy hit records must not write the desensitized original text value |
| REC-05 | The recorded data is saved in local SQLite and will not be automatically uploaded to the cloud |

---

## 10. Installation, upgrade and data directory

### 10.1 Installer Specifications

| Item | Specifications |
| --- | --- |
| Installation technology | NSIS (`apps/desktop/installer/windows.nsh`) |
| Installation scope | Default user-level installation; when the VC++ x64 runtime library is missing, the installer detects and silently completes it, which may require administrator rights |
| Silent installation | Support `/S` |
| Self-update | Support `/UPDATE` protocol |
| Package files | `MAR.exe`, Gateway/Worker executable, DirectML.dll (approximately 18.5 MB) and ONNX Runtime license statement, third-party license text |
| Start Menu/Shortcut | `MAR.lnk`; Display name `Madigi Router - AstrLink` |
| Registry uninstall item | `Software\Microsoft\Windows\CurrentVersion\Uninstall\MRA` |

### 10.2 Data Directory

| Data | Location |
| --- | --- |
| Application installation | Current user program directory (`%LOCALAPPDATA%\Programs\MAR`) and user data directory (`%LOCALAPPDATA%\MAR`) |
| SQLite database, configuration, credential table, local key `local.key` | User data directory (managed by desktop host) |
| Guard model weight | Model directory under user data directory (in-app download or local import) |
| System-level credentials such as subscription authorization | Windows system credential storage |
| OTA settings, state and verified downloads | `<userData>/ota/` (`settings.json`, `state.json`, `downloads/`, `staging/`, `logs/`) |

### Compatible with version 10.3

- Application upgrades must preserve user data, configurations, tokens, and credentials; database migrations are managed by the core migration checklist (see `AGENTS.md` database migration rules).
- The published migration version cannot be modified, only subsequent versions can be added.

### 10.4 Standalone OTA module

- `ota/protocol`, `ota/client`, `ota/server`, `ota/cmd/otad` and `ota/cmd/mar-ota` form a separate Go module with no dependency on the AstrLink core; the desktop host only builds the manager (`commands_ota.go`) and binds it as `OTA`.
- The service implements the documented app-service (`/manager-app-service`: `system/time`, `config/app`, `catalog/driver`, `upgrade/app`, `upgrade/driver`, `device/heartbeat`, `feedback/record`, `oss/presignedUploadUrl`, `agent/oss/download/**`) and admin-service (`/manager-admin-service`: `oss/presignedUploadUrl`, `version/driver/upload`, `PUT /presignedUploadUrl`) endpoints with the documented envelope, business codes, `Accept-Language` messages and common headers (including `X-Api-Signature`).
- Releases are published by uploading the package file (presigned `PUT`) and a metadata JSON (`version/driver/upload`) through `mar-ota publish` or the `/admin/` upload console; clients parse the catalog JSON, download with resume, verify `fileSize` and `checksum` (SHA-256), install by `installationMethod` (`powershell`, `exe`, `msi`, `bat`, `inf`, `manual`) and report the result through `upgrade/app`, retrying a queued report until delivered.
- MAR application packages use `packageType: "app"`, `driverGroupId: "software-components"`, `driverVersion` = application version, and `*` as the wildcard for manufacturer/model/SKU/board in the catalog filter.
- The OTA panel in About (`src/ota/OtaPanel.tsx`) shows phase, offered version, verified progress, installer confirmation, the last report and the service settings; the API key is masked in every snapshot.

---

## 11. Quality attributes and acceptance matrix

### 11.1 Non-functional indicators

| Category | Indicator | Acceptance method |
| --- | --- | --- |
| Privacy | Number of cloud detection calls = 0 | Disconnected + rule detection available; network packet capture confirms no detection outgoing |
| Privacy | Silent release on model failure = 0 | Model failure injection test: request rejected and error logged |
| Privacy | The upstream request does not contain the original text | Simulate the upstream capture request body and assert that the hit entity has been replaced with a placeholder |
| Privacy | Placeholders are consistent across rounds/across restarts | Multi-round requests with the same value + requests after restarts, assert that the placeholders are the same |
| Features | Four types of ingress protocols available | Protocol compatibility test suite: Request/Streaming/Error Path |
| Function | Four levels of policy actions are in line with expectations | Unit test + integration test coverage allow/warn/block/redact |
| Function | Full life cycle of model management | Download/pause/resume/cancel/delete/local import/failure prompt |
| Features | Route redirection, priority, retry, switchover, stickiness | Simulate multi-provider fault injection testing |
| Features | Token Creation/Revocation/Quarantine | Authentication Test: Missing/Error/Revoked Token Rejected |
| Security | Upstream requests do not inject brand headers | Final outbound request assertion check (HTTP with WebSocket handshake) |
| Security | Text capture is turned off by default | Under the default configuration, there is no text field in the check database; after it is turned on, it can be cleaned separately |
| Engineering | Document synchronization verification | `node scripts/sync-docs.mjs --check` exit code 0 |
| Engineering | Fully automatic release | `powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -DryRun` preview; test clone verification version upgrade, document synchronization, submission, labeling and push full process |
| License | The license file is complete and consistent with the actual dependencies | Review against `core/go.mod`, `LICENSES/`, `LICENSING.md`, `NOTICE` |

### 11.2 Compatibility Matrix

| Platform | Official Release | Source Code Build | Description |
| --- | --- | --- | --- |
| Windows 10/11 x64 | Yes (NSIS `mar-setup-<ver>-amd64.exe`) | Yes | Requires WebView2 |
| macOS 13.4+ Intel x64 | Yes (`.dmg`, `.app.zip`) | Yes | Ad-hoc signed and not notarized; right-click → Open on first launch |
| Linux Ubuntu 22.04+ x64 | Yes (`.deb`, `.tar.gz`) | Yes | Built on Ubuntu 22.04 against glibc 2.35; needs GTK 3 and WebKitGTK 4.1 |
| macOS 13.4+ Apple Silicon | No | Upstream build path (`.dmg`, `.app.tar.gz`) | Not part of the current official release |

### 11.3 Test and Check Commands

```sh
# General entrance to quality inspection (requires complete native build environment)
make check

# sub-items
make core-check convo-check contracts-check
make desktop-check
make core-race convo-race contracts-race

# Documentation and Release
node scripts/sync-docs.mjs --check
powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -DryRun
```

Testing uses simulated upstream and synthetic models, no real API key is required.

---

## 12. Appendix

### 12.1 Related documents

| File/Directory | Description |
| --- | --- |
| `contracts/control-api.openapi.yaml` | Control plane OpenAPI contract |
| `contracts/protocol-capabilities.schema.json` | Protocol capability Schema |
| `apps/desktop/package.json` | The only source of product version number and front-end build script |
| `apps/desktop/installer/windows.nsh` | Windows NSIS Installer Script |
| `apps/desktop/scripts/sync-branding.mjs` | Unified brand asset distribution script |
| `core/internal/privacy/` | Rule detection and policy engine |
| `core/internal/privacymodel/` | Privacy model directory, download and selection management |
| `apps/privacy-worker/src/` | Rust privacy model inference process |
| `scripts/sync-docs.mjs` | Document version/statistics automatic synchronization |
| `scripts/publish-github.ps1` | Version upgrade, submission, labeling, push and Release automation |

### 12.2 Change Record

| Document version | Date | Description |
| --- | --- | --- |
| 1.0 | 2026-12-26 | First release: architecture, components, interfaces, privacy engine, logging, installation and acceptance matrix |
| 1.1 | 2026-12-26 | Align to the official version of MAR 1.0.2; add automatic version blocks and source code statistical baselines; supplement release automation and license compliance acceptance items |

<p align="center"><sub>© 2026 Madigi · MAR Product Specification · Version 1.1</sub></p>
