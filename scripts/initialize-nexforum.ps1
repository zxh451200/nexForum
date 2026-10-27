# NexForum 首次初始化（双击 initialize-nexforum.cmd）
# 引导填写数据库/管理员，生成配置并执行迁移、种子与管理员创建。
param(
    [switch]$Yes,
    [string]$InitFile,
    [switch]$Force
)

try { [Console]::OutputEncoding = [Text.Encoding]::UTF8; [Console]::InputEncoding = [Text.Encoding]::UTF8 } catch {}
$ErrorActionPreference = "Stop"
$Host.UI.RawUI.WindowTitle = "NexForum - 初始化向导"

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$Root = Split-Path -Parent $ScriptDir
Set-Location $Root

function Find-Bin([string]$name) {
    foreach ($p in @((Join-Path $Root "bin\$name.exe"), (Join-Path $Root "bin\$name-windows-amd64.exe"), (Join-Path $Root "bin\$name"))) {
        if (Test-Path $p) { return $p }
    }
    return $null
}

function Y([string]$s) {
    if ($null -eq $s) { return "''" }
    return "'" + $s.Replace("'", "''") + "'"
}

function Read-Required([string]$prompt, [string]$default) {
    while ($true) {
        $v = Read-Host "$prompt$(if ($default) { " [$default]" })"
        if ([string]::IsNullOrWhiteSpace($v)) { $v = $default }
        if (-not [string]::IsNullOrWhiteSpace($v)) { return $v.Trim() }
        Write-Host "  不能为空" -ForegroundColor Yellow
    }
}

function Read-Password([string]$prompt) {
    while ($true) {
        $sec = Read-Host $prompt -AsSecureString
        $ptr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($sec)
        try { $pw = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($ptr) }
        finally { [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($ptr) }
        $classes = 0
        if ($pw -cmatch '[a-z]') { $classes++ }
        if ($pw -cmatch '[A-Z]') { $classes++ }
        if ($pw -match '\d') { $classes++ }
        if ($pw -match '[^A-Za-z0-9]') { $classes++ }
        if ($pw.Length -ge 8 -and $classes -ge 3) { return $pw }
        Write-Host "  密码至少 8 位，且包含大写/小写/数字/符号中的至少 3 类。" -ForegroundColor Yellow
    }
}

$bin = Find-Bin "nexforum-server"
if (-not $bin) {
    Write-Host "[X] 未找到 bin\nexforum-server(.exe)" -ForegroundColor Red
    Read-Host "按回车退出"
    exit 1
}

$configFile = Join-Path $Root "config\config.yaml"
if ((Test-Path $configFile) -and -not $Force) {
    Write-Host "[!] config/config.yaml 已存在。" -ForegroundColor Yellow
    Write-Host "    如需重新初始化，请先运行 scripts\reset-nexforum.cmd。" -ForegroundColor Yellow
    Read-Host "按回车退出"
    exit 0
}

Write-Host "============================================" -ForegroundColor Cyan
Write-Host " NexForum 初始化向导" -ForegroundColor Green
Write-Host "============================================" -ForegroundColor Cyan

if (-not $InitFile) {
    if ($Yes) {
        Write-Host "[X] -Yes 模式必须提供 -InitFile（无交互参数文件）。" -ForegroundColor Red
        exit 1
    }

    $dbType = Read-Required "数据库类型 postgres/mysql/mariadb" "postgres"
    $dbHost = Read-Required "数据库主机" "127.0.0.1"
    $defaultPort = if ($dbType -match '^(postgres|postgresql)$') { "5432" } else { "3306" }
    $dbPort = Read-Required "数据库端口" $defaultPort
    $dbName = Read-Required "数据库名" "nexforum"
    $dbUser = Read-Required "数据库用户名" "postgres"
    $dbPass = Read-Password "数据库密码"

    $cacheType = Read-Required "缓存驱动 memory/valkey" "memory"
    $cacheAddr = ""
    $cachePass = ""
    if ($cacheType -eq "valkey" -or $cacheType -eq "redis") {
        $cacheType = "valkey"
        $cacheAddr = Read-Required "缓存地址 host:port" "127.0.0.1:6379"
        $cachePass = Read-Host "缓存密码（无则回车）"
    }

    Write-Host ""
    $adminUser = Read-Required "管理员用户名" "admin"
    $adminPass = Read-Password "管理员密码"
    $siteName = Read-Required "站点名称" "NexForum"
    $lang = Read-Required "界面语言 zh-CN/en-US/ja-JP/ar-SA" "zh-CN"
    $tz = Read-Required "默认时区" "Asia/Shanghai"

    $temp = Join-Path $Root "init.yaml"
    $yaml = @"
db:
  type: $(Y $dbType)
  host: $(Y $dbHost)
  port: $dbPort
  username: $(Y $dbUser)
  password: $(Y $dbPass)
  database: $(Y $dbName)
  autoCreate: true
cache:
  type: $(Y $cacheType)
  addr: $(Y $cacheAddr)
  password: $(Y $cachePass)
admin:
  username: $(Y $adminUser)
  password: $(Y $adminPass)
  siteName: $(Y $siteName)
  language: $(Y $lang)
  timezone: $(Y $tz)
"@
    Set-Content -Path $temp -Value $yaml -Encoding UTF8
    $InitFile = $temp
    $generated = $true
} else {
    $InitFile = (Resolve-Path $InitFile).Path
    $generated = $false
    Write-Host "[+] 使用参数文件：$InitFile" -ForegroundColor Cyan
}

Write-Host ""
Write-Host "[+] 正在执行初始化（迁移 / 种子 / 管理员）..." -ForegroundColor Cyan
& $bin init --config $InitFile
if ($LASTEXITCODE -ne 0) {
    Write-Host ""
    Write-Host "[X] 初始化失败，请根据上面的错误检查数据库连接与参数。" -ForegroundColor Red
    Write-Host "    参数文件保留在：$InitFile" -ForegroundColor Yellow
    Read-Host "按回车退出"
    exit 1
}
if ($generated) { Remove-Item -Force $InitFile -ErrorAction SilentlyContinue }

Write-Host ""
Write-Host "[OK] 初始化完成。配置文件：config/config.yaml" -ForegroundColor Green
Write-Host ""
if (-not $Yes) {
    $next = Read-Host "现在启动服务? (Y/N)"
    if ($next -match '^[Yy]') {
        & (Join-Path $ScriptDir "start-nexforum.ps1")
        exit 0
    }
    Read-Host "按回车退出（之后可双击 start-nexforum.cmd 启动）"
}