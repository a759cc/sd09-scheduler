# SD-09 Task Scheduler

这是一个用于 AI Coding 课题 SD-09 的简化版任务调度系统。系统参考 Linux `cron` 的基本思想，但第一版只实现适合课题周期的最小可用能力：读取任务配置、按固定间隔调度、执行本机命令、失败重试、记录执行历史。

## 当前能力

- 读取 `tasks.json` 中的任务配置。
- 支持 `@every 10s`、`@every 1m` 这类固定间隔调度规则。
- 执行本机系统命令。
- 采集 stdout、stderr 和 exit code。
- 支持失败后的有限次数重试。
- 将执行历史追加保存到 `history.json`。
- 支持命令行新增、删除、启用、禁用任务。
- 支持命令行查看任务列表和执行历史。

## 运行环境

项目使用 Go 实现。为了避免依赖管理员权限，Go 工具链放在本项目的 `.tools/` 目录中，并通过 `scripts/go.ps1` 运行。

常用命令：

```powershell
.\scripts\go.ps1 version
.\scripts\go.ps1 test ./...
.\scripts\go.ps1 run .
```

## 示例任务

根目录下的 `tasks.json` 包含两个演示任务：

- `task-hello`：每 5 秒执行一次 `Write-Output hello`，用于演示成功任务。
- `task-fail-once`：每 7 秒执行一次 `exit 7`，最大重试 1 次，用于演示失败重试。

## 演示步骤

最快方式是运行一键演示脚本：

```powershell
.\scripts\demo.ps1
```

为了避免修改正式的 `tasks.json`，也可以手动复制到临时目录后演示：

```powershell
New-Item -ItemType Directory -Force .run | Out-Null
Copy-Item -LiteralPath tasks.json -Destination .run\tasks.json -Force
```

启动调度器运行 13 秒：

```powershell
.\scripts\go.ps1 run . run -tasks .run\tasks.json -history .run\history.json -duration 13s
```

查看执行历史：

```powershell
.\scripts\go.ps1 run . history -history .run\history.json
```

查看任务列表：

```powershell
.\scripts\go.ps1 run . list -tasks .run\tasks.json
```

## 命令说明

```powershell
.\scripts\go.ps1 run . run
```

启动调度器。默认读取 `tasks.json`，默认写入 `history.json`。

```powershell
.\scripts\go.ps1 run . list
```

查看任务列表。

```powershell
.\scripts\go.ps1 run . add -id manual-hello -name "manual hello" -command "Write-Output hello" -schedule "@every 10s"
```

新增一个任务。新增后任务会写入 `tasks.json`。

```powershell
.\scripts\go.ps1 run . disable -id manual-hello
```

禁用一个任务。禁用后调度器不会自动执行该任务。

```powershell
.\scripts\go.ps1 run . enable -id manual-hello
```

重新启用一个任务。

```powershell
.\scripts\go.ps1 run . delete -id manual-hello
```

删除一个任务。

```powershell
.\scripts\go.ps1 run . history
```

查看执行历史。

## 已知限制

- 第一版只支持 `@every` 固定间隔规则，不支持完整 Cron 表达式。
- 第一版使用 JSON 文件持久化，不使用数据库。
- 第一版主要面向本机 Windows PowerShell 环境演示。
- 第一版不实现 Web UI、RESTful API、分布式调度或多用户权限。

## 更多文档

- [操作手册](docs/操作手册.md)
- [3-5 分钟演示讲稿](docs/3-5分钟演示讲稿.md)
- [验证报告](docs/验证报告.md)
- [评分对照表](docs/评分对照表.md)
- [AI 协作说明](docs/AI协作说明.md)
- [最终演示检查清单](docs/最终演示检查清单.md)
