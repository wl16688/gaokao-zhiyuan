.PHONY: help deps up down api web migrate

help:
	@echo "targets:"
	@echo "  make up        # 启动依赖（docker compose）"
	@echo "  make down      # 停止依赖"
	@echo "  make migrate   # 执行数据库迁移（需先启动 MySQL）"
	@echo "  make api       # 启动后端（Go）"
	@echo "  make web       # 启动前端（Nuxt）"

up:
	cd deployments && docker compose up -d

down:
	cd deployments && docker compose down

migrate:
	cd apps/api && cp -n .env.example .env || true
	cd apps/api && go run ./cmd/migrate -dir migrations -action up

api:
	cd apps/api && cp -n .env.example .env || true
	cd apps/api && go run ./cmd/server

web:
	cd apps/web && cp -n .env.example .env || true
	cd apps/web && npm run dev

