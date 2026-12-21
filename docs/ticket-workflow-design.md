# 工单 / 审批流程模块设计文档

> 版本：v1.1（2026-12-21）  
> 状态：已实现（2026-12-21 已按本设计实现，当前处于验收修复 / 复验阶段）  
> 文档定位：本文件是工单 / 审批流程模块的设计与实现口径文档（架构、数据模型、接口、权限、交互与验收标准）；模块完成进度与勾选以 `docs/todo-feature.md` 为准，最终复验通过后再回填进度文档。  
> 适用仓库：`ops-go/`（Go + Gin + GORM）、`ops-go-ui/`（Vue 3 + Element Plus）  
> 依据：`AGENTS.md`、`CLAUDE.md`、`docs/todo-feature.md`（第 8 节「工单系统」）以及 `services/database`、`services/cmdb`、`services/logs`、`services/monitor` 等既有模块的实际实现。

---

## 1. 目标与范围

为 Ops-Go 新增「工单 / 审批流程」模块，覆盖：

1. **工单类型**：内置「权限申请 / 资源申请 / 故障处理 / 变更申请」四类；类型可增删改、启停，可绑定审批流程、SLA 时限、是否需要执行环节、是否允许自审、执行器标识（预留）。
2. **工单生命周期状态机**：草稿、待审批、审批中、已通过、已驳回、执行中、已完成、已关闭、已取消；每个状态明确可进入的角色、操作、接口与前置校验。
3. **串行多级审批**：审批流程模板由若干串行节点组成，节点审批人可配置为「指定用户」或「指定角色」，节点内为或签（任一匹配用户同意即通过）。支持同意 / 驳回 / 撤回 / 取消，留存审批意见与流转记录。
4. **数据范围**：申请人只能看自己的工单；审批人看待办与经手工单；拥有 `ticket:all:list` 权限的用户（工单管理员）与超管（用户 ID=1）可看全部。
5. **评论 / 时间线 / 操作日志**：工单评论、审批流转时间线；接口访问日志复用现有 `sys_log` 审计中间件。
6. **SLA / 超时提示（基础版）**：提交时按类型 `sla_hours` 写入 `due_at`，列表/详情显示超时标识，统计给出超时数量与平均处理时长。
7. **统计**：按状态、按类型、按天趋势、平均审批时长、平均处理时长、超时统计。
8. **扩展点（本期不自动执行）**：工单类型保留 `executor` / `exec_config`，工单保留 `biz_type` / `biz_id` / `extra`，后续可对接主机授权（`ops_user_instance_auth`）、任务执行（`ops_task_execution`）、SQL 执行（`ops_db_query_log`）、证书部署（`ops_cert_deploy_task`）。

**本期不做**：自动执行器、通知推送、超时自动升级/催办、会签（all）与条件分支、转交/加签/抄送、附件上传、自定义表单字段、导出。

---

## 2. 既有约束（实现必须遵守）

| 约束 | 现有依据 | 本模块做法 |
| --- | --- | --- |
| 分层 | `CLAUDE.md`：Router → Controller → Service → Model | 新增 `routers/ticket_router.go`、`controllers/ticket/`（含 `api/` DTO）、`services/ticket/`、`models/ops_ticket_*.go` |
| 静态 POST 路由 | `routers/database_router.go` 注释：Casbin 精确匹配，路径参数无法授权给非超管 | 全部接口 `/api/ticket/<group>/<action>`，ID 走请求体；不出现 `:id` 路径参数 |
| Casbin 权限 | `middleware/casbin.go`；菜单 `request_url/request_method` 是策略来源 | 每个接口在菜单种子中登记一条（页面 C 或按钮 F），`RequestUrl` 与路由逐字一致 |
| 菜单种子 | `services/logs/menu_seed.go`（按名称幂等、新建菜单授予管理员角色及拥有父菜单的角色）、`main.go` 在 `systemService.SyncRolePolicies()` 之前调用各 `Init*Menu()` | 新增 `services/ticket/menu_seed.go` 的 `InitTicketMenu()`，在 `main.go` 中紧邻其他 `Init*Menu()` 调用，且必须在 `SyncRolePolicies()` 之前 |
| AutoMigrate | `models/setup.go` 的 `MigrateTables()` | 新增 7 个模型并在 `MigrateTables()` 注册；无独立 migration 文件 |
| 双驱动（MySQL / PostgreSQL） | `AGENTS.md`；`models/dialect.go`（`DayExpr`、`QuotedIdent`） | 标志列一律 `varchar(1)` 传字符串 `'1'/'0'`；日期分组用 `models.DayExpr`；时长统计在 Go 内聚合，不用 `TIMESTAMPDIFF`/`EXTRACT`；原始 SQL 别名用小写 snake_case；关键字搜索统一 `LOWER(col) LIKE ?`（PG 的 LIKE 区分大小写，MySQL 不区分） |
| 分页与响应 | `models.Paginate`、`BaseController.PageSuccess/JustSuccess/Failure` | 分页请求 `{pageNum,pageSize,...}`，响应 `{code,msg,data,total,totalPage,pageNum,pageSize}` |
| 软删除 | `models.Base`：`del_flag` `'0'/'1'` | 仅草稿可删（软删）；所有查询过滤 `del_flag='0'` |
| 操作日志 | `middleware/log.go` + `models/sys_log.go` 的 `ClassifyOper` / `UriModule` | `/api/ticket/**` 自动归入 `oper_module=ticket`；建议在 `postOperType` 的 `edit` 分支补 `approve/reject/withdraw/cancel/submit/complete/close/start-execute`（可选，便于行为分析） |
| 前端动态路由 | `router/backEnd.ts` 按菜单 `component` 映射 `views/**` | 页面组件路径见第 7 节，必须真实存在对应 `.vue` 文件 |
| 按钮权限 | `directive/authDirective.ts`：`v-auth`、`v-auths`、`v-auth-all`；超管 `id=1`/`username=admin` 旁路 | 页面按钮统一用 `v-auths="['ticket:xxx']"`，并叠加状态判断（见第 8 节） |

---

## 3. 总体方案与文件清单

```
ops-go/
  models/
    ops_ticket_type.go            # 工单类型（含内置标记、SLA、执行器预留）
    ops_ticket_flow.go            # 审批流程模板
    ops_ticket_flow_node.go       # 流程节点模板
    ops_ticket.go                 # 工单主表
    ops_ticket_approval_node.go   # 审批节点实例（提交时快照）
    ops_ticket_record.go          # 流转/审批记录（时间线、幂等键）
    ops_ticket_comment.go         # 工单评论
    setup.go                      # MigrateTables 注册 7 张表
  services/ticket/
    state.go                      # 状态/动作/节点状态常量、优先级等
    actor.go                      # Actor（用户/角色/管理员身份）加载与判定
    flow_service.go               # 流程模板 CRUD
    type_service.go               # 类型 CRUD、内置类型种子
    ticket_service.go             # 工单 CRUD、列表/详情/数据范围、提交
    approval_service.go           # 同意/驳回/撤回/取消/开始执行/完成/关闭（事务+CAS）
    comment_service.go            # 评论增删、时间线合并
    stats_service.go              # 统计
    menu_seed.go                  # InitTicketMenu（类型/流程/工单全部菜单与按钮）
    ticket_service_test.go 等     # 单测（纯函数不依赖 DB；DB 用例与项目其他测试一致需 .env 可达）
  controllers/ticket/
    api/ticket_request.go         # 请求 DTO
    api/ticket_response.go        # 响应 DTO
    ticket_controller.go          # 工单接口、评论、审批动作
    ticket_type_controller.go
    ticket_flow_controller.go
    ticket_stats_controller.go
  routers/ticket_router.go        # 32 个静态 POST
  routers/router.go               # 注册 TicketRouter
  main.go                         # 调用 ticketService.InitTicketMenu()（在 SyncRolePolicies 之前）
  sql/ops-go.sql / ops-go-pg.sql  # 按 AGENTS.md 约定手工补入 7 张新表（DDL 快照）

ops-go-ui/src/
  api/ticket/index.ts             # useTicketApi()
  types/views.d.ts                # 增加 RowTicketType / RowTicketFlowType / TicketState 等
  views/ticket/
    mine/index.vue                # 我的工单
    todo/index.vue                # 待我审批（页签：待我审批 / 经手记录）
    all/index.vue                 # 全部工单（管理员）
    stats/index.vue               # 工单统计
    type/index.vue + dialog.vue   # 工单类型管理
    flow/index.vue + dialog.vue   # 审批流程管理
    components/
      detailDrawer.vue            # 工单详情抽屉（含审批进度、时间线、评论）
      formDialog.vue              # 新建/编辑工单弹框
      approveDialog.vue           # 同意/驳回弹框
      dict.ts                     # 状态/优先级/动作字典（label、tag 颜色）
```

> 不修改现有业务模块。唯一的可选项是对 `models/sys_log.go` 的 `postOperType` 补动作分类字符串（见第 2 节），不影响功能。

---

## 4. 数据模型

### 4.1 表清单

| 表名 | 模型 | 说明 |
| --- | --- | --- |
| `ops_ticket_type` | `OpsTicketType` | 工单类型（内置 4 类 + 自定义） |
| `ops_ticket_flow` | `OpsTicketFlow` | 审批流程模板 |
| `ops_ticket_flow_node` | `OpsTicketFlowNode` | 流程节点模板（串行） |
| `ops_ticket` | `OpsTicket` | 工单主表 |
| `ops_ticket_approval_node` | `OpsTicketApprovalNode` | 工单审批节点实例（提交时快照） |
| `ops_ticket_record` | `OpsTicketRecord` | 流转/审批记录（时间线、幂等键） |
| `ops_ticket_comment` | `OpsTicketComment` | 工单评论 |

所有模型嵌入 `models.Base`（`id`、`created_at`、`updated_at`、`create_by`、`update_by`、`del_flag`、`remark`），`TableName()` 返回上表名。JSON 字段名沿用项目 camelCase。

> **重要**：`ops_ticket` 的申请时间、审批时间、完成时间等业务时间戳单独建列（`submitted_at` 等），不要靠 `Base.created_at` 推断。

### 4.2 `ops_ticket_type`（工单类型）

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `code` | varchar(32) | not null；uniqueIndex `uk_ticket_type_code` | 类型编码：内置 `permission` / `resource` / `incident` / `change`；自定义为小写字母数字下划线（服务层校验 `^[a-z][a-z0-9_]{1,31}$`），创建后不可改 |
| `name` | varchar(64) | not null | 显示名，服务层校验未删除记录内唯一 |
| `description` | varchar(500) | | 说明 |
| `icon` | varchar(64) | | 展示图标（可空） |
| `need_execute` | varchar(1) | not null；default '1' | `'1'` 审批通过后需「开始执行 → 完成」；`'0'` 审批通过后可直接「完成」（无需执行环节） |
| `allow_self_approve` | varchar(1) | not null；default '0' | `'1'` 允许申请人审批自己的工单；`'0'` 禁止（工单管理员与超管不受此限，见 5.3/5.4） |
| `executor` | varchar(32) | not null；default 'none' | 执行器标识：`none`（本期全部）、预留 `instance_auth` / `task` / `sql` / `cert_deploy` |
| `exec_config` | text | | 执行器参数 JSON（本期只保存不消费） |
| `sla_hours` | int | not null；default 0 | 提交后的处理时限（小时）；`0` 表示不限；服务层上限 8760 小时（含，1 年） |
| `flow_id` | int | not null；default 0 | 绑定的审批流程模板 ID（启用中的流程） |
| `sort` | int | not null；default 1 | 排序（升序） |
| `enabled` | varchar(1) | not null；default '1' | `'1'` 启用 / `'0'` 停用（停用后不可新建/提交该类型工单，存量工单不受影响） |
| `builtin` | varchar(1) | not null；default '0' | `'1'` 内置（不可删除；可改名、改流程、改 SLA、启停）；内置与自定义类型的 `code` 创建后均不可改 |

索引：`uk_ticket_type_code(code)`；普通索引 `idx_ticket_type_enabled(enabled, sort)`。

内置 4 类（种子，`builtin='1'`，`enabled='1'`，`need_execute='1'`，`allow_self_approve='0'`，`executor='none'`，默认绑定「默认一级审批」流程）：

| code | name | sla_hours | sort |
| --- | --- | --- | --- |
| `permission` | 权限申请 | 24 | 1 |
| `resource` | 资源申请 | 48 | 2 |
| `incident` | 故障处理 | 8 | 3 |
| `change` | 变更申请 | 24 | 4 |

### 4.3 `ops_ticket_flow`（审批流程模板）与 `ops_ticket_flow_node`（节点模板）

`ops_ticket_flow`：

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `name` | varchar(64) | not null | 流程名称，服务层校验未删除记录内唯一 |
| `description` | varchar(500) | | 说明 |
| `enabled` | varchar(1) | not null；default '1' | 启停；被启用中的工单类型引用时禁止停用/删除 |

`ops_ticket_flow_node`：

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `flow_id` | int | not null | 所属流程 |
| `seq` | int | not null | 串行顺序（1..n） |
| `name` | varchar(64) | not null | 节点名称（如「直属主管审批」） |
| `approver_type` | varchar(8) | not null | `user` 指定用户 / `role` 指定角色 |
| `approver_ids` | varchar(1000) | not null | 规范化 ID 串：`",1,5,9,"`（前后都有逗号），用户 ID 或角色 ID；用 `LIKE '%,5,%'` 匹配（双库通用，不用 JSON 函数） |
| `approve_mode` | varchar(8) | not null；default 'any' | `any` 或签（任一人同意即通过，本期唯一支持）；`all` 会签（预留，保存时拒绝） |

索引：`uniqueIndex uk_flow_node_seq(flow_id, seq)`；`idx_flow_node_flow(flow_id)`。

种子：创建或复用流程「默认一级审批」，节点 1：name「管理员审批」、`approver_type='role'`、`approver_ids=",1,"`（内置管理员角色）、`approve_mode='any'`。种子幂等：流程不存在时创建，然后把 4 个内置类型的 `flow_id` 回填到该流程（仅当类型 `flow_id=0`）。

### 4.4 `ops_ticket`（工单主表）

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `ticket_no` | varchar(32) | not null；uniqueIndex `uk_ticket_no` | 工单号 `TK<YYYYMMDD>-<id 六位补零>`（如 `TK20261221-000123`）；插入后用自增 ID 回填（见 5.7） |
| `type_id` | int | not null | 类型 ID |
| `type_name` | varchar(64) | not null | 类型名快照（提交时写；草稿创建时写） |
| `title` | varchar(128) | not null | 标题 |
| `content` | MySQL `longtext` / PostgreSQL `text` | | 申请说明/详情；两库均无长度上限（模型 `gorm:"type:longtext"`，PG 由 `models/pgdialect.go` 映射为 `text`），服务层保持 20000 字上限校验 |
| `extra` | text | | 扩展字段 JSON 文本，默认 `{}`（如主机 ID、SQL、证书域名等，见 5.8） |
| `priority` | varchar(8) | not null；default 'normal' | `low` / `normal` / `high` / `urgent` |
| `status` | varchar(16) | not null；default 'draft' | 见 4.8 |
| `applicant_id` | int | not null | 申请人用户 ID |
| `applicant_name` | varchar(32) | not null | 申请人用户名快照 |
| `flow_id` | int | not null；default 0 | 提交时绑定的流程 ID |
| `flow_name` | varchar(64) | | 流程名快照 |
| `round` | int | not null；default 0 | 审批轮次：每次 `submit` +1；撤回后重新提交进入新轮次 |
| `current_node_id` | int | not null；default 0 | 当前激活的审批节点实例 ID（0 表示无待审批节点） |
| `current_node_seq` | int | not null；default 0 | 当前节点序号（展示用） |
| `submitted_at` | datetime（*time.Time） | | 最近一次提交时间 |
| `approved_at` | datetime（*time.Time） | | 全部审批通过（进入 `approved`）的时间 |
| `exec_started_at` | datetime（*time.Time） | | 开始执行时间 |
| `completed_at` | datetime（*time.Time） | | 完成时间（`complete` 动作写入） |
| `closed_at` | datetime（*time.Time） | | 关闭时间（`close` 动作写入） |
| `cancelled_at` | datetime（*time.Time） | | 取消时间（`cancel` 动作写入） |
| `due_at` | datetime（*time.Time） | | SLA 截止时间：提交时 `submitted_at + sla_hours`（`sla_hours=0` 则为 NULL）；重提交时重算 |
| `sla_hours` | int | not null；default 0 | 提交时的类型 SLA 快照 |
| `need_execute` | varchar(1) | not null；default '1' | 提交时的类型 `need_execute` 快照 |
| `allow_self_approve` | varchar(1) | not null；default '0' | 提交时的类型 `allow_self_approve` 快照 |
| `result` | varchar(1000) | | 最终结果/执行结果说明（`complete` 可选填写） |
| `biz_type` | varchar(32) | | 关联业务类型（扩展）：`instance_auth` / `task` / `sql` / `cert_deploy` / 空 |
| `biz_id` | varchar(64) | | 关联业务主键（扩展，字符串） |

索引：`uk_ticket_no(ticket_no)`；`idx_ticket_status(status)`；`idx_ticket_type(type_id)`；`idx_ticket_applicant(applicant_id, status)`；`idx_ticket_due(status, due_at)`；`idx_ticket_created(created_at)`；`idx_ticket_completed(completed_at)`。

### 4.5 `ops_ticket_approval_node`（审批节点实例）

提交时从流程模板**快照**生成（后续修改流程不影响在途工单）。

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `ticket_id` | int | not null | 工单 ID |
| `round` | int | not null | 所属审批轮次 |
| `seq` | int | not null | 在本轮中的顺序 |
| `name` | varchar(64) | not null | 节点名快照 |
| `approve_mode` | varchar(8) | not null；default 'any' | 或签 |
| `approver_type` | varchar(8) | not null | `user` / `role` 快照 |
| `approver_ids` | varchar(1000) | not null | `",1,5,"` 快照 |
| `status` | varchar(16) | not null；default 'waiting' | `waiting` 未轮到 / `active` 当前处理中 / `approved` 已同意 / `rejected` 已驳回 / `cancelled` 已作废（撤回、取消、驳回时把未完成节点置此值） |
| `approver_id` | int | not null；default 0 | 实际处理人 ID |
| `approver_name` | varchar(32) | | 实际处理人用户名 |
| `comment` | varchar(1000) | | 审批意见 |
| `acted_at` | datetime（*time.Time） | | 处理时间 |

索引：`uniqueIndex uk_node_ticket_round_seq(ticket_id, round, seq)`；`idx_node_ticket_status(ticket_id, status)`；`idx_node_status(status)`。

### 4.6 `ops_ticket_record`（流转/审批记录）

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `ticket_id` | int | not null | 工单 ID |
| `round` | int | not null；default 0 | 轮次 |
| `node_id` | int | not null；default 0 | 审批节点实例 ID（工单级动作为 0） |
| `node_name` | varchar(64) | | 节点名快照 |
| `action` | varchar(24) | not null | `submit` / `approve` / `reject` / `withdraw` / `cancel` / `start_execute` / `complete` / `close` |
| `from_status` | varchar(16) | | 动作前工单状态 |
| `to_status` | varchar(16) | | 动作后工单状态 |
| `operator_id` | int | not null | 操作人 ID |
| `operator_name` | varchar(32) | not null | 操作人用户名 |
| `comment` | varchar(1000) | | 意见/原因 |
| `dedup_key` | varchar(64) | not null；uniqueIndex `uk_record_dedup` | 幂等键，规则见 5.5 |

索引：`idx_record_ticket(ticket_id, created_at)`；`uk_record_dedup(dedup_key)`；`idx_record_operator(operator_id, action)`（经手工单查询）。

### 4.7 `ops_ticket_comment`（评论）

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `ticket_id` | int | not null | 工单 ID |
| `user_id` | int | not null | 评论人 ID |
| `user_name` | varchar(32) | not null | 评论人用户名 |
| `content` | varchar(2000) | not null | 内容（非空，服务层 trim 后校验） |

索引：`idx_comment_ticket(ticket_id, created_at)`。删除为软删（`del_flag='1'`），仅作者本人或工单管理员可删。

> **索引与升级兼容**：`idx_record_ticket(ticket_id, created_at)`、`idx_comment_ticket(ticket_id, created_at)`（以及 `idx_ticket_created(created_at)`）包含嵌入 `Base` 的 `created_at`，无法用 GORM 标签直接声明，由 `services/ticket/type_service.go` 的 `ensureTicketIndexes()` 在启动时（`InitTicketBaseData()`）幂等补齐：检查同名索引，若列集合与期望的复合索引不一致（例如存量库已有只有单列 `(ticket_id)` 的旧索引），先删除旧索引再按 `(ticket_id, created_at)` 重建；列集合一致（不比较列顺序，兼容 PostgreSQL）则跳过，重复启动幂等。其余索引由模型标签 / AutoMigrate 创建。

### 4.8 状态常量（Go 常量，放在 `services/ticket/state.go`；模型层不依赖 service）

```go
// 工单状态
const (
    TicketStatusDraft     = "draft"     // 草稿
    TicketStatusPending   = "pending"   // 待审批（尚未有任何审批节点通过）
    TicketStatusApproving = "approving" // 审批中（已有节点通过，等待后续节点）
    TicketStatusApproved  = "approved"  // 已通过（全部节点通过）
    TicketStatusRejected  = "rejected"  // 已驳回
    TicketStatusExecuting = "executing" // 执行中
    TicketStatusCompleted = "completed" // 已完成
    TicketStatusClosed    = "closed"    // 已关闭（归档终态）
    TicketStatusCancelled = "cancelled" // 已取消（终态）
)

// 审批节点实例状态
const (
    NodeStatusWaiting   = "waiting"
    NodeStatusActive    = "active"
    NodeStatusApproved  = "approved"
    NodeStatusRejected  = "rejected"
    NodeStatusCancelled = "cancelled"
)

// 流转动作
const (
    ActionSubmit       = "submit"
    ActionApprove      = "approve"
    ActionReject       = "reject"
    ActionWithdraw     = "withdraw"
    ActionCancel       = "cancel"
    ActionStartExecute = "start_execute"
    ActionComplete     = "complete"
    ActionClose        = "close"
)

// 优先级
const (
    TicketPriorityLow    = "low"
    TicketPriorityNormal = "normal"
    TicketPriorityHigh   = "high"
    TicketPriorityUrgent = "urgent"
)

// 审批人类型 / 审批模式
const (
    ApproverTypeUser = "user"
    ApproverTypeRole = "role"
    ApproveModeAny   = "any" // 或签（本期）
    ApproveModeAll   = "all" // 会签（后续，保存时拒绝）
)

// 执行器（扩展预留）
const (
    ExecutorNone         = "none"
    ExecutorInstanceAuth = "instance_auth"
    ExecutorTask         = "task"
    ExecutorSQL          = "sql"
    ExecutorCertDeploy   = "cert_deploy"
)

// 开放中的状态（可超时统计、可走审批/执行动作）
var ticketOpenStatuses = []string{
    TicketStatusPending, TicketStatusApproving, TicketStatusApproved, TicketStatusExecuting,
}
```

---

## 5. 状态机与流转规则

### 5.1 状态定义与语义

| 状态 | 中文 | 语义 | 是否终态 |
| --- | --- | --- | --- |
| `draft` | 草稿 | 申请人尚未提交，可编辑/删除/提交；可被撤回回到此状态 | 否 |
| `pending` | 待审批 | 已提交，**本轮尚未有任何节点通过**，当前节点等待审批人处理 | 否 |
| `approving` | 审批中 | 已有至少一个节点通过，流程流转到后续节点等待处理 | 否 |
| `approved` | 已通过 | 本轮全部节点通过（`approved_at` 写入），等待执行或确认完成/关闭 | 否 |
| `rejected` | 已驳回 | 任一节点驳回，流程终止；可被「关闭」归档，需重新申请请新建工单 | 准终态（仅可 → closed） |
| `executing` | 执行中 | `approved` 后执行人「开始执行」 | 否 |
| `completed` | 已完成 | 执行完成/审批即完成（`completed_at` 写入）；可「关闭」归档 | 准终态（仅可 → closed） |
| `closed` | 已关闭 | 归档终态，不可再变更 | 是 |
| `cancelled` | 已取消 | 申请人/管理员取消，不可再变更 | 是 |

流转规则（唯一来源为 `approval_service.go` 中的受控转移函数；禁止任何接口直接写 `status`）：

- `draft` → `pending`：`submit`
- `pending`/`approving` → `approving`/`approved`：`approve`（若还有下一节点 → `approving`；若是本轮最后一个节点 → `approved` 并写 `approved_at`、`current_node_id=0`）
- `pending`/`approving` → `rejected`：`reject`（当前节点置 `rejected`，其余 `waiting` 节点置 `cancelled`，`current_node_id=0`）
- `pending`/`approving` → `draft`：`withdraw`（申请撤回；本轮未完成节点置 `cancelled`，`current_node_id=0`，`round` 不变；再次提交时 `round+1`）
- `pending`/`approving`/`approved`/`executing` → `cancelled`：`cancel`（写 `cancelled_at`，未完成节点置 `cancelled`）
- `approved` → `executing`：`start-execute`（要求快照 `need_execute='1'`）
- `executing` → `completed`：`complete`（要求 `need_execute='1'`）
- `approved` → `completed`：`complete`（仅当 `need_execute='0'`，审批即完成）
- `approved`/`completed`/`rejected` → `closed`：`close`（写 `closed_at`；若 `need_execute='1'` 且 `approved` 想关闭，仅管理员可操作，语义为「不执行直接关闭」）

### 5.2 操作-人员-状态矩阵

> 「管理员」= 超管（用户 ID=1）或拥有 `ticket:all:list` 权限点的用户（见 5.4）。

| 操作 | 接口 | 允许的当前状态 | 操作人 | 关键前置校验 | 目标状态 | 记录 |
| --- | --- | --- | --- | --- | --- | --- |
| 新建草稿 | `/api/ticket/add` | — | 任何有 `ticket:add` 权限的用户 | 类型存在且启用；`title` 非空；`extra` 为合法 JSON | `draft` | 无（首条记录在 submit 时写） |
| 编辑 | `/api/ticket/edit` | `draft` | 申请人本人 | 同上；不能改 `applicant_id/status/round` | `draft` | 不写流转记录（由 `sys_log` 留痕） |
| 删除 | `/api/ticket/delete` | `draft` | 申请人本人或管理员 | — | 软删除（终） | 不写流转记录 |
| 提交审批 | `/api/ticket/submit` | `draft` | 申请人本人 | 类型启用、流程启用且节点非空、每个节点有合法审批人、每节点至少存在一名可用审批人（见 5.3） | `pending` | `submit` |
| 同意 | `/api/ticket/approve` | `pending` / `approving` | 当前激活节点的匹配审批人（用户或角色） | 节点匹配、自审限制、CAS 成功 | 见 5.1（`approving` 或 `approved`） | `approve` |
| 驳回 | `/api/ticket/reject` | `pending` / `approving` | 当前激活节点的匹配审批人 | 同上 + `comment` 必填 | `rejected` | `reject` |
| 撤回 | `/api/ticket/withdraw` | `pending` / `approving` | 申请人本人 | — | `draft` | `withdraw` |
| 取消 | `/api/ticket/cancel` | `pending` / `approving` / `approved` | 申请人本人或管理员 | `comment`（原因）必填 | `cancelled` | `cancel` |
| 取消（执行中） | `/api/ticket/cancel` | `executing` | 仅管理员 | `comment` 必填 | `cancelled` | `cancel` |
| 开始执行 | `/api/ticket/start-execute` | `approved` | 申请人本人或管理员（需 `ticket:execute` 权限） | 快照 `need_execute='1'` | `executing` | `start_execute` |
| 完成 | `/api/ticket/complete` | `executing`（`need_execute='1'`）或 `approved`（`need_execute='0'`） | 申请人本人或管理员（需 `ticket:complete` 权限） | — | `completed` | `complete`（可带 `result`） |
| 关闭 | `/api/ticket/close` | `approved` / `completed` / `rejected` | 申请人本人或管理员；`approved` 且快照 `need_execute='1'` 时仅管理员 | — | `closed` | `close` |
| 发表评论 | `/api/ticket/comment/add` | 任意（含终态） | 能查看该工单的用户 | `content` 非空且 ≤2000 字 | 不变 | 写 `ops_ticket_comment` |
| 删除评论 | `/api/ticket/comment/delete` | — | 评论作者本人或管理员 | — | 不变 | 软删评论 |

规则补充：

1. 只有 `draft` 可编辑/删除；编辑只允许申请人本人，管理员也不可改内容（管理员可删任意草稿）。
2. `submit` 后类型/流程/标题/内容再不可改；要改只能 `withdraw`（回到草稿）或驳回后新建工单。
3. `rejected` 不能直接重新提交（避免半途状态歧义）；如需再次申请，新建工单。前端在驳回后展示「新建同类工单」快捷入口。
4. 终态 `closed` / `cancelled` 对任何操作都不可变，只允许查看/评论/删除评论。
5. 开始执行与完成默认由「申请人本人或管理员」操作；如需运维工程师代执行，给其授予 `ticket:all:list`（获得管理员数据范围）与 `ticket:execute`（开始执行）、`ticket:complete`（完成）按钮权限即可，不额外引入「执行人」字段。
6. 权限点口径：「开始执行」需 `ticket:execute`，「完成」需 `ticket:complete`，两者互不复用；`detail.actions.canStartExecute` / `canComplete` 分别要求对应权限点，服务层动作方法再校验「申请人或工单管理员 + 状态/快照」条件，接口层由 Casbin 按 6.4 所列权限点拦截。

### 5.3 审批节点流转

- 提交时：按流程模板节点顺序快照写入 `ops_ticket_approval_node`（`round` 为提交后的值），第 1 个节点 `status='active'`，其余 `waiting`；工单 `current_node_id` 指向第 1 个节点，工单状态 `pending`。
- 同意时：当前节点 `status='approved'`、`approver_id/name/comment/acted_at` 写入；若存在下一节点（`seq+1`）→ 下一节点 `active`，工单 `current_node_id` 更新，工单状态 `approving`；否则工单 `approved`（`approved_at`）。
- 驳回时：当前节点 `status='rejected'`；本轮所有 `waiting` 节点置 `cancelled`；工单 `rejected`，`current_node_id=0`。
- 撤回/取消时：本轮所有 `waiting`/`active` 节点置 `cancelled`，`current_node_id=0`。
- 节点审批人的匹配（`actorMatchesNode`）：
  - `approver_type='user'`：`actor.UserId` ∈ `approver_ids`；
  - `approver_type='role'`：`actor.RoleIds`（仅启用角色）∩ `approver_ids` 非空；
  - 自审限制：若 `actor.UserId == ticket.ApplicantId` 且 `ticket.AllowSelfApprove='0'` 且 `actor.IsTicketAdmin == false`，则不匹配（返回「不能审批自己提交的工单」）。工单管理员（`ticket:all:list` 或超管）与 `allow_self_approve='1'` 的类型可自审。
- 提交时的审批人可用性校验（提示性防御，不替代运行时校验）：对每个节点解析候选审批人（`user` 直接取用户；`role` 取 `sys_user_role JOIN sys_role(status='1')` 且用户 `status='1'`、`del_flag='0'`），按上述自审规则排除申请人；若为空 → 提交失败并返回「审批节点『X』没有可用审批人（仅匹配到申请人本人），请调整流程或允许自审」。若一个节点有多个匹配人，只要有一人可用即可（或签）。
- 角色成员变化：待办查询按**当前**用户角色实时匹配（不固化），把用户加入角色后立刻能看到对应待办，移出角色后立即看不到；已产生的审批记录不回改。

### 5.4 数据范围与越权防护

`Actor`（`services/ticket/actor.go`）由请求上下文构造：

```go
type Actor struct {
    UserId        int
    UserName      string
    RoleIds       []int  // 仅启用中的角色（sys_role.status='1'）
    IsSuperAdmin  bool   // UserId == 1
    IsTicketAdmin bool   // IsSuperAdmin || 拥有权限点 ticket:all:list
    Perms         map[string]bool // 权限点集合（含 C 页面与 F 按钮权限点，用于 actions 计算）
}
```

`LoadActor(userId, userName)` 查询 `sys_user_role JOIN sys_role` 取启用角色；再调用 `services/system.GetUserPerms(userId)`（返回该用户启用角色所关联菜单中 `type IN ('C','F')` 的页面与按钮权限点，不含目录 `M`）填充 `Actor.Perms`。`IsTicketAdmin = 超管 || Perms 含 ticket:all:list`；`actions` 计算使用 `HasPerm` 判断 `ticket:execute` / `ticket:complete`（超管旁路）。

| 列表/接口 | 数据范围（服务层强制） |
| --- | --- |
| 我的工单 `mine/page` | 无条件 `applicant_id = actor.UserId`（请求体里的任何 applicant 字段一律忽略） |
| 待我审批 `todo/page` | 工单状态 ∈ (`pending`,`approving`) 且 join 当前激活节点：`(approver_type='user' AND approver_ids LIKE '%,<uid>,%') OR (approver_type='role' AND approver_ids LIKE '%,<rid>,%')`（对 actor 的每个启用角色生成 LIKE 条件）；且非管理员时叠加 `(allow_self_approve='1' OR applicant_id <> <uid>)` |
| 经手记录 `handled/page` | `EXISTS (SELECT 1 FROM ops_ticket_record r WHERE r.ticket_id=t.id AND r.operator_id=<uid> AND r.action IN ('approve','reject'))`，按工单 `updated_at` 倒序 |
| 全部工单 `all/page` | 必须 `actor.IsTicketAdmin`，否则返回 403「仅工单管理员可查看全部工单」 |
| 工单详情 `detail` | `canView` 为真：工单管理员；或申请人本人；或该工单任一节点（历史+当前）的匹配审批人（按用户/角色，含未处理但被指定的）；或 `ops_ticket_record` 中 `operator_id=uid` 且 action ∈(`approve`,`reject`)（经手人）。否则统一返回 403「工单不存在或无权查看」（不区分不存在与无权限，避免探测） |
| 评论 | 与 detail 相同的 `canView` |
| 审批动作 | 必须匹配**当前激活节点**且满足自审限制；非匹配用户返回 400「你不是当前审批人」 |
| 撤回/取消/开始执行/完成/关闭 | 按 5.2 的人员条件判断；非申请人非管理员返回 403 |
| 统计 `stats/*` | 必须 `actor.IsTicketAdmin`（统计页只授予管理员角色），否则返回 403「仅工单管理员可查看工单统计」 |
| 类型/流程管理 | 由 Casbin 权限点控制（`ticket:type:*` / `ticket:flow:*`）；服务层不做额外数据范围 |

前端隐藏按钮不等于权限控制：**所有上述校验必须在服务层执行**，不能只靠接口权限点或前端判断。

### 5.5 并发与幂等

所有状态转移在单个 `models.DB.Transaction` 中完成，按固定顺序：

1. **CAS 更新工单**（乐观锁，条件包含状态、轮次、当前节点）：
   ```go
   res := tx.Model(&models.OpsTicket{}).
       Where("id = ? AND status = ? AND round = ? AND current_node_id = ? AND del_flag = ?",
           id, fromStatus, ticket.Round, ticket.CurrentNodeId, "0").
       Updates(map[string]any{ /* status, current_node_id, current_node_seq, 时间戳字段 */ })
   if res.Error != nil { return res.Error }
   if res.RowsAffected == 0 { return ErrTicketStateChanged } // 前端提示“工单已被处理或状态已变化，请刷新”
   ```
   - `approve` 的 `fromStatus` 可为 `pending`/`approving` 两种，条件写成 `status IN ?`；同一节点并发同意只可能有一个成功。
   - `submit` 条件 `status='draft' AND round=<读到的 round>`（用 `Updates` map 同时 `round = round+1`）。
2. **CAS 更新节点**：`UPDATE ops_ticket_approval_node SET status='approved', ... WHERE id=? AND status='active'`，`RowsAffected==0` 视为已被处理 → 回滚返回冲突。
3. **写流转记录**：`ops_ticket_record` 插入，`dedup_key` 唯一约束兜底：
   - 节点级：`t:<ticketId>:r:<round>:n:<nodeId>:<action>`（approve / reject）
   - 工单级：`t:<ticketId>:r:<round>:<action>`（submit / withdraw / cancel / start_execute / complete / close；`nodeId` 记为 0）
   - 撤回后重提交 `round+1`，不会与上一轮冲突；终态动作不可重复，天然唯一。
   - 唯一键冲突（如重复点击）→ 捕获错误返回「该操作已处理，请刷新」，不写脏数据。
4. **写审批人**（节点 `approve/reject`）：`approver_id/name/comment/acted_at`。

其他幂等/防重：

- 前端按钮提交中 loading 禁用（体验层）；服务层 CAS + 唯一键是最终保障。
- `add` 可重复创建多个草稿（允许）；`submit` 对同一草稿重复点击只有一次成功。
- 重复请求返回明确冲突提示即可，不做复杂的天然幂等设计。

### 5.6 时间戳与 SLA

- 提交（`submit`）：`submitted_at=now`；`due_at = sla_hours>0 ? now+sla_hours : nil`；`sla_hours` 取当时类型值并快照；`approved_at/exec_started_at/completed_at/closed_at/cancelled_at` 不重置。
- 撤回后重新提交：`submitted_at`、`due_at` 重算（以最后一次提交为准），`approved_at` 置空。
- 各终态时间戳只写入一次。
- 超时判定（服务层 DTO 计算，不落冗余列）：
  - `overdue` = 当前状态 ∈ 开放状态 且 `due_at != nil && now > due_at`；
  - `overdueCompleted` = `completed_at != nil && due_at != nil && completed_at > due_at`；
  - 列表筛选 `overdue=true`：`due_at IS NOT NULL AND due_at < now AND status IN ('pending','approving','approved','executing')`（仅未终结的超时工单，便于催办）。
- 超时统计：`overdueOpenCount`（同筛选条件计数）、`overdueCompletedCount`（完成的工单中 `completed_at > due_at`），均按时间窗（`submitted_at` 落入 `[startAt, endAt]`）统计。
- 平均处理时长（小时）= 窗口内 `completed_at != nil` 的工单的 `completed_at - submitted_at` 平均（Go 内聚合）；平均审批时长 = `approved_at != nil` 的工单的 `approved_at - submitted_at` 平均。
- 本期不做超时通知/自动升级，只做标识与统计（后续复用 `services/monitor` 的通知能力）。

### 5.7 提交与工单号生成

`submit` 事务内：

1. 校验（类型启用、流程启用、节点、审批人可用性，见 5.2/5.3）；
2. 生成节点实例（`round = ticket.round + 1`，`seq` 从 1 递增）；
3. CAS 更新工单（`status='pending'`、`round=round+1`、`current_node_id`、`submitted_at`、`due_at`、`flow_id/flow_name`、快照字段）；
4. 写 `submit` 记录。

工单号：`add` 事务内先插入工单（`ticket_no` 临时给唯一占位值，如 `TMP-<随机 16 位十六进制>`），拿到自增 `id` 后立刻 `UPDATE ops_ticket SET ticket_no = ? WHERE id = ?`，格式 `TK<yyyyMMdd>-<id 六位补零>`（如 `TK20261221-000123`），同一事务提交，外部读不到占位值。不用序列/日期计数表，双库通用。

### 5.8 与现有能力的扩展点（本期只留字段/接口，不自动执行）

| 预留点 | 位置 | 本期行为 | 后续接入方式 |
| --- | --- | --- | --- |
| 类型执行器 | `ops_ticket_type.executor` / `exec_config` | 仅保存、展示 | 新增 `services/ticket/executor.go`，定义 `TicketExecutor` 接口（`Execute(ctx, ticket) (refType, refID, result, err)`）并按 `executor` 注册；`approved` 后自动/手动触发，回写 `biz_type`/`biz_id`/`result`，失败可保持在 `executing` 并记录 |
| 主机授权联动 | 预留 `executor='instance_auth'`；关联对象写 `biz_type='instance_auth'`、`biz_id` 或 `extra.instanceIds` | `extra` 保存申请主机列表 | 审批通过后调用 `services/instance` 写 `ops_user_instance_auth`（注意其标志字段风格）并在 `result` 记录 |
| 任务执行联动 | `executor='task'`；`biz_type='task'`，`biz_id=<ops_task_execution.id>` | 手工开始/完成，可把执行记录 ID 写入 `biz_id` | 通过 `services/instance` 任务引擎创建执行并回读 `ops_task_execution.status` 自动完成/失败 |
| SQL 执行联动 | `executor='sql'`；`extra` 存 `{instanceId, db, sql, allowWrite}` | 仅保存 | 审批通过后走 `services/database` 的 SQL 守卫与执行，结果引用 `ops_db_query_log.id` |
| 证书部署联动 | `executor='cert_deploy'`；`biz_type='cert_deploy'`，`biz_id=<ops_cert_deploy_task.id>` | 仅保存 | 复用 `services/cmdb/cert_deploy_service.go` 的预览/确认/部署流程 |
| 通知 | 无 | 无 | 在状态转移成功后发事件，复用 `services/monitor` 的通知渠道（邮件/机器人/Webhook） |

约定：`extra` 始终是 JSON 对象字符串，本期约定模板（前端「扩展信息」折叠区提供占位提示，仅做 JSON 合法性校验，不强制字段）：

```json
// 权限申请
{"instanceIds":[1,2],"keyIds":[3],"account":"ops"}
// 资源申请
{"resourceType":"ecs","spec":"4C8G","quantity":1}
// 故障处理
{"level":"P1","affectedInstanceIds":[1,2]}
// 变更申请
{"changeWindow":"2026-12-22 02:00~04:00","commands":["..."]}
```

---

## 6. 接口清单

### 6.1 通用约定

- 前缀 `/api/ticket`，全部 `POST`，`Content-Type: application/json`，除特别说明外 ID 走请求体。
- 响应沿用 `BaseController`：成功 `{code:200,msg:"success",data:...}`（分页为 `{code,msg,data,total,totalPage,pageNum,pageSize}`）；失败 `{code:<httpStatus>,msg:"中文原因"}`，HTTP 状态码用 400（参数/状态不合法）、403（无权/数据范围外）、409（并发状态变化，沿用 `Failure` 传 409 即可）、500（系统错误）。
- 分页：服务层统一 `pageNum<=0→1`、`pageSize<=0→10`、`pageSize>200→200`（与 `controllers/database` 的 `normalizePage` 一致）。
- 当前用户信息从 gin.Context 的 `userId`/`userName` 取（`BaseController.GetUserId/GetUserName`），**不信任请求体里的操作人字段**。
- 时间参数：`startAt`/`endAt` 为 Unix 秒（int64，`<=0` 表示不限），与 `database/monitor` 风格一致；响应时间为 RFC3339 字符串（Go `time.Time`）。
- 关键字：`keyword` 匹配 `ticket_no` 或 `title`，统一 `LOWER(col) LIKE ?`（入参 `strings.ToLower(strings.TrimSpace(keyword))`）以兼容 PG。

DTO 命名建议：`controllers/ticket/api/ticket_request.go` 与 `ticket_response.go`，结构名 `TicketPageRequest`、`TicketAddRequest`、`TicketActionRequest`、`TicketDetailResponse` 等。

### 6.2 工单类型

| # | 路径 | 权限点 | 入参 | 出参 | 说明 |
| --- | --- | --- | --- | --- | --- |
| 1 | `/api/ticket/type/page` | `ticket:type:list` | `{pageNum,pageSize,keyword,enabled}` | 分页 `TypeRow[]`：`{id,code,name,description,icon,needExecute,allowSelfApprove,executor,execConfig,slaHours,flowId,flowName,sort,enabled,builtin,createdAt,updatedAt}` | keyword 匹配 `name`/`code` |
| 2 | `/api/ticket/type/add` | `ticket:type:add` | `{code,name,description,icon,needExecute,allowSelfApprove,executor,execConfig,slaHours,flowId,sort,enabled}` | `{id}` | code 校验格式与唯一；flowId 必须指向存在的流程；slaHours ≥ 0；executor 必须在枚举内 |
| 3 | `/api/ticket/type/edit` | `ticket:type:edit` | 同 add + `id` | 无 | 所有类型（内置与自定义）的 `code` 创建后均不可改（编辑请求省略 `code` 或与原值相同则保留，不同则拒绝「类型编码创建后不可修改」）；name 未删除内唯一；变更流程只影响后续提交 |
| 4 | `/api/ticket/type/delete` | `ticket:type:delete` | `{id}` | 无 | 内置类型拒绝「内置工单类型不可删除」；存在任意未删除工单引用该类型时拒绝「该类型下已有工单，不可删除，可停用」；否则软删 |
| 5 | `/api/ticket/type/toggle` | `ticket:type:toggle` | `{id,enabled}` | 无 | `enabled` 仅接受 `'1'/'0'` |
| 6 | `/api/ticket/type/options` | `ticket:type:options` | `{}` | `[{id,code,name,needExecute,allowSelfApprove,slaHours,flowId,flowName}]` | 仅启用类型，按 `sort,id` 升序；新建/编辑工单弹框使用 |

### 6.3 审批流程

| # | 路径 | 权限点 | 入参 | 出参 | 说明 |
| --- | --- | --- | --- | --- | --- |
| 7 | `/api/ticket/flow/page` | `ticket:flow:list` | `{pageNum,pageSize,keyword,enabled}` | 分页 `FlowRow[]`：`{id,name,description,enabled,nodes:[{id,seq,name,approverType,approverIds:[int],approverNames:[string],approveMode}],createdAt,updatedAt}` | 每行内联节点（按 seq 升序）；`approverNames` 为解析后的用户名/角色名（用于展示，ID 数组给编辑用） |
| 8 | `/api/ticket/flow/add` | `ticket:flow:add` | `{name,description,enabled,nodes:[{name,approverType,approverIds:[int],approveMode}]}` | `{id}` | nodes 至少 1 个；节点顺序即 seq；`approverIds` 非空且去重；`approverType` ∈ user/role；用户/角色必须存在；`approveMode` 仅允许 `any`；name 唯一 |
| 9 | `/api/ticket/flow/edit` | `ticket:flow:edit` | 同 add + `id` | 无 | 编辑同时把流程改为停用（`enabled='0'`）时复用与 `flow/toggle` 相同的停用校验（被启用中的工单类型引用则拒绝）；保存时事务内硬删旧节点（物理删除，非软删）再插新节点（模板节点不保留历史 ID）；只影响后续提交，在途工单用快照 |
| 10 | `/api/ticket/flow/delete` | `ticket:flow:delete` | `{id}` | 无 | 被任一未删除类型 `flow_id` 引用时拒绝并指出类型名 |
| 11 | `/api/ticket/flow/toggle` | `ticket:flow:toggle` | `{id,enabled}` | 无 | 停用时若被启用中的类型引用则拒绝 |
| 12 | `/api/ticket/flow/options` | `ticket:flow:options` | `{}` | `[{id,name}]` | 启用流程下拉，供类型管理弹框使用 |

> 提示：流程节点选择用户/角色时复用现有系统接口（用户列表 `/api/user/page`、角色列表 `/api/role/list`），不新增接口。配置流程的管理员角色需同时拥有这两个接口的权限（`sys:user:list`、`sys:role:list` 或等价的用户/角色查询权限），否则审批人选择下拉加载会返回 403；现有角色权限体系已覆盖，无需额外新增接口。

### 6.4 工单（我的 / 审批 / 全部 / 动作 / 详情 / 评论）

列表行 `TicketRow` 字段（所有列表接口统一）：

```json
{
  "id": 12, "ticketNo": "TK20261221-000012", "typeId": 1, "typeName": "权限申请",
  "title": "申请 10.0.0.5 主机 ops 账号", "priority": "normal", "status": "approving",
  "applicantId": 7, "applicantName": "zhangsan",
  "currentNodeId": 33, "currentNodeSeq": 1, "currentNodeName": "管理员审批",
  "round": 1, "flowName": "默认一级审批",
  "needExecute": "1", "allowSelfApprove": "0", "slaHours": 24,
  "submittedAt": "...", "approvedAt": null, "execStartedAt": null, "completedAt": null,
  "dueAt": "...", "overdue": false, "overdueCompleted": false,
  "createdAt": "...", "updatedAt": "..."
}
```

> `needExecute` / `allowSelfApprove` / `slaHours` 取自工单表自身的快照字段（草稿创建/编辑时按所选类型写入，提交时按当时类型刷新），列表行**不读取类型当前配置**；`detail` 响应内嵌 `TicketRow`，字段与列表完全一致。

| # | 路径 | 权限点 | 入参 | 出参 | 说明 |
| --- | --- | --- | --- | --- | --- |
| 13 | `/api/ticket/mine/page` | `ticket:mine:list` | `{pageNum,pageSize,status,typeId,keyword,priority,overdue}` | 分页 `TicketRow[]` | 仅 `applicant_id=当前用户`；默认 `created_at` 倒序 |
| 14 | `/api/ticket/todo/page` | `ticket:todo:list` | `{pageNum,pageSize,typeId,keyword,priority}` | 分页 `TicketRow[]` | 待我审批（当前激活节点匹配我，含角色匹配；自审规则过滤）；按 `updated_at` 倒序 |
| 15 | `/api/ticket/handled/page` | `ticket:handled:list` | `{pageNum,pageSize,typeId,status,keyword}` | 分页 `TicketRow[]` | 经手工单（我 approve/reject 过的工单，任一状态） |
| 16 | `/api/ticket/all/page` | `ticket:all:list` | `{pageNum,pageSize,status,typeId,priority,keyword,applicant,overdue,startAt,endAt}` | 分页 `TicketRow[]` | 仅工单管理员；`applicant` 匹配申请人用户名（`LOWER(applicant_name) LIKE`）；`startAt/endAt` 过滤 `created_at` |
| 17 | `/api/ticket/add` | `ticket:add` | `{typeId,title,content,priority,extra,remark}` | `{id,ticketNo}` | 创建草稿；`extra` 留空存 `{}`；`content` ≤ 20000 字 |
| 18 | `/api/ticket/edit` | `ticket:edit` | `{id,typeId,title,content,priority,extra}` | 无 | 仅本人草稿；`typeId` 可改（草稿未绑定流程） |
| 19 | `/api/ticket/delete` | `ticket:delete` | `{id}` | 无 | 仅草稿；申请人本人或管理员；软删 |
| 20 | `/api/ticket/submit` | `ticket:submit` | `{id}` | 无 | 仅本人草稿；失败原因返回可读中文 |
| 21 | `/api/ticket/withdraw` | `ticket:withdraw` | `{id,comment}` | 无 | 仅申请人本人；`pending/approving → draft`；`comment` 可选 |
| 22 | `/api/ticket/cancel` | `ticket:cancel` | `{id,comment}` | 无 | `comment` 必填（原因）；状态规则见 5.2 |
| 23 | `/api/ticket/start-execute` | `ticket:execute` | `{id}` | 无 | 需 `need_execute='1'`；`approved → executing` |
| 24 | `/api/ticket/complete` | `ticket:complete` | `{id,result}` | 无 | `result` 可选 ≤1000 字；状态规则见 5.2 |
| 25 | `/api/ticket/close` | `ticket:close` | `{id,comment}` | 无 | `comment` 可选；状态规则见 5.2 |
| 26 | `/api/ticket/approve` | `ticket:approve` | `{id,comment}` | 无 | `comment` 可选 ≤1000 字；当前节点匹配 + 自审规则 |
| 27 | `/api/ticket/reject` | `ticket:reject` | `{id,comment}` | 无 | `comment` 必填 |
| 28 | `/api/ticket/detail` | `ticket:detail` | `{id}` | `TicketDetailResponse`（见下） | `canView` 校验；含审批节点进度、可执行动作、时间线 |
| 29 | `/api/ticket/comment/add` | `ticket:comment` | `{ticketId,content}` | `{id}` | `canView` 校验；content trim 后非空 ≤2000 |
| 30 | `/api/ticket/comment/delete` | `ticket:comment:delete` | `{id}` | 无 | 作者本人或工单管理员；软删 |

`TicketDetailResponse`（在 `TicketRow` 基础字段上追加；`needExecute` / `allowSelfApprove` / `slaHours` 已由内嵌的 `TicketRow` 提供）：

```json
{
  "content": "...", "extra": "{\"instanceIds\":[1,2]}",
  "remark": "...", "result": "...", "bizType": "", "bizId": "",
  "approvedAt": null, "execStartedAt": null, "completedAt": null, "closedAt": null, "cancelledAt": null,
  "currentNode": { "id": 33, "seq": 1, "name": "管理员审批", "status": "active",
                   "approverType": "role", "approverIds": [1], "approverNames": ["管理员"] },
  "nodes": [
    { "id": 33, "round": 1, "seq": 1, "name": "管理员审批", "approveMode": "any",
      "approverType": "role", "approverIds": [1], "approverNames": ["管理员"],
      "status": "active", "approverId": 0, "approverName": "", "comment": "", "actedAt": null }
  ],
  "timeline": [
    { "kind": "record", "action": "submit", "fromStatus": "draft", "toStatus": "pending",
      "operatorId": 7, "operatorName": "zhangsan", "comment": "", "createdAt": "..." },
    { "kind": "comment", "id": 5, "userId": 7, "userName": "zhangsan", "content": "补充说明", "createdAt": "..." }
  ],
  "timelineTruncated": false,
  "actions": {
    "canEdit": false, "canDelete": false, "canSubmit": false, "canWithdraw": true,
    "canCancel": true, "canApprove": false, "canReject": false,
    "canStartExecute": false, "canComplete": false, "canClose": false,
    "canComment": true, "canDeleteComment": false
  }
}
```

- `nodes` 返回**所有轮次**的节点（按 `round, seq` 升序），前端按轮次分组展示；`currentNode` 仅当前激活节点，可能为 null。
- `timeline` = `ops_ticket_record`（按 `created_at`）与未删除评论合并，按时间升序，最多 500 条（超出时保留最新 500 条并置 `timelineTruncated=true`）。
- `actions` 由服务端按「当前 Actor + 状态 + 快照 + 权限」计算，作为按钮显示的唯一依据（前端仍叠加 `v-auths`）；`canDeleteComment` 表示是否具备删除他人评论的管理权限（`actor.IsTicketAdmin`）。

### 6.5 统计

| # | 路径 | 权限点 | 入参 | 出参 |
| --- | --- | --- | --- | --- |
| 31 | `/api/ticket/stats/overview` | `ticket:stats:view` | `{startAt,endAt,typeId}`（`startAt/endAt` 过滤 `submitted_at`，缺省为全部） | 见下 |
| 32 | `/api/ticket/stats/trend` | `ticket:stats:trend` | `{startAt,endAt,typeId}`（必传时间窗，上限 366 天；服务层以整数秒比较 `endAt-startAt <= 366*86400` 防止超大差值溢出，默认前端给近 30 天） | 见下 |

`overview` 出参：

```json
{
  "total": 120,
  "openCount": 18,
  "completedCount": 76,
  "rejectedCount": 6,
  "cancelledCount": 5,
  "closedCount": 15,
  "overdueOpenCount": 3,
  "overdueCompletedCount": 4,
  "avgApproveHours": 1.8,
  "avgHandleHours": 5.6,
  "byStatus": [{ "status": "draft", "count": 4 }],
  "byType": [{ "typeId": 1, "typeName": "权限申请", "count": 30,
               "overdueCount": 2, "avgApproveHours": 1.2, "avgHandleHours": 4.1 }]
}
```

- `byStatus` 固定返回 9 个状态（无数据为 0），便于前端 ECharts 图例稳定。
- 聚合方式：状态/类型计数用 `GROUP BY`；时长与超时在 Go 内聚合（查询窗口内 `submitted_at, approved_at, completed_at, due_at, status, type_id` 最小列集），避免 `TIMESTAMPDIFF`/`EXTRACT` 方言差异；工单类型名优先取 `ops_ticket_type.name`，类型已删除则用 `ops_ticket.type_name` 快照，保证图表不丢分类。
- 未提供时间窗时统计全量；`startAt/endAt` 同时给时闭区间。

`trend` 出参：

```json
{ "days": ["2026-12-01", "2026-12-02"],
  "created": [3, 5], "completed": [1, 4] }
```

- **新建趋势**按 `created_at` 过滤/分组：`SELECT <DayExpr(created_at)> AS day, COUNT(*) AS cnt FROM ops_ticket WHERE del_flag='0' AND created_at >= ? AND created_at < ? [AND type_id = ?] GROUP BY <DayExpr(created_at)>`（窗口结束端点为 `endAt+1s`，半开区间）。
- **完成趋势**按 `completed_at` 过滤/分组：`SELECT <DayExpr(completed_at)> AS day, COUNT(*) AS cnt FROM ops_ticket WHERE del_flag='0' AND completed_at IS NOT NULL AND completed_at >= ? AND completed_at < ? [AND type_id = ?] GROUP BY <DayExpr(completed_at)>`。
- 日期表达式用 `models.DayExpr(...)`（PostgreSQL 允许按表达式分组，MySQL 同样）。别名 `day`/`cnt` 为小写 snake_case，用 `Scan` 到结构体字段 `gorm:"column:day"` / `gorm:"column:cnt"`（PG 会把未加引号的别名折叠为小写，禁止 camelCase 别名）。
- 后端把窗口内无数据的日期补 0（按本地时区逐日循环，端点用 `time.Unix` 构造，不受 DB 时区影响；366 天窗口按自然日最多覆盖 367 天）。
- 时间窗校验：`startAt/endAt` 必传、`endAt >= startAt`，且 `endAt-startAt` 以 Unix 秒整数比较不超过 `366*24*3600` 秒，避免差值转 `time.Duration` 溢出绕过上限。
- 两个统计接口除 Casbin 权限点（`ticket:stats:view` / `ticket:stats:trend`）外，服务层均额外校验 `actor.IsTicketAdmin`（超管或拥有 `ticket:all:list`），非管理员返回 403「仅工单管理员可查看工单统计」。

---

## 7. 菜单与按钮权限种子清单

在 `services/ticket/menu_seed.go` 定义 `ticketMenuSeeds` 与 `InitTicketMenu()`：

- 结构与 `logs/menu_seed.go` 的 `seed` 一致：`Name, ParentKey, Key, OrderNum, Path, Component, Type, Icon, Perms, RequestUrl, RequestMethod`。
- 逐条按 `name + del_flag='0'` 查重，已存在则跳过；缺失的按 `ParentKey` 取父菜单 ID 创建。**已存在的菜单若 `request_url/request_method` 与种子不一致，按 `database/menu_seed.go` 的做法回填**（升级兼容）。
- 新建的菜单/按钮授予内置管理员角色（`sys_role.id=1`）以及「已拥有其父菜单的角色」（同 `logs/menu_seed.go` 的 `grantLogMenus`），保证按钮不会漏授给已有该模块访问权的角色。
- `main.go` 调用顺序：`ticketService.InitTicketMenu()` 必须在 `systemService.SyncRolePolicies()` 之前。
- `Type`：`M` 目录、`C` 页面、`F` 按钮；按钮的 `Component/Path` 留空、`KeepAlive=false`。
- `Name` 全局唯一（`sys_menu.name` 有唯一索引），按钮统一带「工单」前缀避免与已有菜单重名。
- 页面 `Icon` 只使用仓库现有种子出现过的 Element Plus 图标名（`ele-*`）。

| # | 名称 | 父级 Key | 类型 | 排序 | Path | Component | perms | request_url | Method | Icon |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 工单中心 | — | M | 11 | `/ticket` | `layout/routerView/parent` | | | | `ele-Ticket` |
| 2 | 我的工单 | ticket | C | 1 | `/ticket/mine` | `ticket/mine/index` | `ticket:mine:list` | `/api/ticket/mine/page` | POST | `ele-Document` |
| 3 | 新建工单 | mine | F | 1 | | | `ticket:add` | `/api/ticket/add` | POST | |
| 4 | 编辑工单 | mine | F | 2 | | | `ticket:edit` | `/api/ticket/edit` | POST | |
| 5 | 删除工单 | mine | F | 3 | | | `ticket:delete` | `/api/ticket/delete` | POST | |
| 6 | 提交工单审批 | mine | F | 4 | | | `ticket:submit` | `/api/ticket/submit` | POST | |
| 7 | 工单撤回 | mine | F | 5 | | | `ticket:withdraw` | `/api/ticket/withdraw` | POST | |
| 8 | 工单取消 | mine | F | 6 | | | `ticket:cancel` | `/api/ticket/cancel` | POST | |
| 9 | 工单开始执行 | mine | F | 7 | | | `ticket:execute` | `/api/ticket/start-execute` | POST | |
| 10 | 工单完成 | mine | F | 8 | | | `ticket:complete` | `/api/ticket/complete` | POST | |
| 11 | 工单关闭 | mine | F | 9 | | | `ticket:close` | `/api/ticket/close` | POST | |
| 12 | 工单类型下拉 | mine | F | 10 | | | `ticket:type:options` | `/api/ticket/type/options` | POST | |
| 13 | 工单详情 | mine | F | 11 | | | `ticket:detail` | `/api/ticket/detail` | POST | |
| 14 | 发表工单评论 | mine | F | 12 | | | `ticket:comment` | `/api/ticket/comment/add` | POST | |
| 15 | 删除工单评论 | mine | F | 13 | | | `ticket:comment:delete` | `/api/ticket/comment/delete` | POST | |
| 16 | 待我审批 | ticket | C | 2 | `/ticket/todo` | `ticket/todo/index` | `ticket:todo:list` | `/api/ticket/todo/page` | POST | `ele-AlarmClock` |
| 17 | 同意工单审批 | todo | F | 1 | | | `ticket:approve` | `/api/ticket/approve` | POST | |
| 18 | 驳回工单审批 | todo | F | 2 | | | `ticket:reject` | `/api/ticket/reject` | POST | |
| 19 | 经手工单 | todo | F | 3 | | | `ticket:handled:list` | `/api/ticket/handled/page` | POST | |
| 20 | 全部工单 | ticket | C | 3 | `/ticket/all` | `ticket/all/index` | `ticket:all:list` | `/api/ticket/all/page` | POST | `ele-Tickets` |
| 21 | 工单统计 | ticket | C | 4 | `/ticket/stats` | `ticket/stats/index` | `ticket:stats:view` | `/api/ticket/stats/overview` | POST | `ele-DataLine` |
| 22 | 工单趋势统计 | stats | F | 1 | | | `ticket:stats:trend` | `/api/ticket/stats/trend` | POST | |
| 23 | 工单类型 | ticket | C | 5 | `/ticket/type` | `ticket/type/index` | `ticket:type:list` | `/api/ticket/type/page` | POST | `ele-PriceTag` |
| 24 | 新增工单类型 | type | F | 1 | | | `ticket:type:add` | `/api/ticket/type/add` | POST | |
| 25 | 编辑工单类型 | type | F | 2 | | | `ticket:type:edit` | `/api/ticket/type/edit` | POST | |
| 26 | 删除工单类型 | type | F | 3 | | | `ticket:type:delete` | `/api/ticket/type/delete` | POST | |
| 27 | 启停工单类型 | type | F | 4 | | | `ticket:type:toggle` | `/api/ticket/type/toggle` | POST | |
| 28 | 审批流程下拉 | type | F | 5 | | | `ticket:flow:options` | `/api/ticket/flow/options` | POST | |
| 29 | 审批流程 | ticket | C | 6 | `/ticket/flow` | `ticket/flow/index` | `ticket:flow:list` | `/api/ticket/flow/page` | POST | `ele-Share` |
| 30 | 新增审批流程 | flow | F | 1 | | | `ticket:flow:add` | `/api/ticket/flow/add` | POST | |
| 31 | 编辑审批流程 | flow | F | 2 | | | `ticket:flow:edit` | `/api/ticket/flow/edit` | POST | |
| 32 | 删除审批流程 | flow | F | 3 | | | `ticket:flow:delete` | `/api/ticket/flow/delete` | POST | |
| 33 | 启停审批流程 | flow | F | 4 | | | `ticket:flow:toggle` | `/api/ticket/flow/toggle` | POST | |

共 1 个目录 + 6 个页面 + 26 个按钮 = 33 条种子；接口与种子一一对应（32 个接口 + 1 个目录）。

### 7.1 权限点 → 接口对应（Casbin）

- Casbin 策略由 `request_url + request_method` 生成，同一 URL 对应多个按钮时按 URL 去重（`system.policiesOfMenus` 已处理）；本设计每个接口恰好一个种子，不存在一 URL 多权限点。
- `ticket:all:list` 既是「全部工单」页面权限，也是服务层管理员数据范围判定的权限点（通过 `GetUserPerms` 读取）。若未来拆分，必须同步修改 `services/ticket/actor.go` 与本文档。
- 超管（用户 ID=1）在 Casbin 中间件直接放行；前端 `v-auths` 指令对 `id=1`/`username=admin` 有旁路；但**路由菜单仍需被授予**（种子已授予管理员角色 `id=1`，超管通常拥有该角色；若某超管账号没有角色 1，需要手工授予菜单）。

### 7.2 角色最小授权矩阵

> 审批动作接口受 Casbin 保护，因此「节点配置为角色 A」时，**必须同时把 待我审批页面 + 同意/驳回按钮授权给角色 A**，否则服务层虽然认定其是审批人，请求仍会在 Casbin 被 403 拦截。流程节点配置弹框需要显示这条提示。

| 使用场景 | 需要的菜单/按钮（在角色权限树中勾选） |
| --- | --- |
| 普通申请人（所有员工） | 目录 `工单中心` → 我的工单（页面）+ 新建工单 / 编辑工单 / 删除工单 / 提交工单审批 / 工单撤回 / 工单取消 / 工单开始执行 / 工单完成 / 工单关闭 / 工单类型下拉 / 工单详情 / 发表工单评论 / 删除工单评论（按需） |
| 审批人角色（如部门主管、DBA 审批角色） | 待我审批（页面）+ 同意工单审批 + 驳回工单审批 + 经手工单；另加「工单详情」「发表工单评论」（按钮位于我的工单下，勾按钮即可，不必勾我的工单页面） |
| 工单管理员（运维负责人） | 全部工单（页面）+ 我的工单下的 工单详情 / 发表工单评论 / 删除工单评论 / 工单取消 / 工单关闭 / 工单开始执行 / 工单完成 / 工单类型下拉 + 待我审批整组 |
| 工单配置管理员 | 工单类型（页面）+ 新增/编辑/删除/启停类型 + 审批流程下拉；审批流程（页面）+ 新增/编辑/删除/启停流程 |
| 报表查看者 | 工单统计（页面）+ 工单趋势统计；同时需要具备 `ticket:all:list` 权限点（统计接口服务层校验 `IsTicketAdmin`，可通过授予「全部工单」页面满足） |
| 超管（id=1） | 全量放行；种子已把全部菜单授予角色 1 |

> 补充权限说明：
> - 配置流程审批人时，选择指定用户 / 角色依赖现有系统接口 `/api/user/page`、`/api/role/list` 的接口权限（`sys:user:list`、`sys:role:list` 或等价的用户/角色查询权限）；未授予时审批人选择下拉加载会返回 403。该权限与工单菜单权限相互独立。
> - 统计页/统计接口需要 `ticket:all:list`（工单管理员判定 `actor.IsTicketAdmin`）：除授予「工单统计」页面与「工单趋势统计」按钮外，还需具备 `ticket:all:list`（通常通过授予「全部工单」页面满足），否则 `stats/*` 返回 403。
> - 服务层权限点判定统一使用 `services/system.GetUserPerms(userId)`（返回用户启用角色下 `type IN ('C','F')` 的页面 + 按钮权限点）：`Actor.IsTicketAdmin` 依据其是否包含 `ticket:all:list`；`detail.actions` 的 `canStartExecute` / `canComplete` 依据是否包含 `ticket:execute` / `ticket:complete`。

---

## 8. 前端页面与交互

### 8.1 通用说明

- API 层 `ops-go-ui/src/api/ticket/index.ts` 导出 `useTicketApi()`，方法以 `/api/ticket/...` 一一对应（参考 `api/database/index.ts`）。
- 类型定义加在 `src/types/views.d.ts`：`RowTicketTypeItem`（工单类型行）、`RowTicketFlowType`、`TicketDetailType` 等；字典放 `views/ticket/components/dict.ts`：
  - 状态：`draft 草稿(info)`、`pending 待审批(warning)`、`approving 审批中(primary)`、`approved 已通过(success)`、`rejected 已驳回(danger)`、`executing 执行中(warning)`、`completed 已完成(success)`、`closed 已关闭(info)`、`cancelled 已取消(info)`；
  - 优先级：`low 低`、`normal 普通`、`high 高`、`urgent 紧急`；
  - 动作：`submit 提交`、`approve 同意`、`reject 驳回`、`withdraw 撤回`、`cancel 取消`、`start_execute 开始执行`、`complete 完成`、`close 关闭`。
- 所有按钮：`v-auths="['ticket:xxx']"` + 状态条件（与服务端 `actions` 语义一致，服务端仍兜底）。时间统一本地化展示；`overdue=true` 在行上显示红色「已超时」标签，`overdueCompleted=true` 显示橙色「超时完成」标签。
- 跳转/刷新：审批/状态动作成功后同时刷新列表和详情抽屉；`detail` 接口返回 `actions`，详情抽屉底部按钮完全由它决定显隐（并叠加 `v-auths`）。
- 空态：列表无数据时显示引导文案（如「暂无工单，点击『新建工单』发起」）；无权限页由动态路由保证不挂载。

### 8.2 我的工单 `views/ticket/mine/index.vue`

- 筛选区：状态下拉、类型下拉（`type/options`）、优先级、关键字（工单号/标题）、「仅看超时」开关、查询/重置；右上角「新建工单」按钮（`ticket:add`）。
- 表格列：工单号、标题（点击打开详情）、类型、状态（tag）、优先级、当前节点、提交时间、SLA 截止（超时标红）、操作列（按行状态显示：查看详情 / 编辑 / 删除 / 提交审批 / 撤回 / 取消 / 开始执行 / 完成 / 关闭）。
- 行操作对应关系（仅控制显隐，最终以服务端为准）：
  - `draft`：编辑、删除、提交审批
  - `pending`/`approving`：撤回、取消、查看详情
  - `approved`：开始执行（`needExecute='1'`）/ 完成（`needExecute='0'`）、取消、关闭（仅管理员时展示）、查看详情
  - `executing`：完成、取消（仅管理员）、查看详情
  - `completed`：关闭、查看详情
  - `rejected`：关闭、查看详情（另提供「新建同类工单」快捷入口）
  - `closed`/`cancelled`：查看详情
- 新建弹框 `components/formDialog.vue`：类型（启用类型下拉，选择后展示提示：需执行/自审规则/流程名/SLA）、标题、正文（textarea）、优先级、扩展信息（折叠的 JSON textarea + 所选类型对应模板占位）、备注；按钮「保存草稿」「保存并提交」（先 `add` 再 `submit`，`submit` 失败时保留草稿并提示原因）。编辑时类型可改（草稿阶段）。
- 分页组件沿用项目现有 `el-pagination` 写法。

### 8.3 待我审批 `views/ticket/todo/index.vue`

- 页签：`待我审批`（调用 `todo/page`）与 `经手记录`（调用 `handled/page`，权限 `ticket:handled:list`，无权限时隐藏该页签）。
- 筛选：类型、优先级、关键字；表格列：工单号、标题、类型、申请人、状态、当前节点、提交时间、SLA 截止（超时标红）、操作。
- 操作：`待我审批` 页签中显示「同意」「驳回」「查看详情」；点击同意/驳回打开 `components/approveDialog.vue`（展示工单摘要+当前节点+申请人+审批意见 textarea；驳回时意见必填；按钮 loading；成功后关闭弹框、刷新列表与详情）；`经手记录` 页签仅「查看详情」。审批后工单仍在经手列表里可查。
- 冲突处理：接口返回冲突（状态已变化/已被他人处理）时提示并刷新列表。

### 8.4 全部工单 `views/ticket/all/index.vue`

- 仅管理员可见（菜单授权 + 服务端校验）。
- 筛选：状态、类型、优先级、申请人、关键字、创建时间范围、仅看超时；表格列同我的工单 + 申请人列；操作：查看详情 + 与我的工单共用的管理动作（取消/关闭/开始执行/完成，按权限与状态）。本页不提供编辑；删除他人草稿按 `ticket:delete` 权限与 `actions.canDelete` 在详情抽屉提供（列表不放删除按钮）。

### 8.5 工单详情抽屉 `views/ticket/components/detailDrawer.vue`

- 入参 `ticketId`（打开时调用 `detail`）；顶部：工单号、标题、状态 tag、优先级、类型、申请人、SLA（截止时间/是否超时/已用时）。
- 区块：
  1. **基本信息**：正文、扩展信息（JSON 美化展示，非法 JSON 原样文本）、关联对象（`bizType/bizId`，预留展示）。
  2. **审批进度**：按轮次展示 `nodes`（轮次标题「第 N 轮」；每节点显示节点名、审批人（用户/角色解析后的名字）、状态、处理人、意见、处理时间）；当前轮当前节点高亮。`el-steps` 可表达单轮串行进度，多轮用折叠面板/分段。
  3. **时间线**：`timeline` 按 `el-timeline` 展示 record（动作中文、操作人、时间、意见、状态变化）与 comment（评论气泡，作者本人或管理员可删）。
  4. **评论输入**：底部 textarea +「发表评论」按钮（`ticket:comment`）；`canComment=false` 时隐藏。
- 底部动作区：按 `actions` 显示 提交审批 / 撤回 / 取消 / 开始执行 / 完成 / 关闭 / 同意 / 驳回；点击逻辑复用列表动作与审批弹框（在抽屉内完成审批时，`approveDialog` 需要能带 `ticketId` 与模式；或者详情页调用同一个组件并传入工单摘要）。
- 关闭抽屉后 emit `refresh` 通知父列表刷新。

### 8.6 工单类型 `views/ticket/type/index.vue` + `dialog.vue`

- 表格列：ID、名称、编码、需执行（tag）、允许自审、审批流程、SLA（小时）、排序、内置、启停开关（`ticket:type:toggle`）、操作（修改/删除；内置类型隐藏删除按钮）。
- 弹框字段：编码创建后不可修改（内置与自定义类型一致，编辑时禁用）、名称、说明、图标（可选）、是否需要执行（radio 是/否）、允许申请人自审（radio 是/否，默认否，旁注说明）、审批流程（启用流程下拉，`flow/options`，必选）、SLA 小时（数字 ≥0，0 为不限）、排序、执行器（下拉：无/主机授权/任务执行/SQL 执行/证书部署，预留；选择非 `none` 时显示提示「本期仅保存配置，不会自动执行」）、执行器参数（JSON textarea，可选）、启用开关、备注。
- 保存校验：编码格式、名称必填、流程必选；失败按接口 msg 提示。

### 8.7 审批流程 `views/ticket/flow/index.vue` + `dialog.vue`

- 表格列：名称、说明、节点概览（如「1. 管理员审批（角色：管理员） → 2. 运维负责人（用户：张三）」）、启停开关（`ticket:flow:toggle`）、操作（修改/删除）。
- 弹框：名称、说明、启用开关；节点列表（可增删、上移/下移，顺序即 seq）：
  - 节点名称（必填）
  - 审批人类型：指定用户 / 指定角色（radio）
  - 审批人（多选）：用户用 `/api/user/page` 搜索选择；角色用 `/api/role/list` 选择；提交时传 ID 数组，后端存为 `",id1,id2,"`
  - 审批模式：固定「或签（任一审批人同意即通过）」；「会签」置灰并提示「后续支持」
- 弹框底部提示：**「节点审批人配置为某个角色时，请到『角色管理』把『待我审批』页面及『同意/驳回』按钮授权给该角色，否则该角色用户看不到待办且接口会被拒绝。」**

### 8.8 工单统计 `views/ticket/stats/index.vue`

- 仅管理员可见。
- 顶部筛选：时间范围（快捷：近 7/30/90 天 + 自定义）、类型下拉；右上角「查询」。
- 概览指标卡：工单总数、处理中（open）、已完成、已驳回、已取消、未终结超时数、超时完成数、平均审批时长、平均处理时长。
- 图表（ECharts，沿用 `views/database/monitor` 的封装方式）：
  - 按状态分布（饼图/横向条形图，状态字典着色）；
  - 按类型分布（柱状图：数量，可切换显示平均处理时长）；
  - 每日新建 / 完成趋势（折线图，来自 `stats/trend`，X 轴 `days`，两条 series）。
- 按类型明细表：类型、工单数、超时数、平均审批时长（h）、平均处理时长（h）。
- 无趋势权限时隐藏趋势图并提示；无数据时显示空态。

---

## 9. 实现要点（给后端 / 前端的硬约束）

### 9.1 后端

1. **模型与注册**：7 个模型文件；`OpsTicket` 等嵌入 `models.Base`；`TableName()` 返回本文表名；`models/setup.go` 的 `MigrateTables()` 追加；`sql/ops-go.sql`、`sql/ops-go-pg.sql` 按 `AGENTS.md` 约定手工补入 7 张表 DDL（AutoMigrate 是运行期建表来源，快照仅用于全新环境）。
2. **标志列**：`enabled`、`builtin`、`need_execute`、`allow_self_approve`、`del_flag` 以及接口里的 `enabled` 入参，Go 侧一律 `string` 传 `'0'/'1'`（PG 下 `varchar` 列绑定 int 会报 `unable to encode ... for text (OID 25)`）。
3. **不使用 MySQL 专有语法**：不用 `DATE_FORMAT`（用 `models.DayExpr`）、不用 `TIMESTAMPDIFF/UNIX_TIMESTAMP/IFNULL`（`COALESCE` 可移植）、不用反引号（用 `models.QuotedIdent` 或 GORM 条件）、不用 `JSON_CONTAINS`/`->>`。`approver_ids` 匹配用 `LIKE`；关键字用 `LOWER(col) LIKE ?`。
4. **别名**：手写 SQL 的 `SELECT ... AS day/cnt/status` 等别名必须小写 snake_case，扫入结构体用 `gorm:"column:xxx"`。
5. **路由**：`routers/ticket_router.go` 的 `Setup(r *gin.RouterGroup)` 注册 32 个静态 POST；`routers/router.go` 中实例化并调用；Controller 内 `normalizePage` 与错误码处理沿用 `controllers/database/database_controller.go` 的风格。
6. **事务与 CAS**：第 5.5 节的条件 UPDATE，必须检查 `RowsAffected`；事务内失败回滚并返回可读错误；`dedup_key` 唯一索引兜底。
7. **数据范围**：第 5.4 节全部由服务层用 `Actor` 判定；查询条件从 `ctx` 取当前用户构造，忽略请求体中的身份字段。
8. **菜单与策略顺序**：`InitTicketMenu()` 在 `main.go` 中位于 `systemService.SyncRolePolicies()` 之前；种子幂等、回填 request_url；新建菜单授予管理员角色及拥有父菜单的角色。
9. **操作日志**：无需新增中间件；`/api/ticket/*` 自动记入 `sys_log`（`oper_module=ticket`）。建议在 `models/sys_log.go` 的 `postOperType` 增加 `approve/reject/withdraw/cancel/submit/complete/close/start-execute` → `"edit"`。审批意见/正文不涉及口令脱敏，但 `extra` 中不要放密码/密钥（文档约定并在界面提示）。
10. **历史数据/兼容**：全新功能，无存量数据迁移；种子对空库和存量库都安全（按名称查重）。
11. **并发读一致性**：`detail` 读取工单、节点、记录、评论时用只读查询即可（单事务快照非必须）；`actions` 以读取到的状态计算，前端以动作接口结果为准。
12. **索引补齐**：`main.go` 启动时 `InitTicketBaseData()`（内部调用 `ensureTicketIndexes()`）先于 `InitTicketMenu()` 与 `SyncRolePolicies()` 执行；存量库旧的单列索引会被幂等删除并重建为 `(ticket_id, created_at)` 复合索引。

### 9.2 前端

1. 页面文件必须实际存在，路径与第 7 节 `Component` 完全一致（`ticket/mine/index` 等），否则 `backEnd.ts` 的 `dynamicImport` 匹配不到组件。
2. 按钮权限用 `v-auths="['...']"`（与项目一致），不要用 `v-auth`；列表/详情按钮叠加状态判断，以服务端 `detail.actions` 为准。
3. 所有请求放 `api/ticket/index.ts`，统一 `method: 'post'`。
4. 审批后/状态变化后必须刷新：列表 + 详情抽屉；遇到 403/409 提示并刷新。
5. 详情抽屉的 `extra`、`execConfig` 是 JSON 字符串：展示前 `JSON.parse`，失败则原样显示；提交时前端校验 JSON 合法性（空串允许，后端存 `{}`）。
6. 角色菜单授权提示（8.7）必须出现在审批流程配置弹框中。

---

## 10. 测试点与验收标准

### 10.1 单元测试（建议 `services/ticket/*_test.go`；纯函数不依赖 DB，DB 用例需 `.env` 可达，与项目现有测试一致）

1. **状态机纯函数**：`actionsFor` / `canApprove` / `canWithdraw` / `canCancel` / `canStartExecute` / `canComplete` / `canClose` 的矩阵覆盖（9 状态 × 申请人/审批人/管理员/无关用户 × 类型标志组合）。
2. **审批人匹配**：`CanonicalIDs`（`",1,5,"` 规范化、去重、空值）、`ContainsID`（边界：`1` 不匹配 `11`）、角色匹配（启用/禁用角色）、自审规则（申请人 + allowSelfApprove 0/1 + 管理员身份）。
3. **提交校验**：无流程/流程停用/无节点/节点审批人为空/节点仅匹配申请人且不允许自审 → 返回可读错误；正常生成节点快照、`round+1`、`due_at` 计算（sla_hours 0/24）。
4. **状态转移**：每类动作的 `from→to`、时间戳写入与清空（撤回后重提交重算 `due_at`/清 `approved_at`）、`current_node_id` 变化。
5. **幂等键**：同节点同动作重复生成相同 `dedup_key`；不同轮次不同；`withdraw` 后重提交不冲突。
6. **数据范围**：`todo` 查询条件构造（用户/角色/多角色/无角色/自审过滤）；`handled` 的 EXISTS 条件；`mine` 强制 applicant；`all` 非管理员拒绝。
7. **统计**：按状态补零、按类型聚合、平均时长计算（含除零、无完成工单）、超时数量（未终结 + 完成超时）、趋势补零。
8. **评论/时间线**：合并排序、截断 500 条、软删过滤。
9. **类型/流程校验**：编码格式、内置类型不可删、有工单的类型不可删、被引用流程不可删/停用、会签参数被拒绝。

### 10.2 接口/联调测试点

| 类别 | 用例 |
| --- | --- |
| 生命周期 | 新建草稿 → 编辑 → 提交 → 第 1 级同意 → 第 2 级同意 → 开始执行 → 完成 → 关闭；每步校验状态、时间戳、时间线记录 |
| 驳回 | 任一节点驳回 → `rejected`；其余节点 `cancelled`；`comment` 必填；之后不可提交/同意，仅可关闭/评论 |
| 撤回 | 审批中撤回 → `draft`；再提交生成 `round=2` 节点；历史节点仍可查；第 1 轮 `withdraw` 记录保留 |
| 取消 | 申请人取消 `pending/approving/approved`；管理员取消 `executing`；终态后任何操作返回明确错误 |
| 并发同意 | 两个审批人同时同意同一节点：仅一个成功，另一个返回冲突「已被处理」；用并发请求/重复提交验证节点只审批一次 |
| 重复提交 | 同一草稿并发两次 submit：仅一次成功，另一返回状态变化 |
| 越权 | 非审批人调用 approve → 400；非申请人调用 edit/delete/withdraw/start-execute/complete → 403；其他用户 detail → 403「工单不存在或无权查看」；非管理员 all/page、stats → 403；审批人校验角色变更后的待办可见性 |
| 自审 | `allow_self_approve='0'` 时申请人本人（非管理员）作为节点审批人无法通过；管理员可自审；提交时仅匹配申请人 → 提交失败 |
| 数据范围 | 申请人 mine 只看到自己；审批人 todo 仅当前节点且非自审；经手列表包含已审批工单；管理员全部可见；mine 传 applicant 参数无效 |
| 类型管理 | 新增/编辑/删除/启停；内置类型不可删；有工单类型不可删；禁用类型后新建/提交被拒，存量工单不受影响；修改流程只影响后续提交 |
| 流程管理 | 节点顺序、用户/角色审批人、多审批人；修改流程不影响在途工单（快照）；删除被引用流程被拒；停用被启用类型引用流程被拒 |
| 评论/时间线 | 有权限用户评论；无权限用户评论被拒；删除他人评论仅管理员；时间线顺序与截断 |
| SLA/统计 | 构造 `due_at` 已过期数据：列表 `overdue=true` 只命中未终结工单；overview 计数正确；avgApprove/avgHandle 手算核对；trend 按天补零 |
| 操作日志 | 调用审批/取消等接口后 `sys_log` 有记录，`oper_module=ticket`、`oper_type` 合理、敏感标记正确 |
| 双驱动 | 同一套用例在 MySQL 与 PostgreSQL 下各跑一遍（重点：LIKE 匹配、GROUP BY 日期表达式、时间比较、唯一索引冲突、`enabled` 字符串绑定） |
| 菜单/权限 | 启动后菜单 33 条齐全、`request_url` 与路由一致、重复启动幂等；管理员角色自动获得；`SyncRolePolicies` 后非超管授权角色可调对应接口；`v-auths` 按钮显示正确 |

### 10.3 验收标准

- [ ] 4 个内置工单类型存在且可配置；类型/流程管理页可完成增改删启停，校验规则生效。
- [ ] 完整生命周期在界面上可走通，每个状态只出现合法按钮；服务端对所有动作做状态与人员校验。
- [ ] 多级串行审批按配置执行，用户/角色审批人均可匹配，审批意见与时间线完整。
- [ ] 5 类数据范围（申请人/审批人待办/经手/管理员/无权限）均符合 5.4 节。
- [ ] 并发重复操作不产生双审批/双状态迁移/重复记录。
- [ ] 列表/详情超时标识与统计数字可手工核对；平均时长计算正确。
- [ ] 菜单 33 条、32 个接口权限点与种子清单一致，普通角色经授权可用，未授权被 403。
- [ ] MySQL 与 PostgreSQL 两种驱动下核心链路（新建→审批→完成→统计）通过。
- [ ] `go build ./...`、`go vet ./...`、`go test ./services/ticket/...` 通过；前端 `npm run build` 通过。

---

## 11. 分期范围

### 本期（P0，按本文档实施）

- 7 张表 + AutoMigrate 注册 + DDL 快照补录。
- 4 个内置类型 + 默认审批流程种子；类型 CRUD/启停/下拉；流程 CRUD/启停/下拉（串行节点，用户/角色审批人，或签）。
- 工单完整生命周期：草稿/编辑/删除/提交/同意/驳回/撤回/取消/开始执行/完成/关闭。
- 审批节点实例快照；时间线（流转记录 + 评论）；数据范围；管理员全部视图；SLA 截止时间、超时标识与筛选；基础统计（状态/类型/趋势/时长/超时）。
- 菜单与权限种子 33 条、32 个接口；前端 6 个页面 + 共享组件。
- 扩展字段预留：`executor/exec_config`、`biz_type/biz_id/extra`，不接入自动执行。
- 单测：状态机/审批人匹配/校验/统计/权限纯函数为主。

### 后续（P1/P2）

1. **通知与催办**：状态变更事件通知（复用 `services/monitor` 的邮件/机器人/Webhook 渠道）；待办超时提醒、超时升级（定时评估器，复用现有 ticker 服务模式）。
2. **审批增强**：会签（all，需要按审批人记录表扩展为每审批人一条）、条件分支、转交/加签/代审/抄送、批量审批、审批人离职/角色变更后的兜底。
3. **执行器自动联动**：主机授权（`ops_user_instance_auth`）、任务执行（`ops_task_execution`）、SQL 执行、证书部署（`ops_cert_deploy_task`）执行器与结果回写；失败重试与人工介入。
4. **表单与附件**：类型自定义字段（`form_schema` JSON）、附件上传（复用文件/SFTP 能力）、审批意见模板。
5. **导出与报表**：工单 CSV/Excel 导出、按月报表、SLA 达成率。
6. **体验**：消息中心站内信、工单搜索高级筛选、移动端适配。

---

## 12. 风险与注意事项

1. **Casbin 与动态审批人的衔接**：审批人是运行时数据，但接口权限仍由 Casbin 的「角色-菜单」决定。配置角色审批人时必须同时授权「待我审批」页面与同意/驳回按钮，否则 403。这是最容易踩的坑，前端流程配置弹框必须提示，交付时在权限矩阵中写清（7.2 节）。
2. **按钮散布导致授权遗漏**：`detail`/`comment` 等通用按钮放在「我的工单」下，给「待我审批」「全部工单」角色授权时需额外勾选。若不接受这种复杂度，后续可改为把通用接口加入 `middleware.AuthenticatedOnlyPaths` 并在服务层严格校验（本期不采用，保持全量 Casbin 一致）。
3. **`ticket:all:list` 双重职责**：既控制页面又作为服务层管理员数据范围判定的权限点；修改权限点时必须同步 `services/ticket/actor.go`。
4. **节点无可用审批人导致卡单**：角色成员变化、用户被禁用/删除或节点仅匹配申请人（禁止自审）时，待办可能无人可处理。本期提供管理员取消/关闭兜底；提交时做可用性校验降低概率；后续加通知与转办。
5. **并发与幂等**：必须用条件 UPDATE + `RowsAffected` + `dedup_key` 唯一索引；不能先读后无条件写。前端重复点击只是次要保障。
6. **双驱动**：特别注意 `LIKE` 大小写、日期分组表达式、时间差计算、别名大小写、varchar 标志列传字符串。`stats` 的时长聚合避免写方言 SQL。
7. **审计与敏感信息**：`sys_log` 会记录请求体；`extra` 中不要存放密码/密钥/私钥等敏感内容（界面提示）；审批意见可能含敏感信息，`sys_log` 已有统一存储，不额外脱敏。
8. **菜单命名唯一**：`sys_menu.name` 全局唯一，种子里按钮名统一带「工单」前缀避免与已有菜单冲突；若后续新增种子，保持唯一。
9. **统计性能**：本期 `stats` 的时长在 Go 内聚合，按 `submitted_at` 窗口查最小列集；工单量很大时应加预聚合或迁移到带索引的聚合 SQL，并在文档中标注。
10. **快照语义**：类型、流程、节点审批人、SLA、`need_execute`、`allow_self_approve` 在提交时快照到工单/节点实例，确保后续配置变更不影响在途工单；实现时务必复制而不是只存 ID。

---

## 附录 A：种子与内置流程（实现参考）

```go
// services/ticket/type_service.go 中调用的内置类型种子（示例）
builtinTypes := []models.OpsTicketType{
    {Code: "permission", Name: "权限申请", SlaHours: 24, Sort: 1, NeedExecute: "1", AllowSelfApprove: "0", Executor: "none", Enabled: "1", Builtin: "1"},
    {Code: "resource",   Name: "资源申请", SlaHours: 48, Sort: 2, NeedExecute: "1", AllowSelfApprove: "0", Executor: "none", Enabled: "1", Builtin: "1"},
    {Code: "incident",   Name: "故障处理", SlaHours: 8,  Sort: 3, NeedExecute: "1", AllowSelfApprove: "0", Executor: "none", Enabled: "1", Builtin: "1"},
    {Code: "change",     Name: "变更申请", SlaHours: 24, Sort: 4, NeedExecute: "1", AllowSelfApprove: "0", Executor: "none", Enabled: "1", Builtin: "1"},
}
// 默认流程「默认一级审批」节点：{Seq:1, Name:"管理员审批", ApproverType:"role", ApproverIds:",1,", ApproveMode:"any"}
// 内置类型 flow_id = 0 时回填为该默认流程 ID；类型按 code 查重（存在则跳过，不覆盖管理员修改过的字段）
```

## 附录 B：前端 API 方法清单（`ops-go-ui/src/api/ticket/index.ts`）

```ts
useTicketApi() => {
  // 类型
  getTypePage, addType, editType, deleteType, toggleType, getTypeOptions,
  // 流程
  getFlowPage, addFlow, editFlow, deleteFlow, toggleFlow, getFlowOptions,
  // 工单
  getMinePage, getTodoPage, getHandledPage, getAllPage,
  addTicket, editTicket, deleteTicket, submitTicket, withdrawTicket, cancelTicket,
  startExecuteTicket, completeTicket, closeTicket, approveTicket, rejectTicket, getTicketDetail,
  addComment, deleteComment,
  // 统计
  getStatsOverview, getStatsTrend,
}
```

每个方法对应第 6 节接口路径，`method: 'post'`，入参为对象。
