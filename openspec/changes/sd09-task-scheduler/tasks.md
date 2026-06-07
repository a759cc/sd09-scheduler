# Tasks: SD-09 任务调度系统

## Phase 1: 基础架构

- [x] Task 1.1: 安装并验证 Go 工具链，确保 `go version` 可以正常输出版本号。
- [x] Task 1.2: 初始化 Go module，模块名使用 `sd09-scheduler`。
- [x] Task 1.3: 创建最小 `main.go`，确保 `go run .` 可以启动程序并输出基础提示。
- [x] Task 1.4: 建立基础目录结构，包含任务模型、调度规则、命令执行、存储和调度器模块。
- [x] Task 1.5: 创建项目脚本目录 `scripts`，提供本地 Go 入口脚本。

## Phase 2: 核心功能

- [x] Task 2.1: 定义 `Task` 数据结构，包含 ID、Name、Command、Schedule、Enabled、MaxRetries、RetryIntervalSeconds 和 NextRunAt。
- [x] Task 2.2: 实现任务配置校验，拒绝缺少 Command 或 Schedule 的任务。
- [x] Task 2.3: 准备示例 `tasks.json`，包含一个成功任务和一个失败重试任务。
- [x] Task 2.4: 实现 `@every` 调度规则解析，支持秒级规则，例如 `@every 10s`。
- [x] Task 2.5: 扩展 `@every` 调度规则解析，支持分钟级规则，例如 `@every 1m`。
- [x] Task 2.6: 实现下一次执行时间计算。
- [x] Task 2.7: 实现本机命令执行，采集 stdout、stderr 和 exit code。
- [x] Task 2.8: 实现失败重试逻辑，重试次数不得超过任务配置的 MaxRetries。
- [x] Task 2.9: 实现 `tasks.json` 读取和保存逻辑。
- [x] Task 2.10: 实现执行历史结构和 `history.json` 追加保存逻辑。
- [x] Task 2.11: 实现调度器主循环，每秒检查任务是否到期。
- [x] Task 2.12: 实现 `run`、`list`、`history` 三类命令行能力。
- [x] Task 2.13: 实现 `add` 命令，支持通过命令行新增任务配置。
- [x] Task 2.14: 实现 `delete` 命令，支持通过命令行删除任务配置。
- [x] Task 2.15: 实现 `enable` 和 `disable` 命令，支持通过命令行切换任务启用状态。

## Phase 3: 测试与优化

- [x] Task 3.1: 为任务配置校验编写单元测试。
- [x] Task 3.2: 为 `@every` 调度规则解析编写单元测试。
- [x] Task 3.3: 为命令执行成功、失败和输出采集编写单元测试。
- [x] Task 3.4: 为任务配置和执行历史的 JSON 读写编写单元测试。
- [x] Task 3.5: 为调度主循环、到期触发和失败重试编写测试。
- [x] Task 3.6: 为新增、删除、启用和禁用任务命令编写集成式 CLI 测试。
- [x] Task 3.7: 创建 `scripts/test.ps1`，用于一键运行全部测试。
- [x] Task 3.8: 修复 Go telemetry 对用户目录的访问提示，保证测试输出适合截图。
- [x] Task 3.9: 创建 `scripts/demo.ps1`，用于一键演示成功任务、失败任务、失败重试和历史查询。
- [x] Task 3.10: 运行 `openspec validate sd09-task-scheduler`，确认 OpenSpec 文档格式通过。

## Phase 4: 交付与演示准备

- [x] Task 4.1: 更新 README，说明项目用途、运行方式、示例任务和演示步骤。
- [x] Task 4.2: 准备操作手册，说明常用命令和文件作用。
- [x] Task 4.3: 准备 3-5 分钟演示讲稿，覆盖项目介绍、技术栈、功能演示和 SDD 过程回顾。
- [x] Task 4.4: 准备验证报告，记录测试命令、OpenSpec 状态、Demo 输出和验证结论。
- [x] Task 4.5: 准备评分对照表，对应 SDD 完整性、代码质量、AI 工具使用和 Demo 表现。
- [x] Task 4.6: 准备 AI 协作说明，说明没有黑盒使用 AI，而是按任务逐步拆解。
- [x] Task 4.7: 检查 Git 提交记录，确认 proposal、specs、design、tasks、代码和验证材料都有阶段性提交。
- [ ] Task 4.8: 如需云端备份，将本地仓库推送到个人 GitHub 私有仓库。

## Day 4 Implementation 提交规范

实现阶段按 Task 逐个完成，并使用以下 commit message 规范:

- `feat: 添加 XXX 功能`
- `fix: 修复 XXX 问题`
- `test: 添加 XXX 测试`
- `docs: 更新 XXX 文档`
- `chore: 初始化或维护性修改`

本项目已经按阶段提交，可通过以下命令查看:

```powershell
git log --oneline
```

## Day 5 Verification + Demo 准备

验证清单:

- [x] 所有核心 Specs 场景都有对应测试或演示验证。
- [x] 自动化测试通过，满足测试通过率不低于 80% 的要求。
- [x] 核心功能可通过纯软件运行演示。
- [x] 代码按模块组织，风格统一。
- [x] 当前未发现影响演示的严重 bug。

Demo 准备:

- 3 分钟: 项目介绍 + 技术栈说明。
- 5 分钟: 功能演示，运行 `.\scripts\test.ps1` 和 `.\scripts\demo.ps1`。
- 2 分钟: SDD 过程回顾，包括 OpenSpec 文档、Git 提交历史、遇到的挑战和 AI 使用心得。
