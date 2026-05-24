## ADDED Requirements

### Requirement: 简单调度规则解析
The system SHALL 解析 `@every` 固定间隔调度规则，并拒绝无法识别的非法规则。

#### Scenario: 解析秒级调度规则
- **GIVEN** 用户配置调度规则为 `@every 10s`
- **WHEN** 系统解析该调度规则
- **THEN** 系统 MUST 将该规则解析为每 10 秒执行一次

#### Scenario: 解析分钟级调度规则
- **GIVEN** 用户配置调度规则为 `@every 1m`
- **WHEN** 系统解析该调度规则
- **THEN** 系统 MUST 将该规则解析为每 1 分钟执行一次

#### Scenario: 拒绝非法调度规则
- **GIVEN** 用户配置无法识别的调度规则
- **WHEN** 系统解析该调度规则
- **THEN** 系统 MUST 拒绝该规则，并返回明确的错误信息

### Requirement: 到期任务触发
The system SHALL 在启用任务到达下一次执行时间时触发该任务。

#### Scenario: 到达执行时间后触发任务
- **GIVEN** 一个启用任务的下一次执行时间小于或等于当前时间
- **WHEN** 调度器检查任务列表
- **THEN** 系统 MUST 触发该任务执行

#### Scenario: 未到执行时间不触发任务
- **GIVEN** 一个启用任务的下一次执行时间晚于当前时间
- **WHEN** 调度器检查任务列表
- **THEN** 系统 MUST NOT 提前触发该任务

### Requirement: 下一次执行时间计算
The system SHALL 在任务执行完成后，根据调度规则计算并更新下一次执行时间。

#### Scenario: 执行后更新下一次执行时间
- **GIVEN** 一个任务的调度规则为 `@every 10s`
- **WHEN** 该任务执行完成
- **THEN** 系统 MUST 将该任务的下一次执行时间更新为当前时间之后 10 秒

#### Scenario: 非法调度规则不更新时间
- **GIVEN** 一个任务的调度规则无法被解析
- **WHEN** 系统尝试计算下一次执行时间
- **THEN** 系统 MUST 返回错误，并且 MUST NOT 生成错误的下一次执行时间
