#requires -Version 5.1
<#
.SYNOPSIS
  MAR iteration fully automatic release: version upgrade -> document synchronization -> commit -> tag -> push to GitHub -> GitHub Release.

.DESCRIPTION
  Just run this script in the root directory of the warehouse after each iteration is completed. The workspace is not modified by default unless publishing is explicitly performed.
  - The only source of version number: apps/desktop/package.json
  - Automatic document synchronization: node scripts/sync-docs.mjs (README/docs/PRODUCT_SPEC.md)
  - Change record: automatically write to the top of docs/CHANGELOG.md and update the version link
  - Use GitHub REST API to create a Release after pushing (available -Assets to attach installation packages and other products)

  Credentials are only read from and never written to the repository, logs, or command line output:
    1. Environment variable GH_TOKEN / GITHUB_TOKEN
    2. Git Credential Manager (git in Windows Credential Manager: https://github.com)

.PARAMETER Bump
  none (default, only publish the current version/synchronized documents), patch, minor, major.

.PARAMETER Version
  Explicitly specify the target version (x.y.z), mutually exclusive with -Bump.

.PARAMETER Notes
  Summary of changes in this iteration (multiple lines will be converted into a CHANGELOG list). Required when upgrading the version (unless CHANGELOG already has an entry for this version).

.PARAMETER NotesFile
  Read change summaries from UTF-8 files (Markdown lists/tabs are left intact, normal lines are converted to list items).

.PARAMETER Assets
  Optional: A local file path to append to GitHub Release (such as the installation package exe). Skip if the asset with the same name already exists.

.PARAMETER DryRun
  Only preview and check the document synchronization status, no files will be modified, submitted, tagged, or pushed.

.PARAMETER RunTests
  Perform additional make check before publishing (requires complete native tool chain).

.PARAMETER SkipRelease
  Push the source code and tags, but do not create a GitHub Release.

.PARAMETER SkipPush
  Only local version upgrade, document synchronization, submission and labeling are completed, and no push is performed.

.EXAMPLE
  powershell -ExecutionPolicy Bypass -File .\scripts\publish-github.ps1 -Bump patch -Notes "Fix placeholder across block restore boundaries; add usage trend chart"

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
if ($Version -and $Bump -ne 'none') { Stop-Publish 'Please use only one of -Version or -Bump. ' }
if (-not (Get-Command git -ErrorAction SilentlyContinue)) { Stop-Publish 'git not found. ' }
$nodeCommand = Get-Command node -ErrorAction SilentlyContinue
if (-not $nodeCommand) { Stop-Publish 'Node.js not found (requires 22+) to run scripts/sync-docs.mjs. ' }

$pkgText = (Read-Utf8 'apps/desktop/package.json') -replace "`r`n", "`n"
$pkg = $pkgText | ConvertFrom-Json
$currentVersion = [string]$pkg.version
if ($currentVersion -notmatch '^\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$') { Stop-Publish "package.json version number format is invalid: $currentVersion" }

$newVersion = $currentVersion
if ($Version) {
  $newVersion = $Version.Trim()
  if ($newVersion -notmatch '^\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$') { Stop-Publish "-Version must be the semantic version x.y.z:$newVersion" }
} elseif ($Bump -ne 'none') {
  $core = ($currentVersion -split '-')[0]
  $parts = $core -split '\.'
  if ($parts.Count -ne 3) { Stop-Publish "The current version number cannot be automatically incremented: $currentVersion" }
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
  if (-not (Test-Path -LiteralPath $NotesFile)) { Stop-Publish "NotesFile does not exist: $NotesFile" }
  $notesText = [IO.File]::ReadAllText((Resolve-Path -LiteralPath $NotesFile).Path, [Text.Encoding]::UTF8)
} elseif ($Notes) {
  $notesText = $Notes
}
$notesText = ($notesText -replace "`r`n", "`n").Trim()
$releaseDate = Get-Date -Format 'yyyy-MM-dd'
$tag = "v$newVersion"

Write-Step "MAR GitHub Publisher"
Write-Info "Repository:$RepoRoot"
Write-Info "Product version: $currentVersion -> $newVersion (tag $tag)"
Write-Info "Target repository: $Repository (remote: $Remote)"

if ($DryRun) {
  Write-Step "DryRun: preview mode (no files modified, submitted, tagged, or pushed)"
  if ($newVersion -ne $currentVersion) {
    Write-Info "Will update apps/desktop/package.json, write the docs/CHANGELOG.md entry ($releaseDate) and regenerate the documentation autoblock."
  }
  $r = Invoke-Native $nodeCommand.Source @('scripts/sync-docs.mjs', '--check')
  $r.Output | ForEach-Object { Write-Info $_ }
  if ($r.ExitCode -ne 0) {
    if ($newVersion -ne $currentVersion) { Write-Info '(The document will be automatically synchronized with this version number when it is officially released.)' }
    else { Stop-Publish 'DryRun: The document is not synchronized, please run node scripts/sync-docs.mjs first. ' }
  }
  exit 0
}

# ---------------------------------------------------------------------------
# 1. Bump version & update CHANGELOG
# ---------------------------------------------------------------------------
Write-Step "1/6 version and change log"
$changelog = (Read-Utf8 'docs/CHANGELOG.md') -replace "`r`n", "`n"
$escapedNew = [regex]::Escape($newVersion)
$hasEntry = [regex]::IsMatch($changelog, "(?m)^## \[$escapedNew\]\s*-")

if (-not $hasEntry) {
  if (-not $notesText) { Stop-Publish "The version $newVersion is missing a CHANGELOG entry: please provide -Notes or -NotesFile." }
  $bulletLines = @()
  foreach ($line in ($notesText -split "`n")) {
    $trimmed = $line.Trim()
    if ($trimmed -eq '') { $bulletLines += ''; continue }
    if ($trimmed -match '^#{1,6}\s') { $bulletLines += $trimmed }
    elseif ($trimmed -match '^([-*]|\d+\.)\s+') { $bulletLines += $trimmed }
    else { $bulletLines += ('- ' + $trimmed) }
  }
  $notesBlock = ($bulletLines -join "`n").Trim()
  $entry = "## [$newVersion] - $releaseDate`n`n### Description`n`n$notesBlock`n`n"
  # Zero-width lookahead: insert the new entry BEFORE the previous release
  # heading without consuming its "## [" prefix.
  $headingRx = New-Object System.Text.RegularExpressions.Regex('(?m)^(?=## \[(?!Unreleased\]))')
  if (-not $headingRx.IsMatch($changelog)) { Stop-Publish 'Published version header not found in docs/CHANGELOG.md. ' }
  $changelog = $headingRx.Replace($changelog, $entry.Replace('$', '$$'), 1)
  Write-Info "Added [$newVersion] - $releaseDate at the top of docs/CHANGELOG.md"
} else {
  Write-Info "docs/CHANGELOG.md already contains the [$newVersion] entry"
}

$compareLine = "[Unreleased]: https://github.com/$Repository/compare/v$newVersion...HEAD"
if ($changelog -match '(?m)^\[Unreleased\]:\s*\S+\s*$') {
  $changelog = [regex]::Replace($changelog, '(?m)^\[Unreleased\]:\s*\S+\s*$', $compareLine, 1)
} else {
  $changelog = $changelog.TrimEnd() + "`n`n" + $compareLine + "`n"
  Write-Info 'Added [Unreleased] comparison link'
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
  Write-Info "Added [$newVersion] publishing link"
}
Write-Utf8 'docs/CHANGELOG.md' (($changelog -replace "`n", "`n"))

if ($newVersion -ne $currentVersion) {
  $verRx = New-Object System.Text.RegularExpressions.Regex('"version"\s*:\s*"[^"]+"')
  $pkgNew = $verRx.Replace($pkgText, ('"version": "' + $newVersion + '"'), 1)
  if ($pkgNew -eq $pkgText) { Stop-Publish 'Unable to locate version field in apps/desktop/package.json. ' }
  Write-Utf8 'apps/desktop/package.json' $pkgNew
  Write-Info "apps/desktop/package.json version has been updated to $newVersion"
} else {
  Write-Info "Keep version number $newVersion"
}

# ---------------------------------------------------------------------------
# 2. Sync documentation
# ---------------------------------------------------------------------------
Write-Step "2/6 Automatic synchronization documentation"
$r = Invoke-Native $nodeCommand.Source @('scripts/sync-docs.mjs')
$r.Output | ForEach-Object { Write-Info $_ }
if ($r.ExitCode -ne 0) { Stop-Publish 'scripts/sync-docs.mjs execution failed. ' }
$r = Invoke-Native $nodeCommand.Source @('scripts/sync-docs.mjs', '--check')
$r.Output | ForEach-Object { Write-Info $_ }
if ($r.ExitCode -ne 0) { Stop-Publish 'Document synchronization verification failed. ' }

# ---------------------------------------------------------------------------
# 3. Optional tests
# ---------------------------------------------------------------------------
if ($RunTests) {
  Write-Step "3/6 quality check (make check)"
  if (-not (Get-Command make -ErrorAction SilentlyContinue)) { Stop-Publish ' -RunTests was specified but make was not found. ' }
  $r = Invoke-Native 'make' @('check')
  $r.Output | ForEach-Object { Write-Host "    $_" }
  if ($r.ExitCode -ne 0) { Stop-Publish 'make check failed, publishing has been aborted. ' }
} else {
  Write-Step "3/6 Quality Check (Skip: -RunTests not specified; document synchronization verification passed)"
}

# ---------------------------------------------------------------------------
# 4. Git commit & tag
# ---------------------------------------------------------------------------
Write-Step "4/6 Submit source code and documentation"
$r = Invoke-Native 'git' @('rev-parse', '--is-inside-work-tree')
if ($r.ExitCode -ne 0) { Stop-Publish 'The current directory is not a Git repository. ' }
$branch = (Assert-Git 'branch' @('rev-parse', '--abbrev-ref', 'HEAD')).Output[-1].Trim()
if ($branch -ne 'main') { Stop-Publish "Must be published in the main branch (currently: $branch)." }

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
    Stop-Publish 'git commit failed. '
  }
  Write-Info ("Committed: " + ($commitResult.Output | Select-Object -First 1))
} else {
  Write-Info 'There are no changes to be submitted in the workspace (the source code and documentation are the latest submissions). '
}

$existingTag = Invoke-Native 'git' @('rev-parse', '-q', '--verify', "refs/tags/$tag")
$headSha = (Assert-Git 'rev-parse HEAD' @('rev-parse', 'HEAD')).Output[-1].Trim()
if ($existingTag.ExitCode -eq 0) {
  $tagSha = (Assert-Git 'rev-list tag' @('rev-list', '-n', '1', $tag)).Output[-1].Trim()
  if ($tagSha -ne $headSha) { Stop-Publish "Tag $tag already exists in another commit ($tagSha), please use a new version number." }
  Write-Info "Tag $tag already exists in the current commit $($headSha.Substring(0, 7))"
} else {
  Assert-Git 'tag' @('tag', '-a', $tag, '-m', "MAR $tag") | Out-Null
  Write-Info "Annotation tag $tag -> $($headSha.Substring(0, 7))" has been created
}

# ---------------------------------------------------------------------------
# 5. Push to GitHub
# ---------------------------------------------------------------------------
if ($SkipPush) {
  Write-Step '5/6 Push (SkipPush)'
} else {
  Write-Step "5/6 Push source code and tags to GitHub ($Remote)"
  $remoteUrl = Invoke-Native 'git' @('remote', 'get-url', $Remote)
  if ($remoteUrl.ExitCode -ne 0) { Stop-Publish "The git remote named $Remote is not configured. Please execute git remote add origin https://github.com/$Repository.git" }
  Write-Info "remote $Remote = $($remoteUrl.Output[-1].Trim())"
  $pushMain = Invoke-Native 'git' @('push', $Remote, 'HEAD:refs/heads/main')
  if ($pushMain.ExitCode -ne 0) {
    $pushMain.Output | ForEach-Object { Write-Host "    $_" -ForegroundColor DarkGray }
    Stop-Publish "Pushing main failed. Please confirm that git has logged into github.com through Git Credential Manager, or set the environment variable GH_TOKEN (requires Contents/Workflows write permission)."
  }
  Write-Info 'main branch has been pushed'
  $pushTag = Invoke-Native 'git' @('push', $Remote, "refs/tags/$tag")
  if ($pushTag.ExitCode -ne 0) {
    $pushTag.Output | ForEach-Object { Write-Host "    $_" -ForegroundColor DarkGray }
    Stop-Publish "Failed to push tag $tag."
  }
  Write-Info "Pushed tag $tag"
}

# ---------------------------------------------------------------------------
# 6. GitHub Release
# ---------------------------------------------------------------------------
if ($SkipPush -or $SkipRelease) {
  Write-Step '6/6 GitHub Release (skipped)'
  Write-Step "Complete: v$newVersion (local/push step executed by parameters)"
  exit 0
}

Write-Step "6/6 Create or update GitHub Release"
$token = Get-GitHubToken
if (-not $token) {
  Write-Host ' [WARNING] GitHub API credentials (GH_TOKEN / GITHUB_TOKEN / Git Credential Manager) not found. ' -ForegroundColor Yellow
  Write-Host 'The source code and tags have been pushed successfully; if you want to automatically create a Release, please save the credentials and run again:' -ForegroundColor Yellow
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

$bodyText = Get-ChangelogSection $newVersion
if (-not $bodyText) { $bodyText = $notesText }

if ($existing -and $existing.id) {
  $release = $existing
  if ($bodyText) {
    try {
      $patchPayload = @{
        name       = "MAR $tag"
        body       = $bodyText
        prerelease = [bool]($newVersion -match '-')
      } | ConvertTo-Json -Depth 5
      $patchBytes = [Text.Encoding]::UTF8.GetBytes($patchPayload)
      $release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repository/releases/$($existing.id)" -Headers $apiHeaders -Method Patch -Body $patchBytes -ContentType 'application/json; charset=utf-8' -TimeoutSec 60
      Write-Info "Release already exists; notes refreshed: #$($release.id) $($release.html_url)"
    } catch {
      $release = $existing
      Write-Info "Release already exists (notes unchanged): #$($release.id) $($release.html_url)"
    }
  } else {
    Write-Info "Release already exists: #$($release.id) $($release.html_url)"
  }
} else {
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
    Write-Info "Release created: #$($release.id) $($release.html_url)"
  } catch {
    Stop-Publish ("Failed to create GitHub Release - " + (Get-ApiErrorMessage $_))
  }
}

foreach ($asset in $Assets) {
  if (-not (Test-Path -LiteralPath $asset)) { Stop-Publish "Release asset does not exist: $asset" }
  $resolved = (Resolve-Path -LiteralPath $asset).Path
  $name = [IO.Path]::GetFileName($resolved)
  $existingAsset = $null
  try {
    $assetsList = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repository/releases/$($release.id)/assets" -Headers $apiHeaders -Method Get -TimeoutSec 30
    $existingAsset = @($assetsList | Where-Object { $_.name -eq $name }) | Select-Object -First 1
  } catch { }
  if ($existingAsset) {
    Write-Info "Asset already exists, skip: $name"
    continue
  }
  $sizeMb = [Math]::Round((Get-Item -LiteralPath $resolved).Length / 1MB, 2)
  Write-Info "Upload assets: $name ($sizeMb MB)..."
  $uploadUri = "https://uploads.github.com/repos/$Repository/releases/$($release.id)/assets?name=" + [Uri]::EscapeDataString($name)
  try {
    $resp = Invoke-WebRequest -Uri $uploadUri -Headers $apiHeaders -Method Post -InFile $resolved -ContentType 'application/octet-stream' -UseBasicParsing -TimeoutSec 1800
    $obj = $resp.Content | ConvertFrom-Json
    Write-Info "Asset uploaded successfully: $($obj.name) ($($obj.size) bytes)"
  } catch {
    Stop-Publish ("Failed to upload asset $name - " + (Get-ApiErrorMessage $_))
  }
}

Write-Step "Done: MAR $tag published to GitHub"
if ($release -and $release.html_url) { Write-Info "Release: $($release.html_url)" }
exit 0
