# API（Go / Gin）

## 1) 配置

```bash
cp .env.example .env
```

默认会连接：
- MySQL：`127.0.0.1:3316`（示例：用户 `nobody`；密码请在 `.env` 里自行填写）
- 管理端 token：`ADMIN_TOKEN=devtoken`（请求头 `X-Admin-Token`）

## 2) 运行数据库迁移

在启动 API 前先迁移一次：

```bash
go run ./cmd/migrate -dir migrations -action up
```

## 2.1) 数据抓取（骨架）

1) 先通过后台接口登记 seed（入口页 URL）：

- `POST /api/admin/seeds`（JSON：`seedUrl` 必填，`provinceId/year/notes` 可选）

2) 运行抓取命令（会从 seed 页面发现 PDF/XLSX/CSV 链接，下载并登记 source_file）：

```bash
go run ./cmd/scrape -maxLinks 50
```

可选：对 CSV/XLSX 自动导入录取数据：

```bash
go run ./cmd/scrape -autoImport -maxLinks 50
```

## 3) 启动服务

```bash
go run ./cmd/server
```

健康检查：
- `GET http://localhost:8080/healthz`

## 4) 接口示例

### 4.1 公共查询
- `GET /api/provinces`
- `GET /api/universities?keyword=&page=1&pageSize=20`
- `GET /api/universities/:id`
- `GET /api/universities/:id/admissions?provinceId=&years=2022,2023,2024`
- `GET /api/majors?keyword=&page=1&pageSize=20`
- `GET /api/majors/:id`
- `GET /api/majors/:id/admissions?provinceId=&years=2022,2023,2024`
- `GET /api/articles?status=published&type=&keyword=`
- `GET /api/articles/:id`
- `GET /api/admissions/query?provinceId=&year=&batchCode=&subjectType=&universityId=&majorId=&page=&pageSize=`

### 4.1.1 志愿助手（MVP）
- `POST /api/plans`（创建方案）
- `GET /api/plans/:id`（方案+条目）
- `POST /api/plans/:id/generate`（基于最新年份 min_rank 生成冲稳保清单）

### 4.1.2 测评（MVP）
- `GET /api/assessments/templates`
- `GET /api/assessments/templates/:id`（返回 schemaJson）
- `POST /api/assessments/submit`（提交答案→返回维度分数与方向推荐，同时写入 assessment_result）

### 4.2 后台（MVP token）
> 请求头：`X-Admin-Token: devtoken`

- `POST /api/admin/universities`
- `GET /api/admin/universities?keyword=&page=&pageSize=`
- `PUT /api/admin/universities/:id`
- `DELETE /api/admin/universities/:id`

- `POST /api/admin/majors`
- `GET /api/admin/majors?keyword=&page=&pageSize=`
- `PUT /api/admin/majors/:id`
- `DELETE /api/admin/majors/:id`

- `POST /api/admin/articles`
- `GET /api/admin/articles?status=all&page=&pageSize=`
- `GET /api/admin/articles/:id`
- `PUT /api/admin/articles/:id`
- `POST /api/admin/articles/:id/submit-review`
- `POST /api/admin/articles/:id/publish`
- `DELETE /api/admin/articles/:id`
- `DELETE /api/admin/articles/:id`

### 4.3 导入骨架
> MVP 提供“文件/URL登记 + 任务占位 + 运行导入（CSV/XLSX）”。后续可升级为异步队列解析/入库。

- `POST /api/admin/source-files/upload`（multipart form-data，字段见 handler 注释）
- `POST /api/admin/source-files/register`（JSON：sourceUrl/fileType 等）
- `POST /api/admin/import-jobs`（JSON：sourceFileId）
- `GET /api/admin/import-jobs/:id`
- `POST /api/admin/import-jobs/:id/run`（运行导入：支持 CSV / XLSX）

### 4.4 别名映射（导入纠错）
> 请求头：`X-Admin-Token: devtoken`

- `GET /api/admin/aliases/universities`
- `POST /api/admin/aliases/universities`（aliasName/universityId）
- `DELETE /api/admin/aliases/universities/:id`

- `GET /api/admin/aliases/majors`
- `POST /api/admin/aliases/majors`（aliasName/majorId）
- `DELETE /api/admin/aliases/majors/:id`

### 4.5 测评模板（后台）
> 请求头：`X-Admin-Token: devtoken`

- `GET /api/admin/assessments/templates?page=&pageSize=&keyword=`
- `GET /api/admin/assessments/templates/:id`
- `POST /api/admin/assessments/templates`
- `PUT /api/admin/assessments/templates/:id`
- `DELETE /api/admin/assessments/templates/:id`

#### 4.3.1 CSV 模板
仓库内提供模板（统一列名）：
- `docs/admission_import_template.csv`

#### 4.3.2 curl 联调示例（上传CSV -> 建任务 -> 运行）
> 注意：这里假设你本机已经启动了 MySQL 并执行过迁移；并启动了 API（8080）。

1) 上传文件（得到 source_file.id）
```bash
curl -sS -X POST 'http://localhost:8080/api/admin/source-files/upload' \
  -H 'X-Admin-Token: devtoken' \
  -F 'file=@../../docs/admission_import_template.csv' \
  -F 'fileType=csv' | jq
```

2) 创建导入任务（得到 import_job.id）
```bash
curl -sS -X POST 'http://localhost:8080/api/admin/import-jobs' \
  -H 'Content-Type: application/json' \
  -H 'X-Admin-Token: devtoken' \
  -d '{"sourceFileId": 1}' | jq
```

3) 运行导入任务
```bash
curl -sS -X POST 'http://localhost:8080/api/admin/import-jobs/1/run' \
  -H 'X-Admin-Token: devtoken' | jq
```

4) 查询录取数据（示例：省份ID=1）
```bash
curl -sS 'http://localhost:8080/api/admissions/query?provinceId=1&page=1&pageSize=20' | jq
```
