# 更新日志（Changelog）

本文档记录 MAR 每个正式版本的变更。格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，版本号遵循[语义化版本](https://semver.org/lang/zh-CN/)。

> 发布流程会自动在本文档顶部写入新版本条目；请勿手工删除历史记录。每个版本的官方 Windows 安装包、SHA-256 与源码标签必须一一对应。

## [Unreleased]

### 计划

- 发布自动化深化：Release 自动附加安装包与校验文件，并校验官网与仓库版本一致。
- 隐私策略场景模板与导入导出。
- 用量与费用趋势视图、延迟与失败率分解。

## [1.0.2] - 2026-12-24

### 发布制品

| 制品 | 大小（字节） | SHA-256 |
| --- | ---: | --- |
| `mar-setup-1.0.2-amd64.exe` | 108,656,357 | `36ae7a5d709c00c5e3ed9d25c29043187cce52455e86861602aa385e634a510b` |

### 说明

- 当前正式版。`MAR.exe` 产品版本为 `1.0.2`（`apps/desktop/package.json` 的 `version` 同源）。
- 官方 Windows 10/11 x64 安装包（NSIS），内置本地隐私保护、统一上游接入、模型路由、四协议入口、调用记录与用量统计。
- 本仓库为该版本对应的完整源代码，并首次配套发布产品需求文档（PRD）、产品规格说明书、架构设计、安全策略与全自动 GitHub 发布流程。
- 内核：AstrLink 0.3.20（`e617773`）；Guard 本地隐私模型 `v0.1.3` 按需下载/导入，不随源码仓库分发。

## [1.0.1] - 2026-12-24

### 发布制品

| 制品 | 大小（字节） | SHA-256 |
| --- | ---: | --- |
| `mar-setup-1.0.1-amd64.exe` | 108,654,444 | `4f1cd6d878170fb2c15ccac2e65761ad27c1232c0c8103002bf5ba931316e7a0` |

### 说明

- MAR 1.0.x 安装包修订版，作为 1.0.2 之前的过渡发行；对应源码未单独打标签，历史安装包保留于官方下载目录用于校验追溯。

## [1.0.0] - 2026-12-23

### 说明

- 首个 MAR（Madigi Router - AstrLink）正式发行版：基于 AstrLink 0.3.20（`e617773`）内核，完整保留本地隐私保护、订阅与 API 统一接入、模型路由与故障切换、四协议入口、调用记录与用量统计。
- 品牌体系 v3：琥珀橙 `#F08C00` 图标与统一品牌源、应用图标、Windows 托盘三态、macOS 菜单栏模板、安装器与官网资产；产品蓝 `#2F6BFF` 主题色。
- 官方下载页与多环境下载制品的 SHA-256 校验一致。

[Unreleased]: https://github.com/JenicoMadigi/MadigiRouter/compare/v1.0.2...HEAD
[1.0.2]: https://github.com/JenicoMadigi/MadigiRouter/releases/tag/v1.0.2
[1.0.1]: https://github.com/JenicoMadigi/MadigiRouter/releases/tag/v1.0.1
[1.0.0]: https://github.com/JenicoMadigi/MadigiRouter/releases/tag/v1.0.0
