# 参与开发

<!-- markdownlint-configure-file { "MD013": { "tables": false } } -->

感谢你参与 MAR（Madigi Router - AstrLink）。问题反馈请附上操作系统、应用版本和复现步骤；日志与请求示例请先脱敏。

## 环境要求

- Go 1.27.5 或更新版本。
- Bun 1.3.14 或更新版本。
- Rust stable，至少 1.88，用于构建两个模型 worker。
- `make`；运行契约校验还需要 Ruby。

首次构建需要联网下载语言依赖、ONNX
Runtime 和平台运行库。模型权重不随构建下载，只有用户在应用中选择后才安装。

## 从源码运行

```sh
git clone https://github.com/JenicoMadigi/MadigiRouter.git
cd MadigiRouter
make dev
```

该命令安装前端依赖、构建网关和 worker，然后启动一个隔离的开发实例。它有自己的数据和配置目录，默认端口是 18318，可以和正式版或
`make start`
同时运行。客户端配置和 Agent 工具仍写在当前用户的主目录，与其他实例共用。

在开发实例里写入客户端配置后，客户端就改连开发实例；配置原本连着另一个网关实例时会先确认。两个实例启动时只更新自己写入的配置，不会互相改回。`astrlink`
命令行连接最后启动的实例。

要用原来的数据和端口运行 MAR，执行
`make start`。它只构建一次前端，不监听文件，改代码后重新执行才会生效。

Windows 没有 `make` 时，可在安装好上述工具后执行：

```sh
cd apps/desktop
bun install --frozen-lockfile
bun run desktop:dev
```

`bun run desktop:start` 对应 `make start`。

仅调试前端时，在 `apps/desktop` 下运行
`bun run dev`。纯浏览器预览没有桌面原生接口，需要模拟数据；完整功能请通过
`desktop:dev` 使用。

在 macOS 上，`make dev` 运行 `apps/desktop/.mygo/dev` 中的
`AstrLink Dev.app`，系统身份为
`com.astrlink.desktop.dev`，通知权限与正式版分开；`make start` 构建并运行
`apps/desktop/build/<平台>/AstrLink.app`。开发版在 Go 代码改动后重新构建并重启，前端改动由开发服务器重新加载。

## 检查改动

在仓库根目录运行与改动相关的检查：

```sh
make desktop-install
make core-check convo-check contracts-check
make desktop-check
make core-race convo-race contracts-race
```

`make check`
还会构建 sidecar，并执行两个模型 worker 和桌面 Go 宿主（`make desktop-go-check`）的检查，需要完整的原生构建环境。

测试使用模拟上游和小型合成模型，不需要真实 API
Key。不要把访问令牌、模型权重、应用数据库或生成的安装包加入提交。

## 构建安装包

在目标操作系统上执行：

```sh
cd apps/desktop
bun install --frozen-lockfile
bun run desktop:build
```

构建产物位于 `apps/desktop/build/<系统>-<架构>/`，例如
`build/darwin-arm64/`。应用签名、公证和正式发布需要另行配置。

## 发布与 GitHub 自动化

MAR 的版本发布以 [docs/RELEASE.md](docs/RELEASE.md) 为准。每次迭代完成后在仓库根目录执行一条命令，即可自动完成版本升级、CHANGELOG 更新、说明文档同步、提交、打标签、推送源码到 GitHub 并创建 GitHub Release：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -Bump patch -Notes "本次迭代变更摘要"
```

- 文档自动同步：`node scripts/sync-docs.mjs`（`--check` 用于校验），自动更新 `README.md`、`README.en.md` 与 `docs/PRODUCT_SPEC.md` 的版本、源码统计与发布信息。
- 版本号唯一来源：`apps/desktop/package.json`；变更记录：`docs/CHANGELOG.md`。
- 凭据仅通过 Git Credential Manager 或进程环境变量 `GH_TOKEN` 提供，不写入仓库；详见 [SECURITY.md](SECURITY.md)。
- 上游保留的三平台打包工作流（macOS / Linux / Windows package）仍可在 Actions 页面手动运行；上游的 Release 自动打包流程限定于上游仓库，不适用于本仓库。MAR 的正式发布统一使用上述发布脚本。

## 代码目录

| 目录                     | 内容                     |
| ------------------------ | ------------------------ |
| `apps/desktop`           | React 界面与 Go 桌面宿主 |
| `apps/privacy-worker`    | 本地隐私模型推理         |
| `apps/classifier-worker` | 本地路由分类模型推理     |
| `core`                   | Go 网关与诊断 MCP 程序   |
| `convo`                  | 会话与用户轮次识别库     |
| `contracts`              | 管理接口及协议能力定义   |
| `docs`                   | 产品文档（PRD、规格、架构、发布流程）与用户指南 |
| `scripts`                | 文档同步与 GitHub 发布自动化 |
| `docs/guides`            | 用户指南                 |

桌面界面优先复用 `apps/desktop/src/components`
中的组件。修改持久化配置或接口时，同步检查契约、兼容性与相关测试。提交说明应描述用户可观察到的变化及验证方式。
