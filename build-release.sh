#!/bin/sh
# NexForum 生产构建：强制关闭前端 mock，构建嵌入 SPA 的单一二进制。
# 用法：VERSION=1.0.0 ./build-release.sh
# 交叉编译：GOOS=linux GOARCH=amd64 OUT=bin/nexforum-server-linux-amd64 ./build-release.sh
# 注意：框架自带 scripts/build.sh 未设置 VITE_MOCK=false（开发构建会启用 mock），
# 生产发布请使用本脚本（用户区，升级不覆盖）。
set -eu
# 使用修复了标准库漏洞的 Go 工具链（如未安装会自动下载）
export GOTOOLCHAIN=${GOTOOLCHAIN:-go1.27.3}
ROOT=$(cd "$(dirname "$0")" && pwd)
cd "$ROOT"

VERSION=${VERSION:-1.0.0}
echo "==> 前端依赖"
(cd web && npm ci --no-audit --no-fund)

echo "==> 前端构建（VITE_MOCK=false）"
(cd web && VITE_MOCK=false npm run build)

echo "==> 后端构建 $VERSION"
mkdir -p bin
go build -trimpath -tags embedweb \
  -ldflags "-s -w -X main.version=$VERSION" \
  -o bin/nexforum-server ./cmd/server

echo "完成: $ROOT/bin/nexforum-server (version $VERSION)"
echo "发布前检查："
echo "  1. 不要打包 config/config.yaml 与 data/（含本地凭据/上传文件）"
echo "  2. 生产环境设置 NEXADMIN_APP_ENV=production 与数据库/缓存配置"
echo "  3. 首次部署执行: ./bin/nexforum-server migrate"
echo "  4. 反向代理映射见 OPS_RUNBOOK.md 第 8 节"
