# Proposal: SD-09 任务调度系统

## 背景

日常开发和运维中经常需要按固定时间间隔执行本机命令，例如定时生成日志、定时检查状态或定时运行脚本。Linux 中常见的 `cron` 可以完成类似工作，但完整 Cron 功能较复杂，本课题需要在 5 个工作日内完成一个可演示、可测试、纯软件运行的简化版任务调度系统。

本项目选择 SD-09 课题，目标是通过 SDD 流程和 OpenSpec 文档，把需求分析、规格定义、技术设计、任务拆解、编码实现、测试验证和 Git 提交记录完整串起来。

## 目标

实现一个命令行版任务调度系统，能够从 JSON 配置文件读取任务，按 `@every` 固定间隔规则触发任务，执行本机命令，记录 stdout、stderr、exit code，并在失败时按配置进行有限次数重试。

第一版重点不是做完整生产级调度平台，而是完成一个清晰、可运行、可讲解的最小可用系统。

## 范围

### 包含

- 从 `tasks.json` 读取任务配置。
- 校验任务 ID、命令、调度规则、启用状态和重试配置。
- 支持通过命令行新增、删除、启用和禁用任务。
- 支持 `@every 5s`、`@every 1m` 这类固定间隔调度规则。
- 按任务的下一次执行时间触发本机命令。
- 采集命令执行的 stdout、stderr 和 exit code。
- 支持任务失败后的有限次数重试。
- 将执行历史追加保存到 JSON 文件。
- 提供 `run`、`list`、`add`、`delete`、`enable`、`disable`、`history` 命令行能力。
- 提供自动化测试和一键演示脚本。

### 不包含

- 不实现完整 Cron 表达式解析。
- 不实现 Web UI、RESTful API 或多用户权限系统。
- 不实现分布式调度、远程执行或高可用集群。
- 不接入数据库，第一版只使用 JSON 文件持久化。
- 不依赖额外硬件，所有功能均为纯软件运行。

## 验收标准

- [x] 标准 1: 系统可以读取 `tasks.json` 中的任务配置，并能拒绝缺少命令或调度规则的非法任务。
- [x] 标准 2: 系统可以通过命令行新增、删除、启用和禁用任务配置。
- [x] 标准 3: 系统可以解析 `@every` 秒级和分钟级固定间隔规则，并能拒绝非法调度规则。
- [x] 标准 4: 系统可以执行成功命令，并记录 stdout、执行状态和 exit code。
- [x] 标准 5: 系统可以识别失败命令，并在未超过最大重试次数时进行重试。
- [x] 标准 6: 系统可以将成功和失败执行记录保存到历史文件，并支持查询。
- [x] 标准 7: `.\scripts\test.ps1` 可以运行全部自动化测试并通过。
- [x] 标准 8: `.\scripts\demo.ps1` 可以完成纯软件演示，无需额外硬件。
- [x] 标准 9: Git 历史能够体现 proposal、specs、design、tasks、实现和验证的阶段性提交。

## 技术栈

- 语言: Go
- 主要依赖: Go 标准库，OpenSpec，PowerShell 脚本
- 运行环境: 纯软件运行，本机 Windows PowerShell
- 数据存储: JSON 文件，包括 `tasks.json` 和 `history.json`
- 测试方式: Go 单元测试，一键测试脚本，一键演示脚本

## Capabilities

### New Capabilities

- `task-management`: 任务配置、任务新增、任务删除、任务列表、任务启用状态和任务配置持久化。
- `schedule-trigger`: 固定间隔调度规则解析、到期任务触发和下一次执行时间计算。
- `command-execution`: 本机命令执行、输出采集、退出码记录和失败重试。
- `execution-history`: 执行历史记录、查询和持久化。

### Modified Capabilities

无。当前项目是新建能力，不修改已有规格。

## Impact

本变更会新增一个 Go CLI 项目，主要影响范围包括:

- 新增命令行入口 `main.go`。
- 新增核心代码模块 `internal/task`、`internal/schedule`、`internal/executor`、`internal/store`、`internal/scheduler`。
- 新增示例任务配置 `tasks.json`。
- 新增测试、演示和辅助脚本 `scripts/*.ps1`。
- 新增 OpenSpec 文档、验证报告、演示讲稿和评分对照材料。
