# NexForum 一键重新初始化（双击 reset-nexforum.cmd）
# 会停止服务、删除数据库与本地运行数据，恢复到“刚解压”的状态。
param(
    [switch]$DryRun,
    [switch]$Yes,
    [switch]$AllNexforum
)

try { [Console]::OutputEncoding = [Text.Encoding]::UTF8; [Console]::InputEncoding = [Text.Encoding]::UTF8 } catch {}
$ErrorActionPreference = "Stop"
$Host.UI.RawUI.WindowTitle = "NexForum - 重置（危险操作）"

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$Root = Split-Path -Parent $ScriptDir
Set-Location $Root

function Find-Bin([string]$name) {
    foreach ($p in @((Join-Path $Root "bin\$name.exe"), (Join-Path $Root "bin\$name-windows-amd64.exe"), (Join-Path $Root "bin\$name"))) {
        if (Test-Path $p) { return $p }
    }
    return $null
}

function Get-ConfigDb {
    $f = Join-Path $Root "config\config.yaml"
    if (-not (Test-Path $f)) { return $null }
    $inDb = $false
    foreach ($line in Get-Content $f) {
        if ($line -match '^database:\s*$') { $inDb = $true; continue }
        if ($inDb -and $line -match '^\s+name:\s*"?([A-Za-z0-9_]+)"?') { return $Matches[1] }
        if ($inDb -and $line -match '^\S') { $inDb = $false }
    }
    return $null
}

$bin = Find-Bin "nexforum-server"
$dbadmin = Find-Bin "nexforum-dbadmin"
$configFile = Join-Path $Root "config\config.yaml"
$configDb = Get-ConfigDb

# ---- 收集要删除的数据库 ----
$dbTargets = @()
$dbOthers = @()
if ($configDb) {
    $dbTargets += $configDb
    if ($dbadmin) {
        try {
            $all = & $dbadmin list 2>$null
            foreach ($n in $all) {
                if ($n -match '^nexforum' -and $dbTargets -notcontains $n) {
                    if ($AllNexforum) { $dbTargets += $n } else { $dbOthers += $n }
                }
            }
        } catch { }
    }
}

# ---- 收集本地运行文件 ----
$paths = @(
    "config\config.yaml",
    "data\jwt.secret",
    "data\secret.key",
    "data\file.secret",
    "data\unsubscribe.secret",
    "data\sso-keys",
    "data\uploads",
    "data\plugin-inbox",
    "data\logs",
    "data\tokens",
    "data\cache",
    "data\run",
    "logs",
    "init.yaml"
)
$fileTargets = @()
foreach ($rel in $paths) {
    $p = Join-Path $Root $rel
    if (Test-Path $p) { $fileTargets += $rel }
}

# ---- 展示清单 ----
Write-Host ""
Write-Host "============================================================" -ForegroundColor Red
Write-Host "  !! 危险操作：将删除以下数据，且不可撤销 !!" -ForegroundColor Red
Write-Host "============================================================" -ForegroundColor Red
Write-Host ""
Write-Host "将删除的数据库：" -ForegroundColor Yellow
if ($dbTargets.Count -eq 0) {
    Write-Host "  （未发现可删除的数据库）" -ForegroundColor Gray
} else {
    foreach ($d in $dbTargets) { Write-Host "  - $d" -ForegroundColor White }
}
if ($dbOthers.Count -gt 0) {
    Write-Host ""
    Write-Host "其它 nexforum* 数据库（默认保留，加 -AllNexforum 才会删除）：" -ForegroundColor Gray
    foreach ($d in $dbOthers) { Write-Host "  · $d" -ForegroundColor DarkGray }
}
Write-Host ""
Write-Host "将删除的本地文件/目录：" -ForegroundColor Yellow
if ($fileTargets.Count -eq 0) {
    Write-Host "  （无）" -ForegroundColor Gray
} else {
    foreach ($f in $fileTargets) { Write-Host "  - $f" -ForegroundColor White }
}
Write-Host ""
Write-Host "将停止的服务：NexForum Server（如正在运行）" -ForegroundColor Yellow
Write-Host "保留：migrations/、config/default.yaml、bin/、data/ops、data/e2e" -ForegroundColor Gray
Write-Host ""

if ($dbTargets.Count -gt 0 -and -not $dbadmin) {
    Write-Host "[X] 未找到 bin\nexforum-dbadmin，无法删除数据库。" -ForegroundColor Red
    Write-Host "    请使用完整交付包（包含 dbadmin）。" -ForegroundColor Yellow
    Read-Host "按回车退出"
    exit 1
}

if ($DryRun) {
    Write-Host "[DryRun] 仅列出，不删除。" -ForegroundColor Gray
    exit 0
}

if (-not $Yes) {
    $ans = Read-Host "确认删除以上内容？输入 Y 继续，其它任意键取消"
    if ($ans -notmatch '^[Yy]$') {
        Write-Host "已取消，未做任何更改。" -ForegroundColor Green
        Read-Host "按回车退出"
        exit 0
    }
}

# ---- 停止服务 ----
Write-Host ""
Write-Host "[1/4] 停止服务..." -ForegroundColor Cyan
if ($bin) {
    try { & $bin stop 2>$null | Out-Null } catch { }
}
Get-Process -Name "nexforum-server*" -ErrorAction SilentlyContinue | ForEach-Object {
    Stop-Process -Id $_.Id -Force -ErrorAction SilentlyContinue
}
Start-Sleep -Seconds 2
Write-Host "  done" -ForegroundColor Green

# ---- 删除数据库 ----
Write-Host "[2/4] 删除数据库..." -ForegroundColor Cyan
if ($dbTargets.Count -gt 0) {
    & $dbadmin drop @dbTargets
    if ($LASTEXITCODE -ne 0) {
        Write-Host "  [X] 删除数据库失败，已中止（配置文件未删除）。" -ForegroundColor Red
        Read-Host "按回车退出"
        exit 1
    }
} else {
    Write-Host "  无数据库需要删除" -ForegroundColor Gray
}

# ---- 删除本地运行文件 ----
Write-Host "[3/4] 删除本地运行数据..." -ForegroundColor Cyan
foreach ($rel in $fileTargets) {
    $p = Join-Path $Root $rel
    if (Test-Path $p) {
        Remove-Item -LiteralPath $p -Recurse -Force -ErrorAction SilentlyContinue
        Write-Host "  已删除 $rel" -ForegroundColor Gray
    }
}

# ---- 完成 ----
Write-Host "[4/4] 完成" -ForegroundColor Green
Write-Host ""
Write-Host "已恢复到首次部署状态（缺少 config/config.yaml）。" -ForegroundColor Green
Write-Host "下一步：双击 scripts\initialize-nexforum.cmd 重新初始化。" -ForegroundColor Yellow
Write-Host ""
if (-not $Yes) {
    $next = Read-Host "现在运行初始化向导? (Y/N)"
    if ($next -match '^[Yy]') {
        & (Join-Path $ScriptDir "initialize-nexforum.ps1")
        exit 0
    }
    Read-Host "按回车退出"
}