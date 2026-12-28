# 发布流程（Release & GitHub Publishing）

本文档规定 MAR 的版本号规则、文档同步、全自动 GitHub 发布与回滚方式。**每次迭代完成后必须执行本文档的发布流程，确保源代码与说明文档同时、自动、规范化地上传到 GitHub。**

---

## 1. 单一事实来源

| 内容 | 唯一来源 | 同步方式 |
| --- | --- | --- |
| 产品版本号 | `apps/desktop/package.json` → `version` | `publish-github.ps1` 仅替换该字段（`-Bump` / `-Version`） |
| 版本发布日期与变更说明 | `docs/CHANGELOG.md` | `publish-github.ps1 -Notes/-NotesFile` 自动在顶部写入 `## [x.y.z] - YYYY-MM-DD` |
| 内核基线 | `scripts/sync-docs.mjs` 中 `KERNEL` 常量 | 升级 AstrLink 内核时同步更新该常量、`docs/CHANGELOG.md`、`LICENSING.md` |
| README / 规格书的版本块与源码统计 | 源码树实时扫描 | `node scripts/sync-docs.mjs` 自动改写 `<!-- AUTO:*:START --> … <!-- AUTO:*:END -->` |
| 官方安装包与 SHA-256 | 官方下载目录 / GitHub Release 资产 | `docs/CHANGELOG.md` 的「发布制品」表 + `-Assets` 上传 |
| Git 标签 | `v<version>`（附注标签） | `publish-github.ps1` 创建并推送 |

自动化会更新以下文件中的自动块：

- `README.md`：版本徽章与概览（`AUTO:OVERVIEW`）、源码统计（`AUTO:STATS`）、当前发布信息（`AUTO:RELEASE`）
- `README.en.md`：同上（英文）
- `docs/PRODUCT_SPEC.md`：版本概览（`AUTO:OVERVIEW`）与源码统计（`AUTO:STATS`）

> 请勿手工编辑 `AUTO:*` 标记之间的内容；修改统计口径请改 `scripts/sync-docs.mjs`。

---

## 2. 版本号规则（语义化版本）

`MAJOR.MINOR.PATCH`（预发布可加 `-beta.1` 等后缀）：

| 变更类型 | 版本位 | 示例 |
| --- | --- | --- |
| 破坏性变更、内核大版本升级、不兼容的数据/契约迁移 | `MAJOR` | 1.0.2 → 2.0.0 |
| 向后兼容的新功能（新策略能力、新协议、新界面模块） | `MINOR` | 1.0.2 → 1.1.0 |
| 向后兼容的修复、文档、构建与发布自动化 | `PATCH` | 1.0.2 → 1.0.3 |

同一版本号不得重复发布；标签 `v<version>` 一旦推送到 GitHub 不可移动。需要重发时使用新版本号。

---

## 3. 一次性准备：GitHub 凭据

发布器只通过 `git push`（HTTPS）推送，并使用 GitHub REST API 创建 Release。凭据**绝不写入仓库**，仅存放在本机 Windows 凭据管理器（由 Git Credential Manager 管理，目标 `git:https://github.com`），或由调用者在当前进程临时设置环境变量 `GH_TOKEN` / `GITHUB_TOKEN`。

**推荐的最小权限：**

| 凭据类型 | 权限 |
| --- | --- |
| Fine-grained personal access token（仅选择 `JenicoMadigi/MadigiRouter`） | `Contents: Read and write`；修改 `.github/workflows` 时需 `Workflows: Read and write`；`Metadata: Read`（必选） |
| GitHub CLI OAuth 设备授权令牌（`gho_…`） | `repo`、`workflow` 范围 |

**保存到 Git Credential Manager（交互式一次）：**

```powershell
$cred = "protocol=https`nhost=github.com`nusername=<github-username>`npassword=<token>`n"
# 在可信的本机终端执行；不要把真实 token 写入脚本、仓库或聊天记录
$cred | git credential approve
```

或仅在当前终端会话中临时提供：

```powershell
$env:GH_TOKEN = '<token>'   # 仅本进程可见，不落盘
```

验证凭据是否可用：

```powershell
git ls-remote https://github.com/JenicoMadigi/MadigiRouter.git
```

凭据到期前请轮换；泄露时立即在 GitHub 设置中撤销并重新保存。

---

## 4. 每次迭代的标准发布流程（一条命令）

### 4.1 迭代开发完成后

1. 完成代码修改与本地验证（至少运行与改动相关的检查；发布前推荐运行 `make check`）。
2. 确认 `git remote -v` 中 `origin` 指向 `https://github.com/JenicoMadigi/MadigiRouter.git`，当前分支为 `main`。
3. 在仓库根目录执行（Windows 自带 PowerShell 5.1 即可，无需安装额外工具）：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -Bump patch -Notes "本次迭代变更摘要"
```

多行说明、Markdown 或安装包附件：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 `
  -Bump minor `
  -NotesFile .\docs\release-notes.md `
  -Assets C:\path\mar-setup-1.1.0-amd64.exe
```

### 4.2 脚本自动完成的工作

| 步骤 | 动作 |
| --- | --- |
| 1/6 版本与日志 | 按 `-Bump`/`-Version` 更新 `apps/desktop/package.json`；在 `docs/CHANGELOG.md` 顶部写入 `## [新版本] - 日期` 与变更说明，并更新比较/发布链接 |
| 2/6 文档同步 | 运行 `node scripts/sync-docs.mjs` 重写 README、README.en.md、docs/PRODUCT_SPEC.md 的自动块，再以 `--check` 校验 |
| 3/6 质量检查 | 默认已包含文档同步校验；附加 `-RunTests` 时执行 `make check`，失败则中止发布 |
| 4/6 提交与标签 | `git add -A` → `git commit -m "release: v<版本> — <摘要>"` → 创建附注标签 `v<版本>`（已存在且指向同一提交则复用，指向其他提交则报错中止） |
| 5/6 推送 | `git push origin HEAD:refs/heads/main` 与 `git push origin refs/tags/v<版本>` |
| 6/6 GitHub Release | 使用 REST API 创建 Release（标题 `MAR v<版本>`，正文取自 CHANGELOG 该版本条目）；`-Assets` 指定的文件上传为 Release 资产；已存在则复用并跳过同名资产 |

### 4.3 常用参数

| 参数 | 说明 |
| --- | --- |
| `-Bump patch\|minor\|major` | 自动递增版本号（默认 `none`：保持当前版本，仅同步文档并发布当前版本） |
| `-Version x.y.z` | 显式指定版本号（与 `-Bump` 互斥） |
| `-Notes "..."` / `-NotesFile path` | 变更摘要；版本升级且 CHANGELOG 尚无该版本条目时必填 |
| `-Assets path1,path2` | 附加到 GitHub Release 的本地文件（如安装包） |
| `-DryRun` | 预演：只检查版本、文档同步状态并输出计划，不修改文件、不推送 |
| `-RunTests` | 发布前执行 `make check` |
| `-SkipPush` | 只做本地升级、同步、提交、打标签，不推送；配合已保存凭据可再次运行 `-SkipPush` 仅补建 Release |
| `-SkipRelease` | 推送源码与标签，但不创建 Release |
| `-Remote origin` | 指定 git remote（默认 `origin`） |
| `-Repository owner/repo` | 指定 GitHub 仓库（默认 `JenicoMadigi/MadigiRouter`） |

### 4.4 退出码

| 退出码 | 含义 |
| ---: | --- |
| `0` | 发布成功（或 `-DryRun` 预演成功） |
| `1` | 校验/提交/推送/Release 创建失败（查看红色错误信息；源码与标签可能已部分推送，按 §6 处理） |
| `2` | 源码与标签已成功推送，但未找到 GitHub API 凭据，Release 未创建；保存凭据后运行 `-SkipPush` 补建 |

---

## 5. 发布前检查清单

发布脚本已自动完成文档同步、CHANGELOG 校验与标签管理。以下为脚本之外仍需人工确认的事项：

- [ ] 仓库不包含访问令牌、密钥、真实模型权重、应用数据库、生成的安装包或本机日志（检查 `git status --short`）。
- [ ] 若升级了 AstrLink 内核：更新 `scripts/sync-docs.mjs` 的 `KERNEL` 常量、`docs/CHANGELOG.md`、`LICENSING.md` 与 `NOTICE` 中的上游版本/提交。
- [ ] 若修改了 `.github/workflows/`：确保 GitHub 凭据具备 `workflow` 写权限。
- [ ] 若提供了 `-Assets`：确认安装包 SHA-256 已写入 `docs/CHANGELOG.md` 的「发布制品」表，且 Release 资产上传成功。
- [ ] 发布后在 GitHub 仓库首页确认：版本徽章、README 自动块、最新 Release、标签 `v<版本>` 均已更新。
- [ ] 若本次迭代同时更新官网下载：同步官网版本号与安装包 SHA-256，确保与 GitHub Release 资产一致。

### 5.1 仅同步文档（不发布新版本）

```powershell
node scripts/sync-docs.mjs          # 重新生成自动块
node scripts/sync-docs.mjs --check  # 校验是否最新（CI/本地门禁）
```

### 5.2 预演

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -Bump patch -Notes "示例" -DryRun
```

---

## 6. 失败处理与回滚

| 场景 | 处理 |
| --- | --- |
| 推送 main 失败（认证/网络） | 本地提交与标签已存在，工作区干净。修复凭据后重新运行同一命令（或 `-SkipPush:$false` 配合相同版本）；脚本会跳过已提交内容并推送 |
| 推送标签失败 | 重跑脚本；标签已存在且指向当前 HEAD 时会复用并重试推送 |
| Release 创建失败（API/权限） | 源码与标签已推送成功；修复凭据/权限后运行 `powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -SkipPush` 补建 Release。若该版本已误推错内容，请使用新版本号，不移动已推送标签 |
| 资产上传失败 | Release 已创建但缺少资产；修复网络后重跑 `-SkipPush`（同名资产已存在会跳过，缺失的会补传） |
| CHANGELOG 已包含目标版本但内容需修正 | 手工编辑 `docs/CHANGELOG.md` 对应条目后，运行 `node scripts/sync-docs.mjs` 并提交；Release 正文不会自动覆盖已存在的 Release，可在 GitHub 页面编辑或重新运行脚本（脚本只复用已有 Release，不覆盖正文） |
| 需要撤销一次发布 | 不要删除或移动已推送的标签；在 GitHub 将 Release 标记为 pre-release 或撤回，然后在新的版本号中修复并重新发布 |
| 文档 `--check` 失败 | 运行 `node scripts/sync-docs.mjs` 生成后检查差异并提交；禁止手工修改 `AUTO:*` 块内内容 |

---

## 7. 本地 Git 历史与首次发布说明

本仓库首次发布采用干净历史：以 GitHub 仓库初始提交（README / LICENSE / .gitignore）为父提交，压入 MAR 1.0.2 完整源码与文档快照，不携带任何本机中间日志或内部脚本历史。此后每次迭代由 `publish-github.ps1` 生成线性发布提交并打标签。

## 8. 相关文件

| 文件 | 作用 |
| --- | --- |
| `scripts/publish-github.ps1` | 一键发布：升级版本、写 CHANGELOG、同步文档、提交、标签、推送、Release + 资产上传 |
| `scripts/sync-docs.mjs` | 自动同步 README / 规格书的版本、统计与发布信息 |
| `docs/CHANGELOG.md` | 版本历史与发布制品（SHA-256） |
| `docs/PRD.md` · `docs/PRODUCT_SPEC.md` · `docs/ARCHITECTURE.md` | 产品与工程文档，随源码一同发布 |
| `SECURITY.md` | 凭据管理与漏洞披露规范 |

<p align="center"><sub>© 2026 Madigi · MAR 发布流程 · 版本 1.1</sub></p>
