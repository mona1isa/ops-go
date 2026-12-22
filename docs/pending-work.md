# 待处理事项与交接记录（2026-12-22）

> 状态（2026-12-22 收尾）：额度恢复后已按本文档执行完毕全部条目——阻断缺陷与配置管理 11 项返工、第三阶段欠账①④③⑤，并**完成部署**（后端重启建表、前端发布、接口冒烟通过）。按用户决定跳过测试工程师复验，真实 SSH/Ansible 端到端仍待真人复验。
> 定位：交接与待办清单（已执行完毕留档）；功能完成度与勾选以 `docs/todo-feature.md` 为准，设计口径见 `docs/config-management-design.md` 与 `docs/ticket-workflow-design.md`。

---

## 1. 进度快照

### 1.1 工单 / 审批流程：已交付并部署（2026-12-21）

- 后端线上二进制：2026-12-21 11:25 构建，PID 2892877，systemd 管理。
- 前端：2026-12-21 14:25 发布，含工单页面。
- 代码与文档：后端 `models/ops_ticket_*.go`（7 表）、`services/ticket/`、`controllers/ticket/`、`routers/ticket_router.go`（32 个静态 POST）、`services/ticket/menu_seed.go`（33 条菜单种子）；前端 6 个工单页面与共享组件；设计文档 `docs/ticket-workflow-design.md` v1.1；进度文档 `docs/todo-feature.md` 第 8 节四项已标 `[x]`。
- QA 复验结论「可交付」（验证细节与局限见 `docs/todo-feature.md` 第 8 节与缺陷修复记录）。

### 1.2 配置管理：代码完成，验收需返工，未部署

- 后端：47 个接口、48 条菜单种子（1 目录 + 5 页面 + 42 按钮）、10 张表（`models/ops_config_*.go` 7 张 + `models/ops_ansible_*.go` 3 张，已在 `models/setup.go` 注册 AutoMigrate）；`services/configmgmt/` 含 8 个单测文件（40 个 `Test` 函数）。
- 前端：5 个页面（`src/views/config/{template,variable,binding,deploy,ansible}/` 及共享组件）、`src/api/config/index.ts`（47 个接口）；类型在 `src/types/views.d.ts`。
- 验收结论：测试工程师「需返工」。修复任务已派发给后端开发与前端开发，刚启动即因额度暂停，工作区尚无对应的新修复改动。
- DDL 快照已更新：`ops-go/sql/ops-go-pg.sql` 58 → 68 张表；`ops-go/sql/ops-go.sql` 48 → 58 张表（新增配置管理 10 张表）。运维已用本地临时 PG16 空库验证快照可一次导入（`PSQL_EXIT=0`），并比对了 PG/MySQL 结构。
- 线上状态：仍是旧二进制（PID 2892877），生产 PG 共 58 张表，配置管理 10 张表**尚未建**；配置管理前端页面**尚未发布**。

### 1.3 git 与工作区现状（2026-12-22 核对）

| 仓库 | 工作区状态 | 说明 |
| --- | --- | --- |
| `ops-go` | `sql/ops-go.sql`、`sql/ops-go-pg.sql` 已修改（未提交）；未跟踪文件 `.env.bak-mysql-20261021`、`ops-go.bak-20261221-112531` | 配置管理后端业务代码已包含在提交 `bed0357`（2026-12-21 17:29，`feat: 工单系统功能`）中 |
| `ops-go-ui` | 工作区干净 | 配置管理前端代码已包含在提交 `9efc561`（2026-12-21 17:31，`feat: 工单系统功能`）中 |

- 与派发说明中「所有改动未提交 git」不一致：**业务代码实际已提交**；未提交的只有两份 SQL 快照。恢复后不要丢弃或回滚这些改动，也不要把 `.env.bak-*` 等含敏感内容的备份文件提交或外泄。
- 现有前端 vitest 框架（`vitest.config.ts`、`tests/`）共 5 个 spec 文件、14 个用例（工单页面挂载 6、主机 3、登录 2、告警规则 2、终端 1）；**没有配置管理前端专项用例**，返工验证时注意补充或人工冒烟。

### 1.4 当前最高优先级阻塞项

`models/pgdialect.go` 的 `pgTypeOfTag` 对**无宽度修饰**的 `longtext` / `mediumtext` 直接 `return "", false`，未映射为 `text`。在 PostgreSQL 上 AutoMigrate 会报 `type "longtext" does not exist`（`ops_config_template_version.content` 与 `ops_ticket.content` 都会触发），且 `InitDB` 会在 `ops_config_template_version` 迁移失败后直接 return，`models.DB` 在循环结束后才赋值，导致启动时数据库初始化失败并退出。
**在修复该缺陷并验证前，绝不可重启新二进制。** 详见第 2.1 节。

---

## 2. 配置管理返工清单（额度恢复后优先处理）

### 2.1 后端（后端开发负责）

1. **【高 / 阻断】`models/pgdialect.go` 的 `pgTypeOfTag`：无宽度 `longtext`/`mediumtext` 未映射为 `text`**
   - 现状（`pgTypeOfTag` 约 62–92 行）：类型标签不带 `(` 时进入 `else` 分支，只处理整型别名与 `datetime`/`timestamp`，`default: return "", false`，因此后面的 `case "longtext", "mediumtext"` 永远不会执行。
   - 修复要求：无宽度的 `longtext` / `mediumtext` 也映射为 `text`；补单测覆盖带宽度与不带宽度两类；检查其他无宽度类型别名是否有同样遗漏。
   - 影响：修复前重启新二进制会使 PG 启动失败（见 1.4）。

2. **【高】下发主机输出 / 错误未做敏感值掩码**
   - 涉及文件：`services/configmgmt/deploy_service.go`（`renderForHost` 丢弃 secrets；`DeployToHost` / `RollbackHost` 原样落库 `output` / `error`；`deploy/detail` 响应原样返回）、`services/configmgmt/deploy_host.go`（拼接远端输出）、`ExecuteRollbackTask`。
   - 修复要求：把 secrets 传递到 `DeployToHost` / `RollbackHost`；在落库和返回前对 `Output`、`Error`、`RollbackError` 调用 `MaskSensitive`；`ExecuteRollbackTask` 同步处理；补单测（伪造远端输出含敏感值，断言落库/返回无明文）。违反设计 4.5.4 / 4.5.5 / 15.3。

3. **【中】Ansible `output_truncated` 永远为 0**
   - 涉及文件：`services/configmgmt/ansible_exec.go`（`LimitedBuffer` 上限恰为 limit，`Truncated` 仅 `len>limit` 时置真，实际恒不触发）、`RunAnsibleCommand`。
   - 修复要求：把 `Truncated` 经 `CommandRunner` 结果回传（或将缓冲上限设为 `limit+1`），`RunAnsibleCommand` 合并截断标记，补真实 runner 超限单测。

4. **【中低】`AnsibleRunDetail` 缺 `targetCount`**
   - 涉及文件：`controllers/configmgmt/api/config_response.go`、`services/configmgmt/ansible_service.go`。
   - 修复要求：在 `AnsibleRunDetail` 增加 `TargetCount int`（JSON tag `targetCount`）；详情赋值口径与列表一致（建议 `len(targetIds)`）。前端已按 `runDetail.data.targetCount` 读取。

5. **【中低】`BindingRow` 缺模板发布信息**
   - 涉及文件：`controllers/configmgmt/api/config_response.go`、`services/configmgmt/binding_service.go`。
   - 修复要求：增加 `TemplateVersionNo int`（JSON tag `templateVersionNo`，模板当前已发布版本号，未发布为 0）与 `TemplateEnabled string`（JSON tag `templateEnabled`，`'1'`/`'0'`），在 binding 列表查询中回填（可复用模板查询，注意 PG 兼容）。前端据此区分「已停用 / 未发布」。

6. **【低】手工回滚未复核操作人主机授权与凭证归属**
   - 涉及文件：`services/configmgmt/deploy_service.go`。
   - 修复要求：回滚前按当前操作人复核目标主机授权与凭证可用性（复用 `checkHostAuthorization` / `GetUserAvailableKeys` 口径）；不通过则该主机失败或拒绝发起。

7. **【低】Ansible 取消竞态**
   - 涉及文件：`services/configmgmt/ansible_service.go`。
   - 修复要求：`RunCancel` 可能把 running 置 cancelled 后被进程 finish 无条件覆盖回终态；`finish` 的更新加 `status IN ('running','pending')` 条件（注意 PG/MySQL 通用写法）。

### 2.2 前端（前端开发负责）

1. **版本抽屉「查看」「对比」按钮缺少权限控制**
   - 文件：`ops-go-ui/src/views/config/template/components/TemplateEditor.vue`、`src/views/config/ansible/components/PlaybookEditor.vue`。
   - 要求：版本查看按钮补 `config:template:version-detail` / `config:ansible:version-detail`；对比按钮补 `config:template:diff` / `config:ansible:diff`（已核对 `services/configmgmt/menu_seed.go` 权限点名称一致）。
   - 现状核对：两文件的版本历史/保存/发布按钮已有 `v-auths`，但版本抽屉内「查看」「对比」尚未加。

2. **变量集敏感开关切换语义不一致**
   - 文件：`src/views/config/variable/index.vue`。
   - 问题：非敏感项切到敏感时只清空 `value` 未重置 `hasValue`，输入框仍提示「已设置，留空不修改」但留空保存会清空。
   - 要求：切换敏感开关时始终 `row.hasValue = false`，或按提交语义调整占位提示，保证提示与实际保存行为一致。

3. **配置项列表模板状态显示**
   - 文件：`src/views/config/binding/index.vue`、`src/types/views.d.ts`。
   - 要求：模板列优先用行字段 `templateVersionNo`（>0 显示 `vN`，若 `templateEnabled==='0'` 追加「已停用」标识；否则显示「未发布版本」）；编辑回填时 `publishedVersionId`/`publishedVersionNo` 的来源同步改为 `templateVersionOf`，不要依赖只含启用模板的 `templateOptions` 判断已停用模板；类型定义补字段。

4. **Ansible 执行详情「目标数」字段对齐**
   - 文件：`src/views/config/ansible/index.vue`、`src/types/views.d.ts`。
   - 要求：确认详情读取字段名与后端新增 `targetCount` 一致，类型定义（`RunAnsibles` 详情类型）同步修正。

### 2.3 文档（文档工程师）

- 本次暂停时已完成：`docs/config-management-design.md` 第 12.1 节最小授权矩阵补充 `config:binding:detail`（配置下发执行者）与 `config:target:options`（模板编辑者），并更新文档头部状态为「实现完成、验收返工中，未部署」。
- 本次暂停时已完成：`docs/todo-feature.md` 第 5 节配置管理四项由 `[ ]` 改为 `[~]`，注明「代码完成、验收返工、未部署」与证据路径。
- 复验通过后待做：`todo-feature.md` 配置管理四项 `[~]` → `[x]`，补写缺陷修复记录；`config-management-design.md` 状态更新为已交付；`ticket-workflow-design.md` 无需改动（已核对状态与权限口径一致）。

---

## 3. 第三阶段「扫描代码时发现的具体欠账」清单

按当时建议顺序记录，并逐项核对当前代码状态（核对时间 2026-12-22）：

| # | 事项 | 当前状态 | 核对依据 / 备注 |
| --- | --- | --- | --- |
| ① | 审计类表保留期清理：`sys_log`、`ops_command_block_log`、`ops_db_query_log`、`ops_monitor_alert_event`、`ops_monitor_notify_log` 只增不删，仿 `services/logs/login_log_cleanup.go` 统一清理 | **代码完成（2026-12-22，未部署）** | 新增 `services/logs/audit_log_cleanup.go`（`AUDIT_LOG_RETENTION_DAYS`，默认 180 天，0 永久保留），按主键分批 Pluck+`DELETE ... IN`（PG/MySQL 通用）；`main.go` 启动。`go build ./...` 通过 |
| ② | 会话录像命令级检索（解析 `.cast` 输入做命令审计检索） | **代码完成（2026-12-22，未部署）** | 新增 `services/instance/cast_commands.go`（asciinema v2 解析 + 输入行还原：退格/回车/ANSI 剔除）与 `SearchCommands`（`/api/session-record/search-commands`，按用户/实例/时间过滤、上限 500 条）；前端 `terminal/record.vue` 加「命令检索」。单测 `cast_commands_test.go` 2 项通过 |
| ③ | 主机批量调整分组 / 批量绑定凭证 | **代码完成（2026-12-22，未部署）** | 后端接口本已存在；前端 `instance/index.vue` 加批量按钮与弹窗，`keys/index.ts` 加 `batchBindInstances`。`todo-feature.md` 第 274 行已标 `[x]` |
| ④ | 通知渠道短信、告警升级策略（此前记录暂不实施，需重启评估） | **暂不实施（待重新评估）** | `services/monitor/` 无短信渠道与告警升级策略实现；此前已记录「决定暂不实施」 |
| ⑤ | 监控采集边界（`collect.sh` 仅 Linux/Darwin 无 Windows） | **代码完成（2026-12-22，未部署）** | `collect.sh` 增 `MINGW*\|MSYS*\|CYGWIN*` 分支，经 `powershell.exe` 采集 CPU/内存/运行时长/进程/端口/磁盘并输出同构 JSON；`bash -n` 通过 |
| ⑥ | PG DDL 快照滞后项 | **已完成** | `sql/ops-go-pg.sql` 已含 `ops_monitor_group_rule` 表与 `ops_monitor_alert_event.group_rule_id` 列；工单 7 表与配置管理 10 表已同步（PG 68 表、MySQL 58 表）。剩余：线上重启 AutoMigrate 后以 `cmd/pgdump` 复核 |
| ⑦ | 前端模板演示页残留清理、假数据字典页（`views/system/dic`）；前端测试框架（vitest） | **已完成** | `src/views/pages/workflow`、`src/views/system/dic` 均已不存在；`vitest.config.ts` + `tests/`（5 spec / 14 用例）+ `package.json` 的 `test` 脚本已接入。缺口：无配置管理前端专项用例 |
| ⑧ | 前端 `package.json` build 脚本依赖 `/var/www/ops/web` 本机目录权限（可由部署脚本处理） | **已完成** | `package.json` 的 `build` 已为纯 `vite build`；发布由 `scripts/deploy-web.sh` 处理（`WEB_ROOT` 默认 `/var/www/ops/web`） |
| ⑨ | 主机清单导出待办标为「决定不做」，需求变化再提 | **已完成** | `docs/todo-feature.md` 第 263 行已标注「**2026-10-23 决定：不做**」 |

---

## 4. 遗留验证与风险

- 真实 SSH 下发 / 回滚未验证。
- 真实 `ansible-playbook` 运行（check 模式、超时、取消、临时目录清理）未验证。
- MySQL / PostgreSQL 双驱动实跑未验证（仅在本地临时 PG16 空库做过 DDL 快照导入与 AutoMigrate 比对）。
- 运行时 Casbin 权限联调未做（配置管理菜单种子 48 条已单测，但未在真实角色上联调）。
- `go vet ./...` 有既有告警：`services/instance/health_check_service.go:129`（IPv6 相关，非本次引入）。
- 配置管理前端无专项单测；验收返工涉及的前端问题需构建后人工冒烟或补测。
- 线上 PG 尚无配置管理 10 张表；**必须先确认 `pgdialect` 修复再重启**，否则 PG 初始化失败导致服务无法启动。
- 工作区备份文件 `.env.bak-mysql-20261021`、`ops-go.bak-20261221-112531` 含敏感/旧二进制内容，不要提交或外泄。
- 文档一致性提醒：`docs/todo-feature.md` 原 2026-12-01 备注中「PG 快照尚未包含 `ops_monitor_group_rule` 与 `group_rule_id`」已过期（本次已补记）；`todo-feature.md` 中工单章节 `[x]` 与 `ticket-workflow-design.md` 头部「验收修复 / 复验阶段」表述已由交付结果确认，无需改动。

---

## 5. 恢复后执行顺序

1. **后端修复**第 2.1 节 7 项并补单测；运行 `go build ./...`、`go vet ./...`（既有 IPv6 告警除外）、`DB_AUTOINIT=off go test ./services/configmgmt/ ./middleware/ ./models/` 及受影响单测。
2. **前端修复**第 2.2 节 4 项；运行 `npx vite build` 与 `npx vitest run`。
3. **测试工程师复验**（接口/菜单权限、配置渲染与下发、敏感值掩码、Ansible 截断与取消、回滚授权等）。
4. **先确认 `models/pgdialect.go` 修复及单测通过**，再构建并重启 `ops-go`（AutoMigrate 建配置管理 10 张表 + `InitConfigMenu()` 写入 48 条菜单种子，`main.go` 中该调用必须在 `SyncRolePolicies` 之前）；核对线上 PG 为 68 张表、菜单与角色授权符合预期。
5. **重新构建并发布前端**（`ops-go-ui/scripts/deploy-web.sh`）。
6. **前端 / 接口冒烟**：配置管理 5 个页面、真实 SSH 下发 / 回滚、真实 Ansible 执行（含取消/超时）。
7. **更新文档**：复验通过后将 `docs/todo-feature.md` 配置管理四项改为 `[x]` 并写入「缺陷修复记录」；更新 `docs/config-management-design.md` 状态；在本文件勾掉已完成条目。
8. **按第 3 节顺序处理第三阶段欠账**（①→②→③→⑤，④需重新评估，⑥/⑦/⑧/⑨ 已解决）。

### 5.1 执行结果（2026-12-22）

- 第 1/2 步：后端 7 项 + 前端 4 项返工完成；`go build ./...`、`go test ./...` 全通过（仅既有 IPv6 vet 告警），前端 `vite build` / `vitest`（5 spec / 14 用例）通过。
- 第 3 步：**按用户决定跳过测试工程师复验**（真人接口/权限/下发复验未做）。
- 第 4 步：确认 `pgdialect` 单测通过后构建新二进制并 `systemctl restart ops-go`；线上 PG 表数 58→68（配置管理 `ops_config_%` 7 + `ops_ansible_%` 3 = 10 表），配置管理菜单 48 条（1 M + 5 C + 42 F），含 `config:binding:detail`/`config:target:options`；新 PID 3719907，进程 exe 指向新二进制。旧二进制备份 `ops-go.bak-20261222-predeploy`。
- 第 5 步：`bash scripts/deploy-web.sh` 发布前端至 `/var/www/ops/web`（09:18）。
- 第 6 步：接口冒烟——`/api/config/{template,binding}/page`、`/api/config/ansible/run/page`、`/api/session-record/search-commands` 均返回 401（路由已注册、服务正常）。**真实 SSH 下发/回滚、Ansible 执行（取消/超时）未做真人端到端验证**。
- 第 7 步：`todo-feature.md` 配置管理四项 `[~]`→`[x]`、`config-management-design.md` 状态更新为已交付、本文件头部与第 3 节同步更新。
- 第 8 步：第三阶段欠账①④③⑤代码完成并随本次部署上线；④（短信/告警升级）维持「暂不实施」。

---

## 6. 关键文件与命令速查

- 设计文档：`ops-go/docs/config-management-design.md`（12.1 授权矩阵）、`ops-go/docs/ticket-workflow-design.md`。
- 后端实现：`ops-go/models/ops_config_*.go`、`ops-go/models/ops_ansible_*.go`、`ops-go/models/pgdialect.go`、`ops-go/services/configmgmt/`、`ops-go/controllers/configmgmt/`、`ops-go/routers/config_router.go`、`ops-go/services/configmgmt/menu_seed.go`。
- 前端实现：`ops-go-ui/src/views/config/`、`ops-go-ui/src/api/config/index.ts`、`ops-go-ui/src/types/views.d.ts`。
- DDL 快照：`ops-go/sql/ops-go.sql`（MySQL，58 表）、`ops-go/sql/ops-go-pg.sql`（PostgreSQL，68 表）。
- 启动初始化顺序：`main.go` 中 `InitConfigMenu()` 在 `SyncRolePolicies()` 之前；`InitDB()` 循环迁移失败会在 `models.DB` 赋值前 return。
- 备份：`/home/ubuntu/.dsh/bot/workspace/ddlwork/ops-go.sql.orig`、`/home/ubuntu/.dsh/bot/workspace/ddlwork/ops-go-pg.sql.orig`（运维保留的 DDL 原文件备份）；工作区 `ops-go/ops-go.bak-20261221-112531`（旧二进制备份）。
- 运维结论：两份 DDL 快照已在本地临时 PG16 空库验证一次导入成功；未重启线上服务、未写线上数据库。
