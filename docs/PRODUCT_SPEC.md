# MAR 产品规格说明书（Product Specification）

| 项目 | 内容 |
| --- | --- |
| 产品名称 | MAR（Madigi Router - AstrLink） |
| 文档名称 | 产品规格说明书（Product Specification / SRS） |
| 文档版本 | 1.1 |
| 适用产品版本 | MAR 1.0.2 |
| 内核版本 | AstrLink 0.3.20（提交 `e617773`） |
| 文档状态 | 正式发布 |
| 最近更新 | 2026-12-26 |

<!-- AUTO:OVERVIEW:START -->
**当前版本：v1.0.2** · 内核：AstrLink 0.3.20（e617773） · 最新发布：2026-12-24 · 官方平台：Windows 10/11 x64

[![Version](https://img.shields.io/badge/version-v1.0.2-2F6BFF.svg)](docs/CHANGELOG.md) [![License](https://img.shields.io/badge/license-Apache--2.0%20%7C%20AGPL--3.0-F08C00.svg)](LICENSING.md) [![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-05080F.svg)](#快速开始)
<!-- AUTO:OVERVIEW:END -->

> 本规格说明书定义 MAR 的系统边界、组件职责、接口契约、数据与隐私行为、性能与安全要求以及验收矩阵，是研发、测试、发布与合规评审的共同基线。需求背景与优先级见 [产品需求文档（PRD）](PRD.md)，实现地图见 [架构设计](ARCHITECTURE.md)。

---

## 1. 范围与术语

### 1.1 文档范围

本规格覆盖 MAR 桌面应用（Windows 10/11 x64 官方发行版）及其本机网关、本地模型 worker、控制面契约与上游适配；跨平台源码路径（macOS / Linux）作为上游兼容能力保留，不属于当前官方发行验收范围。

### 1.2 规范性用语

- **必须 / MUST**：强制要求，缺失即不通过验收。
- **应该 / SHOULD**：推荐要求，偏离需记录理由。
- **可以 / MAY**：可选能力。

### 1.3 术语

| 术语 | 定义 |
| --- | --- |
| 入口（Ingress） | 客户端访问 MAR 的本机 HTTP/WebSocket 服务入口，默认 `127.0.0.1:8317` |
| 上游（Upstream） | MAR 转发请求的最终模型服务（厂商 API、订阅端点、Coding Plan、兼容网关） |
| 实体（Entity） | 本地检测识别出的敏感片段，含类别、字符跨度与置信度 |
| 策略（Policy） | 实体类别到动作（`allow` / `warn` / `block` / `redact`）及白名单、阈值等规则的集合 |
| 占位符（Placeholder） | 脱敏时替代原文的可逆标记，如 `<EMAIL_a91f3c…>` |
| 还原（Restore） | 在响应返回客户端前，把本机占位符替换回原文的过程 |
| 控制面（Control API） | 桌面界面/宿主管理核心的本地接口，契约位于 `contracts/control-api.openapi.yaml` |

---

## 2. 产品标识与版本

| 项 | 规格 |
| --- | --- |
| 显示名称 | MAR（Madigi Router - AstrLink）；开发版显示 `MAR Dev` |
| 可执行程序 | `MAR.exe`（桌面宿主，MyGo 打包） |
| 应用标识符 | `com.madigi.mra` |
| URL 协议 | `mar://` |
| 快捷方式 | `MAR.lnk` |
| 产品版本来源 | `apps/desktop/package.json` 的 `version` 字段（当前 `1.0.2`） |
| 内核来源 | AstrLink `0.3.20`（`e617773`） |
| 品牌色 | 图标底座琥珀橙 `#F08C00`；深空蓝 `#05080F`；产品蓝 `#2F6BFF`；聚焦环 `#7AA5FF`；长春花蓝 `#6F9BFF` |
| 界面主题 | 浅色 `--primary #2F6BFF`；深色 `--primary-fill #2F6BFF`；聚焦环 `#7AA5FF` |
| 官方发行平台 | Windows 10 / 11 x64（NSIS 安装器，`mar-setup-<版本>-amd64.exe`） |
| 文档语言 | 简体中文（主）、English（README.en.md）；界面支持 简体中文 / English / 日本語 |

---

## 3. 系统总体架构

### 3.1 分层模型

```text
L1 宿主层      apps/desktop（Go + MyGo 0.9.0）
              窗口 · 托盘三态 · 单实例 · 开机自启 · 系统凭据 · 进程守护 · 本地 IPC
        │
L2 界面层      apps/desktop/src（React 19.2.8 + TypeScript 7.0.2 + Rsbuild 2.1.7 + Tailwind CSS 4.3）
              254 个根级 TS/TSX 模块 · 230 个组件文件 · 三语 i18n · WebView2 渲染
        │  contracts/control-api.openapi.yaml（本地控制面契约）
L3 网关核心层  core/internal（Go 单进程 astrlink-core · 52 个内部包）
              ingress · controlapi · pluginhost · plugin · privacy · privacymodel · storage ·
              transport · providerapi · subscription · pricing · accountauth · acprelay ...
        │
L4 隐私与模型层  core/internal/privacy（规则）· privacymodel（模型管理）
              apps/privacy-worker（Rust + ONNX Runtime，Guard）· apps/classifier-worker（Rust，路由分类）
        │
L5 上游与协议层  providerapi · subscription · codingplan · accountauth · transport · networkproxy ·
              claudeofficial · relaykitbridge（RelayKit 协议桥）
```

### 3.2 运行时进程拓扑

```text
MAR.exe（桌面宿主 · MyGo）
 ├─ WebView2（React 界面渲染）
 ├─ astrlink-core.exe      Go 网关 · 127.0.0.1:8317 · 单二进制 · 纯 Go SQLite
 ├─ astrlink-privacy-worker.exe     Rust · Guard 隐私模型推理（ONNX Runtime 1.31.0 DirectML / macOS Core ML）
 ├─ astrlink-classifier-worker.exe  Rust · 模型路由分类
 ├─ astrlink-cli.exe       命令行诊断（连接最后启动的实例）
 └─ astrlink-mcp           MCP 请求诊断工具
```

| 进程 | 语言/运行时 | 启动方式 | 职责 |
| --- | --- | --- | --- |
| `MAR.exe` | Go + MyGo 0.9.0 / WebView2 | 用户启动 | 窗口、托盘、单实例、自启动、系统凭据、子进程管理与守护 |
| `astrlink-core.exe` | Go（`go build -trimpath ./cmd/astrlink-core`） | 由桌面宿主拉起 | 鉴权、路由、隐私策略执行、协议转换、流式转发、记录与用量、控制 API、插件宿主 |
| `astrlink-privacy-worker.exe` | Rust 1.88+ / ONNX Runtime | 按需拉起 | Guard 模型推理，返回实体类别、跨度、置信度 |
| `astrlink-classifier-worker.exe` | Rust | 按需拉起 | 模型路由自动分类 |
| `astrlink-cli.exe` / `astrlink-mcp` | Go | 用户或 Agent 调用 | 诊断、请求轨迹读取、MCP 工具 |

### 3.3 代码规模基线

<!-- AUTO:STATS:START -->
| 指标 | 数值 |
| --- | ---: |
| Go 源码（非测试） | 233,353 行 |
| TypeScript / TSX 源码（非测试） | 164,471 行 |
| Rust 模型 Worker | 9,893 行 |
| Go 内部包（`core/internal`） | 52 个 |
| 自动化测试代码（Go / TS / TSX） | 266,933 行 |
| Markdown 文档 | 41 个 |

_统计数据由 `scripts/sync-docs.mjs` 在每次发布时从当前源码树自动计算。_
<!-- AUTO:STATS:END -->

> 统计由 `scripts/sync-docs.mjs` 从当前源码实时计算；历史网站公开的 1.0.0 数据（499,322 行核心源码、269,628 行测试代码）与此处基线口径一致。

### 3.4 核心内部包地图（`core/internal`，52 个）

| 领域 | 代表包 | 规格说明 |
| --- | --- | --- |
| 入口与转发 | `ingress`、`transport`、`endpoint`、`networkproxy`、`relaykitbridge` | 四协议接入、SSE/WebSocket、协议转换、出站代理 |
| 隐私 | `privacy`、`privacymodel`、`privacyworker`、`injection` | 规则检测、模型生命周期、策略执行、注入防护 |
| 账号与凭据 | `accesstoken`、`secretstore`、`localkey`、`accountauth`、`claudeofficial`、`vertexauth`、`subscription`、`codingplan`、`providerapi` | 访问令牌、凭据保险箱、本地密钥、订阅与上游适配 |
| 路由与模型 | `automodel`、`autoclassifier`、`autotaxonomy`、`autotext`、`modelmeta`、`metadata`、`planner`、`servicemodel`、`servicetest` | 模型名解析、自动分类与路由、提供商选择 |
| 记录与费用 | `storage`、`pricing`、`pluginstats` | SQLite 持久化、定价与费用估算、统计 |
| 控制面与插件 | `controlapi`、`plugin`、`pluginhost`、`pluginbuild`、`plugininstall`、`plugincli`、`taskplugin`、`coreapp`、`console` | OpenAPI 控制面、插件生命周期与市场 |
| 会话与系统 | `acprelay`、`agentcli`、`claudecli`、`clientcli`、`builtintools`、`imagecompress`、`systemprompt`、`sync`、`jsonedit`、`jsonpatch`、`parentwatch`、`buildinfo`、`testutil` | ACP 中继、客户端识别、上下文与配置处理、可观测信息 |

---

## 4. 组件规格

### 4.1 桌面宿主（`apps/desktop`，L1）

| 编号 | 规格 |
| --- | --- |
| HOST-01 | 单实例运行；再次启动已运行的实例时激活原窗口 |
| HOST-02 | 管理主窗口显示/隐藏与托盘面板；关闭主窗口可选择隐藏到托盘或退出；隐藏到托盘时网关继续运行 |
| HOST-03 | 托盘实时反映网关状态，至少包含三态：运行 / 被 CLI 读取 / 已停止 |
| HOST-04 | 支持登录系统后自动启动（可在设置中启用） |
| HOST-05 | 通过系统凭据存储保存订阅授权等敏感凭据；本地数据目录保存 SQLite、配置、凭据表与本地密钥 `local.key` |
| HOST-06 | 拉起并守护 `astrlink-core`，按需拉起 Rust worker；退出应用时停止所管理的子进程 |
| HOST-07 | 为界面提供本地 IPC / 类型化桥接（`native-host/`）；界面不直连外网 |
| HOST-08 | 支持更新检查、更新提示与覆盖升级；升级保留用户数据与配置 |
| HOST-09 | 安装器为 NSIS：支持 `/S` 静默安装与 `/UPDATE` 自更新协议；检测并静默补齐 VC++ x64 运行库；随包分发 DirectML.dll（约 18.5 MB）与 ONNX Runtime 许可声明 |
| HOST-10 | 网络：默认启用系统代理，支持手动 HTTP/HTTPS 与 SOCKS5，不支持 PAC/WPAD 自动代理脚本；修改端口或代理后需重启网关生效 |

### 4.2 界面层（`apps/desktop/src`，L2）

| 编号 | 规格 |
| --- | --- |
| UI-01 | 技术栈：React 19.2.8、TypeScript 7.0.2、Rsbuild 2.1.7、Tailwind CSS 4.3、Radix UI、motion 13、Recharts 3.10、Shiki 4.4、i18next 26 |
| UI-02 | 界面语言：简体中文 / English / 日本語，文案资源位于 `apps/desktop/src/i18n/locales/` |
| UI-03 | 功能模块：实时请求（请求轨迹 / 会话上下文 / 工具调用）、API 提供商与额度、访问令牌、模型路由与重定向、安全策略与试运行、隐私模型管理、定价与用量图表、插件市场、设置中心（托盘面板 / 外观 / 网络代理） |
| UI-04 | 主题：跟随系统 / 浅色 / 深色，修改立即生效 |
| UI-05 | 品牌：应用名称、Logo、主题色板由 `app-branding.ts` 与统一品牌资产生成；品牌替换不改变功能模块 |
| UI-06 | 界面通过受控管理接口与桌面宿主本地 IPC 读写状态，不直连上游；界面关闭或隐藏不作为网关停止条件 |

### 4.3 网关核心（`core`，L3）

| 编号 | 规格 |
| --- | --- |
| CORE-01 | 单个 Go 进程 `astrlink-core`，内部包含 52 个包；版本经 `-ldflags -X buildinfo.Version` 注入 |
| CORE-02 | 推理监听默认 `127.0.0.1:8317`，支持端口占用时回退到空闲端口（`--inference-port-fallback`） |
| CORE-03 | 数据存储使用纯 Go SQLite 驱动（`modernc.org/sqlite`），免 CGO；数据库位于数据目录 |
| CORE-04 | 核心直接链接 RelayKit（`relaykitbridge`）；分发时须遵守 [LICENSING.md](../LICENSING.md) 中 AGPL-3.0 义务 |
| CORE-05 | 独立运行（自定义宿主）时必须同时传入 `--data-dir` 与 `--control-token-stdin`，控制令牌从标准输入读取，禁止出现在命令行参数 |
| CORE-06 | 不带参数独立启动时仅提供基础健康检查，不自动加载桌面配置，不能直接用于上游推理 |
| CORE-07 | 支持 `--max-request-body-mib`（请求体上限，`0` 表示不设本地上限） |
| CORE-08 | 日志与错误记录不得包含访问令牌、控制令牌、上游密钥与未经策略允许的敏感原文 |

### 4.4 会话识别库（`convo`）

| 编号 | 规格 |
| --- | --- |
| CONVO-01 | Go 库，识别会话与用户轮次、请求摘要与用户摘要（`RequestSummary.UserDigests`）、辅助调用不改变线程轮次等 |
| CONVO-02 | 使用规范化版本 `NormalizationVersion = 1` 与 HMAC 指纹、HKDF 密钥派生 |
| CONVO-03 | 遵循语义化版本，模块标签采用 `convo/vX.Y.Z` 形式；变更记录见 `convo/CHANGELOG.md` |

### 4.5 契约（`contracts`）

| 编号 | 规格 |
| --- | --- |
| CTR-01 | `contracts/control-api.openapi.yaml`：控制面 API 的 OpenAPI 契约，界面与核心共同遵循 |
| CTR-02 | `contracts/protocol-capabilities.schema.json`：协议能力声明 Schema |
| CTR-03 | `contracts/examples/`：契约示例（包含凭据引用示例，使用占位符而非真实密钥） |
| CTR-04 | 契约变更必须通过 `make contracts-check` 与契约校验脚本 |

---

## 5. 接口规格

### 5.1 推理入口（Ingress）

监听地址：`127.0.0.1:8317`（仅回环；端口被占用时自动回退，实际地址以界面或日志为准）。

| 协议 | 方法与路径 | 说明 |
| --- | --- | --- |
| OpenAI Responses | `POST /v1/responses` | 支持 SSE 流式与 Responses WebSocket 续接 |
| OpenAI Chat Completions | `POST /v1/chat/completions` | 兼容主流 OpenAI 客户端与 SDK |
| Anthropic Messages | `POST /v1/messages` | 兼容 Anthropic 协议客户端 |
| Gemini GenerateContent | `POST /v1beta/models/{model}:generateContent` | 兼容 Gemini 协议客户端 |

通用要求：

- **鉴权**：推理请求必须携带有效的访问令牌（`Authorization: Bearer <token>`），令牌可独立撤销。
- **协议转换**：按上游能力做协议转换；转换细节与诊断信息遵循 `protocol-capabilities.schema.json`。
- **流式**：支持 SSE；Responses 支持 WebSocket；流式响应中的占位符还原遵循 §6.5。
- **请求体上限**：按配置的 MiB 上限拒绝超限请求；`0` 表示不设本地上限，上游自身限制仍然适用。
- **错误语义**：上游失败先按策略重试并切换提供商；所有尝试与最终错误原因写入记录；对客户端返回与协议一致的错误响应。

### 5.2 控制面接口

- 契约文件：`contracts/control-api.openapi.yaml`（OpenAPI）。
- 使用方：桌面宿主与界面（通过本地 IPC / 受控管理通道）。
- 鉴权：控制令牌（独立于推理访问令牌），由宿主经 stdin 传给核心。
- 兼容性：控制面新增字段遵循向后兼容原则；破坏性变更必须提升契约版本并在 PRD/规格中记录。

### 5.3 出站请求身份约束

MAR 作为 API 网关，转发到上游的请求**不得**将 MAR / AstrLink 标识为转发客户端：

- 不得向上游注入 `originator`、`User-Agent`、`Via`、`X-Powered-By`、`X-AstrLink-*` 等品牌头、URL 参数、生成的请求 ID、元数据、系统提示或请求体字段。
- 网关自有头保留在本地；转发 HTTP 与 WebSocket 握手前剥离保留的 `X-AstrLink-*` 命名空间（含目标覆盖场景）。
- 当上游要求客户端身份时，复用其共享身份策略并保持一致：Codex、Claude、Grok 订阅身份策略默认开启，并在 Routing 中提供独立持久化开关；任何模式都不得引入 AstrLink/MAR 的 `originator` 或 `User-Agent`。
- 该约束适用于推理、重试、协议转换、模型发现、连接测试、OAuth/设备授权、令牌刷新与配额/资料请求，验收以最终发出的请求为准。
- 保留调用方编写的提示词、文件与工具 Schema，不因其中提到 AstrLink/MAR 而改写用户内容。

---

## 6. 隐私引擎规格（L4）

### 6.1 处理流水线

```text
请求正文
  │
  ├─► 规则通道  core/internal/privacy（正则 + 结构校验：Luhn / IP 段 / URL 形态）
  │
  ├─► 模型通道  privacy-worker（Rust）→ ONNX Runtime → Guard 模型
  │       输出：实体类别 ∈ 10 类、字符跨度 [start, end)、置信度 score
  │
  ▼
策略引擎：按类别/白名单/阈值 → allow | warn | block | redact
  │
  ├─ block  → 拒绝请求，不转发；记录原因
  ├─ warn   → 记录提醒并按策略继续（不替换或按配置处理）
  ├─ allow  → 原样放行
  └─ redact → 占位符派生 → 替换后的请求体 → 转发上游
  ▼
响应流 → RestorePlaceholders / CarryRestorer → 原文返回客户端
```

### 6.2 实体类别（10 类）

| 序号 | 类别 | 标识符 | 主要检测通道 |
| --- | --- | --- | --- |
| 1 | 邮箱 | `email` | 规则 + 模型 |
| 2 | 电话 | `phone` | 规则 + 模型 |
| 3 | 账号 | `account` | 规则 + 模型 |
| 4 | 银行卡 | `payment_card` | 规则（Luhn）+ 模型 |
| 5 | IP 地址 | `ip_address` | 规则（IP 段）+ 模型 |
| 6 | 链接 | `url` | 规则（URL 形态）+ 模型 |
| 7 | 通用密钥 | `common_secret` | 规则 + 模型 |
| 8 | 地址 | `private_address` | 模型（上下文） |
| 9 | 日期 | `private_date` | 模型（上下文） |
| 10 | 姓名 | `private_person` | 模型（上下文） |

### 6.3 策略动作

| 动作 | 请求处理 | 响应处理 | 记录 |
| --- | --- | --- | --- |
| `allow` | 原样转发 | 原样返回 | 常规请求记录 |
| `warn` | 不替换，提醒用户/记录告警（按策略配置） | 原样返回 | 记录告警事件 |
| `block` | 拒绝，不向上游发送 | 不适用 | 记录拦截原因 |
| `redact` | 用占位符替换命中值后转发 | 本地还原占位符为原文 | 记录脱敏命中（不落盘原文） |

规则可按实体类别逐项配置、维护白名单并设置置信度阈值；Guard 模型低于 0.80 置信度时桌面端给出告警。所有策略支持 dry-run 试运行验证命中效果。

### 6.4 Guard 本地模型规格

| 项 | 规格 |
| --- | --- |
| 模型名 | AstrLink Guard |
| 模型仓库 | `QuantumNous/astrlink-guard` · `v0.1.3` |
| 定位 | 紧凑型中英文隐私模型，面向提示词与代码微调 |
| 实体类别 | 10 类（见 §6.2） |
| INT8 权重 | `model_int8.onnx` 331 KB + `model_int8.onnx_data` 37.12 MB，合计约 37.1 MB（≈ 35.7 MiB） |
| FP16 权重 | `model_fp16_static512.onnx` 75.46 MB，定长 1×512 |
| 分词器 | `tokenizer.json` 约 1.5 MB，pad id = 1 |
| 推理引擎 | `privacy-worker`（Rust）→ ONNX Runtime 1.31.0 DirectML（Windows）/ 1.23.2 Core ML（macOS） |
| 置信度阈值 | ≥ 0.80；低于阈值时桌面端告警 |
| 安装方式 | 应用内按需下载，或从本地目录 / `.onnx` 文件导入并校验校验和 |
| 权重分发 | **不随源码仓库、不随安装包强制分发**；由用户在应用内选择安装 |

### 6.5 占位符派生与还原规格

| 编号 | 规格 |
| --- | --- |
| PRIV-01 | `redact` 使用占位符替换命中值，形如 `<CATEGORY_suffix>`（示例：`<EMAIL_a91f3c…>`、`<PAYMENT_CARD_5e7b02…>`、`<IP_ADDRESS_19be44…>`） |
| PRIV-02 | 后缀必须由 HMAC 派生：`suffix = HMAC(K_hmac, category ‖ value)`，同一「类别 + 值」在跨轮、跨会话、重启后得到同一后缀；不得使用随机后缀导致前缀缓存失效 |
| PRIV-03 | `K_hmac` 由设备审计数据密钥经 HKDF 派生；禁止使用可被枚举还原的裸哈希（邮箱/手机号不可枚举） |
| PRIV-04 | 映射密钥与应用数据不离开本机；上游仅收到占位符，得不到可逆推映射密钥 |
| PRIV-05 | 占位符映射由 stand-in ledger 在本机持久化；重启后历史消息回传仍可匹配与还原 |
| PRIV-06 | 响应还原：`RestorePlaceholders` 还原完整占位符；`CarryRestorer` 缓存被 SSE 分块切开的占位符并在后续分块拼接后还原；状态在流式分块之间保持不变 |
| PRIV-07 | 含引号、反斜杠等需要 JSON 转义的值，宁可不还原也不破坏响应报文合法性；涉及思考签名 / 加密续传数据时走专门保护路径，普通正文外的协议数据按保护策略处理 |
| PRIV-08 | 检测或模型推理失败时请求必须被拒绝并记录，**不得静默跳过隐私检测** |

### 6.6 隐私模型生命周期

| 操作 | 行为要求 |
| --- | --- |
| 下载 | 按模型与量化版本下载；显示进度；支持断点续传；重启应用后可继续未完成任务 |
| 暂停 / 恢复 | 暂停保留已下载内容；恢复或重试尽量续传 |
| 取消 / 删除 | 删除该次安装记录与下载文件；被策略选用的模型必须先取消选用才能删除 |
| 本地导入 | 选择已准备好的模型目录或支持的 `.onnx` 文件；网络共享需先挂载为本地路径；应用校验并复制所需文件到自身模型目录 |
| 启用 | 在「安全策略」中选择模型与量化版本后启用；启用前显示资源估算（内存/磁盘） |
| 失败处理 | 加载或推理失败 → 请求被拒绝并写入错误记录，界面给出可操作错误提示 |

---

## 7. 路由、上游与协议转换规格

### 7.1 路由决策

| 编号 | 规格 |
| --- | --- |
| ROUTE-01 | 模型重定向：将客户端请求的模型名映射到目标模型，可配置多条规则 |
| ROUTE-02 | 提供商选择：按优先级选择同时支持目标模型与当前入口协议的可用提供商 |
| ROUTE-03 | 会话粘性：同一会话优先复用上次选中的提供商；可在提供商不可用或策略调整时重新选择 |
| ROUTE-04 | 重试与故障切换：上游失败按策略重试；仍失败时切换到下一个可用提供商；所有上游尝试记录在请求记录中 |
| ROUTE-05 | 协议转换：按上游声明的协议能力转换请求与响应（OpenAI Responses / Chat Completions / Anthropic Messages / Gemini），能力声明由 `contracts/protocol-capabilities.schema.json` 约束 |
| ROUTE-06 | 分类辅助：`classifier-worker` 为自动模型/自动分类提供本地推理支持 |

### 7.2 上游账号类型

| 类型 | 说明 | 凭据 |
| --- | --- | --- |
| 订阅账号 | Codex、Claude、Grok 等订阅（含 OAuth / 设备授权流程） | 系统凭据存储；支持令牌刷新与身份策略 |
| 厂商 API Key | 按量付费的 OpenAI、Anthropic、Google 等兼容或原生接口 | 本机凭据存储；支持模型发现与连接测试 |
| Coding Plan | 按套餐计费的编码套餐账号 | 本机凭据存储 |
| 兼容网关 | New API 等兼容 OpenAI 协议的第三方网关 | Base URL + API Key；支持自定义 Header（如需要） |
| 云端 / 自建兼容端点 | 用户自建的兼容服务 | 用户配置的 URL 与凭据 |

### 7.3 传输与网络

| 编号 | 规格 |
| --- | --- |
| NET-01 | 支持 SSE 流式响应；Responses 支持 WebSocket 模式（续接与并发限制见使用指南） |
| NET-02 | 支持出站代理模式：环境代理 / 系统代理 / 直连；系统代理支持手动 HTTP/HTTPS 与 SOCKS5，不支持 PAC/WPAD |
| NET-03 | DNS 与 TLS 行为遵循上游传输实现；不得因代理配置回退明文发送凭据 |
| NET-04 | 请求体上限以 MiB 配置，超过上限在本地拒绝，不转发上游 |

---

## 8. 访问令牌、凭据与安全存储规格

| 编号 | 规格 |
| --- | --- |
| SEC-01 | 访问令牌：创建、命名、启用、撤销；每个 Agent 客户端可独立分配；推理入口强制校验 |
| SEC-02 | 控制令牌：与访问令牌隔离；仅用于桌面宿主/控制面；经 stdin 传入核心 |
| SEC-03 | 凭据保险箱：上游 API Key、OAuth 令牌等保存在本机受保护存储；界面只显示掩码/前缀，不完整回显 |
| SEC-04 | 本地密钥：`local.key` 保存在数据目录；审计数据密钥用于派生 HMAC 密钥；不写入日志或导出默认包 |
| SEC-05 | 请求正文捕获默认关闭；开启后可单独清理已捕获正文 |
| SEC-06 | 导出或分享诊断信息前应检查其中可能包含的私人信息；工具本身不主动上传 |
| SEC-07 | 上游请求身份按 §5.3 执行，不得注入网关品牌身份 |
| SEC-08 | 应用仅监听本机回环地址，不对局域网/公网开放推理入口 |

---

## 9. 记录、用量与费用规格

### 9.1 数据模型（逻辑）

| 实体 | 内容 | 说明 |
| --- | --- | --- |
| Request / Attempt | 请求标识、会话标识、客户端/令牌、协议、模型、上游提供商、上游尝试序列、耗时、状态与错误原因 | SQLite 持久化；用于「实时请求」与回放 |
| Session Trace | 会话轨迹、工具调用、性能统计、用户轮次识别（由 `convo` 辅助） | 供界面与诊断技能读取 |
| Usage Record | 输入/输出 Token 数、缓存命中、按提供商 / 模型 / 访问令牌聚合 | 用于用量统计 |
| Cost Estimate | 定价规则 × 用量得到的估算费用 | 未计价调用遵循使用指南说明并可自动补算 |
| Privacy Hit | 命中的实体类别、动作、跨度/计数（不记录原文值） | 供策略验证与审计 |
| Policy / Whitelist / Route / Token / Provider | 配置类数据 | 本机存储，经控制面读写 |

### 9.2 行为规格

| 编号 | 规格 |
| --- | --- |
| REC-01 | 每次推理请求必须可追溯到实际使用的上游尝试、模型、协议、耗时与最终状态 |
| REC-02 | 正文捕获关闭时不得持久化提示词/响应正文；开启时仅保存在本机并支持单独清除 |
| REC-03 | 用量与费用支持按提供商、模型、访问令牌三个维度统计；支持时间范围筛选 |
| REC-04 | 隐私命中记录不得写入被脱敏的原文值 |
| REC-05 | 记录数据保存在本机 SQLite，不自动上传云端 |

---

## 10. 安装、升级与数据目录

### 10.1 安装器规格

| 项 | 规格 |
| --- | --- |
| 安装技术 | NSIS（`apps/desktop/installer/windows.nsh`） |
| 安装范围 | 默认用户级安装；VC++ x64 运行库缺失时安装器检测并静默补齐，可能需要管理员权限 |
| 静默安装 | 支持 `/S` |
| 自更新 | 支持 `/UPDATE` 协议 |
| 随包文件 | `MAR.exe`、Gateway/Worker 可执行文件、DirectML.dll（约 18.5 MB）与 ONNX Runtime 许可声明、第三方许可文本 |
| 开始菜单/快捷方式 | `MAR.lnk`；显示名 `Madigi Router - AstrLink` |
| 注册表卸载项 | `Software\Microsoft\Windows\CurrentVersion\Uninstall\MRA` |

### 10.2 数据目录

| 数据 | 位置 |
| --- | --- |
| 应用安装 | 当前用户程序目录（`%LOCALAPPDATA%\Programs\MAR`）与用户数据目录（`%LOCALAPPDATA%\MAR`） |
| SQLite 数据库、配置、凭据表、本地密钥 `local.key` | 用户数据目录（由桌面宿主管理） |
| Guard 模型权重 | 用户数据目录下的模型目录（应用内下载或本地导入） |
| 订阅授权等系统级凭据 | Windows 系统凭据存储 |

### 10.3 版本兼容

- 应用升级必须保留用户数据、配置、令牌与凭据；数据库迁移由核心的迁移清单管理（见 `AGENTS.md` 数据库迁移规则）。
- 已发布的迁移版本不得修改，只能新增后续版本。

---

## 11. 质量属性与验收矩阵

### 11.1 非功能指标

| 类别 | 指标 | 验收方式 |
| --- | --- | --- |
| 隐私 | 云端检测调用次数 = 0 | 断网 + 规则检测可用；网络抓包确认无检测外发 |
| 隐私 | 模型故障时静默放行 = 0 | 模型故障注入测试：请求被拒绝并记录错误 |
| 隐私 | 上游请求不含原文 | 模拟上游捕获请求体，断言命中实体已被替换为占位符 |
| 隐私 | 占位符跨轮/跨重启一致 | 同值多轮请求 + 重启后请求，断言占位符相同 |
| 功能 | 四类入口协议可用 | 协议兼容性测试套件：请求/流式/错误路径 |
| 功能 | 四档策略动作符合预期 | 单元测试 + 集成测试覆盖 allow/warn/block/redact |
| 功能 | 模型管理全生命周期 | 下载/暂停/续传/取消/删除/本地导入/失败提示 |
| 功能 | 路由重定向、优先级、重试、切换、粘性 | 模拟多提供商故障注入测试 |
| 功能 | 令牌创建/撤销/隔离 | 鉴权测试：缺失/错误/已撤销令牌被拒绝 |
| 安全 | 上游请求不注入品牌头 | 最终出站请求断言检查（HTTP 与 WebSocket 握手） |
| 安全 | 正文捕获默认关闭 | 默认配置下检查数据库无正文字段；开启后可单独清理 |
| 工程 | 文档同步校验 | `node scripts/sync-docs.mjs --check` 退出码 0 |
| 工程 | 全自动发布 | `powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -DryRun` 预演；测试克隆验证版本升级、文档同步、提交、标签与推送全流程 |
| 许可 | 许可文件齐全且与实际依赖一致 | 对照 `core/go.mod`、`LICENSES/`、`LICENSING.md`、`NOTICE` 评审 |

### 11.2 兼容性矩阵

| 平台 | 官方发行 | 源码构建 | 说明 |
| --- | --- | --- | --- |
| Windows 10/11 x64 | 是（NSIS `mar-setup-<ver>-amd64.exe`） | 是 | 当前正式验收平台；需 WebView2 |
| macOS 13.4+（Apple Silicon / Intel） | 否 | 上游脚本保留（`.dmg`、`.app.tar.gz`） | 需自行配置签名/公证 |
| Linux x64（Debian 12+ 等） | 否 | 上游脚本保留（`.deb`、AppImage、`install.sh`） | 需自行验证依赖 |

### 11.3 测试与检查命令

```sh
# 质量检查总入口（需要完整原生构建环境）
make check

# 分项
make core-check convo-check contracts-check
make desktop-check
make core-race convo-race contracts-race

# 文档与发布
node scripts/sync-docs.mjs --check
powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -DryRun
```

测试使用模拟上游与合成模型，不需要真实 API Key。

---

## 12. 附录

### 12.1 相关文件

| 文件/目录 | 说明 |
| --- | --- |
| `contracts/control-api.openapi.yaml` | 控制面 OpenAPI 契约 |
| `contracts/protocol-capabilities.schema.json` | 协议能力 Schema |
| `apps/desktop/package.json` | 产品版本号唯一来源与前端构建脚本 |
| `apps/desktop/installer/windows.nsh` | Windows NSIS 安装器脚本 |
| `apps/desktop/scripts/sync-branding.mjs` | 统一品牌资产分发脚本 |
| `core/internal/privacy/` | 规则检测与策略引擎 |
| `core/internal/privacymodel/` | 隐私模型目录、下载与选择管理 |
| `apps/privacy-worker/src/` | Rust 隐私模型推理进程 |
| `scripts/sync-docs.mjs` | 文档版本/统计自动同步 |
| `scripts/publish-github.ps1` | 版本升级、提交、标签、推送与 Release 自动化 |

### 12.2 变更记录

| 文档版本 | 日期 | 说明 |
| --- | --- | --- |
| 1.0 | 2026-12-26 | 首次发布：架构、组件、接口、隐私引擎、记录、安装与验收矩阵 |
| 1.1 | 2026-12-26 | 对齐 MAR 1.0.2 正式版；增加自动版本块与源码统计基线；补充发布自动化与许可合规验收项 |

<p align="center"><sub>© 2026 Madigi · MAR 产品规格说明书 · 版本 1.1</sub></p>
