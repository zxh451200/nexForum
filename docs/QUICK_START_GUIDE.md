# Quick Start Guide

## 快速开始（推荐：一行命令）

```bash
cd D:/home/work/data/xxx/nexForum
.\scripts\start.bat
```

等待约 15 秒后访问：
- **前端**: http://localhost:5173
- **后台**: http://localhost:5050 (PgAdmin)

默认账号：
- 超级管理员：`admin` / `Admin123456`

---

## 手动启动（有 Docker 环境）

```bash
docker-compose -f deploy/docker-compose.dev.yml up -d
# 等待 15 秒后访问 http://localhost:5173
```

或者本地安装模式：

```bash
# 准备依赖
cp .env.example .env
# 编辑 .env 填入数据库凭据

# 运行迁移
go run ./cmd/server migrate

# 启动后端（新终端）
go run ./cmd/server

# 启动前端（另一终端）
cd web
npm install
npm run dev
# 访问 http://localhost:5173
```

---

## 常见故障排查

### Q1: 前端空白或报错
**检查**：控制台是否有 React 错误  
**解决**：确保 App.tsx 包含 QueryClientProvider + Toaster；清理浏览器缓存

### Q2: 后端无法连接数据库
**检查**：`.env` 中 `DATABASE_URL` 是否正确；PostgreSQL 是否启动  
**解决**：确认 `postgres` 服务正在运行；尝试 `psql -U postgres -h 127.0.0.1`

### Q3: 前端加载失败
**检查**：Vite 日志 `logs/frontend.log`  
**解决**：确认端口 5173 未被占用；清理 node_modules 重试

### Q4: 登录页白屏
**检查**：控制台错误堆栈  
**解决**：通常是 QueryClientProvider 缺失或 API 路径错误；确认 `api.baseURL` 配置正确

---

## 常用命令

| 命令 | 说明 |
|---|---|
| `go run ./cmd/server` | 启动后端（开发模式） |
| `go build ./...` | 构建二进制文件 |
| `go test ./...` | 运行单元测试 |
| `npm run dev` | 启动前端（带热更新） |
| `npm run build` | 生产构建 (~3m) |
| `npm run lint` | ESLint 检查 |
| `go run ./cmd/server migrate` | 运行数据库迁移 |
| `docker-compose ps` | 查看容器状态 |

---

## 常见问题

### A1: 内嵌浏览器无法渲染某些页面？
**原因**: 内嵌视口为 0x0（隐藏），evaluate/click 操作会超时  
**解决**: 使用外部浏览器（Chrome/Firefox）打开 http://localhost:5173；或用 Playwright 自动测试

### A2: Org/Analytics 页面加载不出来？
**原因**: 可能是 API 未返回数据（无权限/未登录）  
**解决**: 先用 admin 账号登录；若仍不行，检查 `web/src/pages/org/api.ts` 与 `analytics/api.ts` 的请求路径

### A3: 偏好设置保存失败？
**原因**: POST `/api/v1/preference` 接口被 mock 拦截或 CORS 问题  
**解决**: 确认 `VITE_MOCK=false`；或暂时用 API 工具测试真实接口

---

## 下一步

- 阅读 [`FINAL_ACCEPTANCE_REPORT.md`](../../FALL_ACCEPTANCE_REPORT.md) 获取完整验收记录
- 查看 [`NEXFORUM_FINAL_DELIVERABLES.md`](../NEXFORUM_FINAL_DELIVERABLES.md) 了解交付清单
- 需要帮助？查看 [`GAP_ANALYSIS.md`](../../GAP_ANALYSIS.md) 中的已知限制

---

*最后更新*: 2026-10-20
