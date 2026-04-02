# Web（Nuxt / Vue）

本前端用于展示高校词典/专业库/文章内容，并与 Go API 进行联调。

## 1) 配置

复制环境变量（可选）：

```bash
cp .env.example .env

# pnpm
默认 API 地址：`http://localhost:8080`（对应 `NUXT_PUBLIC_API_BASE`）。

## 体验入口（页面）
- `/universities` 高校
- `/majors` 专业
- `/articles` 词典内容
- `/assessments` 测评
- `/admissions` 录取查询
- `/plans` 志愿助手
- `/admin` 简易后台（上传导入、创建内容、创建测评模板等）

## 2) 安装依赖

```bash
npm install
```

## 3) 启动开发服务（http://localhost:3000）
yarn install

bun install

# pnpm
## 4) 构建
yarn dev

bun run dev
