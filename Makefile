# NexForum 开发命令（只包含仓库中真实存在的命令）
# 后端: go run ./cmd/server；管理 CLI: go run ./cmd/nexadmin；前端: cd web && npm run <script>

.PHONY: help install backend web build test lint fmt check clean

help:
	@echo "NexForum commands:"
	@echo "  make install   - go mod download + cd web && npm install"
	@echo "  make backend   - run backend (go run ./cmd/server)"
	@echo "  make web       - run frontend dev server (vite)"
	@echo "  make build     - go build ./... && cd web && npm run build"
	@echo "  make test      - go test ./..."
	@echo "  make lint      - go vet ./... && cd web && npm run lint"
	@echo "  make fmt       - gofmt -w . (Go only)"
	@echo "  make check     - build + test + lint (提交前跑这个)"
	@echo ""
	@echo "数据库/缓存（开发依赖）:"
	@echo "  docker compose -f deploy/docker-compose.dev.yml up -d"
	@echo "  业务迁移文件在 migrations/business/{postgres,mysql,mariadb}/，由框架迁移机制执行。"
	@echo "  （不要手工执行未列在 AGENTS.md 里的子命令）"

install:
	go mod download
	cd web && npm install

backend:
	go run ./cmd/server

web:
	cd web && npm run dev

build:
	go build ./...
	cd web && npm run build

test:
	go test ./...

lint:
	go vet ./...
	cd web && npm run lint

fmt:
	gofmt -w -s .

check: build test lint

clean:
	rm -rf bin dist
