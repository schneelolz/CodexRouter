#requires -Version 7.0
[CmdletBinding()]
param([string]$Version = '0.1.0-test')
$ErrorActionPreference = 'Stop'
if ($Version -notmatch '^[0-9A-Za-z.+_-]+$') { throw '版本号包含无效字符。' }
$repoRoot = Split-Path $PSScriptRoot -Parent
Push-Location $repoRoot
try {
    $sha = (& git rev-parse HEAD).Trim()
    if ($LASTEXITCODE -ne 0) { throw '发布需要已有本地提交。' }
    $dirty = & git status --porcelain --untracked-files=normal
    if ($LASTEXITCODE -ne 0 -or $dirty) { throw '发布需要干净工作区，防止可执行文件与源码归档不一致。' }
    $branch = (& git branch --show-current).Trim()
    $releaseId = "$Version-$(Get-Date -Format 'yyyyMMdd-HHmmss-fff')"
    $releaseRoot = Join-Path $repoRoot "artifacts/releases/$releaseId"
    New-Item -ItemType Directory -Path $releaseRoot | Out-Null
    $buildDir = Join-Path $releaseRoot 'build'
    & (Join-Path $PSScriptRoot 'build.ps1') -OutputDir $buildDir -Version "$Version+$($sha.Substring(0,12))"
    $packageDir = Join-Path $releaseRoot 'windows'
    New-Item -ItemType Directory -Path $packageDir | Out-Null
    Copy-Item -LiteralPath (Join-Path $buildDir 'codexrouter.exe') -Destination $packageDir
    Copy-Item -LiteralPath (Join-Path $buildDir 'ui') -Destination $packageDir -Recurse
    Copy-Item -LiteralPath (Join-Path $repoRoot 'README.md') -Destination $packageDir
    New-Item -ItemType Directory -Path (Join-Path $packageDir 'docs') | Out-Null
    foreach ($name in @('handoff.md', 'verification.md', 'acceptance-matrix.md', 'protocol.md', 'protocol-evidence.json', 'klauspost-compress-LICENSE.txt')) {
        Copy-Item -LiteralPath (Join-Path $repoRoot "docs/$name") -Destination (Join-Path $packageDir 'docs')
    }
    $screenshotDir = Join-Path $packageDir 'docs/screenshots'
    New-Item -ItemType Directory -Path $screenshotDir | Out-Null
    foreach ($name in @('desktop-overview.png', 'mobile-overview.png', 'mobile-settings.png', 'disconnected.png')) {
        $imagePath = Join-Path $repoRoot "frontend/test-results/$name"
        if (-not (Test-Path -LiteralPath $imagePath)) { throw "缺少浏览器验收截图：$name；请先执行 E2E 并实际查看截图。" }
        Copy-Item -LiteralPath $imagePath -Destination $screenshotDir
    }
    Copy-Item -LiteralPath (Join-Path $repoRoot 'contracts') -Destination $packageDir -Recurse
    $goExe = Join-Path $env:LOCALAPPDATA 'CodexRouter/toolchains/go/bin/go.exe'
    if (-not (Test-Path -LiteralPath $goExe)) { $goExe = (Get-Command go -ErrorAction Stop).Source }
    $goVersion = & $goExe version
    if ($LASTEXITCODE -ne 0) { throw '读取 Go 版本失败。' }
    $nodeVersion = & node --version
    if ($LASTEXITCODE -ne 0) { throw '读取 Node 版本失败。' }
    $buildInfo = [ordered]@{
        version = "$Version+$($sha.Substring(0,12))"; git_sha = $sha; git_branch = $branch
        go = $goVersion; node = $nodeVersion; built_at_utc = [DateTime]::UtcNow.ToString('o')
        backend_cgo_enabled = $false; protocol_status = 'experimental'; transports = @('http-sse')
        real_official_verified = $false; real_company_verified = $false; desktop_verified = $false
    }
    $infoPath = Join-Path $releaseRoot 'build-info.json'
    $buildInfo | ConvertTo-Json -Depth 4 | Set-Content -LiteralPath $infoPath -Encoding utf8
    Copy-Item -LiteralPath $infoPath -Destination $packageDir
    $windowsZip = Join-Path $releaseRoot "CodexRouter-$Version-windows-amd64.zip"
    $uiZip = Join-Path $releaseRoot "CodexRouter-$Version-ui.zip"
    $sourceZip = Join-Path $releaseRoot "CodexRouter-$Version-source.zip"
    Compress-Archive -Path (Join-Path $packageDir '*') -DestinationPath $windowsZip
    Compress-Archive -Path (Join-Path $buildDir 'ui/*') -DestinationPath $uiZip
    & git archive --format=zip "--output=$sourceZip" HEAD
    if ($LASTEXITCODE -ne 0) { throw '源码归档失败。' }
    $historyBundle = Join-Path $releaseRoot "CodexRouter-$Version-history.git.bundle"
    & git bundle create $historyBundle --all
    if ($LASTEXITCODE -ne 0) { throw '本地阶段提交归档失败。' }
    & git bundle verify $historyBundle
    if ($LASTEXITCODE -ne 0) { throw '本地提交归档验证失败。' }
    foreach ($zip in @($windowsZip, $uiZip, $sourceZip)) {
        $archive = [IO.Compression.ZipFile]::OpenRead($zip)
        try {
            foreach ($entry in $archive.Entries) {
                if ($entry.FullName -match '(^|/)(node_modules|runtime|\.git|\.env[^/]*|auth\.json|state\.json|config\.json|bindings\.json|[^/]+\.log)(/|$)') {
                    throw "归档含禁止的运行数据或开发目录：$($entry.FullName)"
                }
            }
        } finally { $archive.Dispose() }
    }
    $sumLines = foreach ($file in @($windowsZip, $uiZip, $sourceZip, $historyBundle, $infoPath)) {
        $hash = (Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash.ToLowerInvariant()
        "$hash *$([IO.Path]::GetFileName($file))"
    }
    $sumLines | Set-Content -LiteralPath (Join-Path $releaseRoot 'SHA256SUMS.txt') -Encoding utf8
    Write-Host "发布归档已生成：$releaseRoot"
    Write-Host '实机验收状态仍以 docs/acceptance-matrix.md 为准。'
} finally { Pop-Location }
