# Online Judge Lite

Online Judge Lite 是一个 Go 后端项目，用来展示算法竞赛背景、Docker 沙箱、异步任务和自动评测能力。项目刻意收敛在后端核心闭环：题目、测试点、提交、Redis 队列、Worker 判题和失败解释接口。

## 技术栈

- Go + chi：HTTP API
- PostgreSQL + pgx：业务数据
- Redis + Asynq：异步评测任务
- Docker：隔离编译和运行用户代码
- golang-migrate：数据库迁移

## 架构

```mermaid
flowchart LR
  Client["Client / curl"] --> API["Go API"]
  API --> PG["PostgreSQL"]
  API --> Redis["Redis / Asynq"]
  Redis --> Worker["Judge Worker"]
  Worker --> Docker["Docker Sandbox"]
  Worker --> PG
  API --> AI["Mock AI Explanation Provider"]
```

## 本地启动

先安装 Docker Desktop，并确保命令行可以运行 `docker version`。

```powershell
$env:HTTP_ADDR=":18080"
make docker-runner
make dev-up
$env:AUTO_MIGRATE="true"
go run ./cmd/api
```

另开一个终端启动 worker：

```powershell
go run ./cmd/worker
```

如果当前终端刚安装完 Docker Desktop 还没刷新 PATH，可以先执行：

```powershell
$env:Path += ";C:\Program Files\Docker\Docker\resources\bin"
```

健康检查：

```powershell
Invoke-RestMethod http://localhost:18080/healthz
Invoke-RestMethod http://localhost:18080/readyz
```

注意：本项目本地 API 端口使用 `18080`，不是 `8080`。如果访问 `http://localhost:8080/healthz` 返回 `Embedthis-http` 的 404，说明命中的是本机其他服务。

## 桌面 GUI

项目提供一个传统 Qt 6 Widgets 桌面端，不使用 HTML、WebView、Electron 或 Wails。GUI 负责：

- 检查 Docker、构建 C++17 runner 镜像、启动/停止 Compose 服务。
- 调用现有 Go HTTP API 管理演示题目。
- 提交 C++17 代码、轮询评测结果、展示测试点明细。
- 对失败提交调用 mock AI explanation 接口。
- 汇总 Docker/API 操作日志，方便现场演示。

开发机已按本项目约定把 MSYS2 + Qt6 UCRT64 工具链放在 `D:\Tools\msys64`。构建 GUI：

```powershell
.\scripts\build-desktop.ps1
```

生成 Windows 发布目录：

```powershell
.\scripts\package-windows.ps1
```

发布产物位于 `dist\online-judge-lite-desktop`，包含 `oj-lite-desktop.exe`、Qt 运行库、Go 后端二进制和 Docker Compose 所需资源。解压后先确保 Docker Desktop 正常运行，再从 GUI 的 Environment 页依次执行 `Build Runner Image` 和 `Start Compose Stack`。

## 演示流程

创建 A+B 题目：

```powershell
$problem = .\examples\seed_ab.ps1
```

提交 AC 代码：

```powershell
$submission = .\examples\submit_ab_ac.ps1 $problem.id
Start-Sleep -Seconds 2
Invoke-RestMethod "http://localhost:18080/api/submissions/$($submission.id)"
```

对失败提交生成解释：

```powershell
Invoke-RestMethod -Method Post "http://localhost:18080/api/submissions/<submission-id>/explain"
```

## API

OpenAPI 文档在 [docs/openapi.yaml](docs/openapi.yaml)。

核心接口：

- `GET /healthz`
- `GET /readyz`
- `POST /api/admin/problems`
- `POST /api/admin/problems/{id}/cases`
- `GET /api/problems`
- `GET /api/problems/{id}`
- `POST /api/submissions`
- `GET /api/submissions/{id}`
- `POST /api/submissions/{id}/explain`

后台接口使用 `X-Admin-Token`，默认开发 token 是 `dev-admin-token`。

## Docker 沙箱策略

Worker 通过 Docker CLI 启动 runner 镜像，执行用户代码时使用：

- `--network none`
- `--cpus 1.0`
- `--memory` 和 `--memory-swap`
- `--pids-limit 64`
- `--read-only`
- `/tmp` tmpfs
- Go context 超时控制

v1 支持 `cpp17`，语言配置在 `internal/judge/language.go`，后续可以继续加 Go/Python。

本地开发推荐在宿主机直接启动 worker。Compose 中的 worker 使用 `JUDGE_DOCKER_VOLUMES_FROM=onlinejudgelite-worker` 和共享 `/runner` 卷，让 sibling runner 容器可以访问同一份临时源码目录。

## 测试

```powershell
go test ./...
```

测试覆盖：

- 输出比较的 CRLF 与末尾空白归一化
- TLE/MLE/RE/IE verdict 映射
- mock AI 失败解释
- HTTP 提交入队和后台鉴权
- Worker 消费任务、跳过已完成提交、写回评测结果

## 简历材料

项目亮点和岗位对齐写法见 [docs/resume-points.md](docs/resume-points.md)。
