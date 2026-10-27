@echo off
chcp 65001 >/dev/null
cd /d "%~dp0.."
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0stop-nexforum.ps1" %*
if errorlevel 1 pause
