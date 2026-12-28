#requires -Version 5.1
<#
.SYNOPSIS
  MAR 迭代全自动发布：版本升级 -> 文档同步 -> 提交 -> 标签 -> 推送 GitHub -> GitHub Release。

.DESCRIPTION
  每次迭代完成后在仓库根目录运行本脚本即可。默认不修改工作区，除非显式执行发布。
  - 版本号唯一来源：apps/desktop/package.json
  - 文档自动同步：node scripts/sync-docs.mjs（README / README.en / docs/PRODUCT_SPEC.md）
  - 变更记录：自动写入 docs/CHANGELOG.md 顶部并更新版本链接
  - 推送后使用 GitHub REST API 创建 Release（可用 -Assets 附加安装包等制品）

  凭据只从以下位置读取，绝不会写入仓库、日志或命令行输出：
    1. 环境变量 GH_TOKEN / GITHUB_TOKEN
    2. Git Credential Manager（Windows 凭据管理器中的 git:https://github.com）

.PARAMETER Bump
  none（默认，仅发布当前版本/同步文档）、patch、minor、major。

.PARAMETER Version
  显式指定目标版本（x.y.z），与 -Bump 互斥。

.PARAMETER Notes
  本次迭代变更摘要（多行会转为 CHANGELOG 列表）。版本升级时必填（除非 CHANGELOG 已有该版本条目）。

.PARAMETER NotesFile
  从 UTF-8 文件读取变更摘要（Markdown 列表/小标题原样保留，普通行转为列表项）。

.PARAMETER Assets
  可选：要附加到 GitHub Release 的本地文件路径（例如安装包 exe）。同名资产已存在时跳过。

.PARAMETER DryRun
  只预演并检查文档同步状态，不修改任何文件、不提交、不打标签、不推送。

.PARAMETER RunTests
  发布前额外执行 make check（需要完整原生工具链）。

.PARAMETER SkipRelease
  推送源码与标签，但不创建 GitHub Release。

.PARAMETER SkipPush
  只完成本地版本升级、文档同步、提交与打标签，不推送。

.EXAMPLE
  powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -Bump patch -Notes "修复占位符跨分块还原边界；新增用量趋势图"

.EXAMPLE
  powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -NotesFile .\docs\release-notes.md -Assets C:\path\mar-setup-1.1.0-amd64.exe
#>
[CmdletBinding()]
param(
  [ValidateSet('none', 'patch', 'minor', 'major')]
  [string]$Bump = 'none',
  [string]$Version = '',
  [string]$Notes = '',
  [string]$NotesFile = '',
  [string[]]$Assets = @(),
  [switch]$DryRun,
  [switch]$RunTests,
  [switch]$SkipRelease,
  [switch]$SkipPush,
  [string]$Remote = 'origin',
  [string]$Repository = 'JenicoMadigi/MadigiRouter'
)

$ErrorActionPreference = 'Stop'
try { [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12 } catch { }

$RepoRoot = Split-Path -Parent $PSScriptRoot
Set-Location -LiteralPath $RepoRoot
$Utf8NoBom = New-Object System.Text.UTF8Encoding($false)

function Write-Step([string]$Message) { Write-Host "==> $Message" -ForegroundColor Cyan }
function Write-Info([string]$Message) { Write-Host "    $Message" }
function Stop-Publish([string]$Message) {
  Write-Host "publish-github: ERROR - $Message" -ForegroundColor Red
  exit 1
}
function Read-Utf8([string]$RelativePath) {
  $path = Join-Path $RepoRoot $RelativePath
  if (-not (Test-Path -LiteralPath $path)) { Stop-Publish "$RelativePath not found" }
  return [IO.File]::ReadAllText($path, [Text.Encoding]::UTF8)
}
function Write-Utf8([string]$RelativePath, [string]$Text) {
  [IO.File]::WriteAllText((Join-Path $RepoRoot $RelativePath), $Text, $Utf8NoBom)
}
function Invoke-Native([string]$FilePath, [string[]]$Arguments) {
  $global:LASTEXITCODE = 0
  # Windows PowerShell 5.1 turns native stderr into a terminating error when
  # $ErrorActionPreference is Stop, so relax it only around the invocation.
  $previous = $ErrorActionPreference
  $ErrorActionPreference = 'Continue'
  try {
    $lines = @(& $FilePath @Arguments 2>&1 | ForEach-Object { "$_" })
    $code = $LASTEXITCODE
  } finally {
    $ErrorActionPreference = $previous
  }
  return [pscustomobject]@{ ExitCode = $code; Output = $lines }
}
function Assert-Git([string]$What, [string[]]$Arguments) {
  $r = Invoke-Native 'git' $Arguments
  if ($r.ExitCode -ne 0) {
    $r.Output | ForEach-Object { Write-Host "    $_" -ForegroundColor DarkGray }
    Stop-Publish "git $What failed (exit $($r.ExitCode))"
  }
  return $r
}
function Get-GitHubToken {
  foreach ($name in @('GH_TOKEN', 'GITHUB_TOKEN')) {
    $value = [Environment]::GetEnvironmentVariable($name)
    if ($value) { return $value.Trim() }
  }
  # Ask the configured git credential helper (Git Credential Manager) for the
  # stored https://github.com credential. Feed the query through a temporary
  # file so it works identically on Windows PowerShell 5.1 and PowerShell 7.
  $queryFile = Join-Path ([IO.Path]::GetTempPath()) ("mar-gh-cred-" + [Guid]::NewGuid().ToString('N') + ".txt")
  try {
    [IO.File]::WriteAllText($queryFile, "protocol=https`nhost=github.com`n`n", (New-Object Text.UTF8Encoding($false)))
    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = 'cmd.exe'
    $psi.Arguments = "/c git credential fill < `"$queryFile`""
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $psi.UseShellExecute = $false
    $psi.CreateNoWindow = $true
    $psi.EnvironmentVariables['GIT_TERMINAL_PROMPT'] = '0'
    $p = [System.Diagnostics.Process]::Start($psi)
    $stdout = $p.StandardOutput.ReadToEnd()
    $stderr = $p.StandardError.ReadToEnd()
    if (-not $p.WaitForExit(15000)) { try { $p.Kill() } catch { }; return $null }
    if ($p.ExitCode -ne 0) { return $null }
    foreach ($line in ($stdout -split "`n")) {
      if ($line -match '^password=(.+)$') { return $Matches[1].Trim() }
    }
  } catch { } finally {
    Remove-Item -LiteralPath $queryFile -Force -ErrorAction SilentlyContinue
  }
  return $null
}
function Get-ChangelogSection([string]$TargetVersion) {
  $cl = (Read-Utf8 'docs/CHANGELOG.md') -replace "`r`n", "`n"
  $pattern = "(?ms)^## \[" + [regex]::Escape($TargetVersion) + "\][^\n]*\n(.*?)(?=^## \[|\z)"
  $m = [regex]::Match($cl, $pattern)
  if ($m.Success) { return $m.Groups[1].Value.Trim() }
  return ''
}
function Get-ApiErrorMessage($ErrorRecord) {
  try {
    $resp = $ErrorRecord.Exception.Response
    if ($null -ne $resp) {
      $reader = New-Object System.IO.StreamReader($resp.GetResponseStream())
      $body = $reader.ReadToEnd()
      if ($body) {
        try {
          $obj = $body | ConvertFrom-Json
          if ($obj.message) { return ("HTTP " + [int]$resp.StatusCode + ": " + $obj.message) }
        } catch { }
        return ("HTTP " + [int]$resp.StatusCode + ": " + $body.Substring(0, [Math]::Min(300, $body.Length)))
      }
      return ("HTTP " + [int]$resp.StatusCode)
    }
  } catch { }
  return $ErrorRecord.Exception.Message
}

# ---------------------------------------------------------------------------
# 0. Preconditions & version resolution
# ---------------------------------------------------------------------------
if ($Version -and $Bump -ne 'none') { Stop-Publish '请只使用 -Version 或 -Bump 其中之一。' }
if (-not (Get-Command git -ErrorAction SilentlyContinue)) { Stop-Publish '未找到 git。' }
$nodeCommand = Get-Command node -ErrorAction SilentlyContinue
if (-not $nodeCommand) { Stop-Publish '未找到 Node.js（需要 22+）以运行 scripts/sync-docs.mjs。' }

$pkgText = (Read-Utf8 'apps/desktop/package.json') -replace "`r`n", "`n"
$pkg = $pkgText | ConvertFrom-Json
$currentVersion = [string]$pkg.version
if ($currentVersion -notmatch '^\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$') { Stop-Publish "package.json 版本号格式无效：$currentVersion" }

$newVersion = $currentVersion
if ($Version) {
  $newVersion = $Version.Trim()
  if ($newVersion -notmatch '^\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$') { Stop-Publish "-Version 必须是语义化版本 x.y.z：$newVersion" }
} elseif ($Bump -ne 'none') {
  $core = ($currentVersion -split '-')[0]
  $parts = $core -split '\.'
  if ($parts.Count -ne 3) { Stop-Publish "当前版本号无法自动递增：$currentVersion" }
  $major = [int]$parts[0]; $minor = [int]$parts[1]; $patch = [int]$parts[2]
  switch ($Bump) {
    'patch' { $patch = $patch + 1 }
    'minor' { $minor = $minor + 1; $patch = 0 }
    'major' { $major = $major + 1; $minor = 0; $patch = 0 }
  }
  $newVersion = "$major.$minor.$patch"
}

$notesText = ''
if ($NotesFile) {
  if (-not (Test-Path -LiteralPath $NotesFile)) { Stop-Publish "NotesFile 不存在：$NotesFile" }
  $notesText = [IO.File]::ReadAllText((Resolve-Path -LiteralPath $NotesFile).Path, [Text.Encoding]::UTF8)
} elseif ($Notes) {
  $notesText = $Notes
}
$notesText = ($notesText -replace "`r`n", "`n").Trim()
$releaseDate = Get-Date -Format 'yyyy-MM-dd'
$tag = "v$newVersion"

Write-Step "MAR GitHub 发布器"
Write-Info "仓库：$RepoRoot"
Write-Info "产品版本：$currentVersion -> $newVersion（标签 $tag）"
Write-Info "目标仓库：$Repository（remote: $Remote）"

if ($DryRun) {
  Write-Step "DryRun：预演模式（不会修改文件、提交、打标签或推送）"
  if ($newVersion -ne $currentVersion) {
    Write-Info "将更新 apps/desktop/package.json、写入 docs/CHANGELOG.md 条目（$releaseDate）并重新生成文档自动块。"
  }
  $r = Invoke-Native $nodeCommand.Source @('scripts/sync-docs.mjs', '--check')
  $r.Output | ForEach-Object { Write-Info $_ }
  if ($r.ExitCode -ne 0) {
    if ($newVersion -ne $currentVersion) { Write-Info '（文档将在正式发布时由本次版本号自动同步。）' }
    else { Stop-Publish 'DryRun：文档未同步，请先运行 node scripts/sync-docs.mjs。' }
  }
  exit 0
}

# ---------------------------------------------------------------------------
# 1. Bump version & update CHANGELOG
# ---------------------------------------------------------------------------
Write-Step "1/6 版本与更新日志"
$changelog = (Read-Utf8 'docs/CHANGELOG.md') -replace "`r`n", "`n"
$escapedNew = [regex]::Escape($newVersion)
$hasEntry = [regex]::IsMatch($changelog, "(?m)^## \[$escapedNew\]\s*-")

if (-not $hasEntry) {
  if (-not $notesText) { Stop-Publish "版本 $newVersion 缺少 CHANGELOG 条目：请提供 -Notes 或 -NotesFile。" }
  $bulletLines = @()
  foreach ($line in ($notesText -split "`n")) {
    $trimmed = $line.Trim()
    if ($trimmed -eq '') { $bulletLines += ''; continue }
    if ($trimmed -match '^#{1,6}\s') { $bulletLines += $trimmed }
    elseif ($trimmed -match '^([-*]|\d+\.)\s+') { $bulletLines += $trimmed }
    else { $bulletLines += ('- ' + $trimmed) }
  }
  $notesBlock = ($bulletLines -join "`n").Trim()
  $entry = "## [$newVersion] - $releaseDate`n`n### 说明`n`n$notesBlock`n`n"
  # Zero-width lookahead: insert the new entry BEFORE the previous release
  # heading without consuming its "## [" prefix.
  $headingRx = New-Object System.Text.RegularExpressions.Regex('(?m)^(?=## \[(?!Unreleased\]))')
  if (-not $headingRx.IsMatch($changelog)) { Stop-Publish 'docs/CHANGELOG.md 中找不到已发布版本标题。' }
  $changelog = $headingRx.Replace($changelog, $entry.Replace('$', '$$'), 1)
  Write-Info "已在 docs/CHANGELOG.md 顶部加入 [$newVersion] - $releaseDate"
} else {
  Write-Info "docs/CHANGELOG.md 已包含 [$newVersion] 条目"
}

$compareLine = "[Unreleased]: https://github.com/$Repository/compare/v$newVersion...HEAD"
if ($changelog -match '(?m)^\[Unreleased\]:\s*\S+\s*$') {
  $changelog = [regex]::Replace($changelog, '(?m)^\[Unreleased\]:\s*\S+\s*$', $compareLine, 1)
} else {
  $changelog = $changelog.TrimEnd() + "`n`n" + $compareLine + "`n"
  Write-Info '已补充 [Unreleased] 比较链接'
}
$linkPattern = "(?m)^\[" + $escapedNew + "\]:"
if (-not [regex]::IsMatch($changelog, $linkPattern)) {
  $newLink = "[$newVersion]: https://github.com/$Repository/releases/tag/$tag"
  $clRx = New-Object System.Text.RegularExpressions.Regex('(?m)^\[Unreleased\]:[^\n]*\n')
  $m = $clRx.Match($changelog)
  if ($m.Success) {
    $changelog = $changelog.Insert($m.Index + $m.Length, $newLink + "`n")
  } else {
    $changelog = $changelog.TrimEnd() + "`n" + $newLink + "`n"
  }
  Write-Info "已加入 [$newVersion] 发布链接"
}
Write-Utf8 'docs/CHANGELOG.md' (($changelog -replace "`n", "`n"))

if ($newVersion -ne $currentVersion) {
  $verRx = New-Object System.Text.RegularExpressions.Regex('"version"\s*:\s*"[^"]+"')
  $pkgNew = $verRx.Replace($pkgText, ('"version": "' + $newVersion + '"'), 1)
  if ($pkgNew -eq $pkgText) { Stop-Publish '无法在 apps/desktop/package.json 中定位 version 字段。' }
  Write-Utf8 'apps/desktop/package.json' $pkgNew
  Write-Info "apps/desktop/package.json 版本已更新为 $newVersion"
} else {
  Write-Info "保持版本号 $newVersion"
}

# ---------------------------------------------------------------------------
# 2. Sync documentation
# ---------------------------------------------------------------------------
Write-Step "2/6 自动同步说明文档"
$r = Invoke-Native $nodeCommand.Source @('scripts/sync-docs.mjs')
$r.Output | ForEach-Object { Write-Info $_ }
if ($r.ExitCode -ne 0) { Stop-Publish 'scripts/sync-docs.mjs 执行失败。' }
$r = Invoke-Native $nodeCommand.Source @('scripts/sync-docs.mjs', '--check')
$r.Output | ForEach-Object { Write-Info $_ }
if ($r.ExitCode -ne 0) { Stop-Publish '文档同步校验未通过。' }

# ---------------------------------------------------------------------------
# 3. Optional tests
# ---------------------------------------------------------------------------
if ($RunTests) {
  Write-Step "3/6 质量检查（make check）"
  if (-not (Get-Command make -ErrorAction SilentlyContinue)) { Stop-Publish '指定了 -RunTests 但未找到 make。' }
  $r = Invoke-Native 'make' @('check')
  $r.Output | ForEach-Object { Write-Host "    $_" }
  if ($r.ExitCode -ne 0) { Stop-Publish 'make check 未通过，已中止发布。' }
} else {
  Write-Step "3/6 质量检查（跳过：未指定 -RunTests；文档同步校验已通过）"
}

# ---------------------------------------------------------------------------
# 4. Git commit & tag
# ---------------------------------------------------------------------------
Write-Step "4/6 提交源码与文档"
$r = Invoke-Native 'git' @('rev-parse', '--is-inside-work-tree')
if ($r.ExitCode -ne 0) { Stop-Publish '当前目录不是 Git 仓库。' }
$branch = (Assert-Git 'branch' @('rev-parse', '--abbrev-ref', 'HEAD')).Output[-1].Trim()
if ($branch -ne 'main') { Stop-Publish "必须在 main 分支发布（当前：$branch）。" }

Assert-Git 'add' @('add', '-A') | Out-Null
$status = Assert-Git 'status' @('status', '--porcelain')
$changes = @($status.Output | Where-Object { $_ -and $_.Trim() -ne '' })
if ($changes.Count -gt 0) {
  $subject = "release: v$newVersion"
  $firstNote = @($notesText -split "`n" | Where-Object { $_.Trim() -ne '' } | Select-Object -First 1)
  if ($firstNote.Count -gt 0) {
    $oneLine = ($firstNote[0].Trim() -replace '^([-*]|\d+\.)\s+', '')
    if ($oneLine.Length -gt 72) { $oneLine = $oneLine.Substring(0, 72) + '…' }
    $subject = "$subject — $oneLine"
  }
  $commitResult = Invoke-Native 'git' @('commit', '-m', $subject)
  if ($commitResult.ExitCode -ne 0) {
    $commitResult.Output | ForEach-Object { Write-Host "    $_" -ForegroundColor DarkGray }
    Stop-Publish 'git commit 失败。'
  }
  Write-Info ("已提交：" + ($commitResult.Output | Select-Object -First 1))
} else {
  Write-Info '工作区没有待提交的变更（源码与文档已是最新提交）。'
}

$existingTag = Invoke-Native 'git' @('rev-parse', '-q', '--verify', "refs/tags/$tag")
$headSha = (Assert-Git 'rev-parse HEAD' @('rev-parse', 'HEAD')).Output[-1].Trim()
if ($existingTag.ExitCode -eq 0) {
  $tagSha = (Assert-Git 'rev-list tag' @('rev-list', '-n', '1', $tag)).Output[-1].Trim()
  if ($tagSha -ne $headSha) { Stop-Publish "标签 $tag 已存在于其他提交（$tagSha），请使用新的版本号。" }
  Write-Info "标签 $tag 已存在于当前提交 $($headSha.Substring(0, 7))"
} else {
  Assert-Git 'tag' @('tag', '-a', $tag, '-m', "MAR $tag") | Out-Null
  Write-Info "已创建附注标签 $tag -> $($headSha.Substring(0, 7))"
}

# ---------------------------------------------------------------------------
# 5. Push to GitHub
# ---------------------------------------------------------------------------
if ($SkipPush) {
  Write-Step '5/6 推送（已跳过：-SkipPush）'
} else {
  Write-Step "5/6 推送源码与标签到 GitHub（$Remote）"
  $remoteUrl = Invoke-Native 'git' @('remote', 'get-url', $Remote)
  if ($remoteUrl.ExitCode -ne 0) { Stop-Publish "未配置名为 $Remote 的 git remote。请先执行 git remote add origin https://github.com/$Repository.git" }
  Write-Info "remote $Remote = $($remoteUrl.Output[-1].Trim())"
  $pushMain = Invoke-Native 'git' @('push', $Remote, 'HEAD:refs/heads/main')
  if ($pushMain.ExitCode -ne 0) {
    $pushMain.Output | ForEach-Object { Write-Host "    $_" -ForegroundColor DarkGray }
    Stop-Publish "推送 main 失败。请确认 git 已通过 Git Credential Manager 登录 github.com，或设置环境变量 GH_TOKEN（需 Contents/Workflows 写权限）。"
  }
  Write-Info '已推送 main 分支'
  $pushTag = Invoke-Native 'git' @('push', $Remote, "refs/tags/$tag")
  if ($pushTag.ExitCode -ne 0) {
    $pushTag.Output | ForEach-Object { Write-Host "    $_" -ForegroundColor DarkGray }
    Stop-Publish "推送标签 $tag 失败。"
  }
  Write-Info "已推送标签 $tag"
}

# ---------------------------------------------------------------------------
# 6. GitHub Release
# ---------------------------------------------------------------------------
if ($SkipPush -or $SkipRelease) {
  Write-Step '6/6 GitHub Release（已跳过）'
  Write-Step "完成：v$newVersion（本地/推送步骤按参数执行）"
  exit 0
}

Write-Step "6/6 创建或更新 GitHub Release"
$token = Get-GitHubToken
if (-not $token) {
  Write-Host '    [警告] 未找到 GitHub API 凭据（GH_TOKEN / GITHUB_TOKEN / Git Credential Manager）。' -ForegroundColor Yellow
  Write-Host '    源码与标签已成功推送；如需自动创建 Release，请保存凭据后重新运行：' -ForegroundColor Yellow
  Write-Host "    powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -SkipPush" -ForegroundColor Yellow
  exit 2
}

$apiHeaders = @{
  Authorization          = "Bearer $token"
  Accept                 = 'application/vnd.github+json'
  'X-GitHub-Api-Version' = '2022-11-28'
  'User-Agent'           = 'MAR-Release-Bot'
}
$release = $null
$existing = $null
try {
  $existing = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repository/releases/tags/$tag" -Headers $apiHeaders -Method Get -TimeoutSec 30
} catch { $existing = $null }

if ($existing -and $existing.id) {
  $release = $existing
  Write-Info "Release 已存在：#$($release.id) $($release.html_url)"
} else {
  $bodyText = Get-ChangelogSection $newVersion
  if (-not $bodyText) { $bodyText = $notesText }
  $payload = @{
    tag_name         = $tag
    target_commitish = 'main'
    name             = "MAR $tag"
    body             = $bodyText
    draft            = $false
    prerelease       = [bool]($newVersion -match '-')
  } | ConvertTo-Json -Depth 5
  $payloadBytes = [Text.Encoding]::UTF8.GetBytes($payload)
  try {
    $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repository/releases" -Headers $apiHeaders -Method Post -Body $payloadBytes -ContentType 'application/json; charset=utf-8' -TimeoutSec 60
    Write-Info "已创建 Release：#$($release.id) $($release.html_url)"
  } catch {
    Stop-Publish ("创建 GitHub Release 失败 - " + (Get-ApiErrorMessage $_))
  }
}

foreach ($asset in $Assets) {
  if (-not (Test-Path -LiteralPath $asset)) { Stop-Publish "Release 资产不存在：$asset" }
  $resolved = (Resolve-Path -LiteralPath $asset).Path
  $name = [IO.Path]::GetFileName($resolved)
  $existingAsset = $null
  try {
    $assetsList = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repository/releases/$($release.id)/assets" -Headers $apiHeaders -Method Get -TimeoutSec 30
    $existingAsset = @($assetsList | Where-Object { $_.name -eq $name }) | Select-Object -First 1
  } catch { }
  if ($existingAsset) {
    Write-Info "资产已存在，跳过：$name"
    continue
  }
  $sizeMb = [Math]::Round((Get-Item -LiteralPath $resolved).Length / 1MB, 2)
  Write-Info "上传资产：$name（$sizeMb MB）..."
  $uploadUri = "https://uploads.github.com/repos/$Repository/releases/$($release.id)/assets?name=" + [Uri]::EscapeDataString($name)
  try {
    $resp = Invoke-WebRequest -Uri $uploadUri -Headers $apiHeaders -Method Post -InFile $resolved -ContentType 'application/octet-stream' -UseBasicParsing -TimeoutSec 1800
    $obj = $resp.Content | ConvertFrom-Json
    Write-Info "资产上传成功：$($obj.name)（$($obj.size) 字节）"
  } catch {
    Stop-Publish ("上传资产 $name 失败 - " + (Get-ApiErrorMessage $_))
  }
}

Write-Step "完成：MAR $tag 已发布到 GitHub"
if ($release -and $release.html_url) { Write-Info "Release：$($release.html_url)" }
exit 0
