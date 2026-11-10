#requires -Version 7.0
<#
.SYNOPSIS
    生成不含真实凭据和运行状态的 Windows 测试包。
.DESCRIPTION
    与 release.ps1 不同，本脚本不要求干净 HEAD，也不写入 Git；用于交付未提交工作区的验收构建。
    打包前必须已执行 verify.ps1 与浏览器测试，脚本会复制现有截图并在缺失时失败。
#>
[CmdletBinding()]
param(
    [string]$Version = '0.1.0-test-multiprovider1',
    [string]$OutputDir = '',
    [string]$VerificationRecord = 'artifacts/verification/20261104-123706-276/results.json'
)
$ErrorActionPreference = 'Stop'
if ($Version -notmatch '^[0-9A-Za-z.+_-]+$') { throw '版本号包含无效字符。' }
$repoRoot = Split-Path $PSScriptRoot -Parent
if ([string]::IsNullOrWhiteSpace($OutputDir)) { $OutputDir = 'artifacts/acceptance-build/multi-provider-' + (Get-Date -Format 'yyyyMMdd-HHmmss-fff') }
$outputPath = if ([IO.Path]::IsPathRooted($OutputDir)) { [IO.Path]::GetFullPath($OutputDir) } else { [IO.Path]::GetFullPath((Join-Path $repoRoot $OutputDir)) }
if (Test-Path -LiteralPath $outputPath) { throw "输出目录已存在：$outputPath" }
$previousCGO = $env:CGO_ENABLED
$previousToolchain = $env:GOTOOLCHAIN
Push-Location $repoRoot
try {
    $goExe = Join-Path $env:LOCALAPPDATA 'CodexRouter/toolchains/go/bin/go.exe'
    if (-not (Test-Path -LiteralPath $goExe)) { $goExe = (Get-Command go -ErrorAction Stop).Source }
    New-Item -ItemType Directory -Force -Path $outputPath | Out-Null
    $env:GOTOOLCHAIN = 'local'
    $env:CGO_ENABLED = '0'
    & $goExe build -trimpath -ldflags "-s -w -H windowsgui -X main.version=$Version" -o (Join-Path $outputPath 'codexrouter.exe') ./cmd/codexrouter
    if ($LASTEXITCODE -ne 0) { throw 'Go 构建失败。' }
    $env:CGO_ENABLED = $previousCGO
    & npm.cmd --prefix frontend run build
    if ($LASTEXITCODE -ne 0) { throw '前端构建失败。' }
    Copy-Item -LiteralPath (Join-Path $repoRoot 'frontend/dist') -Destination (Join-Path $outputPath 'ui') -Recurse
    Copy-Item -LiteralPath (Join-Path $repoRoot 'README.md') -Destination $outputPath
    New-Item -ItemType Directory -Path (Join-Path $outputPath 'docs') | Out-Null
    foreach ($name in @('handoff.md', 'verification.md', 'acceptance-matrix.md', 'protocol.md', 'protocol-evidence.json', 'klauspost-compress-LICENSE.txt', 'go-toml-LICENSE.txt', 'sqlite-dependencies-LICENSE.txt', 'quick-start.md', 'lucide-LICENSE.txt', 'sub2api-对照审查-20261106.md', '请求记录修正验收-20261106.md', '紧凑布局逐页验收-20261106.md', '故障诊断与认证恢复验收-20261107.md')) {
        Copy-Item -LiteralPath (Join-Path $repoRoot "docs/$name") -Destination (Join-Path $outputPath 'docs')
    }
    $verificationSource = if ([IO.Path]::IsPathRooted($VerificationRecord)) { $VerificationRecord } else { Join-Path $repoRoot $VerificationRecord }
    if (-not (Test-Path -LiteralPath $verificationSource)) { throw '缺少验证记录。' }
    Copy-Item -LiteralPath $verificationSource -Destination (Join-Path $outputPath 'docs/verification-results.json')
    $supplementSource = Join-Path (Split-Path $verificationSource -Parent) 'supplemental-results.json'
    if (Test-Path -LiteralPath $supplementSource) { Copy-Item -LiteralPath $supplementSource -Destination (Join-Path $outputPath 'docs/verification-supplement.json') }
    foreach ($evidenceName in @('diagnostic-soak.txt', 'backend-source-hashes.json', 'delivery-source-hashes.json', 'race-diagnostic-repeat.txt', 'contract-supplement.txt', 'isolated-tray.txt', 'smoke-results.json', 'integration-supplement.json', 'original-unified-results.json', 'review.json')) {
        $evidenceSource = Join-Path (Split-Path $verificationSource -Parent) $evidenceName
        if (Test-Path -LiteralPath $evidenceSource) { Copy-Item -LiteralPath $evidenceSource -Destination (Join-Path $outputPath ('docs/' + $evidenceName)) }
    }
    $screenshots = Join-Path $outputPath 'docs/screenshots'
    New-Item -ItemType Directory -Path $screenshots | Out-Null
    foreach ($name in @('desktop-overview.png', 'mobile-overview.png', 'mobile-settings.png', 'disconnected.png', 'desktop-clients.png', 'mobile-clients.png', 'desktop-providers.png', 'desktop-models.png', 'mobile-models.png', 'mobile-model-error.png', 'desktop-daily.png', 'mobile-daily.png', 'desktop-daily-preview.png', 'mobile-daily-preview.png', 'desktop-activity.png', 'mobile-activity.png')) {
        $source = Join-Path $repoRoot "frontend/test-results/$name"
        if (-not (Test-Path -LiteralPath $source)) { throw "缺少浏览器截图：$name；请先执行 E2E。" }
        Copy-Item -LiteralPath $source -Destination $screenshots
    }
    Get-ChildItem -LiteralPath (Join-Path $repoRoot 'frontend/test-results') -Filter 'final-*.png' | Copy-Item -Destination $screenshots
    $layoutMetrics = Join-Path $repoRoot 'frontend/test-results/final-layout-metrics.json'
    if (Test-Path -LiteralPath $layoutMetrics) { Copy-Item -LiteralPath $layoutMetrics -Destination (Join-Path $outputPath 'docs/layout-metrics.json') }
    $integrationShot = Join-Path $repoRoot 'frontend/test-results-integration/real-backend-settings.png'
    if (-not (Test-Path -LiteralPath $integrationShot)) { throw '缺少真实 Go 联调截图；请先执行 test:integration。' }
    Copy-Item -LiteralPath $integrationShot -Destination $screenshots
    Copy-Item -LiteralPath (Join-Path $repoRoot 'frontend/test-results-integration/real-backend-daily.png') -Destination $screenshots
    foreach ($authShot in @('auth-expired-desktop.png', 'auth-restored-desktop.png', 'auth-restored-mobile.png')) {
        Copy-Item -LiteralPath (Join-Path $repoRoot ('frontend/test-results-integration/' + $authShot)) -Destination $screenshots
    }
    Copy-Item -LiteralPath (Join-Path $repoRoot 'contracts') -Destination $outputPath -Recurse
    # 交付包绝不能包含运行状态、认证、日志或环境变量文件。
    $forbidden = Get-ChildItem -LiteralPath $outputPath -Recurse -File | Where-Object { $_.Name -match '^(state\.json|\.instance\.lock|auth\.json|\.env)$' -or $_.Extension -in @('.log', '.tmp', '.sqlite', '.db') -or $_.Name -match '(^history\.sqlite|-(wal|shm|journal)$)' }
    if ($forbidden) { throw "交付包包含运行状态或认证文件：$($forbidden.FullName -join ', ')" }
    $executable = Join-Path $outputPath 'codexrouter.exe'
    $executableHash = (Get-FileHash -LiteralPath $executable -Algorithm SHA256).Hash.ToLowerInvariant()
    $head = (& git rev-parse HEAD).Trim()
    $dirty = [bool](& git status --porcelain --untracked-files=normal)
    $info = [ordered]@{
        version             = $Version
        source_head         = $head
        source_modified     = $dirty
        packaged_at         = (Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ')
        executable_sha256   = $executableHash
        dependency          = @('github.com/klauspost/compress v1.20.3','github.com/pelletier/go-toml/v2 v2.4.3','modernc.org/sqlite v1.61.1')
        backend_cgo_enabled = $false
        go                  = (& $goExe version)
        node                = (& node --version)
        verification        = $VerificationRecord
        built_for           = 'one-click launcher and isolated CLI/desktop test build; not a clean-HEAD release'
        unverified          = @(
            'daily desktop normal-entry authentication, history continuity, generation and restore',
            'real official/company upstream with provider model override',
            'responses/compact',
            'subagents',
            'real network outage',
            'Codex desktop authenticated generation (isolation-only probe passed)'
        )
    }
    $info | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath (Join-Path $outputPath 'build-info.json') -Encoding utf8
    $lines = foreach ($file in Get-ChildItem -LiteralPath $outputPath -Recurse -File | Sort-Object FullName) {
        $relative = [IO.Path]::GetRelativePath($outputPath, $file.FullName).Replace('\', '/')
        $hash = (Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
        "$hash  $relative"
    }
    $lines | Set-Content -LiteralPath (Join-Path $outputPath 'SHA256SUMS.txt') -Encoding utf8
    $archiveRoot = Split-Path $outputPath -Parent
    $zipPath = Join-Path $archiveRoot ("CodexRouter-$Version-windows-amd64.zip")
    if (Test-Path -LiteralPath $zipPath) { throw "归档已存在：$zipPath" }
    Compress-Archive -Path (Join-Path $outputPath '*') -DestinationPath $zipPath -CompressionLevel Optimal
    $zipHash = (Get-FileHash -LiteralPath $zipPath -Algorithm SHA256).Hash.ToLowerInvariant()
    $sumPath=Join-Path $archiveRoot 'SHA256SUMS.txt'
    $sumLine="SHA256 ($([IO.Path]::GetFileName($zipPath))) = $zipHash"
    if(Test-Path -LiteralPath $sumPath){Add-Content -LiteralPath $sumPath -Value $sumLine -Encoding utf8}else{$sumLine|Set-Content -LiteralPath $sumPath -Encoding utf8}
    Write-Host "测试包：$outputPath"
    Write-Host "归档：$zipPath"
    Write-Host "可执行文件 SHA256：$executableHash"
    Write-Host "归档 SHA256：$zipHash"
} finally {
    $env:CGO_ENABLED = $previousCGO
    $env:GOTOOLCHAIN = $previousToolchain
    Pop-Location
}
