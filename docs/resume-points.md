# Online Judge Lite 简历表达

## 项目定位

Online Judge Lite 是一个 Go 实现的轻量级自动评测后端，覆盖题目管理、代码提交、Redis 异步任务、Docker 沙箱评测和失败提交解释接口。项目重点展示后端工程能力，而不是堆砌平台功能。

## 推荐简历写法

- 使用 Go + PostgreSQL + Redis/Asynq 构建轻量级 Online Judge，支持题目、测试点、提交和异步评测状态流转。
- 设计 Docker 沙箱执行器，通过禁用网络、限制 CPU/内存/PID、只读根文件系统和超时控制隔离用户代码。
- 抽象判题语言 registry 和 AI Explanation Provider，v1 支持 C++17 与 mock 失败解释，后续可接入 LLM 服务生成调试建议。
- 编写单元测试覆盖输出归一化、判题 verdict 映射、任务消费幂等和 HTTP 核心接口，提升评测链路稳定性。

## 对齐豆包后端实习 JD

- Go 背景：项目主语言为 Go，包含 HTTP API、数据库访问、任务队列、worker 和工程化配置。
- LLM 应用工程：AI 解释接口不侵入评测核心，通过 provider 抽象预留真实模型接入点。
- 稳定性建设：异步队列解耦提交和评测，ready check 覆盖 Postgres/Redis，worker 结果写回使用幂等事务。
- 快速迭代：MVP 范围收敛在核心评测闭环，避免竞赛、排行榜、评论等非核心平台功能分散重点。

