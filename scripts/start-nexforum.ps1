# NexForum 一键启动（双击 start-nexforum.cmd）
param(
    [switch]$DryRun,
    [switch]$NoBrowser,
    [switch]$NoPause
)

$ErrorActionPreference = "Stop"
$Host.UI.RawUI.WindowTitle = "NexForum - 启动"
try { [Console]::OutputEncoding = [Text.Encoding]::UTF8; [Console]::InputEncoding = [Text.Encoding]::UTF8 } catch {}

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$Root = Split-Path -Parent $ScriptDir
Set-Location $Root

function Find-Bin([string]$name) {
    foreach ($p in @("$Root/bin/$name.exe", "$Root/bin/$name-windows-amd64.exe", "$Root/bin/$name")) {
        if (Test-Path $p) { return $p }
    }
    return $null
}

function Get-Port {
    foreach ($file in @("$Root/config/config.yaml", "$Root/config/default.yaml")) {
        if (-not (Test-Path $file)) { continue }
        $inServer = $false
        foreach ($line in Get-Content $file) {
            if ($line -match '^server:\s*$') { $inServer = $true; continue }
            if ($inServer -and $line -match '^\s+port:\s*(\d+)') { return [int]$Matches[1] }
            if ($inServer -and $line -match '^\S') { $inServer = $false }
        }
    }
    return 8080
}

$bin = Find-Bin "nexforum-server"
if (-not $bin) {
    Write-Host "[X] 未找到 bin/nexforum-server(.exe)" -ForegroundColor Red
    Write-Host "    请先运行 build-release 或从交付包解压。" -ForegroundColor Yellow
    if (-not $NoPause) { Read-Host "按回车退出" }
    exit 1
}

$port = Get-Port
$config = "$Root/config/config.yaml"

Write-Host "============================================" -ForegroundColor Cyan
Write-Host " NexForum 启动器" -ForegroundColor Green
Write-Host "============================================" -ForegroundColor Cyan
Write-Host " 程序 : $bin"
Write-Host " 端口 : $port"
Write-Host " 配置 : $(if (Test-Path $config) { $config } else { '未初始化（缺少 config/config.yaml）' })"
Write-Host ""

if (-not (Test-Path $config)) {
    Write-Host "[!] 检测到尚未初始化（缺少 config/config.yaml）。" -ForegroundColor Yellow
    $ans = if ($DryRun) { "N" } else { Read-Host "是否现在运行初始化向导? (Y/N)" }
    if ($ans -match '^[Yy]') {
        & (Join-Path $ScriptDir "initialize-nexforum.ps1")
    } else {
        Write-Host "请先运行 scripts/initialize-nexforum.cmd 完成初始化。" -ForegroundColor Yellow
        if (-not $NoPause) { Read-Host "按回车退出" }
    }
    exit 0
}

if ($DryRun) {
    Write-Host "[DryRun] 仅检查，不启动。" -ForegroundColor Gray
    & $bin status
    exit 0
}

# 已运行判定：只看本目录 pid 文件；端口被别的程序占用则明确报错
$pidFile = "$Root/data/run/nexadmin.pid"
$managedPid = $null
if (Test-Path $pidFile) {
    try { $managedPid = (Get-Content $pidFile -Raw | ConvertFrom-Json).pid } catch { }
}
$running = $false
if ($managedPid) {
    $running = $null -ne (Get-Process -Id $managedPid -ErrorAction SilentlyContinue)
}
$portBusy = Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue
if ($portBusy -and -not $running) {
    Write-Host "[X] 端口 $port 已被其它进程占用，且不是本目录启动的 NexForum。" -ForegroundColor Red
    Write-Host "    请修改 config/config.yaml 的 server.port，或停止占用进程后重试。" -ForegroundColor Yellow
    if (-not $NoPause) { Read-Host "按回车退出" }
    exit 1
}

if (-not $running) {
    Write-Host "[+] 正在后台启动..." -ForegroundColor Cyan
    & $bin start
    if ($LASTEXITCODE -ne 0) {
        Write-Host "[X] 启动失败，请查看控制台输出或日志。" -ForegroundColor Red
        if (-not $NoPause) { Read-Host "按回车退出" }
        exit 1
    }
}

Write-Host "[+] 等待服务就绪..." -ForegroundColor Cyan
$ok = $false
for ($i = 0; $i -lt 120; $i++) {
    if (Test-Path $pidFile) {
        try {
            $resp = Invoke-WebRequest -Uri "http://127.0.0.1:$port/healthz" -UseBasicParsing -TimeoutSec 2
            if ($resp.StatusCode -eq 200) { $ok = $true; break }
        } catch { }
    }
    Start-Sleep -Milliseconds 500
}
if ($ok) {
    Write-Host "[OK] 服务已就绪： http://127.0.0.1:$port/" -ForegroundColor Green
    Write-Host "     后台管理：     http://127.0.0.1:$port/dashboard" -ForegroundColor Green
    if (-not $NoBrowser) { Start-Process "http://127.0.0.1:$port/" }
} else {
    Write-Host "[!] 60 秒内未检测到服务就绪，请查看 data/logs 或运行 status。" -ForegroundColor Yellow
}
Write-Host ""
Write-Host "停止服务请双击 scripts/stop-nexforum.cmd" -ForegroundColor Gray
if (-not $NoPause) { Read-Host "按回车关闭本窗口（服务继续在后台运行）" }