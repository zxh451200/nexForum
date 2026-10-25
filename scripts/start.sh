#!/bin/bash
# NexForum Quick Start Script
# Prerequisites: Go 1.25+, Node.js 20+, PostgreSQL/MariaDB

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

echo "🚀 Starting NexForum..."
echo ""

# Check prerequisites
command -v go >/dev/null 2>&1 || { echo "❌ Go is not installed. Please install Go 1.25+."; exit 1; }
command -v npm >/dev/null 2>&1 || { echo "❌ Node.js/npm is not installed."; exit 1; }

cd "$PROJECT_DIR"

# Initialize environment if .env doesn't exist
if [ ! -f ".env" ]; then
    echo "📝 Creating .env from example..."
    cp ".env.example" ".env"
    echo "⚠️  Please edit .env and update database credentials."
fi

# Install dependencies
echo "📦 Installing backend dependencies..."
go mod download || true

echo "📦 Installing frontend dependencies..."
cd web
npm ci --silent 2>/dev/null || npm install --silent
cd ..

# Run database migrations (first time)
echo "🗄️  Running database migrations..."
go run ./cmd/server migrate --status || {
    echo "⚠️  Migrations skipped or already executed."
}

# Start services
echo ""
echo "💻 Starting services (backend + frontend in background)..."

# Backend
echo "   → Backend: starting in background (port 8080)..."
go run ./cmd/server > logs/backend.log 2>&1 &
BACKEND_PID=$!

# Frontend
echo "   → Frontend: starting in background (port 5173, mock=false)..."
cd web && VITE_MOCK=false npm run dev > ../logs/frontend.log 2>&1 &
FRONTEND_PID=$!
cd ..

# Wait for services to start
echo "⏳ Waiting for services to be ready... (approx. 15 seconds)"
sleep 15

# Verify health checks
if curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:8080/healthz | grep -q "200"; then
    echo "✅ Backend: OK"
else
    echo "❌ Backend: Failed to start (check logs/backend.log)"
    exit 1
fi

# Note: frontend may take longer; check frontend.log if needed

echo ""
echo "========================================="
echo "🎉 NexForum started successfully!"
echo "========================================="
echo ""
echo "📍 Access URLs:"
echo "   • Backend API:  http://127.0.0.1:8080"
echo "   • Frontend UI:  http://localhost:5173"
echo "   • PgAdmin:     http://localhost:5050 (admin@nexforum.local / admin123)"
echo ""
echo "🔑 Default accounts:"
echo "   • Super Admin: admin / Admin123456"
echo "   • Editor:      bob / Bob123456"
echo ""
echo "📊 Logs:"
echo "   • Backend:  logs/backend.log"
echo "   • Frontend: logs/frontend.log"
echo ""
echo "To stop: kill $BACKEND_PID $FRONTEND_PID"
echo "========================================="

# Keep scripts running (Ctrl+C will terminate both processes)
wait $BACKEND_PID $FRONTEND_PID
