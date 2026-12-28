# MAR 架构设计（Architecture）

| 项目 | 内容 |
| --- | --- |
| 文档版本 | 1.1 |
| 适用产品版本 | MAR 1.0.2（内核 AstrLink 0.3.20 · `e617773`） |
| 最近更新 | 2026-12-26 |
| 关联文档 | [PRD](PRD.md) · [产品规格说明书](PRODUCT_SPEC.md) · [发布流程](RELEASE.md) |

---

## 1. 设计原则

1. **本地优先（Local-first）**：网关只监听回环地址；隐私检测、策略决策、占位符派生与还原、记录与费用估算全部在本机完成，不依赖任何云端检测服务。
2. **分层与契约驱动**：五层各司其职，层间通过 `contracts/`（OpenAPI 与协议能力 Schema）通信；层可独立测试与替换。
3. **零静默失败**：隐私链路任何环节不可用时拒绝请求并记录原因，绝不静默放行。
4. **可逆但不可枚举**：脱敏占位符由设备密钥经 HKDF 派生 HMAC 稳定映射，同一值跨轮/重启一致；上游无法枚举还原。
5. **界面与执行解耦**：界面只通过桌面宿主 IPC / 受控控制面读写状态；推理流量直接走 Go 网关；界面隐藏到托盘不影响网关运行。
6. **上游身份中立**：转发到上游的请求不注入 MAR/AstrLink 品牌身份，保留调用方内容与客户端身份策略。
7. **配置单一来源**：产品版本来自 `apps/desktop/package.json`；品牌资产来自 `assets/branding/` 并经脚本分发；文档版本与统计来自源码自动同步。

---

## 2. 分层架构

### L1 桌面宿主层 · `apps/desktop`（Go + MyGo 0.9.0）

- 管理窗口、托盘、单实例、开机自启与系统凭据（`internal/keystore`、`internal/prefs`、`internal/instance`、`internal/host`、`internal/ui`）。
- 拉起并守护 `astrlink-core`，按需拉起 Rust worker；向界面提供本地 IPC 桥（`internal/control`、`internal/core`、`internal/devreload` 等）。
- 托盘图标实时反映网关状态：运行 / 被 CLI 读取 / 已停止。
- 更新管理（`internal/updates`）、客户端配置（`internal/clientconfig`）、Agent 诊断技能安装（`internal/agents`）。
- 入口文件：`main.go`、`commands_*.go`（agents / clients / core / plugins / release / window）、`mygo.config.ts`。

### L2 界面层 · `apps/desktop/src`（React 19.2.8 + TypeScript 7.0.2）

- 构建链：Rsbuild 2.1.7、Tailwind CSS 4.3、Radix UI、motion 13、Recharts 3.10、Shiki 4.4、i18next 26；在 WebView2 中渲染。
- 目录：`components/`、`i18n/`、`hooks/`、`toys/`、`styles/`、`lib/`、`native-host/`、`live-crew-art/`、`assets/`。
- 模块：实时请求（请求轨迹、会话上下文、工具调用）、API 提供商与额度、访问令牌、模型路由与重定向、安全策略与试运行、隐私模型管理、定价与用量图表、插件市场、设置中心。
- 品牌：`app-branding.ts` 提供 `MAR` / `MAR Dev` 名称与 Logo；主题色板在 `styles/globals.css`；图标与托盘由 `scripts/sync-branding.mjs` 从统一品牌源生成。

### L3 网关核心层 · `core/internal`（Go，单进程 `astrlink-core`）

`core/cmd/astrlink-core` 为入口，`core/internal` 包含 52 个包，关键包：

| 包 | 职责 |
| --- | --- |
| `ingress` | 四协议入口、访问令牌校验、请求体上限、流式转发与响应还原的编排 |
| `transport` / `endpoint` / `networkproxy` | 出站传输、端点与代理（环境/系统/直连） |
| `relaykitbridge` | RelayKit 协议桥（上游协议转换能力） |
| `privacy` | 规则引擎、策略决策、占位符派生与还原（`RestorePlaceholders` / `CarryRestorer` 所在链路） |
| `privacymodel` / `privacyworker` | Guard 模型目录、下载/导入/选择与 Rust worker 通信 |
| `accesstoken` / `secretstore` / `localkey` | 访问令牌、凭据保险箱、本地密钥管理 |
| `accountauth` / `subscription` / `codingplan` / `providerapi` / `claudeofficial` / `vertexauth` | 上游账号授权、订阅、套餐、API 与 Vertex/Claude 适配 |
| `autoclassifier` / `automodel` / `autotaxonomy` / `autotext` / `modelmeta` / `planner` | 模型元数据、自动分类与路由规划 |
| `storage`（含 `sqlite`）/ `pricing` | SQLite 持久化、定价与费用估算 |
| `controlapi` / `console` | 控制面 API 与本地控制台 |
| `pluginhost` / `plugin` / `plugininstall` / `pluginbuild` / `plugincli` / `taskplugin` / `pluginstats` | 插件宿主、安装、构建、CLI、任务插件与统计 |
| `acprelay` / `agentcli` / `claudecli` / `clientcli` / `builtintools` | ACP 中继、客户端识别与内置工具 |
| `injection` / `imagecompress` / `systemprompt` / `sync` / `jsonedit` / `jsonpatch` | 注入防护、图片压缩、系统提示、同步与 JSON 编辑 |
| `buildinfo` / `parentwatch` / `servicemodel` / `servicetest` / `testutil` | 构建信息注入、父进程看护、服务模型与测试工具 |

独立运行时：`astrlink-core --data-dir <dir> --control-token-stdin`，控制令牌从 stdin 读取；推理监听默认 `127.0.0.1:8317`。

### L4 隐私与本地模型层

#### 4.1 规则通道 · `core/internal/privacy`

- 正则 + 结构校验（Luhn、IP 段、URL 形态等）识别强模式敏感内容，无需模型。
- 策略引擎按实体类别、白名单与阈值执行 `allow` / `warn` / `block` / `redact`。
- 占位符派生：`HMAC(K_hmac, category ‖ value)`，其中 `K_hmac = HKDF(设备审计数据密钥, ...)`；映射由 stand-in ledger 持久化，支持重启后还原。

#### 4.2 模型通道 · `apps/privacy-worker`（Rust）

- 模块：`main.rs`、`engine.rs`、`decoder.rs`、`sensitive.rs`、`manifest.rs`、`patterns.rs`、`pplx.rs`、`priority.rs`、`span_contract.rs`、`protocol.rs` 等（12 个模块）。
- 运行时：ONNX Runtime 1.31.0 + DirectML（Windows），macOS 1.23.2 / Core ML。
- 模型：Guard `v0.1.3`，10 类实体，INT8 约 37.1 MB（`model_int8.onnx` 331 KB + `.onnx_data` 37.12 MB），FP16 静态 1×512 75.46 MB，`tokenizer.json` 1.5 MB。
- 输出：实体类别、字符跨度、置信度；失败时向上游（网关）报告错误以触发拒绝。

#### 4.3 路由分类 · `apps/classifier-worker`（Rust）

9 个模块，用于本地自动模型/路由分类，辅助 `autoclassifier` 等核心包。

### L5 上游与协议适配层

`providerapi`、`subscription`、`codingplan`、`accountauth`、`claudeofficial`、`vertexauth`、`transport`、`networkproxy`、`relaykitbridge` 等把四类入口协议翻译为各上游可理解的格式：

- OpenAI 按量付费 API、Coding Plan、Codex / Claude / Grok 订阅、New API 等兼容网关；
- 出站代理（环境 / 系统 / 直连）、DNS 与 TLS 行为、Responses WebSocket；
- 上游身份策略：订阅身份默认开启且不得注入 MAR/AstrLink 品牌头。

---

## 3. 请求全链路

```text
Agent 客户端
  │  ① POST /v1/chat/completions（Bearer 访问令牌）
  ▼
MAR 网关 astrlink-core :8317（ingress）
  │  ② 鉴权 · 模型重定向 · 选择同时支持目标模型与协议的提供商
  │  ③ 请求正文（仅本机）
  ▼
本地隐私引擎（privacy + privacy-worker）
  │  ④ 检测：10 类实体 · 字符跨度 · 置信度
  │  ⑤ 策略：allow / warn / block / redact
  │     占位符派生：HMAC( K_hmac, category ‖ value )，稳定映射
  ▼
transport / relaykitbridge（协议转换 · 代理 · 流式）
  │  ⑥ 已脱敏请求（上游只看到占位符）→ 上游模型 API
  │  ⑦ SSE / WebSocket 流式响应（含占位符）
  ▼
响应还原（RestorePlaceholders · CarryRestorer）
  │  ⑧ 本地还原占位符 → Agent 拿到原文
  ▼
SQLite 记录 · 用量 · 费用估算（⑨）
```

失败路径：

- `block`：在 ⑤ 终止，不产生上游请求，记录拦截原因。
- 模型不可用：在 ④ 终止，返回错误并记录，**不跳过检测**。
- 上游失败：在 ⑥–⑦ 之间按提供商优先级重试/切换，所有尝试记录为上游尝试。

---

## 4. 数据与状态

| 状态 | 存储 | 生命周期 |
| --- | --- | --- |
| 本地密钥 `local.key`、审计数据密钥 | 本机数据目录 | 首次运行生成；不出本机 |
| 上游凭据 / 订阅授权 | 本机凭据存储 / 系统凭据存储 | 用户创建/授权；可撤销 |
| 访问令牌、控制令牌 | 本机 SQLite / 进程内存 | 访问令牌可撤销；控制令牌每次启动由宿主注入 |
| 策略、白名单、路由、提供商配置 | 本机 SQLite / 配置 | 持久化；可导入导出（不含密钥） |
| 请求记录、上游尝试、用量、费用估算 | 本机 SQLite | 持久化；正文捕获默认关闭 |
| 占位符映射（stand-in ledger） | 本机持久化 | 重启后仍可匹配历史消息 |
| Guard 模型权重 | 本机模型目录 | 用户按需下载/导入；可删除（未被策略选用时） |

---

## 5. 隐私工程要点

### 5.1 为什么用 HMAC + HKDF 而不是随机数或裸哈希

- **随机占位符**：同一邮箱每轮变成不同占位符，破坏上游前缀缓存，模型难以跨轮理解同一实体。
- **裸哈希**：邮箱、手机号等低熵值可被字典枚举反推，存在重标识风险。
- **HMAC + HKDF**：同一「类别 + 值」稳定映射，跨轮/重启一致；密钥由设备审计数据密钥派生且不出本机，上游既无法枚举也无法关联不同用户。

### 5.2 流式还原的边界

- SSE 分块可能把一个占位符切成两半：`CarryRestorer` 缓存未闭合片段，后续分块到达后拼接再还原。
- 含 JSON 转义字符（引号、反斜杠等）的值跳过还原，保证报文合法优先于还原完整。
- 思考签名/加密续传数据不做普通正文替换，走专门保护路径。

---

## 6. 品牌与资产流水线

```text
统一品牌源（1024 网格 · #F08C00 琥珀橙底座 · 白色 R 单线符号 + 星链四芒星）
  assets/branding/astrlink-logo.svg（MAR 标识）
  assets/branding/astrlink-menubar.svg（18pt 模板字形）
        │
        ├─► apps/desktop/scripts/sync-branding.mjs
        │      → 应用图标（.ico/.icns/.png）、托盘三态（color-ready/watched/idle、mac-ready）
        │      → 界面 Logo、安装器、通知大图标
        └─► apps/desktop/scripts/render-mra-site-assets.mjs
               → 官网 favicon / apple-touch / logo PNG / 托盘展示图
```

命名规范：显示名 `MAR`（`Madigi Router - AstrLink`），可执行文件 `MAR.exe`，标识符 `com.madigi.mra`，URL 协议 `mar://`；禁止渐变、阴影、发光、3D 与 emoji。技术标识（Go 模块路径、`astrlink-core` 等内部二进制名）保持上游兼容，不影响用户可见品牌。

---

## 7. 扩展点

| 扩展点 | 机制 | 文档 |
| --- | --- | --- |
| 插件 | 插件宿主 + 插件清单/权限 + `pluginbuild` / `plugininstall` / `plugincli` | [插件 API](plugins/plugin-api.md) |
| 控制面 | OpenAPI 契约 `contracts/control-api.openapi.yaml` | 契约文件 |
| 协议能力 | `contracts/protocol-capabilities.schema.json` 描述上游能力，驱动转换 | 契约文件 |
| Agent 技能 | `agent-bundle/`（ACP 委托、AstrLink Debug、Redaction Placeholders） | 各 `SKILL.md` |
| 文档与发布 | `scripts/sync-docs.mjs` + `scripts/publish-github.ps1` + `docs/RELEASE.md` | [发布流程](RELEASE.md) |

---

## 8. 质量保障

- **静态检查与格式化**：Go `gofmt` / `go vet`；Rust `cargo fmt` / `clippy -D warnings`；前端 `oxlint` / `prettier`；Markdown `markdownlint` / `prettier`。
- **测试**：`make check` 汇总 `model-safety-check`、`convo-check`、`core-check`、`contracts-check`、`desktop-check`、`privacy-worker-check`、`classifier-worker-check`、`desktop-go-check`；`*-race` 提供竞态检测。
- **契约校验**：`contracts/validate.rb` 校验 OpenAPI 与 Schema 示例。
- **测试隔离**：使用模拟上游与合成小模型，不需要真实 API Key；测试不读写生产数据。
- **文档门禁**：`node scripts/sync-docs.mjs --check` 确保 README、规格书中的版本与统计与源码一致；发布脚本在推送前强制执行。

<p align="center"><sub>© 2026 Madigi · MAR 架构设计 · 版本 1.1</sub></p>
