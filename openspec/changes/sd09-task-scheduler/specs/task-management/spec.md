## ADDED Requirements

### Requirement: 任务基础信息
The system SHALL 保存任务的基础信息，包括任务 ID、任务名称、执行命令、调度规则、启用状态、最大重试次数和重试间隔。

#### Scenario: 保存合法任务配置
- **GIVEN** 用户准备了一条包含 ID、命令和调度规则的合法任务配置
- **WHEN** 用户保存该任务配置
- **THEN** 系统 MUST 保存该任务，并能够在任务列表中显示任务 ID、任务名称、执行命令、调度规则和启用状态

#### Scenario: 拒绝缺少命令的任务配置
- **GIVEN** 用户准备了一条缺少执行命令的任务配置
- **WHEN** 用户保存该任务配置
- **THEN** 系统 MUST 拒绝保存该任务，并返回明确的错误信息

#### Scenario: 拒绝缺少调度规则的任务配置
- **GIVEN** 用户准备了一条缺少调度规则的任务配置
- **WHEN** 用户保存该任务配置
- **THEN** 系统 MUST 拒绝保存该任务，并返回明确的错误信息

### Requirement: 任务增删操作
The system SHALL 提供命令行任务新增和删除能力，使用户可以在不手动编辑 JSON 文件的情况下维护任务配置。

#### Scenario: 新增合法任务
- **GIVEN** 本地任务列表中不存在相同 ID 的任务
- **WHEN** 用户通过 `add` 命令提供 ID、命令和调度规则
- **THEN** 系统 MUST 将新任务写入任务配置文件

#### Scenario: 拒绝重复任务 ID
- **GIVEN** 本地任务列表中已经存在相同 ID 的任务
- **WHEN** 用户通过 `add` 命令新增同 ID 任务
- **THEN** 系统 MUST 拒绝新增，并返回任务已存在的错误信息

#### Scenario: 删除已有任务
- **GIVEN** 本地任务列表中存在指定 ID 的任务
- **WHEN** 用户通过 `delete` 命令删除该任务
- **THEN** 系统 MUST 从任务配置文件中移除该任务

#### Scenario: 删除不存在的任务
- **GIVEN** 本地任务列表中不存在指定 ID 的任务
- **WHEN** 用户通过 `delete` 命令删除该任务
- **THEN** 系统 MUST 返回任务不存在的错误信息

### Requirement: 任务列表查询
The system SHALL 提供任务列表查询能力，使用户能够查看当前已经配置的任务。

#### Scenario: 查询空任务列表
- **GIVEN** 本地任务配置文件不存在或任务列表为空
- **WHEN** 用户查询任务列表
- **THEN** 系统 MUST 返回空任务列表，而不是报错退出

#### Scenario: 查询已有任务列表
- **GIVEN** 系统中已经保存一个或多个任务
- **WHEN** 用户查询任务列表
- **THEN** 系统 MUST 返回所有任务的基础信息，并显示每个任务的启用状态

### Requirement: 任务启用和禁用
The system SHALL 根据任务的启用状态决定该任务是否可以被调度器自动执行，并提供命令行启用和禁用能力。

#### Scenario: 启用任务允许执行
- **GIVEN** 一个任务处于启用状态
- **WHEN** 该任务到达调度时间
- **THEN** 系统 MUST 允许调度器执行该任务

#### Scenario: 禁用任务不会自动执行
- **GIVEN** 一个任务处于禁用状态
- **WHEN** 该任务到达调度时间
- **THEN** 系统 MUST NOT 自动执行该任务

#### Scenario: 通过命令禁用任务
- **GIVEN** 本地任务列表中存在一个启用任务
- **WHEN** 用户通过 `disable` 命令禁用该任务
- **THEN** 系统 MUST 将该任务的启用状态保存为 false

#### Scenario: 通过命令启用任务
- **GIVEN** 本地任务列表中存在一个禁用任务
- **WHEN** 用户通过 `enable` 命令启用该任务
- **THEN** 系统 MUST 将该任务的启用状态保存为 true

### Requirement: 任务配置持久化
The system SHALL 将任务配置保存到本地 JSON 文件，并在系统启动时恢复已有任务。

#### Scenario: 重启后加载已有任务
- **GIVEN** 本地任务配置文件已经存在且内容合法
- **WHEN** 系统启动并加载任务配置
- **THEN** 系统 MUST 读取配置文件并恢复已有任务列表

#### Scenario: 配置文件不存在时启动
- **GIVEN** 本地任务配置文件不存在
- **WHEN** 系统启动并加载任务配置
- **THEN** 系统 MUST 使用空任务列表启动，而不是报错退出
