# AGENTS.md

本文件用于指导后续 Agent 在本仓库内分析、修改、验证代码。请先阅读当前文件，再结合实际代码和 `git status` 判断操作范围。

## 项目概览

- 本项目是 `cz-ip-service`，基于 Go + Gin 的纯真 IP 数据库查询服务。
- 入口文件是 `main.go`，启动时会初始化日志、`SearchService`、Gin 路由、Metrics、可选 Redis 缓存以及可选数据库定时更新任务。
- 核心查询逻辑在 `src/service/search_service.go`，数据库读取实现主要在 `src/czdb/`，HTTP API 在 `src/api/`。
- 页面模板和静态资源由 `templates/`、`static/` 提供，Docker 镜像运行时需要一起复制。
- `cz_db/` 是本地数据库运行目录，已在 `.gitignore` 中忽略，不要提交数据库文件。

## 目录约定

- `main.go`：应用启动、路由注册、优雅停机、定时任务上下文管理。
- `src/api/`：HTTP 控制器。当前包含首页、JSON、MessagePack、Metrics 接口。
- `src/service/`：业务服务。`SearchService` 管理数据库下载、加载、查询、Redis 缓存和连接关闭。
- `src/czdb/`：纯真数据库解析和查询实现。
- `src/metrics/`：请求量、响应耗时、IP 查询量、缓存命中等指标统计及 Redis 持久化。
- `src/task/`：定时任务，目前用于数据库更新检查。
- `src/utils/`：日志、HTTP 下载、文件操作、IP 校验等工具。
- `src/vo/`：配置、请求、响应和版本结构体。
- `src/constant/`：数据库类型、查询类型、纯真 API 地址和并发上限等常量。

## 配置与运行

- Go 版本按 `go.mod` 使用 `go 1.25`，当前 toolchain 为 `go1.25.11`。
- 依赖安装和整理：
  ```powershell
  go mod tidy
  ```
- 本地构建：
  ```powershell
  go build -o main.exe main.go
  ```
- 本地启动通常需要纯真社区库密钥：
  ```powershell
  $env:secretKey="your-secret-key"
  $env:fileKey="your-file-key"
  $env:HOST="0.0.0.0"
  $env:PORT="80"
  go run main.go
  ```
- 重要环境变量来自 `src/vo/config.go`：
  - `secretKey`、`fileKey`：纯真数据库解密和下载相关密钥。
  - `dbPath`、`v4File`、`v6File`：数据库目录和文件名，默认 `./cz_db`、`cz88_public_v4.czdb`、`cz88_public_v6.czdb`。
  - `HOST`、`PORT`、`GIN_MODE`、`TRUSTED_PROXIES`：服务监听、Gin 模式和反向代理可信列表。
  - `REDIS_ENABLED`、`REDIS_ADDR`、`REDIS_PASSWORD`、`REDIS_DB`、`REDIS_CACHE_TIME`：Redis 查询缓存。
  - `METRICS_REDIS_ENABLED`、`METRICS_SAVE_INTERVAL`、`METRICS_API_KEY`、`METRICS_EXPOSE_TOP_IPS`：Metrics 持久化、接口鉴权和 IP 明细暴露控制。
  - `DB_UPDATE_ENABLED`、`DB_UPDATE_INTERVAL`：数据库定时更新。
- 不要把真实 `secretKey`、`fileKey`、Redis 密码、Metrics API Key 写入代码、README、测试或提交记录。

## API 行为

- 首页：`GET /`，渲染 `templates/index.html`，默认查询客户端 IP。
- JSON：
  - `GET /json?ip=1.1.1.1`
  - `POST /json/batch`，请求体绑定到 `vo.Reqs`，批量上限当前为 100。
- MessagePack：
  - `GET /msgpack?ip=1.1.1.1`
  - `POST /msgpack/batch`
- Metrics：
  - `GET /metrics`
  - `GET /metrics/save`
  - 配置 `METRICS_API_KEY` 后，需要请求头 `X-API-Key` 或查询参数 `key`。
- 修改查询返回结构时，同时检查 JSON、MessagePack、首页模板和缓存序列化是否需要同步调整。

## 开发注意事项

- 保持 JSON 与 MessagePack 控制器行为一致；新增校验、错误语义、批量逻辑时要同步两边。
- `SearchService` 使用读写锁保护数据库 searcher 的加载、卸载和查询访问；涉及数据库热更新或并发查询时不要绕过锁。
- Redis 查询缓存只在 `REDIS_ENABLED=true` 时启用，初始化失败会导致服务启动失败；Metrics Redis 持久化可通过 `METRICS_REDIS_ENABLED=true` 单独启用。
- 数据库更新流程会按远端版本创建目录，先下载/解压到临时目录，确认 v4/v6 文件完整后再加载并切换 searcher，最后清理历史目录；改动前先确认失败时不会留下不可用状态。
- 批量查询使用 `constant.MaxConcurrent` 控制并发；调整并发或批量上限时要考虑数据库查询耗时、内存占用和接口超时。
- `CheckUpdate`、`GetCZLatestVersion` 依赖纯真外部接口，修改 URL 或参数时要保留 `fileKey` 作为 `key` 查询参数的语义。
- `/metrics` 默认不暴露查询过的 IP 明细，只返回统计数量；公网部署时建议配置 `METRICS_API_KEY`。
- Docker 镜像需要包含 `main`、`static/`、`templates/`；如果引入新的运行时资源，记得同步 Dockerfile。

## 测试与验证

- 代码格式化：
  ```powershell
  gofmt -w main.go src
  ```
- 编译验证：
  ```powershell
  go build ./...
  ```
- 全量测试：
  ```powershell
  go test ./...
  ```
- 注意：当前部分测试依赖本机数据库路径、纯真密钥、外部下载接口或 `cz_db` 数据文件；如果测试失败，先区分是代码问题还是本地数据/密钥/网络环境问题。
- 只改文档时，可至少执行：
  ```powershell
  git diff --check
  ```

## Git 与提交

- 修改前先看：
  ```powershell
  git status --short
  ```
- 不要回滚或覆盖用户已有未提交改动。
- 只提交与当前任务相关的文件；`cz_db/`、构建产物、IDE 文件和密钥配置不要入库。
- 如果用户要求提交代码，默认使用中文提交信息，并在提交前说明实际验证结果。
- 提交需按最小颗粒度拆分；不同功能、不同修复、文档变更和纯格式化调整应拆成不同提交，避免把无关改动混在同一个提交里。
