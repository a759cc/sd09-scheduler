## ADDED Requirements

### Requirement: 执行历史记录
The system SHALL 在每次任务执行后记录执行历史，包括任务 ID、时间、状态、退出码和输出摘要。

#### Scenario: 记录成功执行
- **GIVEN** 一个任务执行成功
- **WHEN** 系统保存执行历史
- **THEN** 系统 MUST 记录任务 ID、开始时间、结束时间、执行状态、退出码和标准输出摘要

#### Scenario: 记录失败执行
- **GIVEN** 一个任务执行失败
- **WHEN** 系统保存执行历史
- **THEN** 系统 MUST 记录任务 ID、开始时间、结束时间、执行状态、退出码和错误摘要

### Requirement: 执行历史查询
The system SHALL 提供执行历史查询能力，使用户能够查看过去的任务执行结果。

#### Scenario: 查询空执行历史
- **GIVEN** 系统中还没有任何执行历史
- **WHEN** 用户查询执行历史
- **THEN** 系统 MUST 返回空历史列表，而不是报错退出

#### Scenario: 查询已有执行历史
- **GIVEN** 系统中已经存在一条或多条执行历史
- **WHEN** 用户查询执行历史
- **THEN** 系统 MUST 返回执行历史列表，并显示每条记录的任务 ID、执行状态和执行时间

### Requirement: 执行历史持久化
The system SHALL 将执行历史保存到本地 JSON 文件，并在后续查询时读取已有记录。

#### Scenario: 重启后加载执行历史
- **GIVEN** 本地执行历史文件已经存在且内容合法
- **WHEN** 系统查询执行历史
- **THEN** 系统 MUST 读取该文件并恢复已有执行历史

#### Scenario: 历史文件不存在时启动
- **GIVEN** 本地执行历史文件不存在
- **WHEN** 系统查询执行历史
- **THEN** 系统 MUST 使用空执行历史启动，而不是报错退出
