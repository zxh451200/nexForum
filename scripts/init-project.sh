#!/bin/bash
# NexForum 初始化：只做确定存在的事（装依赖、复制 env），不猜测框架子命令
set -e
cd "$(dirname "$0")/.."

if [ ! -f .env ]; then
  cp .env.example .env
  echo "已生成 .env（请按需修改数据库连接）"
fi

echo "安装 Go 依赖..."
go mod download

echo "安装前端依赖..."
(cd web && npm install)

echo ""
echo "完成。下一步："
echo "  1) 启动数据库/缓存: docker compose -f deploy/docker-compose.dev.yml up -d"
echo "  2) 启动后端:        make backend"
echo "  3) 启动前端:        make web"
echo "  4) 提交前检查:      make check"
