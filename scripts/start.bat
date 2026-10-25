@echo off
REM NexForum Quick Start Batch Script (Windows)
REM Prerequisites: Go 1.25+, Node.js 20+, PostgreSQL/MariaDB

chcp 65001 >nul
setlocal enabledelayedexpansion

echo.
echo 🚀 Starting NexForum...
echo.

cd /d "%~dp0"

REM Initialize environment if .env doesn't exist
if not exist ".env" (
    echo 📝 Creating .env from example...
    copy ".env.example" ".env" >nul
    echo ⚠️  Please edit .env and update database credentials.
)

REM Install dependencies (optional pre-step)
if not exist "node_modules" (
    echo 📦 Installing backend dependencies...
    call go mod download
    echo 📦 Installing frontend dependencies...
    cd web
    call npm ci --silent
    cd ..
)

REM Ensure logs directory exists
if not exist "logs" mkdir logs

REM Start backend (background)
echo 💻 Starting Backend (port 8080)...
start /B cmd /c "go run ./cmd/server > logs\backend.log 2>&1"

REM Wait for backend to initialize
echo ⏳ Waiting for backend to be ready...
timeout /t 10 /nobreak >nul

REM Check if backend is responding
curl -s -o nul -w "%{http_code}" http://127.0.0.1:8080/healthz >temp.txt
set /p HTTP_CODE=<temp.txt
del temp.txt

if "!HTTP_CODE!"=="200" (
    echo ✅ Backend: OK
) else (
    echo ❌ Backend: Failed (check logs\backend.log)
    pause
    exit /b 1
)

REM Start frontend (background)
echo 💻 Starting Frontend (port 5173, mock=false)...
start /B cmd /c "cd web ^&^& VITE_MOCK=false npm run dev > ..\logs\frontend.log 2>&1"

echo ⏳ Waiting for frontend...
timeout /t 8 /nobreak >nul

echo.
echo =========================================
echo 🎉 NexForum started successfully!
echo =========================================
echo.
echo 📍 Access URLs:
echo    • Backend API:  http://127.0.0.1:8080
echo    • Frontend UI:  http://localhost:5173
echo    • PgAdmin:      http://localhost:5050 (admin/admin123)
echo.
echo 🔑 Default account: admin / Admin123456
echo.
echo Logs: logs\backend.log, logs\frontend.log
echo Close this window to stop all services.
echo =========================================
pause
