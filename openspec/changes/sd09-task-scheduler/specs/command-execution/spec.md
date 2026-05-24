## ADDED Requirements

### Requirement: 系统命令执行
The system SHALL 在本机环境中执行任务配置的命令，并根据执行结果记录成功或失败。

#### Scenario: 执行成功命令
- **GIVEN** 任务命令为一个可以正常完成的本机命令
- **WHEN** 系统执行该任务命令
- **THEN** 系统 MUST 将执行状态记录为成功

#### Scenario: 执行失败命令
- **GIVEN** 任务命令不存在或返回非零退出码
- **WHEN** 系统执行该任务命令
- **THEN** 系统 MUST 将执行状态记录为失败，并保留错误信息

### Requirement: 命令输出采集
The system SHALL 采集任务命令的标准输出、标准错误和退出码。

#### Scenario: 采集标准输出
- **GIVEN** 任务命令产生标准输出 stdout
- **WHEN** 系统执行该任务命令
- **THEN** 系统 MUST 保存该标准输出内容

#### Scenario: 采集标准错误
- **GIVEN** 任务命令产生标准错误 stderr
- **WHEN** 系统执行该任务命令
- **THEN** 系统 MUST 保存该标准错误内容

#### Scenario: 记录退出码
- **GIVEN** 任务命令执行结束
- **WHEN** 系统生成执行结果
- **THEN** 系统 MUST 记录该命令的 exit code

### Requirement: 失败重试
The system SHALL 在任务执行失败时，根据任务配置的最大重试次数和重试间隔进行有限次数重试。

#### Scenario: 失败后进行重试
- **GIVEN** 任务执行失败且当前重试次数小于最大重试次数
- **WHEN** 系统处理该失败结果
- **THEN** 系统 MUST 等待重试间隔后再次执行该任务

#### Scenario: 超过最大重试次数后停止重试
- **GIVEN** 任务执行失败且当前重试次数已经达到最大重试次数
- **WHEN** 系统处理该失败结果
- **THEN** 系统 MUST 停止重试，并将最终执行状态记录为失败
