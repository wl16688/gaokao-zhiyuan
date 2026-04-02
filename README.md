# 高考志愿填报网站（MVP）

本仓库按 **Vue（Nuxt3）+ Go（Gin）+ MySQL** 进行初始化，目标是“内容 + 工具”快速上线，并支持录取数据的官方文件上传导入与追溯。

## 目录结构

```txt
gaokao-zhiyuan/
  apps/
    api/        Go 后端（REST API + 导入任务骨架）
    web/        Nuxt3 前端（词典/测评/志愿助手/查询的页面骨架）
  deployments/  本地/测试环境配置（docker-compose 等）
  docs/         需求与开发对齐文档
```

## 快速开始（本地）

> 说明：本仓库提供 docker-compose 示例，方便你在本机一键拉起 MySQL/Redis/Meilisearch/MinIO。

### 1) 准备环境
- Node.js 18+（推荐 20+）
- Go 1.20+（本地建议用较新版本）
- Docker（用于一键拉起依赖）

### 2) 启动依赖
```bash
cd deployments
docker compose up -d
```

### 3) 启动后端
```bash
cd apps/api
cp .env.example .env
go mod tidy
go run ./cmd/server
```

### 4) 启动前端
```bash
cd apps/web
npm i
npm run dev
```

## 相关文档
- `docs/高考志愿网站_开发对齐文档.md`

