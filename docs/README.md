# MAR 文档中心

本目录是 MAR（Madigi Router - AstrLink）的产品与工程文档入口，随源码一同进行版本管理与自动发布。

## 产品文档

| 文档 | 内容 | 读者 |
| --- | --- | --- |
| [产品需求文档（PRD）](PRD.md) | 背景与问题、产品定位、用户画像、功能需求与优先级、非功能需求、KPI、版本规划、风险、验收准则 | 产品、设计、研发、测试、评审 |
| [产品规格说明书（Product Specification）](PRODUCT_SPEC.md) | 系统架构总览、组件规格、接口规格、隐私引擎规格、路由与网络、安全存储、记录与费用、安装升级、验收矩阵 | 研发、测试、安全、合规、集成方 |
| [架构设计（Architecture）](ARCHITECTURE.md) | 五层架构、代码模块地图、请求全链路、隐私工程要点、品牌资产流水线、扩展点 | 研发、架构评审、贡献者 |
| [更新日志（Changelog）](CHANGELOG.md) | 按版本记录变更、发布制品、大小与 SHA-256 | 所有用户 |
| [发布流程（Release）](RELEASE.md) | 版本号规则、文档自动同步、一条命令全自动上传 GitHub、失败处理与回滚 | 维护者、发布负责人 |

## 使用指南

- [使用指南总览](guides/README.md)：接入 API 与 Coding Plan、测试提供商与模型、WebSocket Responses、会话粘性、未计价调用、隐私续传数据。
- [桌面设置](../apps/desktop/README.md)：网关与网络、外观与窗口、隐私模型、请求记录与诊断。

## 开发与扩展

- [参与开发](../CONTRIBUTING.md)：环境要求、从源码运行、检查与构建安装包。
- [Core 网关说明](../core/README.md)：独立网关进程的构建、启动参数与测试。
- [插件 API](plugins/plugin-api.md)：插件清单、权限与 API 参考。
- [协议能力 Schema](../contracts/protocol-capabilities.schema.json) 与 [Control API 契约](../contracts/control-api.openapi.yaml)。
- [Agent 技能包](../agent-bundle/)：ACP 委托、AstrLink Debug、Redaction Placeholders。

## 安全与许可

- [安全策略](../SECURITY.md)：漏洞披露、安全边界、凭据管理。
- [许可说明](../LICENSING.md)：Apache-2.0 自有源码与 RelayKit AGPL-3.0 合规说明。
- [NOTICE](../NOTICE)：修改声明与第三方声明。

## 文档维护规则

1. 产品行为、接口、隐私策略、发布方式发生变化时，同步更新对应文档；需求背景变化更新 PRD，实现规格变化更新产品规格说明书，架构/模块变化更新架构设计。
2. 版本号唯一来源为 `apps/desktop/package.json`；文档中的版本徽章、源码统计与当前发布信息位于 `<!-- AUTO:*:START -->` 与 `<!-- AUTO:*:END -->` 之间，由 `node scripts/sync-docs.mjs` 自动生成，禁止手工修改块内内容。
3. 每个版本必须在 `docs/CHANGELOG.md` 顶部有对应条目；`scripts/publish-github.ps1` 会自动写入并执行 `sync-docs.mjs --check` 校验。
4. 文档使用简体中文（主）与 English（README.en.md）；界面文案支持简体中文、English、日本語。
5. 不包含真实密钥、令牌、个人信息与内部网络地址。

<p align="center"><sub>© 2026 Madigi · MAR 文档中心</sub></p>
