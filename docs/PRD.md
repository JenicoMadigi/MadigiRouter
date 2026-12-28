# MAR Product Requirements Document (PRD)

| Project | Content |
| --- | --- |
| Product name | MAR (Madigi Router - AstrLink) |
| Document name | Product Requirements Document (Product Requirements Document) |
| Document version | 1.1 |
| Applicable product versions | MAR 1.0.2 (kernel AstrLink 0.3.20 · `e617773`) |
| Document Status | Official Release |
| Maintainers | Madigi Product and Engineering Team |
| Latest update | 2026-12-26 |

> This document describes MAR's product background, goals, users, scope, functional and non-functional requirements, priorities, acceptance criteria and version planning. For the interface, data structure and deployment specifications at the system implementation level, see [Product Specification] (PRODUCT_SPEC.md); for the technical architecture, see [Architecture Design] (ARCHITECTURE.md).

---

## 1. Background and issues

### 1.1 Market background

AI programming assistants and automated agents have entered real production environments: clients such as Codex, Claude Code, Grok, Cursor, and OpenCode also exist in developers' daily work. Each client requires an independent API Key or subscription account, different protocols, and Base URLs, and will send the current warehouse's code, terminal output, configuration fragments, and business data as context to the upstream model.

These contexts are often mixed with sensitive information that should not leave the machine:

- Cloud vendor AccessKey, database connection string, private key, Token and other credentials;
- Real user’s email address, mobile phone number, bank card number, identity document, and account information;
- Intranet IP, internal domain name, private address, undisclosed project code name;
- Contextual entities such as real names, dates, addresses, etc.

Handing over this content to a third-party model involves compliance, privacy, and security risks; manual cleaning one by one is unreliable and interrupts the Agent's workflow.

### 1.2 Shortcomings of existing solutions

| Existing practices | Main issues |
| --- | --- |
| Manual desensitization / post-audit | Low efficiency, easy to miss, unable to cover every request and multiple rounds of tool calls |
| Only perform keyword filtering on the client | The rules are extensive, false positives and false negatives are high, and policies cannot be unified across clients |
| Clear text is forwarded by the gateway and audited by the cloud | Sensitive data has left the local machine, and post-event auditing cannot eliminate the leakage |
| Accounts/keys of multiple clients are managed separately | Credentials are dispersed, quotas are invisible, and unified routing and failover cannot be performed |
| Only desensitization is provided and restoration is not allowed | The model only sees placeholders, the returned results cannot return to the true values, and the Agent task fails |

### 1.3 Product Opportunities

MAR merges "**Unified Gateway**" and "**Local Privacy Gateway**" into the same desktop product: all Agent traffic first passes through the local loopback gateway, sensitive content is detected on the local machine and processed according to policies, and only desensitized requests are sent to the upstream; the upstream response is returned to the local machine and then restored to the real content and returned to the Agent. Users do not need to change clients or change workflows.---

## 2. Product positioning and goals

### 2.1 Product positioning

> **MAR is a local AI privacy gateway running on a personal computer: sensitive information has been identified and processed according to policies before leaving this computer; the model only sees placeholders, and the Agent gets the real results after restoration as usual. **

Product form: Windows 10/11 x64 desktop application (MyGo packaging, NSIS installer) + native loopback gateway
`astrlink-core` (default `127.0.0.1:8317`) + local model worker (Rust/ONNX Runtime).

### 2.2 Product Vision

Let every individual and team that uses AI Agent have a visible, controllable, and verifiable data outlet by default: privacy protection is the default behavior, not an additional option.

### 2.3 Product Goals

| Goal | Description | Measurement |
| --- | --- | --- |
| G1 data does not leave the local machine | Detection, policy, placeholder derivation, restoration, and recording are all completed on the local machine, and no cloud detection service is called | Number of cloud detection calls = 0; rule detection and policies are still available when the network is disconnected |
| G2 zero silent failure | Reject the request and record when the model is abnormal, and do not skip detection | Model fault injection test 100% reject and record |
| G3 multi-client unified management | One gateway accesses all Agents and upstream accounts | Supports 4 entrance protocols; each Agent can be assigned an independent token |
| G4 privacy protection does not destroy the experience | Placeholders are reversible, multi-round stable, streaming restoration, Agent task success rate does not decrease due to desensitization | The same value placeholder is consistent across rounds/restarts; SSE cross-block placeholder restoration is correct |
| G5 can be operated, maintained and audited | Request records, usage, costs, and error reasons can be checked, and the text is not captured by default | Statistics can be made by provider/model/token; text capture is turned off by default |
| G6 deliverable engineering quality | Source code, PRD, specifications, architecture, changelog and release automation are released simultaneously with each iteration | `sync-docs --check` passed for each release; GitHub Release is consistent with the tag |

### 2.4 Non-target (Out of Scope)

- **Does not provide large model inference service itself**: MAR only provides local privacy gateway and upstream routing, and does not have a built-in large language model.
- **No training, no fine-tuning of model**: The Guard model is released by Madigi in a fixed version and downloaded/imported on demand with the installation package.
- **No cloud control plane**: Accounts, policies, and records are all kept on the local machine, and no cloud management backend is built.
- **Not committed to the factual correctness of upstream model output**: MAR is responsible for privacy and gateway behavior and does not change model capabilities.
- **Not a replacement for endpoint security software**: The gateway only handles AI requests flowing through it and does not scan native files or processes.

---

## 3. Target users and portraits

### 3.1 Target users

| User type | Portrait | Core demands | Key scenarios |
| --- | --- | --- | --- |
| Personal full-stack / AI developer | Use multiple AI programming assistants and API accounts at the same time, focusing on efficiency and cost | One entrance to unify accounts, model routing, and cost visibility; do not want to hand over keys and business codes to upstream | Local project development, code review, automated scripts |
| Privacy-sensitive technical team | Small team or outsourced team, customer data and internal system information are sensitive | Unified policy, local desensitization, restoreable, auditable, and able to explain data boundaries to customers | Process customer work orders, internal code bases, and operational data |
| Compliance and security manager | Need to assess the data flow and compliance risks of AI tools | Clear data boundaries, configurable blocking strategies, audit records, traceable releases and licenses | Tool access review, security baseline inspection |
| Heavy users of upstream accounts | Have multiple subscriptions and API accounts with scattered quotas | Unified management of credentials, quotas, priorities, failover and session stickiness | Multi-model switching, current limiting and automatic switching in case of failure |

### 3.2 Typical user journey

1. **Installation**: Download `mar-setup-<version>-amd64.exe` and follow the wizard to complete the installation; the application appears in the start menu and tray.
2. **Connect to upstream**: Connect the subscription account (Codex / Claude / Grok), API Key, Coding Plan or compatible gateway in "API Provider".
3. **Access Client**: Create an access token, point the Agent's Base URL to `http://127.0.0.1:8317`, and select a compatible protocol.
4. **Configure privacy policy**: Enable entity categories and actions (`warn` / `block` / `redact`, etc.) in "Security Policy", and first test run to observe hits; download/import the Guard model when context entities are needed.
5. **Daily use**: Observe request traces, desensitization hits, upstream attempts and restoration results in "Real-time Request"; Agent can obtain real results normally.
6. **Review and Optimization**: View the usage and estimated costs by provider, model, and token in "Usage", and adjust routing, priority, and whitelist.

---

## 4. Scope and priority

Priority definition: **P0** = core capabilities that the first official version must have; **P1** = important enhanced capabilities; **P2** = experience optimization or planning capabilities.

### 4.1 Functional requirements list

#### FR-01 Local Privacy Detection (P0)

| Item | Description |
| --- | --- |
| Requirement description | Detect sensitive content locally before sending out requests, output entity categories, character spans and confidence levels; provide rule channels and local model channels |
| Rule channel | Regular + structure verification (Luhn, IP segment, URL form, etc.), covering strong mode keys, bank cards, email, etc., no need to download the model |
| Model Channel | Guard local model (ONNX Runtime) recognizes contextual entities such as names, addresses, dates, etc.; supports 10 types of entities |
| Scope | Ordinary text; when it comes to signed/encrypted resuming data, it will be processed according to a special protection path without damaging the message |
| Acceptance criteria | Rule detection is available when the model is closed; 10 types of entities can be detected after the model is opened; when the model loading/inference fails, the request is rejected and recorded, and is not released silently |

#### FR-02 Strategy Engine (P0)

| Item | Description |
| --- | --- |
| Requirement description | Execute `allow` (release) / `warn` (reminder) / `block` (interception) / `redact` (desensitization) four-level actions on the detection results |
| Segmentation control | Actions can be set one by one by entity category; supports whitelisting (such as allowing internal domain names); supports hit confidence threshold (Guard default ≥ 0.80, desktop alarm if below the threshold) |
| Trial run | Provide dry-run trial run to check the hit effect before using it for daily requests |
| Acceptance criteria | The four-level action behavior complies with the definition; the interception request will not reach the upstream; the value hit by the whitelist will not be processed; the trial run will not change the online forwarding content |

#### FR-03 Reversible placeholder and response restoration (P0)

| Item | Description |
| --- | --- |
| Requirement description | The `redact` action replaces the hit sensitive value with a placeholder; the placeholder returned by the upstream is restored to the original text locally |
| Stable derivation | Placeholder suffix = HMAC (key, category + original text), not a random number; the same value is mapped to the same placeholder after multiple rounds of conversations, the same session, and even restarts, preserving the upstream prefix cache |
| Key system | The HMAC key is derived from the device audit data key through HKDF; it is persisted in the stand-in ledger after restarting, and can be matched and restored when historical messages are returned |
| Streaming restore | `RestorePlaceholders` handles complete placeholders; `CarryRestorer` handles placeholders cut by SSE chunking |
| Security Boundary | Use HMAC instead of naked hashing, and the email/mobile phone number cannot be enumerated and restored; values involving JSON escape (quotes/backslashes) would rather not be restored or destroy the message; consider signing/encrypted resumable data and take a special protection path |
| Acceptance criteria | The same value is consistent across rounds/restarts; the original text does not appear in the upstream request; the streaming response is correctly restored across chunked placeholders; values containing JSON escape characters will not destroy the legality of the response |

#### FR-04 Guard local model management (P0)

| Item | Description |
| --- | --- |
| Requirement description | Select the model and quantified version in "Security Policy", complete the download or import it locally, and then enable it |
| Download management | Supports pausing (retaining downloaded content), resuming/retrying to resume downloads, and continuing unfinished downloads after restarting the application; cancel/delete to remove installation records and files |
| Local import | You can select the prepared model directory or the supported `.onnx` file; the network share needs to be mounted as a local path first; apply verification and copy the required files to your own model directory |
| Occupancy constraints | Models being used by the policy must be deselected before they can be deleted |
| Resource prompts | Display resource estimates before activation; clear progress and error prompts during download and installation |
| Acceptance criteria | Downloads can be paused/resumed/cancelled; there will be clear prompts if local import verification fails; the selected model cannot be deleted; detection will not be skipped silently when the model is unavailable |

#### FR-05 multi-protocol entrance (P0)

| Item | Description |
| --- | --- |
| Requirement description | Four types of protocol entrances are exposed to the outside world: OpenAI Responses, OpenAI Chat Completions, Anthropic Messages, and Gemini GenerateContent |
| Entry path | `POST /v1/responses`, `POST /v1/chat/completions`, `POST /v1/messages`, `POST /v1beta/models/{model}:generateContent` |
| Streaming and transmission | Supports SSE streaming responses, Responses WebSocket, request body size limit (MiB, `0` means no local upper limit) |
| Acceptance criteria | All four types of protocol requests can be forwarded to the compatible upstream through the gateway and returned correctly; the streaming response is complete; the over-limit request body is rejected and a clear error is returned |

#### FR-06 Upstream unified access and account management (P0)

| Item | Description |
| --- | --- |
| Requirement description | Connect to Codex, Claude, Grok subscriptions, compatible gateways such as mainstream manufacturer APIs, Coding Plan and New API, and uniformly manage accounts, credentials and quotas |
| Credential storage | Credentials and local keys are stored in the local data directory. Subscription authorization uses system credential storage; the complete key is not echoed in clear text on the interface |
| Network | Supports system proxy (manual HTTP/HTTPS and SOCKS5; does not support PAC/WPAD automatic scripts) and outbound proxy configuration (Environment/System/Direct Connect) |
| Upstream identity | Gateway forwarding must not inject MAR/AstrLink branding into upstream request headers, parameters, request IDs, or prompts; retain each client's existing identity policy |
| Acceptance criteria | Each account type can be created, tested, activated/deactivated; the credentials can be used after restarting; outbound requests do not carry the gateway brand header |

#### FR-07 Model Routing and Failover (P0)

| Item | Description |
| --- | --- |
| Requirement description | Support model name redirection to target model, setting provider priority, failure retry and provider switching; perform protocol conversion according to upstream capabilities |
| Selection strategy | Select providers that support both the target model and the current protocol by priority; the same session preferentially reuses the last provider (session stickiness) |
| Acceptance criteria | Redirection rules take effect; when the primary provider fails, retry and switch according to the policy; in scenarios where session stickiness is supported, the same session continues to hit the same provider unless it is unavailable |

#### FR-08 Access token and authentication (P0)

| Item | Description |
| --- | --- |
| Requirement description | Create, name, and revoke access tokens; the inference entrance verifies Bearer tokens; different Agents can allocate independent tokens and revoke them individually |
| Management interface | An independent control token is used between the desktop host and the core (passed in via stdin and does not appear in the command line parameters), which is isolated from the inference access token |
| Acceptance criteria | No token/wrong token request is rejected; invalid immediately after revocation; independent tokens do not affect each other |

#### FR-09 Request records, usage and fees (P0)

| Item | Description |
| --- | --- |
| Requirement description | Record requests, session traces, upstream attempts and error reasons; count usage and estimate costs by provider, model, access token |
| Storage | Local SQLite (pure Go driver, no CGO) |
| Text privacy | Request text capture is turned off by default; it can be turned on as needed and then cleaned separately |
| Acceptance criteria | Requests can be traced back to provider/model/time-consuming/error; body is not persisted when body capture is turned off; usage statistics can be filtered by dimensions |

#### FR-10 Desktop Host and System Integration (P0)

| Item | Description |
| --- | --- |
| Requirement description | MyGo desktop host manages windows, trays, single instances, starts automatically at boot, pulls up and protects `astrlink-core` and on-demand workers |
| Tray | The three states of the tray reflect the status of the gateway in real time (running/read by CLI/stopped); when closing the main window, you can choose to hide it in the tray or exit; the gateway continues to run after hiding |
| Appearance | Follow the system / light / dark; interface language Simplified Chinese / English / Japanese |
| Protocols and Identification | Display name MAR; executable file `MAR.exe`; application identification `com.madigi.mra`; URL protocol `mar://`; shortcut `MAR.lnk` |
| Acceptance criteria | Repeated startup will not generate multiple instances; the tray status is consistent with the actual gateway status; exiting the application will stop the gateway; it will take effect automatically after booting |

#### FR-11 Installation, Upgrade and Diagnosis (P0/P1)

| Item | Description |
| --- | --- |
| Installer | NSIS installer; supports `/S` silent installation and `/UPDATE` self-update protocol; runtime library (DirectML.dll and ONNX Runtime license statements are distributed with the package, VC++ x64 runtime library is detected and silently completed during installation) |
| Update | Version update check and update prompt; update installation retains user data and configuration |
| Diagnosis | Request records and Agent diagnostic skills (AstrLink Debug), MCP diagnostic tools; support the installation of debugging skills and MCP for detected tools |
| Acceptance Criteria | Silent installation is successful; data retention after overwrite upgrade; diagnostic installation/uninstallation only affects the configuration of MAR management |

#### FR-12 Plug-ins and Extensions (P1)

| Item | Description |
| --- | --- |
| Requirement description | Plug-in host and plug-in API: plug-in list, permissions, build/installation/statistics and tool plug-ins; Control API provides external management capabilities through the OpenAPI contract |
| Contract | `contracts/control-api.openapi.yaml` and `contracts/protocol-capabilities.schema.json` are stable contracts; contract verification is included in the check |
| Acceptance criteria | The contract verification is passed; the sample plug-in can be installed and loaded by the host; the plug-in permission boundary takes effect |

#### FR-13 Diagnostic Skill Package and Command Line (P1)

| Item | Description |
| --- | --- |
| Requirement description | Provide `astrlink-cli` command line diagnosis, `astrlink-mcp` MCP request diagnosis tool, as well as ACP delegation, desensitization placeholder and other Agent skill packages |
| Acceptance criteria | CLI can connect to running instances and read desensitized diagnostic information; MCP tools can return request traces |

#### FR-14 multi-platform source code compatible (P2)

| Item | Description |
| --- | --- |
| Requirement description | The source code retains the upstream macOS/Linux build path (`.dmg`, `.deb`, AppImage, etc.); the MAR official release is currently for Windows 10/11 x64, other platforms need to be built from the source code themselves |
| Acceptance Criteria | Upstream cross-platform build scripts remain available and cross-compilation is not broken by MAR brand replacement |

### 4.2 Function priority matrix

| Capability Domain | P0 | P1 | P2 |
| --- | --- | --- | --- |
| Privacy protection | Rule detection, Guard model, four-level strategy, placeholder derivation and restoration, model management | Custom rules and more entities (with upstream) | — |
| Gateway access | Four-protocol entrance, subscription and API access, model routing, token authentication | WebSocket Responses, plug-in ecology | Multi-platform official release |
| Observation and operation and maintenance | Request records, usage and costs, diagnostic skills | Plug-in statistics, cost chart enhancements | — |
| Desktop experience | Tray three-state, single instance, self-starting, trilingual interface, installation and upgrade | More tray panel customization | — |

---## 5. Non-functional requirements

### 5.1 Performance and Resources

| Number | Requirements |
| --- | --- |
| NFR-P1 | The gateway listens to `127.0.0.1:8317` by default and only binds the loopback address; when the port is occupied, it automatically falls back to an idle port and displays the actual address on the interface |
| NFR-P2 | Rule detection does not depend on the model and can be used after cold start; the Guard model is loaded on demand, and the model weights are not forced to be downloaded with the installation package |
| NFR-P3 | Single-process gateway completes authentication, routing, privacy policy, protocol conversion, recording and usage; it will not be interrupted by hiding/minimizing the desktop window |
| NFR-P4 | The upper limit of the request body size can be configured in MiB. `0` means there is no local upper limit; requests exceeding the limit are explicitly rejected |
| NFR-P5 | The official Windows installation package is about 103.62 MB (`mar-setup-1.0.2-amd64.exe` 108,656,357 bytes), and the disk space after installation is about 400 MB (excluding optional models) |

### 5.2 Security and Privacy

| Number | Requirements |
| --- | --- |
| NFR-S1 | Detection, strategy, placeholder derivation and restoration, and recording are all completed locally; the cloud detection service is not called |
| NFR-S2 | Requests must be rejected and logged when local model loading or inference fails, **Zero silent failure** |
| NFR-S3 | HMAC keys are derived from the device audit data key via HKDF; use of enumerable naked hashes is prohibited; keys do not leave the machine |
| NFR-S4 | Access tokens and control tokens are separated; control tokens are passed in via standard input and are prohibited from appearing in command line parameters and logs |
| NFR-S5 | Request body capture is turned off by default; the body after it is turned on can be cleaned individually as needed |
| NFR-S6 | Forwarded requests must not inject gateway brand identity headers (`originator`, `User-Agent`, `Via`, `X-Powered-By`, `X-AstrLink-*`, etc.); retain the caller content and each client identity policy |
| NFR-S7 | Credentials are stored in local protected storage (system credential storage / local key); logs and error messages must not reveal tokens, keys and sensitive text |
| NFR-S8 | Upstream only receives content masked according to policy; restoration only occurs on the local response path |

### 5.3 Reliability and Compatibility

| Number | Requirements |
| --- | --- |
| NFR-R1 | Automatically retry upstream failure and switch providers according to priority; the same session preferentially reuses the last provider to improve cache hits and stability |
| NFR-R2 | The placeholder for the same value is consistent across rounds, across sessions, and after restart; the stand-in ledger supports historical message return matching |
| NFR-R3 | SSE block-cut placeholders can be restored correctly by `CarryRestorer`; values that cannot be restored safely are skipped to ensure that the message is legal |
| NFR-R4 | Supports Windows 10/11 x64 and WebView2; the interface supports three languages: Simplified Chinese, English, and Japanese |
| NFR-R5 | The installer supports silent installation and overwrite self-update; upgrade retains user data, configuration and keys |### 5.4 Maintainability and engineering quality

| Number | Requirements |
| --- | --- |
| NFR-M1 | The five-layer architecture has clear responsibilities, and the layers communicate through the `contracts/` contract; the core internal packages are divided by domain (52 Go internal packages) |
| NFR-M2 | Testing uses simulated upstream and synthetic small models, no real API Key is required; key modules include unit testing and regression testing |
| NFR-M3 | All changes pass `gofmt` / `go vet` / Rust `fmt` + `clippy` / Front-end `oxlint` + `prettier` / Documentation `markdownlint` + `prettier` and other specification checks |
| NFR-M4 | Each version must have a CHANGELOG entry; the version number and source code statistics in the README, PRD, and specifications are automatically synchronized by the script and passed `--check` verification |
| NFR-M5 | Each iteration completes the fully automatic GitHub release of source code, documents, and tags through a single release command. The process is repeatable, rollable, and auditable |

### 5.5 Compliance and Licensing

| Number | Requirements |
| --- | --- |
| NFR-L1 | Own source code complies with Apache License 2.0; Core-linked RelayKit complies with AGPL-3.0, and combined distribution must comply with AGPL-3.0 as a whole and fulfill corresponding source code obligations |
| NFR-L2 | Third-party copyright, license and attribution statements reserved (`LICENSES/`, `NOTICE`, `LICENSING.md`) |
| NFR-L3 | Indicate modifications and upstream sources; the download page and warehouse also provide corresponding source code acquisition methods |
| NFR-L4 | Do not submit access tokens, keys, model weights, application databases, or generated installation packages to the repository |

---

## 6. Data and Privacy by Design

### 6.1 Data classification and flow direction

| Data | Storage location | Whether to leave the machine |
| --- | --- | --- |
| Upstream API Key / Subscription Credentials | Native Credential Store / System Credential Store | Only sent to the upstream configured by the corresponding user |
| Local Key `local.key`, Audit Data Key | Local Data Directory | No |
| Access tokens, policies, whitelists | Native configuration/SQLite | No |
| Request body (when capture is enabled) | Native SQLite | Not persisted by default; desensitized according to policy before forwarding |
| Usage, cost estimates, error reasons | Native SQLite | No |
| Guard model weights | Native model directory (download or import on demand) | No |
| Privacy detection call | Native `privacy-worker` | No (cloud call 0 times) |

### 6.2 Illustration of placeholder reversible mechanism

```text
Original value v, category c
    │
    ├─ HMAC-SHA256( K_hmac, c ‖ v ) ──► Stable suffix suffix
    │ K_hmac = HKDF(Device Audit Data Key, ...)
    ▼
Placeholder = <c_SUFFIX> ──► Upstream only sees placeholder
    ▲
    └─ Native stand-in ledger persistent mapping (restoreable after restart)
Response flow ──► RestorePlaceholders / CarryRestorer ──► Original text returned to Agent
```

---

## 7. Success Indicators (KPIs)

| Dimensions | Metrics | Goals |
| --- | --- | --- |
| Privacy effectiveness | In the request to open `redact`, the number of sensitive values ​​of the original text visible to the upstream | 0 |
| Privacy Reliability | Number of silently released requests in model failure scenarios | 0 |
| Experience continuity | Placeholder consistency rate for the same value in multiple rounds of dialogue | 100% |
| Protocol coverage | Four types of entrance protocol compatibility test pass rate | 100% |
| Routing Reliability | Automatic retry/switchover success rate after primary provider failure | ≥ 99% (when backup provider is available) |
| Engineering quality | Document synchronization verification (`sync-docs --check`) pass rate during release | 100% |
| Release efficiency | Upgrading from version number to GitHub Release in a single iteration requires manual steps | 1 command |
| User cost visualization | Number of dimensions to view usage and estimated charges by provider/model/token | 3-dimensional full coverage |

---

## 8. Version planning

### 8.1 Released version

| Version | Date | Topic |
| --- | --- | --- |
| MAR 1.0.0 | 2026-12-23 | The first MAR release: based on the AstrLink 0.3.20 (`e617773`) kernel to complete the replacement of the brand and icon system, the official website and the three environment download SHA-256 are consistent |
| MAR 1.0.1 | 2026-12-24 | Installation package revision (`mar-setup-1.0.1-amd64.exe`) |
| MAR 1.0.2 | 2026-12-24 | Current official version: `MAR.exe` product version 1.0.2, installation package `mar-setup-1.0.2-amd64.exe`, official website download and installation package SHA-256 acceptance consistent |

### 8.2 Follow-up planning (Roadmap)

| Version theme | Planning content | Priority |
| --- | --- | --- |
| 1.1.x release automation deepening | Automatically generate a draft release note for each iteration, automatically attach installation packages and verification files to GitHub Release, and automatically verify that the official website and warehouse versions are consistent after release | P1 |
| 1.1.x Privacy Policy Template | Provides policy presets, import and export for common scenarios (code warehouse, customer service tickets, financial data) to reduce first-time configuration costs | P1 |
| 1.2.x Observability enhancement | Usage and cost trend view, request delay and failure rate decomposition, export of desensitized diagnostic package | P2 |
| 1.2.x Ecology and Platform | Enhanced plug-in market governance; macOS / Linux official release evaluation and signature, notarization, automatic update pipeline | P2 |

> Planning items do not represent the capabilities of the current version; actual delivery is subject to [CHANGELOG](CHANGELOG.md) and the corresponding version source code.

---

## 9. Risks and Countermeasures

| Risk | Impact | Probability | Countermeasures |
| --- | --- | --- | --- |
| Local model loading/inference failure leads to privacy detection failure | High | Medium | Zero silent failure: Failure is rejected and recorded; the rule channel does not rely on the model; the interface gives actionable errors |
| Desensitized placeholders destroy the upstream prefix cache or cause model misunderstanding | Medium | Medium | HMAC stable derivation remains consistent across rounds; placeholders are semantic prefixes (such as `EMAIL`, `PAYMENT_CARD`); trial run verification |
| Streaming response placeholder is cut off in chunks | Medium | Medium | `CarryRestorer` caches across chunks; skips restoration when it cannot be restored safely to ensure that the message is legal |
| Upstream rejects desensitized content or returns abnormal format | Medium | Low | Provides `warn` and whitelist policies; actions can be adjusted according to entity categories; text capture is turned off by default to facilitate on-demand diagnosis |
| RelayKit AGPL-3.0 Compliance obligations are ignored | High | Medium | `LICENSING.md`, `NOTICE`, `LICENSES/AGPL-3.0.txt` are released with the warehouse; the source code entrance is prominently provided on the download page |
| Third-party account risk control (subscription to identity policy changes) | Medium | Medium | Reuse existing identity policies and shared identity policies for each client, and continuously test connection and quota interfaces |
| The omission of brand replacement causes the interface/installer to still display the upstream name | Low | Medium | Unify the brand source `assets/branding/` and the generation script; check the installer, tray, shortcuts, and official website before publishing |
| Each iteration document lags behind the source code | Medium | High | `sync-docs.mjs` automatically updates and `--check` verifies; `publish-github.ps1` forces synchronization before pushing |

---

## 10. Acceptance Criteria (Definition of Done)

For a MAR version to be releasable, it must also meet:

1. **Source code is complete**: `apps/`, `core/`, `convo/`, `contracts/`, `scripts/`, `docs/` and other source codes and documents are all submitted. The warehouse does not contain tokens, keys, model weights, application databases and build products.
2. **Document synchronization**: The automatic version blocks and source code statistics of `README.md` and `docs/PRODUCT_SPEC.md` are generated by `node scripts/sync-docs.mjs`, and the exit code of `node scripts/sync-docs.mjs --check` is 0.
3. **CHANGELOG Complete**: There is a version entry consistent with the `apps/desktop/package.json` version at the top of `docs/CHANGELOG.md`, including the date and change description.
4. **Quality Check**: `make core-check convo-check contracts-check`, `make desktop-check`, etc. related to the change pass (or a clear reason why the environment is unavailable is documented).
5. **License Integrity**: `LICENSE`, `LICENSING.md`, `NOTICE`, `LICENSES/` are consistent with the actual dependencies of the source code.
6. **Release traceability**: Git tag `v<version>`, GitHub Release title and description, installation package SHA-256 and CHANGELOG records are consistent.
7. **Full-automatic release**: Executing `powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1` can complete version upgrade, document synchronization, submission, labeling, push and Release creation at one time without manual modification of documents.

---

## 11. Glossary

| Terminology | Meaning |
| --- | --- |
| Agent | AI client or automation agent that calls the upstream model (such as code assistant, conversation client, MCP tool) |
| Guard local model | Madigi embedded compact Chinese and English privacy entity detection model (`QuantumNous/astrlink-guard` v0.1.3) |
| Entity | Detected sensitive information fragments, including category, character span and confidence level |
| Placeholder | A reversible mark that replaces the original text after `redact`, such as `<EMAIL_…>`, `<PAYMENT_CARD_…>` |
| Stand-in ledger | Native persistent placeholder mapping records, supporting matching and restoration after restart |
| `warn` / `block` / `redact` / `allow` | Four levels of privacy policy actions: reminder, interception, desensitization, release |
| dry-run | Trial run: only observe the hit effect without changing the actual forwarding content |
| Session stickiness | Priority is given to reusing the last selected provider for the same session |
| Upstream | Vendor API or subscription endpoint that ultimately provides model inference services |
| Access token | Credentials used by clients when calling the native gateway inference interface |
| Control token | Credentials for desktop host management core processes, isolated from access tokens |
| Source code/assembler provided separately | Own source code provided only according to Apache-2.0; and Core assembly program including RelayKit (the whole must comply with AGPL-3.0) |

---

## 12. Reference documentation

- [Product Specifications](PRODUCT_SPEC.md)
- [Architecture Design](ARCHITECTURE.md)
- [Update Log](CHANGELOG.md)
- [Release Process](RELEASE.md)
- [Security Policy](../SECURITY.md)
- [License Description](../LICENSING.md)
- [User Guide](guides/README.md)

<p align="center"><sub>© 2026 Madigi · MAR Product Requirements Document · Version 1.1</sub></p>