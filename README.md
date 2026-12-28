<!-- markdownlint-configure-file { "MD013": { "tables": false }, "MD033": { "allowed_elements": ["p", "img", "br", "sub", "sup"] }, "MD041": false } -->

<p align="center">
  <img src="assets/branding/astrlink-logo.svg" alt="MAR — Madigi Router - AstrLink" width="112" />
</p>

<h1 align="center">MAR · Madigi Router - AstrLink</h1>

<p align="center">
  <strong>为 AI Agent 打造的本地隐私网关：敏感信息先在本地检测与脱敏，再发往模型。</strong><br />
  一个网关，统一接入订阅与 API，完成模型路由、协议转换、隐私保护、调用记录与费用估算。
</p>

<p align="center">
  <strong>简体中文</strong> · <a href="README.en.md">English</a> ·
  <a href="docs/PRD.md">产品需求文档</a> ·
  <a href="docs/PRODUCT_SPEC.md">产品规格说明书</a> ·
  <a href="docs/ARCHITECTURE.md">架构设计</a> ·
  <a href="docs/CHANGELOG.md">更新日志</a>
</p>

<!-- AUTO:OVERVIEW:START -->
**当前版本：v1.0.2** · 内核：AstrLink 0.3.20（e617773） · 最新发布：2026-12-24 · 官方平台：Windows 10/11 x64

[![Version](https://img.shields.io/badge/version-v1.0.2-2F6BFF.svg)](docs/CHANGELOG.md) [![License](https://img.shields.io/badge/license-Apache--2.0%20%7C%20AGPL--3.0-F08C00.svg)](LICENSING.md) [![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64-05080F.svg)](#快速开始)
<!-- AUTO:OVERVIEW:END -->

---

## 目录

- [产品简介](#产品简介)
- [核心能力](#核心能力)
- [系统架构](#系统架构)
- [本地隐私保护是如何工作的](#本地隐私保护是如何工作的)
- [快速开始](#快速开始)
- [从源码构建](#从源码构建)
- [仓库结构](#仓库结构)
- [文档导航](#文档导航)
- [版本与发布](#版本与发布)
- [上游与品牌声明](#上游与品牌声明)
- [许可证](#许可证)

## 产品简介

**MAR（Madigi Router - AstrLink）** 是迈迪杰（Madigi）基于开源项目
[AstrLink](https://github.com/Calcium-Ion/AstrLink) 打造的桌面端本地 AI
隐私网关。它在你的电脑上运行一个仅监听回环地址的网关进程，把 Codex、Claude、Grok
等订阅账号以及主流厂商 API、Coding Plan 与兼容网关统一成一套本机接口，同时把
**敏感信息检测、策略决策、脱敏与还原**全部留在本机完成。

对 Agent 而言，它只是一个标准的 OpenAI Responses、Chat Completions、Anthropic
Messages 或 Gemini 兼容入口；对上游模型而言，它只把已经按策略处理过的请求发送出去——
模型完成了任务，却从未见过你的真实密钥、邮箱、手机号、银行卡号或内网地址。

### 产品定位

| 维度 | 说明 |
| --- | --- |
| 产品形态 | Windows 10/11 x64 桌面应用（`MAR.exe`）+ 本机回环网关（`127.0.0.1:8317`） |
| 内核 | AstrLink 0.3.20（`e617773`），完整保留其本地隐私保护与统一网关能力 |
| 品牌与体验 | MAR 标识、琥珀橙 `#F08C00` 品牌图标、深空蓝 `#05080F` 视觉体系与产品蓝 `#2F6BFF` 主题色 |
| 数据边界 | 网关、隐私检测、占位符派生与还原、SQLite 记录全部在本机完成；云端检测调用 0 次 |
| 目标用户 | 在真实项目中高频使用 AI 编程助手与 API 的个人开发者、技术团队与隐私敏感组织 |

## 核心能力

- **本地隐私保护（Privacy by Default）**：规则引擎 + 本地 Guard
  模型双通道检测敏感实体；支持 `allow` / `warn` / `block` / `redact`
  四档策略，可按实体类别、白名单与置信度阈值精细控制，并支持试运行（dry-run）。
- **可逆占位符，多轮对话不断链**：占位符由设备密钥经 HKDF 派生、按「类别 +
  原文」做 HMAC 稳定映射，同一值在多会话、多轮对话乃至重启后仍映射到同一占位符，保住上游前缀缓存；响应回到本机后再流式还原，`CarryRestorer`
  可跨 SSE 分块拼接被切开的占位符。
- **零静默失败**：本地模型无法加载或推理失败时请求会被直接拒绝并记录原因，绝不静默跳过检测继续外发。
- **订阅与 API 统一接入**：集中管理 Codex、Claude、Grok 订阅、主流厂商 API、Coding
  Plan 与 New API 等兼容网关的账号、凭据与额度。
- **模型路由与故障切换**：模型名重定向、提供商优先级、失败重试与自动切换、同一会话优先复用同一提供商（会话粘性）。
- **四协议入口**：对外提供 OpenAI Responses、OpenAI Chat Completions、Anthropic
  Messages、Gemini GenerateContent 兼容接口，并按上游能力做协议转换，支持 SSE、WebSocket
  与出站代理。
- **调用记录、用量与费用**：SQLite 记录请求、会话轨迹、上游尝试与错误原因；按提供商、模型、访问令牌统计用量与估算费用。请求正文捕获默认关闭。
- **桌面宿主与托盘**：MyGo 桌面宿主管理窗口、托盘三态（运行 / 被 CLI 读取 / 已停止）、单实例、开机自启，并在界面隐藏到托盘后继续守护网关。

## 系统架构

MAR 采用五层分层架构，层与层之间通过明确的契约（`contracts/`）通信，任意一层均可独立测试与替换：

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│ L1 桌面宿主层  apps/desktop（Go + MyGo 0.9.0）                                │
│    窗口 / 托盘 / 单实例 / 开机自启 / 系统凭据 / 拉起并守护 astrlink-core       │
├──────────────────────────────────────────────────────────────────────────────┤
│ L2 界面层      apps/desktop/src（React 19 + TypeScript 7，WebView2 渲染）      │
│    实时请求 · 提供商与额度 · 隐私策略编辑与试运行 · 用量图表 · 三语 i18n         │
├──────────────────────────────────────────────────────────────────────────────┤
│ L3 网关核心层  core/internal（Go，单进程 astrlink-core，52 个内部包）           │
│    ingress 鉴权 · 模型路由 · 策略执行 · 协议转换与流式转发 · 重试/切换           │
│    SQLite 记录与费用估算 · Control API（OpenAPI）· 插件宿主                    │
├──────────────────────────────────────────────────────────────────────────────┤
│ L4 隐私与模型层  privacy（规则） + privacymodel + privacy-worker /            │
│                  classifier-worker（Rust + ONNX Runtime，Guard 本地模型）      │
├──────────────────────────────────────────────────────────────────────────────┤
│ L5 上游与协议层  providerapi · subscription · codingplan · accountauth ·      │
│                  transport · networkproxy · claudeofficial · relaykitbridge   │
└──────────────────────────────────────────────────────────────────────────────┘
```

一次请求的典型生命周期：

1. **入口接入与鉴权**：`ingress` 在 `127.0.0.1:8317` 识别协议并校验访问令牌，不同 Agent 可分配独立令牌并单独撤销。
2. **路由解析**：应用模型重定向规则，按优先级选择同时支持目标模型与当前协议的提供商，同一会话优先复用上次的提供商。
3. **本地隐私检测**：规则引擎与 Guard 模型输出实体类别、字符跨度与置信度。
4. **策略决策**：按 `allow` / `warn` / `block` / `redact` 执行，可按实体类型、白名单与阈值细分。
5. **占位符派生**：为每个「类别 + 值」派生稳定的可逆占位符。
6. **转发与协议转换**：`transport.forwarder` 按上游能力转换协议并流式转发；失败自动重试并切换提供商。
7. **响应还原**：在本机把上游响应中的占位符还原为原文，跨分块占位符由 `CarryRestorer` 处理。
8. **记录与用量**：向 SQLite 写入请求记录、上游尝试与错误原因，并统计用量与估算费用。

> 详细设计见 [架构设计文档](docs/ARCHITECTURE.md) 与 [产品规格说明书](docs/PRODUCT_SPEC.md)。

## 本地隐私保护是如何工作的

### 双通道检测

| 通道 | 实现 | 负责的敏感模式 | 是否需要模型 |
| --- | --- | --- | --- |
| 规则通道 | `core/internal/privacy`（正则 + 结构校验：Luhn、IP 段、URL 形态等） | 强模式密钥、银行卡、邮箱等 | 否，开箱即用 |
| 模型通道 | `privacy-worker`（Rust）+ ONNX Runtime + Guard 本地隐私模型 | 姓名、地址、日期等上下文实体 | 是，应用内按需下载或本地导入 |

Guard 本地模型由迈迪杰以 `AstrLink Guard` 名义内嵌（模型仓库 `QuantumNous/astrlink-guard`
`v0.1.3`），是面向提示词与代码微调的紧凑型中英文隐私模型：INT8 权重约 37.1 MB（`model_int8.onnx`
331 KB + `.onnx_data` 37.12 MB），支持 10 类实体，置信度阈值 ≥ 0.80（低于阈值时桌面端告警）。

### 10 类敏感实体

| 类别 | 标识符 | 类别 | 标识符 |
| --- | --- | --- | --- |
| 邮箱 | `email` | 电话 | `phone` |
| 账号 | `account` | 银行卡 | `payment_card` |
| IP 地址 | `ip_address` | 链接 | `url` |
| 通用密钥 | `common_secret` | 地址 | `private_address` |
| 日期 | `private_date` | 姓名 | `private_person` |

### 四档策略动作

| 动作 | 行为 |
| --- | --- |
| `allow` | 放行，请求按原样转发 |
| `warn` | 提醒并记录，仍按策略继续处理 |
| `block` | 拦截请求，不向上游发送 |
| `redact` | 将命中内容替换为由本机密钥派生的可逆占位符 |

### 示意：脱敏 → 上游 → 还原

```text
Agent 发出（仅本机可见）          上游模型看到（已脱敏）              回到 Agent（本机还原）
邮箱 zhang.san@example.com   →   <EMAIL_a91f3c…>                →   原文
卡号 6222 0212 3456 7890     →   <PAYMENT_CARD_5e7b02…>          →   原文
服务器 10.24.8.16            →   <IP_ADDRESS_19be44…>            →   原文
```

> 以上占位符为示意，实际后缀由本机设备审计数据密钥经 HKDF 派生的 HMAC 密钥计算，重启后仍可在 stand-in ledger 中匹配与还原。

### 隐私模型管理

- **按需安装**：规则检测无需下载模型；启用模型检测时在「安全策略」中选择模型与量化版本并下载，或从本地目录 / `.onnx` 文件导入并校验。
- **可管可控**：下载支持暂停、续传、取消与删除；正在被策略选用的模型需先取消选用才能删除。
- **零静默失败**：模型加载或推理失败时请求被拒绝并给出错误记录，不会「跳过检测继续发」。

## 快速开始

### 系统要求（官方 Windows 发行版）

| 项目 | 要求 |
| --- | --- |
| 操作系统 | Windows 10 / 11 x64 |
| 运行环境 | Microsoft Edge WebView2 Runtime |
| 磁盘空间 | 约 400 MB（不含可选隐私模型与本地记录） |
| 安装包 | NSIS 安装器，支持 `/S` 静默安装与 `/UPDATE` 自更新协议 |
| 默认监听 | `127.0.0.1:8317`（端口被占用时自动回退到空闲端口，以界面显示为准） |

### 安装与首次使用

1. 从官网 <https://v1.pc.madigi.com/MRA/> 下载最新
   `mar-setup-<版本>-amd64.exe` 并安装。当前正式制品为 `mar-setup-1.0.2-amd64.exe`（108,656,357
   字节，SHA-256 `36ae7a5d709c00c5e3ed9d25c29043187cce52455e86861602aa385e634a510b`）。
2. 启动 **MAR**，在界面中添加 API 提供商或连接订阅账号（Codex / Claude / Grok）、API Key、Coding
   Plan 或兼容网关。
3. 创建访问令牌（Access Token）。建议为每个 Agent 客户端分配独立令牌，便于审计与单独撤销。
4. 将客户端的 API Base URL 指向 `http://127.0.0.1:8317`，使用上一步的访问令牌作为 Bearer Token，并选择兼容协议：

| 协议 | 入口路径 |
| --- | --- |
| OpenAI Responses | `POST /v1/responses` |
| OpenAI Chat Completions | `POST /v1/chat/completions` |
| Anthropic Messages | `POST /v1/messages` |
| Gemini GenerateContent | `POST /v1beta/models/{model}:generateContent` |

5. 在「安全策略」中开启隐私保护策略、配置实体类别与动作，并用试运行确认命中效果后再用于日常请求；如需上下文实体检测，再下载或导入 Guard 本地模型。

调用示例（请替换为实际的访问令牌与模型名）：

```bash
curl http://127.0.0.1:8317/v1/chat/completions \
  -H "Authorization: Bearer <YOUR_MAR_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"model":"<MODEL_NAME>","messages":[{"role":"user","content":"你好"}]}'
```

> 数据与密钥默认保存在当前用户的本机数据目录（`%LOCALAPPDATA%\MAR\...`）；订阅授权使用系统凭据存储。请求正文捕获默认关闭，可按需开启后单独清理。

## 从源码构建

### 环境要求

| 工具 | 版本 |
| --- | --- |
| Go | 1.27.5 或更新（`apps/desktop/go.mod` 声明 1.27.5） |
| Bun | 1.3.14 或更新 |
| Rust | stable，至少 1.88（构建隐私与分类模型 worker） |
| Node.js | 22+（仅用于运行本仓库的文档同步与发布脚本） |
| `make`、Ruby | 可选；契约校验与一键检查需要 |

首次构建需要联网下载语言依赖、ONNX Runtime 与平台运行库；模型权重不会随构建下载，只在应用内由用户选择后安装。

### 开发与构建命令

```bash
# 克隆源码
git clone https://github.com/JenicoMadigi/MadigiRouter.git
cd MadigiRouter

# 安装依赖、构建网关与 worker，并启动隔离的开发实例（默认端口 18318）
make dev

# 以正式数据目录与端口运行
make start

# 运行与改动相关的检查
make desktop-install
make core-check convo-check contracts-check
make desktop-check
make core-race convo-race contracts-race

# 构建当前平台的安装包，产物位于 apps/desktop/build/<系统>-<架构>/
cd apps/desktop
bun install --frozen-lockfile
bun run desktop:build
```

Windows 没有 `make` 时，可在 `apps/desktop` 下执行 `bun install --frozen-lockfile` 后运行
`bun run desktop:dev`（对应 `make dev`）或 `bun run desktop:start`（对应 `make start`）。
仅调试前端时运行 `bun run dev`。

测试使用模拟上游和小型合成模型，不需要真实 API Key。请勿把访问令牌、模型权重、应用数据库或生成的安装包加入提交。

更多说明见 [CONTRIBUTING.md](CONTRIBUTING.md)、[发布流程](docs/RELEASE.md) 与
[桌面设置指南](apps/desktop/README.md)。

## 仓库结构

| 路径 | 说明 |
| --- | --- |
| `apps/desktop` | React 19 + TypeScript 桌面界面与 Go（MyGo）桌面宿主、托盘、安装器脚本 |
| `apps/desktop/src` | 前端源码：组件、i18n（简体中文 / English / 日本語）、hooks、原生桥接、样式 |
| `apps/desktop/internal` | 宿主的 Go 内部模块：keystore、prefs、updates、host、control、agents 等 |
| `apps/privacy-worker` | Rust 隐私模型推理进程（Guard，ONNX Runtime） |
| `apps/classifier-worker` | Rust 路由分类模型推理进程 |
| `core` | Go 网关核心 `astrlink-core`、命令行 `astrlink-cli` 与 52 个内部包 |
| `convo` | 会话与用户轮次识别库（Go） |
| `contracts` | Control API OpenAPI 契约、协议能力 Schema 与示例 |
| `agent-bundle` | Agent 调试与脱敏占位符技能包（ACP 委托、AstrLink Debug、Redaction Placeholders） |
| `docker`、`Dockerfile` | 容器化运行与 ACP 部署支持 |
| `docs` | 产品文档（PRD、产品规格、架构、发布流程）与使用指南、插件开发文档 |
| `scripts` | 文档同步 `sync-docs.mjs`、GitHub 发布 `publish-github.ps1` 等工程脚本 |
| `assets` | 品牌标识（SVG/PNG）与截图素材 |
| `apps/desktop/icons` | 应用图标、托盘三态图标与 macOS 菜单栏图标（由统一品牌源生成） |
| `site` | MAR 官网模板（`site/index.template.html`） |
| `.github/workflows` | CI 与打包工作流 |

## 文档导航

### 产品文档

| 文档 | 内容 |
| --- | --- |
| [产品需求文档（PRD）](docs/PRD.md) | 背景与目标、用户画像、功能需求与优先级、非功能需求、指标体系、版本规划、风险与验收准则 |
| [产品规格说明书（Product Spec）](docs/PRODUCT_SPEC.md) | 系统架构、组件规格、接口规格、隐私引擎规格、路由与记录规格、安全规格、部署规格与验收矩阵 |
| [架构设计](docs/ARCHITECTURE.md) | 五层架构、模块地图、关键数据流、隐私工程实现与扩展点 |
| [更新日志](docs/CHANGELOG.md) | 按版本记录变更、发布制品与校验值 |
| [发布流程](docs/RELEASE.md) | 版本号规则、文档同步、全自动 GitHub 上传与发布回滚流程 |
| [安全策略](SECURITY.md) | 漏洞披露、安全边界与凭据管理 |
| [许可说明](LICENSING.md) | Apache-2.0 自有源码与 RelayKit AGPL-3.0 合规说明 |

### 使用指南与开发文档

- [使用指南总览](docs/guides/README.md)：接入 API 与 Coding Plan、测试提供商与模型、WebSocket Responses、会话粘性、未计价调用、隐私续传数据等。
- [桌面设置](apps/desktop/README.md)：网关与网络、外观与窗口、隐私模型、请求记录与诊断。
- [Core 网关说明](core/README.md)：独立网关进程的启动参数与构建测试。
- [插件 API](docs/plugins/plugin-api.md)：插件清单、权限与 API 参考。
- [参与开发](CONTRIBUTING.md)：开发环境、代码检查与打包。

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

## 版本与发布

<!-- AUTO:RELEASE:START -->
**当前发布：v1.0.2（2026-12-24）**

- 版本号唯一来源：`apps/desktop/package.json`
- 更新日志：[docs/CHANGELOG.md](docs/CHANGELOG.md)
- 源码标签：`v1.0.2`
- 发布自动化：[scripts/publish-github.ps1](scripts/publish-github.ps1) · [scripts/sync-docs.mjs](scripts/sync-docs.mjs) · [发布流程](docs/RELEASE.md)
- 官方下载：<https://v1.pc.madigi.com/MRA/>
<!-- AUTO:RELEASE:END -->

每次迭代完成后，在仓库根目录执行一条命令即可完成**版本号升级 → 文档自动同步 → 提交 → 打标签 → 推送源码到 GitHub → 生成 GitHub Release**：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -Bump patch -Notes "本次迭代的变更摘要"
```

文档同步脚本 `scripts/sync-docs.mjs` 会自动更新本 README 中的版本信息、源码统计、英文 README 与产品规格中的版本块；发布脚本会自动在 `docs/CHANGELOG.md`
顶部写入对应版本的变更记录，并在推送前执行 `node scripts/sync-docs.mjs --check` 校验。详细规则见 [docs/RELEASE.md](docs/RELEASE.md)。

## 上游与品牌声明

- 内核来源：开源项目 [AstrLink](https://github.com/Calcium-Ion/AstrLink)，本仓库基于其 `0.3.20`（提交 `e617773`）构建。
- MAR 是 Madigi 的修改版本：品牌替换涉及主题色板、Logo、图标、托盘与文案，并新增产品文档与发布自动化；原有本地隐私保护、统一接入、路由、协议转换等功能模块保持不变。
- MAR 是独立发布的产品，与 AstrLink 上游维护者无隶属关系；上游版权与第三方许可声明继续适用。完整说明见 [NOTICE](NOTICE) 与 [LICENSING.md](LICENSING.md)。

## 许可证

- 本仓库中 AstrLink / MAR 的自有源码采用根目录 [LICENSE](LICENSE) 的 **Apache License 2.0**。
- `core` 直接链接 [RelayKit](https://github.com/QuantumNous/new-api/tree/main/relaykit)，其采用 **GNU Affero General Public License v3.0**（全文见 [LICENSES/AGPL-3.0.txt](LICENSES/AGPL-3.0.txt)）。包含 RelayKit 的 Core 为组合程序，分发该组合程序时须整体遵守 AGPL-3.0 并履行对应源码提供义务；本项目不为 RelayKit 授予任何替代许可、链接例外或豁免。
- 其他第三方组件保留各自许可证与版权声明（见 `LICENSES/` 目录）。

分发或基于 MAR 提供网络服务前，请完整阅读 [LICENSING.md](LICENSING.md)。

---

<p align="center">
  <sub>© 2026 Madigi · MAR — Madigi Router - AstrLink · 本地优先的 AI 隐私网关</sub>
</p>
