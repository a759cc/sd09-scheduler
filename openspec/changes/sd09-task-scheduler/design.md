# Design: SD-09 任务调度系统

## 架构概览

本项目采用本机命令行架构。用户通过 PowerShell 运行 CLI 命令，系统读取 JSON 任务配置，调度器按固定间隔判断任务是否到期，到期后调用命令执行模块运行本机命令，并把执行结果追加写入历史文件。

```text
用户命令
  |
  v
main.go CLI
  |
  +--> task: 任务结构与配置校验
  |
  +--> schedule: @every 调度规则解析
  |
  +--> scheduler: 调度循环与失败重试
  |       |
  |       +--> executor: 执行本机命令
  |       |
  |       +--> store: 保存执行历史
  |
  +--> store: 读取任务配置、查询执行历史
```

系统第一版只做纯软件运行，不依赖数据库、Web 服务或额外硬件。演示时通过 `.\scripts\demo.ps1` 自动准备 `.run` 目录，避免污染正式的 `tasks.json`。

## 模块划分

### Module 1: CLI 入口

- 职责: 解析用户命令，分发到运行调度器、查看任务列表、维护任务配置、查看执行历史等操作。
- 接口: `main.go` 中的 `run`、`list`、`add`、`delete`、`enable`、`disable`、`history` 子命令。

### Module 2: 任务模型

- 职责: 定义任务数据结构、状态常量和配置校验逻辑。
- 接口: `task.Task`、`task.Validate`。

### Module 3: 调度规则

- 职责: 解析 `@every 5s`、`@every 1m` 等固定间隔规则，并计算下一次执行时间。
- 接口: `schedule.ParseEvery`、`schedule.NextRunAt`。

### Module 4: 命令执行

- 职责: 在本机运行任务命令，采集 stdout、stderr、exit code，并区分成功和失败。
- 接口: `executor.Run`、`executor.Result`。

### Module 5: 数据存储

- 职责: 从 JSON 文件读取任务配置，新增、删除、启用、禁用任务，追加保存执行历史，并在文件不存在时提供空列表。
- 接口: `store.LoadTasks`、`store.SaveTasks`、`store.AddTask`、`store.DeleteTask`、`store.SetTaskEnabled`、`store.LoadHistory`、`store.AppendHistory`。

### Module 6: 调度器

- 职责: 周期性检查任务是否到期，触发命令执行，处理失败重试，更新下一次执行时间，写入执行历史。
- 接口: `scheduler.Run`。

### Module 7: 脚本与演示

- 职责: 提供一键测试、一键演示、重置演示目录、查看任务和查看历史的 PowerShell 入口。
- 接口: `scripts/test.ps1`、`scripts/demo.ps1`、`scripts/reset-demo.ps1`、`scripts/list.ps1`、`scripts/history.ps1`。

## 数据模型

### Task

任务配置保存在 `tasks.json` 中。核心字段如下:

```json
{
  "id": "task-hello",
  "name": "hello demo",
  "command": "Write-Output hello",
  "schedule": "@every 5s",
  "enabled": true,
  "max_retries": 0,
  "retry_interval_seconds": 1,
  "next_run_at": "2026-05-23T16:35:32+08:00"
}
```

字段说明:

- `id`: 任务唯一标识。
- `name`: 任务名称，用于展示。
- `command`: 需要执行的本机命令。
- `schedule`: 调度规则，第一版支持 `@every` 固定间隔。
- `enabled`: 是否启用任务。
- `max_retries`: 失败后最多重试次数。
- `retry_interval_seconds`: 两次重试之间的等待秒数。
- `next_run_at`: 下一次执行时间。

### ExecutionRecord

执行历史保存在 `history.json` 中。核心字段如下:

```json
{
  "task_id": "task-hello",
  "status": "success",
  "attempt": 1,
  "exit_code": 0,
  "started_at": "2026-05-23T16:35:22+08:00",
  "finished_at": "2026-05-23T16:35:22+08:00",
  "stdout": "hello",
  "stderr": ""
}
```

字段说明:

- `task_id`: 被执行的任务 ID。
- `status`: 执行状态，取值为 `success` 或 `failed`。
- `attempt`: 当前是第几次尝试。
- `exit_code`: 命令退出码，0 通常表示成功，非 0 通常表示失败。
- `started_at` / `finished_at`: 开始和结束时间。
- `stdout` / `stderr`: 标准输出和标准错误摘要。

## 技术选型说明

- 选择 Go 而不是 Python/Node.js: Go 编译和运行方式清晰，标准库足够完成文件读写、时间处理、命令执行和测试，适合做一个小型系统工具。
- 选择 CLI 而不是 Web UI: 课题周期短，CLI 更容易验证任务增删、启用禁用、调度、执行、重试和历史记录这些核心能力。
- 选择 JSON 而不是 SQLite: 第一版数据量很小，JSON 便于查看、修改和演示，降低环境配置成本。
- 选择 `@every` 而不是完整 Cron: 完整 Cron 表达式边界复杂，第一版优先实现固定间隔调度，保证可测试和可演示。
- 选择 PowerShell 脚本作为演示入口: 用户当前环境是 Windows，脚本能降低演示命令复杂度。

## 仿真/模拟方案说明

本项目不需要硬件。演示中使用两个纯软件任务模拟真实调度场景:

- `task-hello`: 执行 `Write-Output hello`，模拟成功任务。
- `task-fail-once`: 执行 `exit 7`，模拟失败任务和失败重试。

通过这两个任务可以验证成功路径、失败路径、重试路径和历史记录路径。

## 风险与取舍

- 调度精度: 第一版按秒级轮询，适合演示，不适合高精度实时任务。
- 命令安全: 第一版执行本机命令，不做多用户权限隔离，演示时只运行可控命令。
- 持久化能力: JSON 文件适合小规模任务，不适合大量历史数据。
- 平台兼容: 当前演示主要面向 Windows PowerShell，后续可扩展 Linux shell 适配。
