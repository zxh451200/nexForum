#try { [Console]::OutputEncoding = [Text.Encoding]::UTF8; [Console]::InputEncoding = [Text.Encoding]::UTF8 } catch {}
 NexForum 停止服务（双击 stop-nexforum.cmd）
param([switch]$Quiet, [switch]$NoPause)
$ErrorActionPreference = "Stop"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$Root = Split-Path -Parent $ScriptDir
Set-Location $Root
function Find-Bin([string]$name) {
    foreach ($p in @((Join-Path $Root "bin\$name.exe"), (Join-Path $Root "bin\$name-windows-amd64.exe"), (Join-Path $Root "bin\$name"))) {
        if (Test-Path $p) { return $p }
    }
    return $null
}
$bin = Find-Bin "nexforum-server"
if (-not $bin) { Write-Host "[X] 未找到 bin\nexforum-server" -ForegroundColor Red; exit 1 }
Write-Host "[+] 正在停止 NexForum..." -ForegroundColor Cyan
& $bin stop
Get-Process -Name "nexforum-server*" -ErrorAction SilentlyContinue | ForEach-Object {
    Stop-Process -Id $_.Id -Force -ErrorAction SilentlyContinue
}
Write-Host "[OK] 已停止。" -ForegroundColor Green
if (-not $Quiet -and -not $NoPause) { Read-Host "按回车退出" }
