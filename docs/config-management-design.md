# 配置管理模块设计文档

> 版本：v1.1（2026-12-22）  
> 状态：已实现并交付（2026-12-22 验收返工项已修复并完成部署：后端新二进制重启、线上 PG 建配置管理 10 表达 68 表、48 条菜单写入、前端已发布；按用户决定跳过测试工程师复验，真实 SSH/Ansible 端到端仍待真人复验）。返工清单见 `docs/pending-work.md`，修复明细见 `docs/todo-feature.md` 缺陷修复记录 2026-12-22 条目。  
> 文档定位：本文件是配置管理模块的设计与实现口径文档（架构、数据模型、接口、权限、交互与验收标准）；模块完成进度与勾选以 `docs/todo-feature.md` 为准。  
> 适用仓库：`ops-go/`（Go + Gin + GORM）、`ops-go-ui/`（Vue 3 + Element Plus）  
> 依据：`AGENTS.md`、`CLAUDE.md`、`ops-go/docs/todo-feature.md` 第 5 节「配置管理」、`ops-go/docs/ticket-workflow-design.md`（工单/审批扩展点）、`UNSLOP_PLAN.md`（视觉规范），以及 `services/instance`（主机/分组/凭证/任务引擎）、`services/cmdb/cert_deploy_service.go`（预览确认 + 白名单 + 乐观锁）、`services/ticket`（已有实现）等现有代码。

---

## 1. 目标与范围

对应 `todo-feature.md` 第 5 节四项，本期给出可落地方案：

1. **Ansible Playbook 集成**：Playbook 存储与版本、执行入口与执行记录、目标主机/分组选择与权限、依赖检测与降级、执行隔离/超时/输出限制/审计。
2. **配置文件模板管理**：模板（`{{ 变量 }}` 占位）、变量定义与类型校验、渲染预览（区分变量来源与默认值）、敏感变量处理；模板内容与变量的不可变版本。
3. **配置版本控制与对比**：版本号、发布/回滚（按版本号自动判定动作）、变更记录、内容行级 diff 与变量定义 diff、下发时的变量快照。
4. **配置下发与同步**：配置项（模板 + 目标主机/分组 + 远端路径 + 校验/重载命令 + 变量集）的持久化绑定；渲染 → 备份 → 写临时文件 → 原子替换 → 校验 → reload；预览后确认执行（乐观锁）；dry-run 预览；失败自动回滚；手工回滚；执行历史与每主机结果；与工单审批的可选联动字段。
5. 权限/菜单种子、接口契约、表结构、前端页面与交互、无外网/无数据库单测设计、分期与验收。

**本期不做**：通知推送、定时同步/漂移检测、批量多配置项编排、模板片段 include/继承、完整 Jinja2 控制语句（`{% if %}/{% for %}`）、二进制/目录同步、Windows/WinRM、工单审批强制/自动联动、失败主机一键重试、远程备份文件下载、SELinux 上下文修复。

---

## 2. 现有能力盘点与复用（避免重复造轮子）

| 现有能力 | 位置 | 本模块复用方式 |
| --- | --- | --- |
| 主机/分组/启停 | `models/ops_instance.go`、`ops_group.go`、`ops_instance_group.go` | 目标选择与展开；只允许 `status='1'`、`del_flag='0'` 的主机 |
| 主机授权 | `models/ops_user_instance_auth.go`（主机/分组授权）、`services/instance/user_instance_auth_service.go` 的 `GetUserInstances` | 非超管只能选择/下发到已授权主机；服务层校验，不信任请求体 |
| 主机凭证授权 | `GetUserAvailableKeys(userId, instanceId, isAdmin)`（`user_instance_auth_service.go:650`） | 解析目标主机可用凭证（非超管含分组授权凭证）；无凭证则预览阶段即报错 |
| 凭证模型与加密 | `models/ops_key.go`（`type` 1 密码 / 2 密钥，`credentials` 已加密）、`utils.DecryptKey`、`utils.EncryptPassword`（`utils/rsa_util.go`） | 执行时解密；变量集中的敏感值用 `utils.EncryptPassword` 加密存储 |
| SSH 执行 | `services/instance/task_engine.go` 的 `ExecuteOnHost`、`utils/ssh_util.go` | 新增通用 `utils.NewSSHClient(info *HostInfo) (*ssh.Client, error)`（复刻 `TestConnect` 的认证逻辑）供配置下发复用；不改任务引擎 |
| 任务引擎/模板/编排 | `services/instance/task_engine.go`、`task_template_service.go` | **不新增任务类型、不改任务引擎**（理由见 4.2）；作为 Ansible 不可用/目标机缺 Python 时的官方替代路径（页面提示 + 跳转） |
| 证书部署的预览/确认/白名单/乐观锁 | `services/cmdb/cert_deploy_service.go`（`preview → confirmed` 条件更新、`reloadCommandPattern`、`shellQuote`） | 沿用同一模式：预览任务落库、确认时 CAS、命令白名单、单引号转义 |
| 菜单种子 + Casbin | `services/logs/menu_seed.go`（幂等、授管理员及拥有父菜单的角色）、`system.SyncRolePolicies`、`main.go` 调用顺序 | 新增 `services/configmgmt/menu_seed.go` 的 `InitConfigMenu()`，在 `SyncRolePolicies()` 之前调用 |
| 审计中间件 | `middleware/log.go`（`sys_log` 记录请求/响应体、`models.ClassifyOper` 自动 `oper_module=config`） | 新增 `/api/config/varset/*` 请求体脱敏（见 4.5）；建议敏感关键字列表补 `/api/config` |
| 双驱动 | `models/dialect.go`、`models/pgdialect.go`（`longtext/mediumtext → text`） | 标志列 `'0'/'1'`、状态用字符串、JSON 存 `text` 在 Go 解析、不使用 JSON 函数/MySQL 专有语法 |
| 前端 | `views/database/query`（CodeMirror 6）、`views/cmdb/certAlert`（ECharts/页签）、`UNSLOP_PLAN.md` 设计令牌 | 编辑器复用 `vue-codemirror`；diff/终端用等宽字体与语义色；页面结构与 `base` 卡片/表格一致 |
| 工单审批（已实现） | `services/ticket`、`models/ops_ticket.go`（`biz_type`/`biz_id`）、`Executor*` 常量（`state.go`） | 仅预留 `ticket_id` 字段与联动步骤（见第 10 节），本期不修改 ticket 代码 |

**已确认的现状细节**（实现时直接参考）：

- `ops_task_execution` 的 `type` 现有 1–5；任务引擎按主机并发 SSH（`runHostsConcurrent`，上限 50）；`CreateExecution` 不校验主机授权，本模块不照搬这一点（见 8.5）。
- 证书部署预览用 `ops_cert_deploy_task.status='preview'` 落库，确认用 `UPDATE ... WHERE status='preview'` 的 `RowsAffected` 乐锁；本模块沿用并增强为「预览内容哈希校验 + 执行期重渲染比对」。
- 登录日志/中间件已对登录密码做 `******` 替换（`middleware/log.go` 中 `strings.Contains(sysLog.RequestUri, "login")` 分支）；本模块的变量集请求体脱敏按同一思路新增分支。
- `utils.SftpClient` 已有 `NewSftpClient`，但配置下发统一走 SSH 命令 + stdin，不依赖 SFTP 目录写权限（见 8.4）。
- `gopkg.in/yaml.v3` 已作为间接依赖存在于 `go.mod`（v3.0.1），Ansible YAML 校验与 inventory 生成可复用它，升级为直接依赖即可（无需访问外网，模块缓存已有）。

---

## 3. 总体方案与文件清单

```
ops-go/
  models/
    ops_config_template.go           # 配置模板
    ops_config_template_version.go   # 模板不可变版本
    ops_config_template_change.go    # 发布/回滚变更记录
    ops_config_var_set.go            # 变量集（敏感值加密存储）
    ops_config_binding.go            # 配置项（模板+目标+路径+命令绑定）
    ops_config_deploy_task.go        # 下发/回滚任务
    ops_config_deploy_host.go        # 每主机下发结果与快照
    ops_ansible_playbook.go          # Playbook
    ops_ansible_playbook_version.go  # Playbook 不可变版本
    ops_ansible_run.go               # Ansible 执行记录
    setup.go                         # MigrateTables 追加 10 张表
  services/configmgmt/
    state.go                         # 状态/动作常量、合法性校验
    ids.go                           # CanonicalIDs / ContainsID（",1,2," 规范化）
    render.go                        # 受限模板引擎（解析、过滤、渲染、报错定位）
    variables.go                     # 变量定义校验、来源解析、类型校验、敏感掩码
    diff.go                          # 行级 unified diff + 变量定义 diff（纯函数）
    commands.go                      # 路径/权限/命令白名单、远端命令步骤生成、shellQuote
    remote.go                        # Remote 接口 + SSH 实现（utils.NewSSHClient）
    template_service.go              # 模板/版本/发布/回滚/变更记录
    varset_service.go                # 变量集 CRUD 与加解密/掩码
    binding_service.go               # 配置项 CRUD/启停
    deploy_service.go                # 预览/确认/执行/回滚/历史/目标解析与授权
    deploy_host.go                   # 单主机部署状态机（依赖 Remote 接口，可单测）
    ansible_service.go               # Playbook/版本/发布/环境检测/执行入口
    ansible_exec.go                  # 临时目录、inventory/args/env、进程执行、输出限制、取消、PLAY RECAP 解析
    menu_seed.go                     # InitConfigMenu
    render_test.go / diff_test.go / commands_test.go / deploy_host_test.go / ansible_exec_test.go / menu_seed_test.go
  controllers/configmgmt/
    api/config_request.go
    api/config_response.go
    template_controller.go
    varset_controller.go
    binding_controller.go
    deploy_controller.go
    ansible_controller.go
    target_controller.go
    actor.go                        # 从 gin.Context 构造 Actor（userId/userName/IsSuperAdmin）
  routers/config_router.go           # 47 个静态 POST，前缀 /api/config
  routers/router.go                  # 注册 ConfigRouter
  main.go                            # ticketService 之后、systemService.SyncRolePolicies() 之前调用 configmgmt.InitConfigMenu()
  utils/ssh_util.go                  # 新增 NewSSHClient(info *HostInfo) (*ssh.Client, error)（additive）
  middleware/log.go                  # 新增 /api/config/varset/ 请求体敏感值脱敏分支
  models/sys_log.go                  # 可选：postOperType 补 config 动作分类；sensitiveUriKeywords 补 /api/config
  go.mod / go.sum                    # 将 gopkg.in/yaml.v3 提升为直接依赖
  sql/ops-go.sql / sql/ops-go-pg.sql # 按 AGENTS.md 手工补入 10 张表 DDL

ops-go-ui/src/
  api/config/index.ts                # useConfigApi()，47 个接口
  types/views.d.ts                   # RowConfigTemplateType / RowConfigTemplateVersionType / RowConfigVarSetType / RowConfigBindingType / RowConfigDeployTaskType / RowConfigDeployHostType / RowAnsiblePlaybookType / RowAnsibleRunType 等
  views/config/
    template/index.vue               # 配置模板 + 编辑器抽屉 + 版本/对比/渲染预览
    template/components/TemplateEditor.vue
    variable/index.vue               # 变量集
    binding/index.vue                # 配置项 + 下发预览弹框
    binding/components/DeployPreviewDialog.vue
    deploy/index.vue                 # 下发记录 + 详情抽屉 + 回滚
    ansible/index.vue                # Ansible Playbook（页签：Playbook / 执行记录）
    ansible/components/PlaybookEditor.vue
    ansible/components/AnsibleExecuteDialog.vue
    components/DiffView.vue          # unified diff 渲染 + 变量 diff 表
    components/TargetSelector.vue    # 主机/分组树多选（复用 target/options）
    components/dict.ts               # 状态/来源/动作字典
```

---

## 4. 关键设计决策（ADR）

### 4.1 模板渲染引擎：推荐「自研受限变量引擎」，不引入 pongo2、不用 text/template

| 方案 | 优点 | 缺点 / 风险 | 结论 |
| --- | --- | --- | --- |
| **A. 自研受限引擎**（`{{ var }}` + 少量过滤器） | 零新增依赖；语法可控、行为可预测；天然安全（无 include/extends/方法调用）；纯函数、单测容易；与「配置文件变量占位」的真实需求匹配 | 不支持 `{% if %}`/`{% for %}`；与完整 Jinja2 有语法差异 | **推荐（本期）** |
| B. pongo2（Jinja 类 Go 库） | 语法接近 Jinja2，支持条件/循环/过滤器 | 新增直接依赖（需 go mod 拉取与后续维护）；并非 100% Jinja2；**默认模板加载器可能让 `{% include %}` 读取服务器文件**，必须用自定义 `TemplateLoader` 禁掉 include/extends/extends，且 ssi 等标签需关注；错误定位与安全审计成本更高 | 后续可选（见 11 节）；本期不引入 |
| C. 标准库 `text/template` | 标准库零依赖，功能强（if/range/模板调用） | 语法是 `{{ .Var }}`/`{{ if }}`，不是 Jinja2 风格；模板作者心智负担大；方法调用需小心 | 不采用 |
| D. 依赖本机 Python/Jinja2 | 完整 Jinja2 语义 | 本机可能没有 Python/Jinja2；引入进程调用/环境依赖/注入面；与 Ansible 已有依赖重叠 | 不采用（完整 Jinja2 需求走 Ansible，见 4.2） |

**决定的边界**：配置模板只做「变量占位 + 确定性过滤器」；需要循环/条件生成配置时，使用 Ansible Playbook（真实 Jinja2，由 Ansible 控制节点渲染/执行），本模块不重复实现一个半吊子 Jinja2。后续若确有 `{% if %}` 需求，再引入 pongo2（固定版本、自建只读内存 `TemplateLoader` 禁用 include/extend，并仅在 `engine='pongo2'` 的模板上启用），不在本期范围。

### 4.2 Ansible 执行架构：Ops-Go 服务器作为控制节点，独立表，不改任务引擎

| 方案 | 说明 | 结论 |
| --- | --- | --- |
| **A. 控制节点本机执行**（`exec.Command(ansible-playbook)`） | Ansible 无代理：在 Ops-Go 服务器动态生成 inventory（目标主机/凭证来自现有 `ops_instance`+`ops_key`），临时目录写 playbook/vars，超时执行，解析输出 | **推荐（本期）** |
| B. 把 ansible 推到目标机执行 | 目标机必须装 ansible（通常没有）；每台独立执行丢失 Ansible 批量/幂等语义；凭证二次分发风险 | 不采用 |
| C. 扩展 `ops_task_execution` 新增 `ExecTypeAnsible=6` | 表面上复用执行记录页 | 不采用：任务引擎是「主机并发 SSH 执行」模型，Ansible 是「单进程控制节点 + inventory」，分支会侵入稳定引擎（`RunExecution`/`RunPipelineExecution`/取消/汇总），且需要给 `ops_task_execution` 加 playbook/版本/check 模式/exit_code/完整输出等列。独立 `ops_ansible_run` 表更清晰，也不影响任务编排 |

**复用而不重复**：目标主机解析、授权、凭证交给现有模型与 `GetUserAvailableKeys`；异步 goroutine + 超时 + 受控输出沿用 `task_engine.go` 的写法；审计走 `sys_log`；菜单/Casbin 走种子。**不新增 `ops_task_execution.type` 数值**，Ansible 执行记录在「配置管理 → Ansible Playbook → 执行记录」页签查看。

**依赖与降级（必须写进页面提示）**：

- **控制节点（Ops-Go 服务器）**：执行需要 `ansible-playbook`（ansible-core，建议 ≥ 2.12；不强制校验版本，只记录）。二进制路径取环境变量 `ANSIBLE_PLAYBOOK_BIN`，未设置则 `exec.LookPath("ansible-playbook")`。检测结果缓存 60 秒，通过 `/api/config/ansible/status` 返回 `{available, binaryPath, version, message, checkedAt}`。
  - 未安装时：Playbook 的保存/版本/对比/发布/预览**可用**；`execute` 接口快速失败并返回：「当前 Ops-Go 服务器未安装 ansible-playbook（控制节点依赖）。请安装 ansible-core 或设置环境变量 ANSIBLE_PLAYBOOK_BIN 指向可执行文件；目标机无需安装 Ansible。也可改用『任务编排』的 Shell/脚本模板通过 SSH 下发。」页面顶部显示警告条，执行按钮禁用并展示同样提示。
- **被管节点（目标机）**：**不需要安装 Ansible**（无代理，只需 SSH，凭证已由平台托管）。Ansible 大多数模块要求目标机有 Python 3；没有 Python 时可用 `gather_facts: false` + `raw` 模块（或命令尽量用 `raw`）。若输出含 `MODULE FAILURE` / `python` / `No such file or directory` 等特征，详情页附提示：「目标机可能缺少 Python 3；可改用 `raw` 模块或到『任务编排』用 Shell 脚本执行」。
- 平台**不会**自动在目标机安装 ansible/python；不提供远程安装动作。
- Ansible 不可用时的官方替代路径仍是现有「任务编排」：Shell 脚本/命令模板通过 `ExecuteOnHost` 在目标机 SSH 执行（无 Python 依赖）。页面提供跳转链接（不自动翻译 playbook）。

### 4.3 版本模型：不可变版本 + 发布指针 + 变更记录

- `ops_config_template_version` / `ops_ansible_playbook_version` 的每一行是**不可变快照**；每次「保存版本」`version_no = 当前最大 +1`，数据库唯一索引 `(template_id, version_no)` 兜底并发。
- 主表 `published_version_id` 指向当前发布版本；未发布时部署/执行拒绝。
- **发布**与**回滚**共用一个接口（`/publish`）：目标版本号小于当前已发布版本号 → 变更记录 `action='rollback'`，否则 `action='publish'`；界面上对旧版本显示「回滚到此版本」，对新版本显示「发布此版本」。回滚不删除、不重写任何版本。
- 变更记录 `ops_config_template_change` 记录每次发布/回滚的 `from → to` 版本号、操作人、备注、时间；内容级变更说明写在各版本行的 `remark`（保存版本时必填，限制 500 字）。
- 配置下发/Ansible 执行必须引用**具体版本 ID**并写入任务快照：模板后续发布新版本或回滚，不影响已经预览/执行中的任务。回滚部署靠主机上的备份文件，不靠模板版本回滚。

### 4.4 下发模型：配置项（binding）+ 预览/确认 + 快照与哈希

- **配置项** `ops_config_binding` 是长期绑定：模板（始终取当前发布版本）+ 变量集 + 目标（主机或分组）+ 远端路径/权限/校验/重载命令。页面「下发」= 生成预览任务；「同步」= 当模板发布新版本后再点一次下发（本模块不自动定时同步）。
- 也允许**临时下发**（不保存配置项）：`deploy/preview` 直接带 `templateId` 与路径/命令等参数。两种方式落同一种任务表与同一套执行逻辑。
- **预览任务** `status='preview'`：服务端完成渲染（逐主机）、授权校验、凭证解析、命令步骤生成、真实内容 `sha256` 计算、**掩码后的**渲染内容与变量快照落库。不产生任何远端变更。
- **确认**（`/deploy/confirm`）用条件更新 `WHERE id=? AND status='preview'` 抢锁 → `running`，防止重复执行；异步执行时**重新解析变量并重新渲染**，与预览阶段存储的 `render_hash` 逐主机比对，不一致则该主机失败并提示「预览后模板/变量已变化，请重新预览」——解决预览与执行之间变量集被修改的 TOCTOU 问题，同时不需要在库里保存敏感变量明文。
- 命令白名单、路径限制、`use_sudo='1'` 时用 `sudo -n`（非交互，无密码直接失败，绝不挂起），所有远端命令由服务端生成。
- 回滚：自动回滚（校验/重载失败时按备份恢复）与手工回滚（`/deploy/rollback` 创建回滚任务，按原任务的备份路径恢复成功主机）两层。

### 4.5 敏感信息策略（必须按此实现）

1. **哪里能放敏感值**：只有变量集 `ops_config_var_set.vars` 中 `sensitive=true` 的项（或模板变量定义中标记为 `sensitive='1'` 的变量所对应的变量集值）。模板内容、变量默认值、执行时覆盖变量、Playbook 的 `extraVars`、Binding 配置均**不允许**出现敏感值。
2. **存哪里、怎么存**：变量集中 `sensitive=true` 的值用 `utils.EncryptPassword` 加密后存入 JSON（`vars` 字段本身是 `text`）；接口出参一律 `******` 并带 `hasValue`/`sensitive` 标记；编辑时回传 `******` 表示保持原值、空串表示清空。变量集详情接口也绝不返回明文。
3. **请求体不能带敏感值**：`sys_log` 记录所有请求体。因此：
   - `/api/config/varset/add`、`/edit` 的请求体需要在 `middleware/log.go` 新增分支脱敏：解析 `vars[]`，对 `sensitive=true` 的 `value` 替换为 `******` 后再写 `sys_log`（响应体本身已被服务端掩码）。
   - `deploy/preview` 的 `overrides`、`ansible/execute` 的 `extraVars` 只允许非敏感字段；服务端若发现变量名在变量集中标记为敏感（或模板定义 `sensitive='1'`）→ 直接拒绝：「敏感变量不能通过请求覆盖，请保存到变量集」。
4. **库内展示与审计**：任务表的 `vars_snapshot`、`rendered_preview`、`output` 全部是掩码后的内容；真实渲染内容只在内存中存在，`render_hash = sha256(真实渲染内容)` 用于执行期一致性校验（哈希不落明文）。
5. **输出掩码**：Ansible 输出写库前，把本次执行的敏感变量值（非空、按长度降序）替换为 `******`；仍然建议 Playbook 使用 `no_log: true` 避免模块日志输出敏感值。掩码采用简单子串替换，值过短可能「误伤」正常文本（仅影响展示/审计文本，不影响真实执行），文档与页面提示中写明。
6. **密钥依赖**：加解密依赖现有 RSA/AES 配置（`utils.EncryptPassword`/`utils.DecryptKey`）。更换/丢失密钥会导致历史敏感变量无法解密，需重新填写；与现有凭证管理一致，不额外引入 KMS。

---

## 5. 数据模型

所有模型嵌入 `models.Base`（`id`、`created_at`、`updated_at`、`create_by`、`update_by`、`del_flag`、`remark`），`TableName()` 返回下表名；`models/setup.go` 的 `MigrateTables()` 追加 10 个模型。标志列一律 `varchar(1)`，Go 侧传 `'0'/'1'`；状态/枚举用 `varchar`；大文本用 `longtext`（`models/pgdialect.go` 已把 `longtext/mediumtext` 映射为 PG `text`）。

### 5.1 表清单

| 表名 | 模型 | 说明 |
| --- | --- | --- |
| `ops_config_template` | `OpsConfigTemplate` | 配置模板主表 |
| `ops_config_template_version` | `OpsConfigTemplateVersion` | 模板不可变版本 |
| `ops_config_template_change` | `OpsConfigTemplateChange` | 模板发布/回滚变更记录 |
| `ops_config_var_set` | `OpsConfigVarSet` | 变量集（敏感值加密） |
| `ops_config_binding` | `OpsConfigBinding` | 配置项（模板+目标+路径+命令绑定） |
| `ops_config_deploy_task` | `OpsConfigDeployTask` | 下发/回滚任务 |
| `ops_config_deploy_host` | `OpsConfigDeployHost` | 每主机下发/回滚结果 |
| `ops_ansible_playbook` | `OpsAnsiblePlaybook` | Ansible Playbook 主表 |
| `ops_ansible_playbook_version` | `OpsAnsiblePlaybookVersion` | Playbook 不可变版本 |
| `ops_ansible_run` | `OpsAnsibleRun` | Ansible 执行记录 |

### 5.2 `ops_config_template`

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `name` | varchar(64) | not null | 模板名，服务层校验未删除内唯一 |
| `category` | varchar(32) | not null；default '' | 分类（`nginx`/`app`/`system`/自定义，仅展示过滤） |
| `description` | varchar(500) | | 说明 |
| `enabled` | varchar(1) | not null；default '1' | 启停（停用后不可新建下发预览；已有任务不受影响） |
| `published_version_id` | int | not null；default 0 | 当前发布版本 ID（0 未发布） |
| `published_at` | datetime（*time.Time） | | 最近发布时间 |
| `published_by` | varchar(32) | | 最近发布人用户名 |

索引：`idx_config_template_enabled(enabled)`。

### 5.3 `ops_config_template_version`

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `template_id` | int | not null | 模板 ID |
| `version_no` | int | not null | 版本号，从 1 递增 |
| `content` | longtext | not null | 模板内容（`{{ 变量 }}`） |
| `variable_defs` | text | | 变量定义 JSON（见 6.2） |
| `remark` | varchar(500) | not null | 变更说明（保存版本时必填） |

索引：`uniqueIndex uk_ctv_template_version(template_id, version_no)`；`idx_ctv_template(template_id)`。版本行创建后不再更新（仅 Base 的 `update_by` 等字段不使用）。

### 5.4 `ops_config_template_change`

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `template_id` | int | not null | 模板 ID |
| `action` | varchar(16) | not null | `publish` 发布 / `rollback` 回滚 |
| `from_version_id` | int | not null；default 0 | 原发布版本（0 表示此前未发布） |
| `from_version_no` | int | not null；default 0 | 原发布版本号 |
| `to_version_id` | int | not null | 新发布版本 |
| `to_version_no` | int | not null | 新发布版本号 |
| `remark` | varchar(500) | | 发布/回滚备注 |
| `operator_id` | int | not null | 操作人 ID |
| `operator_name` | varchar(32) | not null | 操作人用户名 |

索引：`idx_ctc_template(template_id, created_at)`。

### 5.5 `ops_config_var_set`

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `name` | varchar(64) | not null | 变量集名（如「生产环境」），未删除内唯一 |
| `description` | varchar(500) | | 说明 |
| `vars` | longtext | | JSON 数组 `[{name, value, sensitive}]`；`sensitive=true` 的 `value` 为 `utils.EncryptPassword` 密文 |
| `enabled` | varchar(1) | not null；default '1' | 启停（停用后不可被新的预览/执行选用） |

索引：`idx_config_varset_enabled(enabled)`。变量 `name` 规则同模板变量（`^[A-Za-z_][A-Za-z0-9_]{0,63}$`，禁止点号，避免与内建 `host.*` 冲突），数组内不可重名。

### 5.6 `ops_config_binding`

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `name` | varchar(64) | not null | 配置项名，未删除内唯一 |
| `template_id` | int | not null | 模板 ID（下发时取模板当前发布版本） |
| `var_set_id` | int | not null；default 0 | 变量集 ID（0 不使用） |
| `target_type` | varchar(8) | not null；default 'host' | `host` 主机 / `group` 分组 |
| `target_ids` | varchar(1000) | not null | 规范化 ID 串 `",1,5,"`（`CanonicalIDs` 生成） |
| `remote_path` | varchar(512) | not null | 远端文件绝对路径 |
| `file_mode` | varchar(8) | not null；default '0644' | 八进制权限（`^0[0-7]{3}$`） |
| `file_owner` | varchar(32) | not null；default '' | 属主（空=不改；`^[a-z_][a-z0-9_-]{0,31}$`） |
| `file_group` | varchar(32) | not null；default '' | 属组（同上） |
| `use_sudo` | varchar(1) | not null；default '0' | `'1'` 时所有远端文件命令与校验/重载命令加 `sudo -n ` 前缀（需目标机免密 sudo） |
| `backup_enabled` | varchar(1) | not null；default '1' | 替换前是否备份原文件 |
| `backup_keep` | int | not null；default 5 | 备份保留份数（1–20），同目录 `*.ops-go-bak-*` 仅保留最新 N 份 |
| `validate_cmd` | varchar(512) | not null；default '' | 校验命令（白名单，可空） |
| `reload_cmd` | varchar(512) | not null；default '' | 重载命令（白名单，可空） |
| `timeout` | int | not null；default 120 | 单主机总超时（秒，5–3600） |
| `description` | varchar(500) | | 说明 |
| `enabled` | varchar(1) | not null；default '1' | 启停 |

索引：`idx_config_binding_template(template_id)`；`idx_config_binding_enabled(enabled)`。

### 5.7 `ops_config_deploy_task`

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `task_no` | varchar(32) | not null；uniqueIndex `uk_config_deploy_task_no` | 任务号 `CD<YYYYMMDD>-<id 六位补零>`（插入后回填） |
| `action` | varchar(16) | not null；default 'deploy' | `deploy` 下发 / `rollback` 回滚 |
| `source_task_id` | int | not null；default 0 | 回滚任务指向原下发任务 ID |
| `binding_id` | int | not null；default 0 | 来源配置项（临时下发为 0） |
| `template_id` | int | not null | 模板 ID |
| `template_version_id` | int | not null | 使用的模板版本 ID |
| `template_version_no` | int | not null | 版本号快照 |
| `ticket_id` | int | not null；default 0 | 关联工单 ID（扩展点，0 未关联） |
| `spec_snapshot` | longtext | not null | 配置快照 JSON（模板名、远端路径、权限、属主、sudo、备份、校验/重载、超时、varSetId、targetType、targetIds、overrides 等；回滚任务含原任务路径/重载等） |
| `vars_snapshot` | text | not null | 解析后的变量快照 JSON（**掩码后**，含来源） |
| `status` | varchar(16) | not null；default 'preview' | `preview` 待确认 / `running` 执行中 / `success` 全部成功 / `partial_fail` 部分失败 / `failed` 全部失败 / `cancelled` 已取消（预留） |
| `total_hosts` | int | not null；default 0 | 目标主机数 |
| `success_hosts` | int | not null；default 0 | 成功数 |
| `fail_hosts` | int | not null；default 0 | 失败数 |
| `rollback_started` | varchar(1) | not null；default '0' | 是否已发起过回滚（CAS 防重复回滚） |
| `operator_id` | int | not null | 操作人 ID |
| `operator_name` | varchar(32) | not null | 操作人用户名 |
| `error` | varchar(1000) | | 任务级失败原因（如预览后变量变化） |
| `started_at` | datetime（*time.Time） | | 执行开始 |
| `finished_at` | datetime（*time.Time） | | 执行结束 |

索引：`uk_config_deploy_task_no(task_no)`；`idx_cdt_status(status)`；`idx_cdt_created(created_at)`；`idx_cdt_binding(binding_id)`；`idx_cdt_source(source_task_id)`。

### 5.8 `ops_config_deploy_host`

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `task_id` | int | not null | 任务 ID |
| `instance_id` | int | not null | 主机 ID |
| `instance_name` | varchar(64) | not null | 主机名快照 |
| `instance_ip` | varchar(64) | not null | IP 快照 |
| `port` | int | not null；default 22 | SSH 端口（取自凭证） |
| `key_id` | int | not null；default 0 | 解析到的凭证 ID（预览时解析并固化） |
| `key_name` | varchar(64) | | 凭证名 |
| `key_user` | varchar(64) | | 登录用户 |
| `status` | varchar(16) | not null；default 'pending' | `pending` / `running` / `success` / `failed` |
| `stage` | varchar(16) | not null；default '' | 最后所处阶段：`prepare`/`render`/`connect`/`backup`/`write`/`replace`/`validate`/`reload`/`done`/`rollback` |
| `rendered_preview` | longtext | | 掩码后的渲染内容（预览结果） |
| `render_hash` | varchar(64) | | 真实渲染内容 sha256（预览时计算；确认执行时重算比对） |
| `vars_snapshot` | text | | 该主机解析后的变量快照（掩码；含 `host.*`） |
| `commands_preview` | text | | 命令步骤预览 JSON `[{step,title,command}]`（不含真实内容） |
| `backup_path` | varchar(512) | | 备份文件路径（`<path>.ops-go-bak-<时间戳>`） |
| `had_original` | varchar(1) | not null；default '0' | 替换前原文件是否存在（`'0'` 时回滚为删除新文件） |
| `rolled_back` | varchar(1) | not null；default '0' | 该主机是否已回滚成功 |
| `rollback_error` | varchar(1000) | | 自动/手工回滚失败原因 |
| `error` | varchar(1000) | | 失败原因（含阶段） |
| `output` | text | | 各步骤输出汇总（截断，≤16KB） |
| `duration_ms` | int | not null；default 0 | 耗时（毫秒） |
| `started_at` | datetime（*time.Time） | | 开始 |
| `finished_at` | datetime（*time.Time） | | 结束 |

索引：`uniqueIndex uk_dh_task_instance(task_id, instance_id)`；`idx_dh_task(task_id)`。

> 回滚任务（`action='rollback'`）也会写入自己的 `ops_config_deploy_host` 行：`backup_path`/`had_original` 复制自原任务主机行，`status='success'` 表示恢复成功。

### 5.9 `ops_ansible_playbook` / `ops_ansible_playbook_version`

`ops_ansible_playbook`：

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `name` | varchar(64) | not null | Playbook 名，未删除内唯一 |
| `description` | varchar(500) | | 说明 |
| `enabled` | varchar(1) | not null；default '1' | 启停（停用后不可发起新执行） |
| `published_version_id` | int | not null；default 0 | 当前发布版本 |
| `published_at` | datetime（*time.Time） | | 最近发布时间 |
| `published_by` | varchar(32) | | 最近发布人用户名 |

`ops_ansible_playbook_version`：

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `playbook_id` | int | not null | Playbook ID |
| `version_no` | int | not null | 版本号 |
| `content` | longtext | not null | YAML 内容 |
| `default_vars` | text | | 默认变量 JSON 对象（**非敏感**，会被变量集/extraVars 覆盖） |
| `remark` | varchar(500) | not null | 变更说明 |

索引：`uniqueIndex uk_apv_playbook_version(playbook_id, version_no)`；`idx_apv_playbook(playbook_id)`。

### 5.10 `ops_ansible_run`

| 字段 | 类型 | 约束/默认 | 说明 |
| --- | --- | --- | --- |
| `run_no` | varchar(32) | not null；uniqueIndex `uk_ansible_run_no` | 执行号 `AR<YYYYMMDD>-<id 六位补零>` |
| `playbook_id` | int | not null | Playbook ID |
| `playbook_version_id` | int | not null | 版本 ID |
| `version_no` | int | not null | 版本号快照 |
| `ticket_id` | int | not null；default 0 | 关联工单 ID（扩展点） |
| `check_mode` | varchar(1) | not null；default '0' | `'1'` 传 `--check`（Ansible dry-run，不改目标机；部分任务仍可能被跳过） |
| `target_type` | varchar(8) | not null | `host` / `group` |
| `target_ids` | varchar(1000) | not null | 规范化 ID 串 `",1,2,"` |
| `var_set_id` | int | not null；default 0 | 变量集 ID |
| `extra_vars` | text | | 本次 extraVars JSON（仅非敏感） |
| `vars_snapshot` | text | | 合并后的变量快照（掩码） |
| `timeout` | int | not null；default 300 | 超时（秒，10–3600） |
| `status` | varchar(16) | not null；default 'pending' | `pending` 排队 / `running` 执行中 / `success` / `failed` / `timeout` / `cancelled` |
| `exit_code` | int | not null；default 0 | 进程退出码 |
| `output` | longtext | | 合并输出（stdout+stderr，截断 ≤256KB，已对已知敏感值掩码） |
| `output_truncated` | varchar(1) | not null；default '0' | 输出是否被截断 |
| `host_summary` | text | | 从 `PLAY RECAP` 尽力解析的每主机摘要 JSON（解析不到为空） |
| `error` | varchar(1000) | | 失败/超时/取消原因 |
| `operator_id` | int | not null | 操作人 |
| `operator_name` | varchar(32) | not null | 操作人用户名 |
| `started_at` | datetime（*time.Time） | | 开始 |
| `finished_at` | datetime（*time.Time） | | 结束 |

索引：`uk_ansible_run_no(run_no)`；`idx_ar_status(status)`；`idx_ar_created(created_at)`；`idx_ar_playbook(playbook_id)`。

### 5.11 状态常量（`services/configmgmt/state.go`）

```go
// 下发任务状态
const (
    DeployStatusPreview     = "preview"
    DeployStatusRunning     = "running"
    DeployStatusSuccess     = "success"
    DeployStatusPartialFail = "partial_fail"
    DeployStatusFailed      = "failed"
    DeployStatusCancelled   = "cancelled"
)

// 下发动作
const (
    DeployActionDeploy   = "deploy"
    DeployActionRollback = "rollback"
)

// 主机下发状态 / 阶段
const (
    HostDeployPending = "pending"
    HostDeployRunning = "running"
    HostDeploySuccess = "success"
    HostDeployFailed  = "failed"

    StagePrepare  = "prepare"
    StageRender   = "render"
    StageConnect  = "connect"
    StageBackup   = "backup"
    StageWrite    = "write"
    StageReplace  = "replace"
    StageValidate = "validate"
    StageReload   = "reload"
    StageDone     = "done"
    StageRollback = "rollback"
)

// Ansible 执行状态
const (
    AnsibleRunPending   = "pending"
    AnsibleRunRunning   = "running"
    AnsibleRunSuccess   = "success"
    AnsibleRunFailed    = "failed"
    AnsibleRunTimeout   = "timeout"
    AnsibleRunCancelled = "cancelled"
)

// 版本变更动作
const (
    ChangeActionPublish  = "publish"
    ChangeActionRollback = "rollback"
)

// 目标类型
const (
    TargetTypeHost  = "host"
    TargetTypeGroup = "group"
)

// 变量来源
const (
    VarSourceDefault = "default"
    VarSourceVarSet  = "varset"
    VarSourceOverride = "override"
    VarSourceHost    = "host"
    VarSourceUnset   = "unset"
)
```

---

## 6. 模板引擎与变量体系

实现：`services/configmgmt/render.go`（纯函数）、`variables.go`（纯函数）。**不依赖 Python/Jinja2，不新增 Go 依赖。**

### 6.1 语法

- 变量占位：`{{ name }}` 或 `{{ host.ip }}`（花括号内允许空白）。变量路径规则：`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*$`；用户变量只能是单段标识符（不允许点号），`host.*` 为内建只读变量。
- 过滤器（`|` 串联，从左到右）：`upper`、`lower`、`trim`、`quote`（单引号 shell 转义，输出 `'...'`）、`json`（输出 JSON 字符串字面量，含引号）、`default("字面量")`（仅当变量未解析到值或为空串时生效；参数只支持双引号字符串，支持 `\"` 转义）。示例：`{{ db_host | quote }}`、`{{ port | default("80") }}`、`{{ banner | json }}`。
- 空白裁剪：`{{-` 与 `-}}` 分别裁掉占位符前/后的空白（换行、空格、制表符）。示例：`{%` 不识别，`{{- name -}}\n` 只输出值。
- 转义：`\{{` 输出字面量 `{{`（用于配置内容本身包含 `{{` 的场景）；其他反斜杠原样保留。
- **不支持** `{% if %}`/`{% for %}` 等控制语句（原样当普通文本保留，文档明确说明）；复杂模板请使用 Ansible Playbook。
- 解析错误定位：未闭合的 `{{`、非法变量路径、未知过滤器、`default` 参数格式错误 → 报错「模板第 N 行：……」，保存版本与渲染预览时都会校验。
- 渲染结果：返回 `(rendered string, usedVars []string, err error)`；按行/字符扫描一次完成，不执行任何代码。

### 6.2 变量定义 `variable_defs`（保存在版本行）

JSON 数组，元素：

```json
{
  "name": "listen_port",
  "type": "number",
  "required": false,
  "sensitive": false,
  "defaultValue": "80",
  "description": "监听端口"
}
```

| 字段 | 规则 |
| --- | --- |
| `name` | `^[A-Za-z_][A-Za-z0-9_]{0,63}$`；数组内唯一；不能以 `host` 作为单段名？允许 `host` 本身（不冲突，只有 `host.` 前缀保留） |
| `type` | `string` / `number` / `bool`（`Bool` 接受 `true`/`false`/`1`/`0`，统一规范为 `true/false` 存值） |
| `required` | 必填时最终解析值不能为 `""`（或缺失） |
| `sensitive` | `'1'` 时 `defaultValue` 必须为空；该变量的值只能来自变量集（或内建，但内建不冲突）；渲染预览/输出一律掩码；不允许请求覆盖 |
| `defaultValue` | 保存版本时先按 `type` 校验 |
| `description` | 说明 |

保存版本校验：

1. 解析模板内容语法；收集引用到的变量（`host.*` 除外）。
2. 每个被引用的变量必须在 `variable_defs` 中声明，否则报错列出未声明名称与行号（`default` 过滤器不会豁免「未声明」）。
3. 变量定义字段合法、重名检测、默认值类型校验、`sensitive` 与默认值互斥。
4. 未在模板中使用的变量定义允许存在（不报错，预览时标注「未使用」）。
5. 内容长度上限 256KB（超出拒绝）；变量定义数量上限 200；`defaultValue` ≤ 4KB。

### 6.3 变量来源与优先级

从低到高：

1. **默认值**：`variable_defs[].defaultValue`（来源 `default`）；
2. **变量集**：所选 `ops_config_var_set` 中同名项（来源 `varset`）；敏感值在此解密（仅内存）；
3. **执行时覆盖** `overrides`：仅允许非敏感声明变量，覆盖值当作字符串按声明 `type` 校验（来源 `override`）；`map[string]string`，数量上限 100，单值 ≤ 4KB；
4. **内建主机变量**（来源 `host`，最高且不可覆盖）：`host.id`（int 主键）、`host.name`（`ops_instance.name`）、`host.ip`、`host.os`。仅在按主机渲染（下发预览/渲染预览指定了示例主机）时可用；模板纯预览未选主机但引用了 `host.*` 时返回错误「该模板引用了 host.* 变量，请选择一台示例主机后再预览」。变量集/模板定义/overrides 中不允许出现带点号的名字，`host.` 前缀天然保留。

解析结果（不落明文）：

```json
[{"name":"listen_port","type":"number","required":false,"sensitive":false,
  "source":"varset","value":"8080","defaultValue":"80","used":true},
 {"name":"db_password","type":"string","required":true,"sensitive":true,
  "source":"varset","value":"******","defaultValue":"","used":true},
 {"name":"missing_var","type":"string","required":false,"sensitive":false,
  "source":"unset","value":"","defaultValue":"","used":true}]
```

渲染错误（按优先级返回可读中文）：缺失必填变量（列出所有）、类型不符、变量集被停用/不存在、覆盖敏感变量、模板语法错误。

### 6.4 渲染预览输出与语义

- 模板编辑器预览接口（`/api/config/template/render-preview`）请求可带已保存的 `versionId`，或直接带未保存的 `content` + `variableDefs`；可选 `varSetId`、`overrides`、`hostId`（示例主机，用于解析 `host.*`，要求该主机在当前用户可见范围内；模板预览不需要主机授权则 `hostId` 可省略，此时若引用 `host.*` 报错）。
- 响应：`{rendered, masked, variables:[...], errors:[], warnings:[]}`；`rendered` 是**掩码后**文本（把每个解析到的敏感值子串替换为 `******`，按值长度降序替换）；`masked` 表示是否发生过掩码；`variables` 为 6.3 的来源表；不返回真实内容哈希（避免对含密内容做离线猜测）。
- 下发预览按主机渲染时，除上述内容外还有真实 `render_hash`（仅用于执行期一致性校验，不显示渲染内容中的敏感值）。

### 6.5 掩码实现约定

- `MaskSensitive(rendered string, secrets []string) string`：把非空、按长度降序的 secret 精确子串替换为 `******`；文档注明「值过短（如 1–2 字符）可能导致预览/输出中无关文本被误掩码，仅影响展示文本，真实写入/执行使用未掩码内容」。
- 所有对外的渲染内容、变量快照、Ansible 输出、任务错误信息都走掩码函数；`finally` 类逻辑中不记录解密后的值到日志。

---

## 7. 版本控制与对比

### 7.1 版本操作

| 操作 | 接口 | 说明 |
| --- | --- | --- |
| 新建模板/Playbook | `add` | 创建主表 + 版本 1（未发布）；版本 `remark` 必填（如「初始版本」） |
| 保存新版本 | `version/save` | 不可变：`version_no = 当前最大 +1`；保存前执行模板语法/变量定义校验（模板）或 YAML 校验（Playbook）；不自动发布 |
| 发布 / 回滚 | `publish` | 目标版本必须属于该模板/Playbook；若 `target.version_no < 当前发布版本号` → 记录 `rollback`，否则 `publish`；更新主表 `published_version_id/published_at/published_by`，写 `ops_config_template_change`（模板），Playbook 的发布记录以 `sys_log` + 版本行 remark 体现（不单独建变化表，保持简单；如需审计可在后续复用模板变更表） |
| 版本列表 | `version/list` | 返回 `{id, versionNo, remark, createdBy, createdAt, published}`，按 versionNo 倒序 |
| 版本详情 | `version/detail` | 返回版本内容与变量定义（或 defaultVars） |
| 版本对比 | `version/diff` | 见 7.2 |
| 删除模板/Playbook | `delete` | 软删；模板被未删除的配置项引用时拒绝；Playbook 有待执行/运行中 run 时拒绝；历史版本行保留（随主表软删不可见） |

规则补充：

- 编辑主表元数据（名称/分类/说明/启用）走 `edit`，不产生新版本。
- 「当前发布版本」是部署/执行的默认版本；下发预览与 Ansible 执行记录都固化 `version_id` 与 `version_no`，后续发布/回滚不影响历史。
- 并发保存版本依靠唯一索引 `(template_id/playbook_id, version_no)`；冲突时返回「版本冲突，请刷新后重试」。
- 删除/停用不影响已创建的下发任务/执行记录。

### 7.2 版本对比输出

`version/diff`（模板与 Playbook 各自提供）入参 `{templateId|playbookId, fromVersionId, toVersionId}`（限制在 10000 行内，否则报错提示内容过大）。`services/configmgmt/diff.go` 自研行级 diff（LCS/Myers，纯函数、无依赖）：

```json
{
  "from": {"versionId": 2, "versionNo": 2},
  "to": {"versionId": 3, "versionNo": 3},
  "content": {
    "unified": "--- v2\n+++ v3\n@@ -1,4 +1,4 @@\n listen 80;\n-server_name old;\n+server_name new;\n root /var/www;\n",
    "added": 1, "removed": 1, "changed": 1
  },
  "variables": [
    {"name": "server_name", "change": "changed",
     "from": {"type": "string", "required": true, "sensitive": false, "defaultValue": "", "description": "旧"},
     "to":   {"type": "string", "required": true, "sensitive": false, "defaultValue": "", "description": "新"}},
    {"name": "upstream", "change": "added",
     "from": null,
     "to": {"type": "string", "required": false, "sensitive": false, "defaultValue": "", "description": ""}},
    {"name": "old_var", "change": "removed", "from": {…}, "to": null}
  ]
}
```

- 内容 diff：按行分割（统一 `\n`，保留结尾换行语义），生成带 3 行上下文的 unified diff；`changed` 统计为「一段连续的删除+新增」块数（实现时按 hunk 内配对计数，前端只需展示 `unified` 与 `added/removed`）。输出中不包含变量真实值（模板内容是模板原文，不含变量集值）。
- 变量 diff：按 `name` 键比较定义（类型/必填/敏感/默认值/说明），输出 `added`/`removed`/`changed`；顺序变化不算变更。Playbook 则对比 `default_vars`（按 key 比较，输出同样结构，`change` 同上，值直接是 JSON 字面量——`default_vars` 约定非敏感）。
- 不比较「当前发布状态」（发布状态是主表字段，在版本列表展示）。

### 7.3 与变量快照的关系

- 版本记录的是**变量定义 + 默认值**；变量集的**真实值**不进版本（变量集独立管理、可跨模板复用）。
- 下发任务/Ansible 执行记录保存**解析后的变量快照**（掩码 + 来源）与真实渲染哈希；任务详情可据此复盘「当时用了哪些变量、来自哪一层」。
- 发布/回滚只改模板版本指针，不改变量集；因此同一个版本在不同变量集下可渲染出不同配置（由任务快照记录实际用了哪个变量集）。

---

## 8. 配置下发与同步

### 8.1 状态机

任务（`ops_config_deploy_task.status`）：

```
preview ──confirm(CAS)──> running ──> success
                                   ├─> partial_fail
                                   └─> failed
```
- `preview`：仅预览，不执行；未确认的预览任务永久保留（可由后续清理策略处理），不占资源。
- `confirm` 只能对 `preview` 调用；其他状态返回「任务已确认或状态已变化」。
- 回滚任务（`action='rollback'`）创建即为 `running`（不需要再预览，恢复对象是明确备份；界面要求二次确认），结束后 `success` / `partial_fail` / `failed`。

主机（`ops_config_deploy_host.status`）：`pending → running → success | failed`。  
阶段（`stage`）：`prepare → render → connect → backup → write → replace → validate → reload → done`；校验/重载失败进入 `rollback`。

### 8.2 预览（`/api/config/deploy/preview`）

入参两种模式：

- 配置项模式：`{bindingId, overrides?, ticketId?}`；
- 临时模式：`{templateId, varSetId?, targetType, targetIds:[int], remotePath, fileMode?, fileOwner?, fileGroup?, useSudo?, backupEnabled?, backupKeep?, validateCmd?, reloadCmd?, timeout?, overrides?, ticketId?}`。

服务层步骤（事务内落库）：

1. 构造 `Actor`（`userId/userName` 从 `gin.Context`；`IsSuperAdmin = userId == 1`）；**忽略请求体里的操作人字段**。
2. 取配置：binding 模式校验 binding 存在/启用；模板存在/启用；取模板 `published_version_id`（未发布 →「模板尚未发布版本，请先发布」）；版本行读取内容与变量定义；变量集存在/启用（如指定）。
3. **目标解析与授权**：按 `targetType`/`targetIds` 展开主机（`group` → `ops_instance_group` 关联的 `ops_instance`，仅 `status='1' AND del_flag='0'`；主机类型同）；去重、保持 id 升序；任一目标不存在/停用 → 拒绝并列出；非超管必须对所有目标主机有 `ops_user_instance_auth` 授权（主机授权或分组授权覆盖），否则拒绝并列出未授权主机名（不静默跳过）。
4. **凭证解析**：对每台主机调用 `instance.GetUserAvailableKeys(actor.UserId, instanceId, isSuperAdmin)`，取第一条可用且启用（`ops_key.status`？本项目 `ops_key` 用 `del_flag='0'` 与 `status='1'` 校验，沿用）作为该主机凭证；任一主机无凭证 → 拒绝并列出主机（「未授权登录凭证」）。
5. 变量解析与逐主机渲染（6.3/6.4）：真实内容只在内存；计算 `render_hash`（sha256 hex，小写）；掩码输出。
6. 命令步骤预览（不含真实内容与随机名，统一占位说明）：返回给前端并落库 `commands_preview`。
7. 落库：任务（`status='preview'`，`spec_snapshot` 记录全部参数 + `varSetId` + `templateVersionId` + binding 快照；`vars_snapshot` 掩码）与每主机行（`status='pending'`、`rendered_preview`、`render_hash`、`vars_snapshot`、`commands_preview`、`key_id` 等）。
8. 返回 `{taskId, hosts:[{instanceId,instanceName,instanceIp,renderedPreview,varsSnapshot,commandsPreview}], vars:[...]}`。

说明：配置项「同步」= 前端用 `{bindingId}` 调本接口再确认；临时下发不保存配置项，`binding_id=0`。

### 8.3 确认与执行（`/api/config/deploy/confirm`）

1. `Actor` 权限复核：仍满足目标主机授权与凭证可用（不满足则任务置 `failed` 并记 `error`，不执行任何远端命令）。
2. CAS：`UPDATE ops_config_deploy_task SET status='running', started_at=? WHERE id=? AND status='preview' AND del_flag='0'`；`RowsAffected==0` → 返回「任务已确认或状态已变化」。回滚任务的 CAS 用 `status='preview'` 不适用（不存在）。
3. 启动 goroutine `go ExecuteDeployTask(taskId)`（异步，接口立即返回）；服务进程重启时遗留的 `running` 任务不会自动续跑，需在启动/查询时标记为 `failed`（错误「服务重启导致任务中断」）——实现时在 `main.go` 或首次查询时处理，与证书/资产发现任务的恢复思路一致。
4. 执行 goroutine：加载任务 + 主机行 + `spec_snapshot`；并行度上限 `deployMaxConcurrent = 10`（worker 池）；每主机独立超时 `timeout` 秒；主机内执行 8.4；结束后汇总 `success_hosts/fail_hosts` 与任务 `status`（无失败→`success`；全部失败→`failed`；否则 `partial_fail`），写 `finished_at`。

**执行前重渲染校验**：用任务快照里的模板版本/变量集/覆盖变量重新解析并渲染；与主机行 `render_hash` 不一致 → 该主机 `status='failed', stage='render', error='预览后模板/变量已变化，请重新预览'`，不连接主机。变量集密文解密在内存完成；任务只保存掩码快照。

### 8.4 单主机执行流程（`deploy_host.go`，依赖 `Remote` 接口便于单测）

远端路径/权限/命令校验（`commands.go`）：

- `remote_path`：绝对路径，`^/[A-Za-z0-9_./@+,-]{1,400}$`，`path.Clean(p) == p`，不能是 `/`，禁止 `..` 段；**禁止路径前缀**（不可通过配置绕过）：`/etc/shadow`、`/etc/gshadow`、`/etc/sudoers`、`/etc/sudoers.d/`、`/etc/ssh/authorized_keys`、`/etc/ssh/authorized_keys2`、`/root/.ssh/`、`/proc/`、`/sys/`、`/dev/`。
- `file_mode`：`^0[0-7]{3}$`（如 `0644`）。
- `file_owner`/`file_group`：空或 `^[a-z_][a-z0-9_-]{0,31}$`。
- `validate_cmd` 白名单（Go 正则，**不允许自带 `sudo`**，由 `use_sudo` 统一加 `sudo -n `）：
  ```
  ^(?:nginx -t(?: -c /[A-Za-z0-9_./@-]+)?|httpd -t|systemd-analyze verify /[A-Za-z0-9_./@-]+|(?:bash|sh) -n /[A-Za-z0-9_./@-]+|python3? -m py_compile /[A-Za-z0-9_./@-]+|jq empty /[A-Za-z0-9_./@-]+|true)$
  ```
- `reload_cmd` 白名单（不允许自带 `sudo`）：
  ```
  ^(?:nginx -s (?:reload|reopen)|systemctl (?:reload|restart|reload-or-restart) [A-Za-z0-9@._-]+|apache2ctl (?:graceful|reload)|httpd -k (?:graceful|restart)|supervisorctl (?:reread|update)(?: (?:all|[A-Za-z0-9_.:-]+))?|true)$
  ```
- 白名单集中定义在 `commands.go`，新增命令必须走代码评审；任何 shell 元字符（`; & | > < \` $ ( )`、换行、空字节）都不在白名单内。
- `shellQuote(s)`：单引号包裹并把 `'` 替换为 `'"'"'`（沿用证书部署的写法）。虽然路径已严格校验，仍对拼入命令的所有路径做引号转义。
- `use_sudo='1'`：所有需要特权的命令加 `sudo -n ` 前缀（非交互，无免密 sudo 立即失败并返回可读原因，不会挂起等待密码）。属主/属组的 `chown` 仅在对应字段非空时执行。
- **内容写入**：不经过 shell 转义拼接——通过 SSH 会话的 stdin 传输真实渲染内容，远端执行 `tee '<tmp>' > /dev/null`（有 sudo 时为 `sudo -n tee '<tmp>' > /dev/null`）；临时文件与目标同目录，命名 `.<basename>.ops-go-tmp-<8位随机hex>`（`crypto/rand`）。
- 临时文件先以 `0600` 创建，写完后 `chmod <file_mode> '<tmp>'`，需要时 `chown '<owner>[:<group>]' '<tmp>'`。

`Remote` 接口（`remote.go`）：

```go
type Remote interface {
    // Run 执行单条命令；stdin 非空时经会话标准输入传入；返回合并输出与退出码
    Run(ctx context.Context, cmd string, stdin []byte) (output string, exitCode int, err error)
    Close() error
}
```

- 真实实现 `sshRemote`：用 `utils.NewSSHClient(&utils.HostInfo{Ip, Port, User, Credentials, Type})`（新增的共享助手，复用 `Task` 的凭证解密与密码/密钥认证）建立连接；每条命令新建 session（`session.Stdin`/`CombinedOutput`），上下文超时/取消时关闭 session 并返回错误（沿用 `task_engine.executeCommand` 的 `select ctx.Done()` 写法）；`*ssh.ExitError` 取 `ExitStatus()` 作为退出码，传输层错误单独区分。
- 单测实现 `fakeRemote`：记录命令序列、可注入各命令输出/退出码，不需要数据库/SSH（见第 15 节）。

步骤（成功路径）：

1. `prepare`：校验 snapshot、解密凭证、建立连接；
2. `render`：比对重算的 `render_hash`；
3. 探测原文件：`test -e '<path>'`（退出码 0=存在）；
4. `backup`：存在且 `backup_enabled='1'` → `cp -a '<path>' '<path>.ops-go-bak-<yyyyMMddHHmmss>'`，记录 `backup_path`；`had_original` 按探测结果写（即使未开备份也记录是否存在；未开备份且原文件存在时，失败自动回滚无法恢复原内容 → 文档提示 `backup_enabled='1'` 强烈建议开启）；
5. `write`：`tee '<tmp>' > /dev/null` 传入内容；`chmod`；需要时 `chown`；
6. `replace`：`mv -f '<tmp>' '<path>'`（同目录 rename，原子替换）；成功即目标新配置生效；
7. `validate`（可空）：执行白名单命令（`use_sudo` 时加 `sudo -n `）；
8. `reload`（可空）：执行白名单命令；
9. `done`：清理临时文件（失败路径也 best-effort 清理）、备份轮转（同目录匹配 `<basename>.ops-go-bak-*` 的文件按时间倒序保留最新 `backup_keep` 份，由 Go/SFTP 或内部生成的安全命令完成，见下）。

**失败处理与自动回滚**：

| 失败阶段 | 处理 | 主机结果 |
| --- | --- | --- |
| prepare/render/connect | 未触碰远端文件，不新建临时文件 | `failed`，`stage=...`，`rolled_back='0'` |
| backup/write/replace | 原文件尚未被替换（replace 的 `mv` 失败则原文件仍在），清理临时文件即可；若备份已创建保留 | `failed`，`stage=...` |
| validate | 新文件已替换但校验失败 → 若有备份且 `had_original='1'`：`mv -f '<backup>' '<path>'`；若 `had_original='0'`：`rm -f '<path>'`；未执行 reload（新配置从未上线）。成功恢复 → `rolled_back='1'`；恢复失败 → `rolled_back='0'`、`rollback_error`、`stage='rollback'` | `failed`，`stage=validate` |
| reload | 新文件已替换且校验通过但 reload 失败 → 恢复备份/删除新文件（同上）；恢复后再 best-effort 执行一次 reload 让服务回到旧配置（旧配置原本在运行，失败仅记录） | `failed`，`stage=reload` |

- 回滚在所有阶段都记录 `output`（截断）与 `error`（含关键输出首 500 字符）。
- **手工回滚**（`/api/config/deploy/rollback`）：对 `action='deploy'` 且 `status IN ('success','partial_fail')` 且 `rollback_started='0'` 的任务，CAS `UPDATE ops_config_deploy_task SET rollback_started='1' WHERE id=? AND rollback_started='0' AND status IN ('success','partial_fail')`（失败返回「该任务不可回滚或已发起过回滚」）；创建 `action='rollback'`、`source_task_id=原任务`、`status='running'` 的回滚任务，复制原任务 `spec_snapshot`（含路径、reload、use_sudo、timeout）与成功主机的主机行（`backup_path`、`had_original`），异步逐主机恢复：
  - `had_original='1'`：先确认备份文件仍存在（`test -e '<backup>'`），`mv -f '<backup>' '<path>'`，再执行 `reload_cmd`（若有；`use_sudo` 同样前缀）；成功 → 回滚主机行 `success`，并把原任务主机行 `rolled_back='1'`；
  - `had_original='0'`：`rm -f '<path>'`，再执行 reload（若有）；
  - 失败 → 回滚主机行 `failed`，写 `error`/`rollback_error`。
- 回滚只恢复原任务中 `status='success'` 的主机；自动回滚已成功的主机（`rolled_back='1'`）不重复处理。
- 备份轮转：替换成功且 `backup_enabled='1'` 后，列出同目录 `<basename>.ops-go-bak-*` 文件（通过新增的 `Remote.List`/或 SFTP 当前凭证的 `sftp.Client.ReadDir`），按文件名时间戳倒序保留 `backup_keep` 份、删除其余；失败仅记录不影响主结果。实现上优先复用 `utils.NewSftpClient` 的 `Client.ReadDir/Remove`（一次额外连接），或给 `Remote` 增加 `List/Remove` 方法并在 SSH 实现里用 sftp 子系统（推荐给 `Remote` 增加 `List(ctx, dir) ([]RemoteFile, error)` 与 `Remove(ctx, path) error`，SSH 实现内部建立 `sftp.NewClient(sshClient)`；这样 fake 也能测）。

### 8.5 并发、幂等与越权防护

- 确认并发：任务级 CAS（`status='preview'`）；重复点击只有一个成功。
- 回滚并发：`rollback_started` CAS。
- 主机级：每任务主机行 `(task_id, instance_id)` 唯一；执行 goroutine 内用队列保证每主机只处理一次。
- 越权：目标主机授权在 **预览** 与 **确认**（执行前）各校验一次；「我的主机」范围由 `ops_user_instance_auth` 决定，超管全量；服务层不信任任何前端传的主机/凭证字段（`targetIds` 只作为请求意图，仍需授权校验）；详情/列表按 **创建人/管理员（超管）**？数据范围定义：
  - 超管（用户 ID=1）可查看全部下发任务、执行记录、模板、变量集、配置项、Playbook；
  - 其他用户通过菜单/Casbin 权限点访问页面；`binding`/`template`/`varset` 管理页权限即授予其管理能力（不按创建人隔离，与 `database`/`cmdb` 模块一致）；
  - 下发任务与 Ansible 执行记录：普通用户只能看到**自己发起**的任务/记录及其详情（`operator_id = 当前用户`）；超管可见全部。列表与详情均强制该过滤，请求体中的 `operatorId` 等字段忽略。
- 服务重启后的 `running` 任务：启动时把 `status='running'` 的 config deploy task/Ansible run 标记为 `failed`（错误「服务重启导致任务中断」），避免永远转圈（同资产发现任务的恢复思路）。
- 凭证在任务执行期间可能被删除/停用：执行前重新校验 `ops_key` 可用，不可用则该主机失败并提示（不阻断其他主机）。

### 8.6 配置项与模板联动规则

- 配置项绑定模板，不绑定具体版本：每次预览取模板当前 `published_version_id`（快照进任务）；模板无发布版本时拒绝预览。
- 模板停用/删除：模板删除需无未删除配置项引用；模板停用后新预览拒绝（已有任务继续用快照版本）。
- 变量集删除需无配置项引用（`var_set_id`）；停用后新预览拒绝。
- 目标主机/分组后续变更（如主机从分组移除）以预览/执行时点为准：预览时固化主机列表与凭证到主机行，确认执行使用该固化列表（避免预览后目标漂移）；但执行前仍校验操作人的主机授权与凭证可用。

### 8.7 与工单的可选联动点（本期不强制/不自动）

- 字段：`ops_config_deploy_task.ticket_id`、`ops_ansible_run.ticket_id`（0 未关联）；`deploy/preview` 与 `ansible/execute` 接受可选 `ticketId` 仅作记录（本期不校验其状态、不改变流程）。
- 约定 `biz_type` 取值（工单侧扩展时使用）：`config_deploy`（`biz_id=下发任务 ID`）、`ansible`（`biz_id=Ansible 执行 ID`）。
- 后续接入步骤（见第 10 节）不改本模块表结构。

---

## 9. Ansible Playbook 集成

### 9.1 存储与版本

- 模型见 5.9；版本内容为 YAML，保存版本时做**结构校验**（用 `gopkg.in/yaml.v3`，已在依赖树中）：
  1. 能解析为 YAML（`yaml.Unmarshal` 到 `[]map[string]any`）；
  2. 必须是 plays 列表（顶层为 sequence），至少 1 个 play；
  3. 每个 play 必须有非空字符串 `hosts` 字段；
  4. 内容 ≤ 256KB；`default_vars` 必须是 JSON 对象（`map[string]any`，值仅允许字符串/数字/布尔/字符串数组/嵌套对象简单值，拒绝敏感字段名提示？不强制），≤ 32KB；
  5. 不执行任何 YAML 自定义标签（`yaml.v3` 默认不会调用任意构造函数；不使用 `UnmarshalYAML` 的业务类型）。
- 版本发布/回滚与模板一致（`publish` 接口自动按版本号判定 `publish/rollback`，记录在 `sys_log` 与版本行、主表发布字段）。
- 不提供「从工单/外部仓库同步 Git」等，本期只做手工编辑与版本管理。

### 9.2 目标解析、变量与预览

- 目标解析、权限、凭证解析与第 8.2 节 2–4 步完全相同（复用同一 `resolveTargets` 函数）。
- 变量合并（传给 Ansible 的 extra vars）：Playbook 版本 `default_vars`（低）< 变量集（`var_set_id`，敏感值在内存解密）< 请求 `extraVars`（高；仅非敏感；不能覆盖变量集中标记敏感的同名字段 → 拒绝）。
- 预览接口 `execute-preview`（无副作用、不落库）：返回
  ```json
  {
    "ansibleAvailable": true,
    "binaryPath": "/usr/bin/ansible-playbook",
    "version": "ansible [core 2.16.0]",
    "command": "ansible-playbook -i <临时目录>/inventory.yml -e @<临时目录>/extra_vars.json [--check] <临时目录>/playbook.yml",
    "playbook": {"versionId": 5, "versionNo": 2, "contentHash": "sha256 hex"},
    "playbookContent": "（YAML 原文，便于执行前复核；不是机密）",
    "inventory": [{"instanceId": 1, "alias": "host_1", "name": "web-01", "ip": "10.0.0.5", "port": 22, "user": "root", "authType": "key|password"}],
    "vars": [{"name": "...", "source": "default|varset|extra", "value": "（敏感为 ******）", "sensitive": false}],
    "checkMode": false,
    "warnings": ["目标机可能需要 Python 3；没有 Python 时请使用 gather_facts: false + raw 模块"]
  }
  ```
  `command` 中的临时目录/文件名用占位符，不泄露真实路径；真实执行时由服务端生成临时文件。凭证不出现在预览中。
- 执行接口 `execute` 重新做全部校验（不依赖预览结果），创建 `ops_ansible_run`（`pending`）→ 异步执行；成功后返回 `{runId, runNo}`。

### 9.3 执行隔离与安全（`ansible_exec.go`）

- 二进制路径：`ANSIBLE_PLAYBOOK_BIN` 或 `exec.LookPath("ansible-playbook")`；用 `exec.CommandContext`（**不经 shell**，不允许用户控制二进制）。
- 临时目录：`os.MkdirTemp(configTmpDir(), "ops-ansible-")`（`configTmpDir()` = 环境变量 `CONFIG_TMP_DIR`，默认 `os.TempDir()`），目录权限 `0700`；`defer os.RemoveAll`。目录内：
  - `playbook.yml`（版本内容，`0600`）；
  - `inventory.yml`（用 `yaml.v3` 生成，避免 INI 注入：`all.hosts.<alias>` 中放 `ansible_host/ansible_port/ansible_user/ansible_ssh_private_key_file` 或 `ansible_password`，并统一放 `ansible_ssh_common_args: "-o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR"`；与现有 `InsecureIgnoreHostKey` 一致）；
  - 密钥认证：把解密后的私钥写入 `key_<alias>` `0600`，inventory 引用其临时路径；密码认证：`ansible_password` 写入 inventory（`0600`），不放入命令行参数（避免 `ps` 泄露）；`defer` 清理随目录整体删除；
  - `extra_vars.json`（合并后的变量，`0600`；仅非敏感，敏感值仅存在于变量集解密后的值里？——注意：变量集中的敏感变量若被模板/Playbook 引用，Ansible 需要在 vars 中拿到真实值，因此 extra_vars.json 会包含解密后的敏感值，但该文件在 `0700` 临时目录、`0600`、执行结束即删，且**不写入数据库/日志/命令行**。`vars_snapshot` 只存掩码）；
  - `ansible.cfg`（`[defaults] host_key_checking=False retry_files_enabled=False interpreter_python=auto_silent`），通过 `ANSIBLE_CONFIG` 指向。
- 进程环境（最小化，按白名单构造，不继承 Ops-Go 的 `DB_DSN/JWT_SECRET/RSA_PRIVATE_KEY` 等）：`PATH`、`HOME=<tempdir>`、`TMPDIR=<tempdir>`、`LANG=C.UTF-8`、`PYTHONIOENCODING=utf-8`、`ANSIBLE_CONFIG=<tempdir>/ansible.cfg`、`ANSIBLE_HOST_KEY_CHECKING=False`、`ANSIBLE_FORCE_COLOR=0`、`ANSIBLE_NOCOLOR=1`、`ANSIBLE_RETRY_FILES_ENABLED=False`、`ANSIBLE_LOCAL_TEMP=<tempdir>/.ansible`、`ANSIBLE_REMOTE_TEMP=/tmp/.ansible-ops`。不额外传 `-e` 命令行参数（变量走 `-e @extra_vars.json`）。
- 命令行参数（固定顺序、代码内生成）：`-i <inventory.yml> -e @<extra_vars.json> [--check] <playbook.yml>`；**不提供**任意 CLI 参数/`--limit`（目标已由 inventory 限定），不提供 `--tags`/`--extra-vars` 透传（后续需要再加白名单字段）。`--diff` 可选常量；`--check` 由 `check_mode='1'` 决定（注意 `--check` 是 Ansible 的 dry-run，只做模拟不落盘，部分模块/命令可能不支持检查模式，预览及页面需提示）。
- 超时：默认 300 秒，范围 10–3600；`exec.CommandContext` + 进程组（Linux：`SysProcAttr{Setpgid:true}`，超时/取消时 `syscall.Kill(-pgid, SIGKILL)`；提供 `ansible_proc_unix.go` 与 `ansible_proc_other.go` 构建标签，Windows 退化为 `Process.Kill()`）。
- 输出限制：自定义 `limitedBuffer`（上限 256KB，超出丢弃并置 `output_truncated='1'`）；执行结束把输出中本次敏感变量值（长度降序）替换为 `******` 后入库/返回；`host_summary` 用正则从 `PLAY RECAP` 解析（如 `web-01 : ok=5 changed=2 unreachable=0 failed=0 skipped=0 rescued=0 ignored=0` → `{host, ok, changed, unreachable, failed, skipped}` 数组）。
- 取消：内存注册表 `map[runId]context.CancelFunc`（`sync.Mutex`），取消接口触发 cancel → 进程组被杀 → 状态 `cancelled`（若进程已结束则幂等返回）；服务重启后注册表为空，残留 `running` 记录在启动时置 `failed`。
- 并发限制：同时运行的 Ansible 任务数上限（如 4，信号量）；超过的新任务保持 `pending` 排队或直接拒绝？简单起见：允许同时创建，goroutine 内排队等待信号量（`pending` 状态展示为执行中前置），不拒绝；本期限制单机并发 4，文档注明。
- 审计：`ops_ansible_run` 记录操作人、版本、目标、变量（掩码）、exit code、输出、耗时；`sys_log` 自动记录请求（模块 `config`）。请求体不允许携带敏感值。
- 权限：编辑/发布 Playbook 与执行是不同权限点（`config:ansible:edit` / `config:ansible:execute`），执行权限应只授予可信运维角色；页面在权限说明中注明「Playbook 可在目标机执行任意命令，等同高权限运维操作」。

### 9.4 执行流程

1. `execute`：校验（Playbook 启用、指定版本（默认发布版本）存在、目标授权/凭证、变量校验、Ansible 可用性）；创建 run（`pending`，`run_no` 插入后回填），投递异步执行（受并发信号量约束）。
2. 执行：CAS `pending → running`（写 `started_at`）；创建临时目录与文件；启动 ansible-playbook；等待结束/超时/取消；汇总状态（退出码 0 → `success`；超时 → `timeout`；取消 → `cancelled`；否则 `failed`，`error` 写 stderr 末尾或「退出码 N」）；掩码输出、解析 recap、写 `finished_at`。
3. 页面轮询 `run/detail`（执行中 2 秒轮询，结束停止）；`output` 以等宽字体 `<pre>` 展示（滚动容器，不自动换行破坏 YAML/日志？允许横向滚动）。

---

## 10. 与工单审批的联动扩展点（本期只留字段，不改 ticket）

本期现状：`services/ticket/state.go` 的 `Executor*` 仅有 `none/instance_auth/task/sql/cert_deploy`，工单执行器注册表尚未实现（ticket 设计文档 5.8 预留）。本模块预留：

- `ops_config_deploy_task.ticket_id`、`ops_ansible_run.ticket_id`（默认 0）。
- `deploy/preview`、`deploy/rollback`、`ansible/execute` 入参可选 `ticketId`（仅保存）；`deploy/page`、`deploy/detail`、`ansible/run/page`、`ansible/run/detail` 出参带 `ticketId`。
- 服务层导出可直接被工单执行器调用的方法（签名示意，不 import ticket，避免循环依赖）：
  ```go
  // services/configmgmt
  func (s *DeployService) PreviewFromBinding(bindingId int, overrides map[string]string, actor Actor, ticketId int) (int, error)
  func (s *DeployService) Confirm(taskId int, actor Actor) error
  func (s *DeployService) Rollback(taskId int, actor Actor) (int, error)
  func (s *AnsibleService) Execute(req AnsibleExecuteRequest, actor Actor, ticketId int) (int, error)
  ```
  工单侧后续实现执行器 `config_deploy` / `ansible` 时在 `services/ticket` 中注册并调用上述方法，在任务/执行记录 `ticket_id` 上关联并回写工单 `biz_type='config_deploy'`（`biz_id=taskId`）或 `biz_type='ansible'`（`biz_id=runId`），完成后调用工单完成动作。
- 后续所需的最小改动清单：`services/ticket/state.go` 执行器枚举 + `IsExecutor` 增加 `config_deploy`、`ansible`；`ops-go-ui/src/views/ticket/components/dict.ts` 的执行器选项与 `views/ticket/type/dialog.vue` 下拉；工单执行器适配（新增 `services/ticket/executor_config.go` 与注册）；`docs/ticket-workflow-design.md` 5.8 表格补两行。**本期不做**。

---

## 11. 接口清单

### 11.1 通用约定

- 前缀 `/api/config`，**全部静态 POST**，ID 走请求体（Casbin 精确匹配，不能出现路径参数）。
- 响应沿用 `BaseController`：成功 `{code:200,msg:"success",data:...}`；分页 `{code,msg,data,total,totalPage,pageNum,pageSize}`；失败 `{code:<httpStatus>,msg:"中文原因"}`（400 参数/校验、403 权限/数据范围、409 并发状态变化、500 系统错误）。
- 分页统一 `pageNum<=0→1`、`pageSize<=0→10`、`pageSize>200→200`。
- 操作人身份一律从 `gin.Context`（`userId`/`userName`）取；请求体中的 `operatorId/operatorName/status/round` 等一律忽略。
- 时间参数用 Unix 秒（`startAt`/`endAt`，int64，<=0 不限）；响应时间为 RFC3339 字符串。
- 关键字搜索统一 `LOWER(col) LIKE ?`（入参 `strings.ToLower(strings.TrimSpace(keyword))`），兼容 PG。
- 长度限制：模板/Playbook 内容 ≤256KB；变量定义/变量集 ≤200 项；`extraVars`/`overrides` ≤64KB 且 ≤100 键；`remark` ≤500 字；输出 ≤256KB（Ansible）/16KB（单主机下发）。
- 请求体不携带敏感值（见 4.5）；`sys_log` 会记录请求/响应体，接口设计上已保证响应中敏感值均为 `******`。

### 11.2 通用辅助

| # | 路径 | 权限点 | 入参 | 出参 |
| --- | --- | --- | --- | --- |
| 1 | `/api/config/target/options` | `config:target:options` | `{keyword?}` | `{hosts:[{id,name,ip,os,groupIds:[int]}],groups:[{id,name,parentId}]}`：超管返回全部启用主机/分组；普通用户仅返回其 `ops_user_instance_auth` 授权的主机（含授权分组展开后的主机）与授权分组；供配置项/Ansible 执行弹框选择目标 |
| 2 | `/api/config/ansible/status` | `config:ansible:status` | `{}` | `{available,binaryPath,version,message,checkedAt}`（60 秒缓存；`available=false` 时 `message` 为可读安装/环境变量提示） |

### 11.3 配置模板（12 个）

| # | 路径 | 权限点 | 入参 | 出参 | 说明 |
| --- | --- | --- | --- | --- | --- |
| 3 | `/api/config/template/page` | `config:template:list` | `{pageNum,pageSize,keyword,category,enabled}` | 分页 `TemplateRow[]`：`{id,name,category,description,enabled,publishedVersionId,publishedVersionNo,publishedAt,publishedBy,versionCount,updatedAt}` | keyword 匹配 name/description |
| 4 | `/api/config/template/detail` | `config:template:detail` | `{id,versionId?}` | `{template:{...同 TemplateRow}, version:{id,versionNo,content,variableDefs,remark,createdBy,createdAt}, latestVersionNo, publishedVersionId}` | `versionId` 缺省取发布版本（无发布版本取最新版本） |
| 5 | `/api/config/template/add` | `config:template:add` | `{name,category,description,enabled,content,variableDefs,remark}` | `{id,versionId,versionNo}` | 创建模板 + 版本 1（未发布）；校验模板语法/变量定义/remark 必填 |
| 6 | `/api/config/template/edit` | `config:template:edit` | `{id,name,category,description,enabled}` | 无 | 仅元数据；名称未删除内唯一 |
| 7 | `/api/config/template/delete` | `config:template:delete` | `{id}` | 无 | 被未删除配置项引用时拒绝并给出配置项名；否则软删 |
| 8 | `/api/config/template/version/save` | `config:template:version-save` | `{templateId,content,variableDefs,remark}` | `{versionId,versionNo}` | 不可变新版本；校验同 add；并发唯一索引冲突返回冲突提示 |
| 9 | `/api/config/template/version/list` | `config:template:version-list` | `{templateId}` | `[{id,versionNo,remark,createdBy,createdAt,published}]` | 按 versionNo 倒序 |
| 10 | `/api/config/template/version/detail` | `config:template:version-detail` | `{templateId,versionId}` | `{id,versionNo,content,variableDefs,remark,createdBy,createdAt}` | 版本必须属于该模板 |
| 11 | `/api/config/template/version/diff` | `config:template:diff` | `{templateId,fromVersionId,toVersionId}` | `{from:{versionId,versionNo},to:{...},content:{unified,added,removed,changed},variables:[{name,change,from,to}]}` | 限制 10000 行内 |
| 12 | `/api/config/template/publish` | `config:template:publish` | `{templateId,versionId,remark?}` | `{action:"publish"\|"rollback"}` | 目标版本号 < 当前发布版本号 → 回滚；更新发布指针 + 变更记录（同一事务、CAS 防并发发布：`WHERE id=? AND published_version_id=?`） |
| 13 | `/api/config/template/render-preview` | `config:template:preview` | `{templateId?,versionId?,content?,variableDefs?,varSetId?,overrides?,hostId?}` | `{rendered,masked,variables:[{name,type,required,sensitive,source,value,defaultValue,used}],errors:[],warnings:[]}` | 未保存草稿可传 content/variableDefs；`hostId` 需在当前用户可见主机内（示例主机） |
| 14 | `/api/config/template/options` | `config:template:options` | `{}` | `[{id,name,publishedVersionId,publishedVersionNo,enabled}]` | 仅启用且有发布版本的模板（配置项弹框用；未发布的也返回但前端禁用并提示，`publishedVersionId=0`） |

> 模板变更记录查询：本期不单独提供接口，`version/list` 已含版本 remark/createdBy/createdAt，发布/回滚的 `from→to` 在 `sys_log` 与主表 `published_*` 字段可见；如后续需要「变更历史」页签，可补 `/api/config/template/change/list`（表已设计好）。

### 11.4 变量集（7 个）

| # | 路径 | 权限点 | 入参 | 出参 | 说明 |
| --- | --- | --- | --- | --- | --- |
| 15 | `/api/config/varset/page` | `config:var:list` | `{pageNum,pageSize,keyword,enabled}` | 分页 `{id,name,description,enabled,varCount,sensitiveCount,updatedAt}` | |
| 16 | `/api/config/varset/detail` | `config:var:detail` | `{id}` | `{id,name,description,enabled,vars:[{name,value(masked),sensitive,hasValue}]}` | 敏感值永不返回明文 |
| 17 | `/api/config/varset/add` | `config:var:add` | `{name,description,enabled,vars:[{name,value,sensitive}]}` | `{id}` | 敏感值加密；校验变量名/重名/长度；请求体在中间件脱敏 |
| 18 | `/api/config/varset/edit` | `config:var:edit` | `{id,name,description,enabled,vars}` | 无 | `value='******'` 且原值为敏感 → 保持原密文；`value=''` → 清空/删除该变量值；敏感开关变更需显式给新值（给 `******` 且原非敏感 → 视为空） |
| 19 | `/api/config/varset/delete` | `config:var:delete` | `{id}` | 无 | 被未删除配置项引用时拒绝 |
| 20 | `/api/config/varset/toggle` | `config:var:toggle` | `{id,enabled}` | 无 | |
| 21 | `/api/config/varset/options` | `config:var:options` | `{}` | `[{id,name,varNames:[string]}]` | 仅启用变量集；不返回值 |

### 11.5 配置项（6 个）

| # | 路径 | 权限点 | 入参 | 出参 | 说明 |
| --- | --- | --- | --- | --- | --- |
| 22 | `/api/config/binding/page` | `config:binding:list` | `{pageNum,pageSize,keyword,templateId,enabled}` | 分页 `{id,name,templateId,templateName,varSetId,varSetName,targetType,targetCount,remotePath,validateCmd,reloadCmd,useSudo,enabled,updatedAt}` | targetCount = 展开后的主机数 |
| 23 | `/api/config/binding/detail` | `config:binding:detail` | `{id}` | binding 全字段 + `templateName`、`varSetName`、`targets:[{type:"host"|"group",id,name,ip?}]`、`targetHosts:[{id,name,ip}]` | 详情用于编辑回填 |
| 24 | `/api/config/binding/add` | `config:binding:add` | `{name,templateId,varSetId,targetType,targetIds:[int],remotePath,fileMode,fileOwner,fileGroup,useSudo,backupEnabled,backupKeep,validateCmd,reloadCmd,timeout,description,enabled}` | `{id}` | 校验模板/变量集存在、路径/权限/命令白名单、目标非空（目标授权校验在预览/执行时做，保存时只校验存在性 + 若操作人非超管且 targetIds 超出其可见范围？——保存不做授权拒绝，仅预览/确认时强制，避免配置项由管理员代建给其他人下发；文档明确） |
| 25 | `/api/config/binding/edit` | `config:binding:edit` | 同 add + `id` | 无 | |
| 26 | `/api/config/binding/delete` | `config:binding:delete` | `{id}` | 无 | 软删；不影响历史任务 |
| 27 | `/api/config/binding/toggle` | `config:binding:toggle` | `{id,enabled}` | 无 | |

### 11.6 下发与回滚（5 个；预览接口的权限点在配置项页面）

| # | 路径 | 权限点 | 入参 | 出参 | 说明 |
| --- | --- | --- | --- | --- | --- |
| 28 | `/api/config/deploy/preview` | `config:deploy:preview` | 配置项模式 `{bindingId,overrides?,ticketId?}` 或临时模式 `{templateId,varSetId?,targetType,targetIds:[int],remotePath,fileMode?,fileOwner?,fileGroup?,useSudo?,backupEnabled?,backupKeep?,validateCmd?,reloadCmd?,timeout?,overrides?,ticketId?}` | `{taskId, hosts:[{instanceId,instanceName,instanceIp,keyId,keyName,renderedPreview,varsSnapshot:[...],commandsPreview:[{step,title,command}]}], vars:[...]}` | 落库任务 `status=preview`；仅超管/授权主机可见；不产生远端变更 |
| 29 | `/api/config/deploy/confirm` | `config:deploy:confirm` | `{taskId}` | 无 | 仅 `preview` 可确认；CAS 后异步执行；重复确认返回冲突 |
| 30 | `/api/config/deploy/page` | `config:deploy:list` | `{pageNum,pageSize,status,action,templateId,bindingId,keyword,startAt,endAt}` | 分页 `{id,taskNo,action,sourceTaskId,bindingId,templateId,templateName,templateVersionNo,status,totalHosts,successHosts,failHosts,rollbackStarted,ticketId,operatorName,createdAt,startedAt,finishedAt}` | 普通用户仅自己的（`operator_id`），超管全部；keyword 匹配 taskNo/模板名 |
| 31 | `/api/config/deploy/detail` | `config:deploy:detail` | `{id}` | 任务全字段（含 `specSnapshot` 脱敏后、`varsSnapshot`、`error`）+ `hosts:[{instanceId,instanceName,instanceIp,port,keyName,status,stage,renderedPreview,commandsPreview,varsSnapshot,backupPath,hadOriginal,rolledBack,rollbackError,error,output,durationMs,startedAt,finishedAt}]` | 数据范围同 page；渲染内容/输出均为掩码 |
| 32 | `/api/config/deploy/rollback` | `config:deploy:rollback` | `{taskId,comment?}` | `{rollbackTaskId}` | 仅 `deploy` 且 `success/partial_fail` 且 `rollback_started='0'`；CAS 后创建回滚任务并异步执行；每任务仅可发起一次 |

### 11.7 Ansible Playbook（15 个；另有 11.2 的环境状态接口，Ansible 相关共 16 个）

| # | 路径 | 权限点 | 入参 | 出参 | 说明 |
| --- | --- | --- | --- | --- | --- |
| 33 | `/api/config/ansible/page` | `config:ansible:list` | `{pageNum,pageSize,keyword,enabled}` | 分页 `{id,name,description,enabled,publishedVersionId,publishedVersionNo,publishedAt,publishedBy,versionCount,updatedAt}` | |
| 34 | `/api/config/ansible/detail` | `config:ansible:detail` | `{id,versionId?}` | `{playbook:{...},version:{id,versionNo,content,defaultVars,remark,createdBy,createdAt},latestVersionNo,publishedVersionId}` | |
| 35 | `/api/config/ansible/add` | `config:ansible:add` | `{name,description,enabled,content,defaultVars,remark}` | `{id,versionId,versionNo}` | 创建 + 版本 1；YAML 校验 |
| 36 | `/api/config/ansible/edit` | `config:ansible:edit` | `{id,name,description,enabled}` | 无 | 元数据 |
| 37 | `/api/config/ansible/delete` | `config:ansible:delete` | `{id}` | 无 | 有 `pending/running` 执行时拒绝；软删 |
| 38 | `/api/config/ansible/version/save` | `config:ansible:version-save` | `{playbookId,content,defaultVars,remark}` | `{versionId,versionNo}` | YAML/默认变量校验；不可变 |
| 39 | `/api/config/ansible/version/list` | `config:ansible:version-list` | `{playbookId}` | `[{id,versionNo,remark,createdBy,createdAt,published}]` | |
| 40 | `/api/config/ansible/version/detail` | `config:ansible:version-detail` | `{playbookId,versionId}` | `{id,versionNo,content,defaultVars,remark,createdBy,createdAt}` | |
| 41 | `/api/config/ansible/version/diff` | `config:ansible:diff` | `{playbookId,fromVersionId,toVersionId}` | 同模板 diff 结构（content + `default_vars` 键级 diff，放在 `variables` 字段） | |
| 42 | `/api/config/ansible/publish` | `config:ansible:publish` | `{playbookId,versionId,remark?}` | `{action:"publish"\|"rollback"}` | 同模板发布/回滚判定 |
| 43 | `/api/config/ansible/execute-preview` | `config:ansible:preview` | `{playbookId,versionId?,targetType,targetIds:[int],varSetId?,extraVars?,checkMode,timeout}` | 见 9.2（无副作用） | 目标授权/凭证/变量校验；不落库 |
| 44 | `/api/config/ansible/execute` | `config:ansible:execute` | 同 execute-preview + `ticketId?` | `{runId,runNo}` | 校验后创建 run 并异步执行；Ansible 不可用返回 400 可读错误 |
| 45 | `/api/config/ansible/run/page` | `config:ansible:run-list` | `{pageNum,pageSize,status,playbookId,checkMode,keyword,startAt,endAt}` | 分页 `{id,runNo,playbookId,playbookName,versionNo,checkMode,targetCount,varSetId,timeout,status,exitCode,outputTruncated,ticketId,operatorName,startedAt,finishedAt,createdAt}` | 普通用户仅自己的 run；超管全部 |
| 46 | `/api/config/ansible/run/detail` | `config:ansible:run-detail` | `{id}` | run 全字段（`output` 已掩码、`hostSummary` 解析结果、`varsSnapshot` 掩码）+ `targetSummary:[{type,id,name,ip?}]` | 数据范围同上 |
| 47 | `/api/config/ansible/run/cancel` | `config:ansible:cancel` | `{id}` | 无 | 仅 `pending/running`；内存取消 → 杀进程组 → `cancelled`（幂等） |

---

## 12. 菜单与按钮权限种子清单

在 `services/configmgmt/menu_seed.go` 定义 `configMenuSeeds` 与 `InitConfigMenu()`：

- 结构同 `logs/menu_seed.go`：`Name, ParentKey, Key, OrderNum, Path, Component, Type, Icon, Perms, RequestUrl, RequestMethod`；
- 按 `name + del_flag='0'` 幂等查重；已存在菜单回填/校正 `request_url/request_method`（兼容升级）；缺失的按 `ParentKey` 创建（父未就绪则跳过并记日志）；
- 新建菜单/按钮授予管理员角色（`sys_role.id=1`）以及「已拥有其父菜单的角色」（同 `logs/menu_seed.go` 的 `grantLogMenus`）；
- `main.go` 调用顺序：`configmgmt.InitConfigMenu()` 必须在 `systemService.SyncRolePolicies()` 之前；
- 按钮 `Type='F'`，Path/Component 留空，`KeepAlive=false`；页面 `Type='C'`；目录 `Type='M'`；
- `Name` 全局唯一（`sys_menu.name` 有唯一索引），统一带语义前缀；
- 图标只用仓库现有种子出现过的 `ele-*`（下面使用：`ele-Notebook`、`ele-Document`、`ele-Key`、`ele-Files`、`ele-Promotion`、`ele-SetUp`）；
- 所有接口登记为 POST（与路由逐字一致）。

| # | 名称 | 父级 Key | 类型 | 排序 | Path | Component | perms | request_url | Method | Icon |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | 配置管理 | — | M | 12 | `/config` | `layout/routerView/parent` | | | | `ele-Notebook` |
| 2 | 配置模板 | config | C | 1 | `/config/template` | `config/template/index` | `config:template:list` | `/api/config/template/page` | POST | `ele-Document` |
| 3 | 配置模板详情 | template | F | 1 | | | `config:template:detail` | `/api/config/template/detail` | POST | |
| 4 | 新增配置模板 | template | F | 2 | | | `config:template:add` | `/api/config/template/add` | POST | |
| 5 | 编辑配置模板 | template | F | 3 | | | `config:template:edit` | `/api/config/template/edit` | POST | |
| 6 | 删除配置模板 | template | F | 4 | | | `config:template:delete` | `/api/config/template/delete` | POST | |
| 7 | 保存配置模板版本 | template | F | 5 | | | `config:template:version-save` | `/api/config/template/version/save` | POST | |
| 8 | 配置模板版本列表 | template | F | 6 | | | `config:template:version-list` | `/api/config/template/version/list` | POST | |
| 9 | 配置模板版本详情 | template | F | 7 | | | `config:template:version-detail` | `/api/config/template/version/detail` | POST | |
| 10 | 配置模板版本对比 | template | F | 8 | | | `config:template:diff` | `/api/config/template/version/diff` | POST | |
| 11 | 发布配置模板版本 | template | F | 9 | | | `config:template:publish` | `/api/config/template/publish` | POST | |
| 12 | 渲染配置模板预览 | template | F | 10 | | | `config:template:preview` | `/api/config/template/render-preview` | POST | |
| 13 | 配置模板下拉 | template | F | 11 | | | `config:template:options` | `/api/config/template/options` | POST | |
| 14 | 变量集 | config | C | 2 | `/config/variable` | `config/variable/index` | `config:var:list` | `/api/config/varset/page` | POST | `ele-Key` |
| 15 | 变量集详情 | variable | F | 1 | | | `config:var:detail` | `/api/config/varset/detail` | POST | |
| 16 | 新增变量集 | variable | F | 2 | | | `config:var:add` | `/api/config/varset/add` | POST | |
| 17 | 编辑变量集 | variable | F | 3 | | | `config:var:edit` | `/api/config/varset/edit` | POST | |
| 18 | 删除变量集 | variable | F | 4 | | | `config:var:delete` | `/api/config/varset/delete` | POST | |
| 19 | 启停变量集 | variable | F | 5 | | | `config:var:toggle` | `/api/config/varset/toggle` | POST | |
| 20 | 变量集下拉 | variable | F | 6 | | | `config:var:options` | `/api/config/varset/options` | POST | |
| 21 | 配置项 | config | C | 3 | `/config/binding` | `config/binding/index` | `config:binding:list` | `/api/config/binding/page` | POST | `ele-Files` |
| 22 | 配置项详情 | binding | F | 1 | | | `config:binding:detail` | `/api/config/binding/detail` | POST | |
| 23 | 新增配置项 | binding | F | 2 | | | `config:binding:add` | `/api/config/binding/add` | POST | |
| 24 | 编辑配置项 | binding | F | 3 | | | `config:binding:edit` | `/api/config/binding/edit` | POST | |
| 25 | 删除配置项 | binding | F | 4 | | | `config:binding:delete` | `/api/config/binding/delete` | POST | |
| 26 | 启停配置项 | binding | F | 5 | | | `config:binding:toggle` | `/api/config/binding/toggle` | POST | |
| 27 | 目标主机下拉 | binding | F | 6 | | | `config:target:options` | `/api/config/target/options` | POST | |
| 28 | 配置下发预览 | binding | F | 7 | | | `config:deploy:preview` | `/api/config/deploy/preview` | POST | |
| 29 | 下发记录 | config | C | 4 | `/config/deploy` | `config/deploy/index` | `config:deploy:list` | `/api/config/deploy/page` | POST | `ele-Promotion` |
| 30 | 下发任务详情 | deploy | F | 1 | | | `config:deploy:detail` | `/api/config/deploy/detail` | POST | |
| 31 | 确认配置下发 | deploy | F | 2 | | | `config:deploy:confirm` | `/api/config/deploy/confirm` | POST | |
| 32 | 回滚配置下发 | deploy | F | 3 | | | `config:deploy:rollback` | `/api/config/deploy/rollback` | POST | |
| 33 | Ansible Playbook | config | C | 5 | `/config/ansible` | `config/ansible/index` | `config:ansible:list` | `/api/config/ansible/page` | POST | `ele-SetUp` |
| 34 | Ansible 环境状态 | ansible | F | 1 | | | `config:ansible:status` | `/api/config/ansible/status` | POST | |
| 35 | Playbook 详情 | ansible | F | 2 | | | `config:ansible:detail` | `/api/config/ansible/detail` | POST | |
| 36 | 新增 Playbook | ansible | F | 3 | | | `config:ansible:add` | `/api/config/ansible/add` | POST | |
| 37 | 编辑 Playbook | ansible | F | 4 | | | `config:ansible:edit` | `/api/config/ansible/edit` | POST | |
| 38 | 删除 Playbook | ansible | F | 5 | | | `config:ansible:delete` | `/api/config/ansible/delete` | POST | |
| 39 | 保存 Playbook 版本 | ansible | F | 6 | | | `config:ansible:version-save` | `/api/config/ansible/version/save` | POST | |
| 40 | Playbook 版本列表 | ansible | F | 7 | | | `config:ansible:version-list` | `/api/config/ansible/version/list` | POST | |
| 41 | Playbook 版本详情 | ansible | F | 8 | | | `config:ansible:version-detail` | `/api/config/ansible/version/detail` | POST | |
| 42 | Playbook 版本对比 | ansible | F | 9 | | | `config:ansible:diff` | `/api/config/ansible/version/diff` | POST | |
| 43 | 发布 Playbook 版本 | ansible | F | 10 | | | `config:ansible:publish` | `/api/config/ansible/publish` | POST | |
| 44 | Ansible 执行预览 | ansible | F | 11 | | | `config:ansible:preview` | `/api/config/ansible/execute-preview` | POST | |
| 45 | 执行 Playbook | ansible | F | 12 | | | `config:ansible:execute` | `/api/config/ansible/execute` | POST | |
| 46 | Ansible 执行记录 | ansible | F | 13 | | | `config:ansible:run-list` | `/api/config/ansible/run/page` | POST | |
| 47 | Ansible 执行详情 | ansible | F | 14 | | | `config:ansible:run-detail` | `/api/config/ansible/run/detail` | POST | |
| 48 | 取消 Ansible 执行 | ansible | F | 15 | | | `config:ansible:cancel` | `/api/config/ansible/run/cancel` | POST | |

共 **1 个目录 + 5 个页面 + 42 个按钮 = 48 条种子**，覆盖全部 **47 个接口**（5 个页面 URL + 42 个按钮 URL）。

### 12.1 最小授权矩阵

> 可用性提示：配置项页的「下发预览」、Ansible 页的「执行」都需要使用其他页面的按钮权限——配置项页/Ansible 页授权时要按矩阵把对应按钮一并授予；模板编辑者渲染预览需 `config:target:options`（目标主机下拉），配置项编辑/预览需 `config:binding:detail`（配置项详情回填）。所有接口仍由 Casbin 二次保护，服务层做数据范围（主机授权、超管、任务归属）。

| 角色 | 菜单/按钮（在角色权限树勾选） |
| --- | --- |
| 配置查看者（只读） | 配置管理目录 + 配置模板（页面）+ 模板详情/版本列表/版本详情/版本对比/模板下拉；变量集（页面）+ 变量集详情/变量集下拉；配置项（页面）+ 配置项详情；下发记录（页面）+ 下发任务详情；Ansible Playbook（页面）+ 环境状态/Playbook 详情/版本列表/版本详情/版本对比/执行记录/执行详情 |
| 模板编辑者 | 上述只读 + 新增/编辑/删除配置模板、保存配置模板版本、渲染配置模板预览 + 目标主机下拉（`config:target:options`，渲染预览选目标机用）、新增/编辑/删除变量集、启停变量集 |
| 模板发布者 | 发布配置模板版本（含回滚）；发布 Playbook 版本（含回滚） |
| 配置下发执行者 | 配置项（页面）+ 配置项详情（`config:binding:detail`，编辑回填用）+ 新增/编辑/删除/启停配置项 + 目标主机下拉 + 配置下发预览；下发记录（页面）+ 下发任务详情 + 确认配置下发；配置模板下拉 + 变量集下拉（配置项弹框用） |
| 配置下发回滚者 | 回滚配置下发（危险操作，单独授权） |
| Ansible 运维 | Ansible Playbook（页面）+ 新增/编辑/删除 Playbook + 保存 Playbook 版本 + 发布 Playbook 版本 + Ansible 执行预览 + 执行 Playbook + 执行记录 + 执行详情 + 取消 Ansible 执行；目标主机下拉 + 变量集下拉 + Playbook 详情/版本列表/版本详情/版本对比 |
| 超管（id=1） | 全部放行；种子已授予管理员角色（`sys_role.id=1`）全部菜单 |

> 数据范围（服务层）：非超管用户的主机选择与下发受 `ops_user_instance_auth` 限制；下发任务/Ansible 执行记录仅本人可见（详情也会校验），超管可见全部。类型/流程/模板/变量集/配置项/Playbook 等管理数据不做创建人隔离（与 database/cmdb 现有模块一致，由菜单权限控制）。

---

## 13. 前端页面与交互

### 13.1 通用说明

- API 层 `ops-go-ui/src/api/config/index.ts` 导出 `useConfigApi()`，方法名与第 11 节接口一一对应（风格参考 `api/database/index.ts`）。
- 类型加在 `src/types/views.d.ts`（`RowConfig*`、`RowAnsible*`）；字典放 `views/config/components/dict.ts`（下发任务状态、主机状态/阶段、Ansible 运行状态、变更动作、变量来源、Ansible 执行模式）。
- 页面按钮一律 `v-auths="['...']"`；状态类按钮叠加状态判断，最终以接口结果为准。提交中 loading 防重复点击。
- 轮询：任务/执行记录处于 `preview`（仅列表不需要）/`running`/`pending` 时，详情抽屉每 2 秒轮询一次，终态停止；页面卸载清理定时器。
- 交互错误：接口 400/403/409 直接 `ElMessage.error(msg)` 并刷新当前数据；空态给出下一步引导（如「尚未发布版本，发布后才能下发」）。
- **视觉规范（UNSLOP）**：4px 网格；中性 ink 表面 + 单一强调色钴蓝 `#2f6feb`；语义色仅用于状态（成功 `#16a34a`、失败 `#dc2626`、警告 `#d97706`），不做彩色图标底/彩虹图/渐变/发光；emoji 禁用；中文全角标点、行高 1.6；等宽字体（IBM Plex Mono）用于模板内容、diff、命令预览、Ansible 输出与元信息；卡片/弹窗圆角 12/8；按钮用文字按钮/次按钮，危险操作（回滚、删除、取消执行）用 `ElMessageBox.confirm` 二次确认；不使用 `transition: all`、不做循环/弹跳动效。

### 13.2 配置模板 `views/config/template/index.vue`

- 顶部筛选：关键字、分类、启用状态；右上角「新建模板」。
- 表格：名称、分类、当前发布版本（`vN` 或「未发布」）、启用、最近发布人/时间、操作（编辑信息 / 版本与编辑（打开编辑器抽屉）/ 删除）。没有发布版本的行在发布列显示中性「未发布」并提示需要先发布才能用于配置项。
- 编辑器抽屉 `TemplateEditor.vue`（宽度约 90%）：
  - 顶部：模板名、当前编辑版本号或「新版本（未保存）」、变更说明输入（保存/发布时必填校验）、按钮「保存为新版本」「渲染预览」「版本历史」（打开版本抽屉）；
  - 左侧：CodeMirror 编辑区（复用 `vue-codemirror`；纯文本/可用 `@codemirror/legacy-modes/mode/nginx`？若没有 nginx 模式则用 plain text；示例文件可选）；上方提示支持的语法与「不支持 `{% %}`」；
  - 右侧页签或下方：「变量定义」表格：变量名、类型（string/number/bool 下拉）、必填、敏感（开关，开启时禁用默认值并提示「敏感变量只能来自变量集」）、默认值、说明、删除；底部「添加变量」（自动扫描模板中的 `{{ }}` 提供「同步为变量定义」按钮，未声明变量高亮提示——纯前端便利功能，服务端校验为准）。
- 渲染预览弹框：选择变量集（可空，来自 `varset/options`）、选择示例主机（可空，来自 `target/options`，仅当模板使用 `host.*` 时必填）、覆盖变量（key/value 行，敏感变量不可覆盖，前端提示）；渲染后：左侧/上方显示掩码后的结果（等宽 `<pre>`，滚动），右侧变量来源表（变量名、来源标签 default/varset/override/host/unset、值（掩码）、默认值）；错误列表用红色文本逐条显示；`masked=true` 时显示「含敏感变量，已掩码」提示。
- 版本历史弹框/抽屉：版本列表（版本号、变更说明、创建人、时间、当前发布标记）；操作：查看（只读查看内容/变量）、对比（选择当前版本 vs 另一版本 → 打开 `DiffView`）、发布/回滚到此版本（确认弹框：显示将把 vX 设为当前发布版本，若为旧版本提示「回滚」；需要 `config:template:publish`）。
- 删除确认：提示被配置项引用时无法删除。
- `DiffView.vue`：入参 diff 结果；内容区按行渲染 unified diff（`+` 行浅绿底 `rgba(22,163,74,.10)`、`-` 行浅红底 `rgba(220,38,38,.10)`、`@@` 行中性底，等宽字体，横向滚动），顶部显示 `+N -M` 统计；变量 diff 表格：变量名、变更（新增/删除/修改）、旧值（类型/必填/默认值/说明）、新值；无变化时显示「无差异」。颜色只做低饱和语义底色，不用图标堆叠。

### 13.3 变量集 `views/config/variable/index.vue`

- 表格：名称、说明、变量数、敏感变量数、启用开关（`config:var:toggle`）、更新时间、操作（查看/修改/删除）。
- 弹框：名称、说明、启用；变量行编辑器（可增删）：变量名、值（敏感项用 `type=password` 输入，编辑已有敏感值时显示掩码占位 `******`；顶部提示「敏感值仅通过此表单保存，保存后不再回显」）、敏感开关；保存时前端校验变量名格式与重名，敏感变量值若为 `******` 视为保持原值。
- 查看详情：只读展示变量名、值（掩码）、是否敏感、是否有值。
- 安全提示文案：敏感变量值不会在接口回显，后端加密存储；修改时留空表示清空。

### 13.4 配置项 `views/config/binding/index.vue`

- 顶部筛选：关键字、模板、启用状态；右上角「新增配置项」。
- 表格：名称、模板（+ 当前发布版本，未发布时显示警告标签）、变量集、目标（如「主机 3 台」/「分组 2 个」，悬浮展示展开后主机数）、远端路径、校验/重载命令摘要（超长省略 + tooltip 完整命令，等宽字体）、sudo 标记、启用开关、操作（下发 / 修改 / 删除）。
- 弹框字段：名称、模板下拉（`template/options`，未发布模板禁用并提示）、变量集下拉（`var/options`，可空）、目标类型（主机/分组 radio）+ 目标多选（`TargetSelector`，使用 `target/options`，分组选择时显示将展开的主机数预览/提示）、远端路径（placeholder `/etc/nginx/conf.d/app.conf`）、文件权限（`0644/0640/0600/0755` 下拉，可手输符合 `0xxx`）、属主/属组（可空）、使用 sudo 开关（提示「目标机需为登录用户配置免密 sudo，命令以 `sudo -n` 执行，不会提示输入密码」）、替换前备份开关 + 保留份数、校验命令（下拉预设 + 可自定义：`nginx -t`、`httpd -t`、`systemd-analyze verify /path`、`bash -n /path`、`python3 -m py_compile /path`、`jq empty /path`、`true`；自定义时前端按同一白名单规则提示，服务端为准）、重载命令（预设：`nginx -s reload`、`systemctl reload nginx`、`systemctl restart <service>`、`supervisorctl update`、`true`；可自定义）、超时（秒）、说明、启用。保存失败按接口 msg 提示（白名单/路径不合法等）。
- 「下发」→ `DeployPreviewDialog`：
  1. 打开时调用 `deploy/preview {bindingId}`（或临时下发入口带完整参数；本期页面以配置项模式为主，临时下发先提供「临时下发」按钮复用同一弹框参数表单，若实现成本高可放到后续，不阻塞主体——**设计上接口已支持**）；
  2. 弹框内按主机分组展示：主机名/IP、登录凭证（名称，不显示密文）、渲染后内容（掩码，等宽 `<pre>`，可折叠）、变量来源表、命令步骤表（步骤 + 命令，时间戳/临时文件名用占位符）；
  3. 若有警告（如「已禁用备份，失败时无法自动恢复原文件」）以 `el-alert` 显示；
  4. 底部按钮：取消 / 确认下发（需要 `config:deploy:confirm`，二次确认「将向 N 台主机写入配置并执行校验/重载，确认执行？」）；确认后跳到下发记录详情或关闭弹框并提示，列表刷新；
  5. 接口返回后 taskId 固化，重复点击确认由服务端 CAS + loading 双重防护。
- 需要 `config:deploy:preview` + `config:deploy:confirm` 才能完整下发；仅有 preview 权限时可在弹框内看到预览但确认按钮隐藏。

### 13.5 下发记录 `views/config/deploy/index.vue`

- 筛选：状态、动作（下发/回滚）、模板、配置项、关键字（任务号/模板名）、时间范围；表格列：任务号、动作（下发/回滚 tag，回滚显示原任务号链接）、模板与版本、配置项、状态 tag、成功/失败/总数、操作人、创建时间、耗时、操作（详情；对可回滚任务显示「回滚」）。
- 详情抽屉：任务头（任务号、状态、动作、模板+版本、配置项、操作人、时间、关联工单号若不为 0、变量快照来源表（掩码）、`specSnapshot` 摘要）；主机结果表格：主机、状态、阶段、耗时、备份路径（有无备份）、已回滚标记、错误、操作（展开查看渲染内容/命令步骤/输出）。执行中每 2 秒轮询。
- 回滚：仅当 `action='deploy'` 且 `status IN ('success','partial_fail')` 且 `rollbackStarted='0'` 时显示；确认弹框说明「将把本次成功的 N 台主机恢复到下发前的备份文件并执行重载；原文件不存在的将删除新写入的文件。每任务仅可回滚一次」，确认后调用 `deploy/rollback`，刷新并打开回滚任务详情。
- 状态色：`preview` 中性/信息、`running` 强调色、`success` 成功色、`partial_fail` 警告色、`failed` 失败色、`cancelled` 中性；使用小状态点/文本标签，不用彩色大块。输出/命令预览等宽字体。

### 13.6 Ansible Playbook `views/config/ansible/index.vue`

- 顶部环境条：调用 `ansible/status`；`available=false` 时显示 `el-alert type="warning"`（不可关闭），文案含安装提示与 `ANSIBLE_PLAYBOOK_BIN`，并给「前往任务编排」链接（不自动跳转）；`available=true` 时以中性小字显示版本与二进制路径（等宽字体）。
- 页签一「Playbook」：
  - 表格：名称、说明、当前发布版本、启用、更新时间、操作（编辑/版本/执行/删除）。
  - 编辑器抽屉 `PlaybookEditor.vue`：CodeMirror（YAML 模式，`@codemirror/legacy-modes/mode/yaml`）+ 默认变量 JSON 编辑区（折叠；提示「默认变量会保存到版本中，请勿填写密码/密钥等敏感值」）+ 变更说明 + 「保存为新版本」「版本历史」。版本列表/对比/发布/回滚交互与配置模板一致（diff 的变量区显示 `default_vars` 键级差异）；YAML 保存前可点「语法检查」调用 `version/save` 以外的本地校验？——不新增接口：保存时后端校验，失败提示具体行。可在前端做 JSON.parse 校验默认变量。
  - 「执行」→ `AnsibleExecuteDialog.vue`：选择版本（默认当前发布版本，可选历史版本用于验证）、目标类型 + 目标选择（`TargetSelector`）、变量集下拉、额外变量 JSON（`extraVars`，非敏感提示）、Check 模式开关（说明「Ansible dry-run，仅模拟不修改目标机；部分任务不支持检查模式」）、超时；「预览」按钮调用 `execute-preview` 展示：命令（占位路径）、Playbook 内容（只读折叠/滚动）、Inventory 主机清单（主机名/IP/用户/认证方式，不含密钥）、变量来源表（掩码）、警告（缺 Python 提示等）；「确认执行」按钮需要 `config:ansible:execute` 且 `available=true`，二次确认后调用 `execute`，成功后关闭弹框、切到「执行记录」页签并打开刚创建的 run 详情。
- 页签二「执行记录」：
  - 筛选：状态、Playbook、Check 模式、关键字（runNo/Playbook 名）、时间范围；表格：执行号、Playbook+版本、Check 模式 tag、目标数、状态 tag、退出码、操作人、耗时、创建时间、操作（详情、取消 for pending/running）。
  - 详情抽屉：头部（执行号、状态、Playbook+版本、check 模式、目标、变量快照来源、操作人、起止时间、关联工单号）；`host_summary` 表格（主机、ok/changed/unreachable/failed/skipped）；输出面板（等宽 `<pre>`，浅中性底、最大高度 + 纵向滚动、可横向滚动，`outputTruncated` 时顶部提示「输出超过 256KB 已截断」；`error` 用失败色文本）；执行中每 2 秒轮询；取消按钮调用 `run/cancel` 并二次确认。

---

## 14. 实现要点（给后端/前端）

### 14.1 后端

1. **表与注册**：10 个模型文件，嵌入 `models.Base`；`models/setup.go` 的 `MigrateTables()` 追加；`sql/ops-go.sql`、`sql/ops-go-pg.sql` 手工补入 10 张表 DDL（含 PG 序列/索引，按 `AGENTS.md` 约定）。大文本用 `longtext`（PG 映射为 `text`）。
2. **标志列**：`enabled`、`use_sudo`、`backup_enabled`、`sensitive`、`check_mode`、`had_original`、`rolled_back`、`rollback_started`、`output_truncated`、`del_flag` 全部 `string` 传 `'0'/'1'`；入参 `enabled` 等同样用字符串校验后写库（PG 下不能绑定 int）。
3. **不用 MySQL 专有语法**：无 `DATE_FORMAT/TIMESTAMPDIFF/JSON_*/反引号` 需求；若使用原生 SQL 用 `models.QuotedIdent`；关键字查询用 `LOWER(col) LIKE ?`；JSON 一律 `text` 读写，Go 内 `encoding/json`。时间比较在 Go 内或传 `time.Time` 参数；不使用 JSON 函数做查询。
4. **静态 POST 路由**：`routers/config_router.go` 47 个接口全部 `POST`，ID 走请求体；`routers/router.go` 注册 `&ConfigRouter{}`；Controller 内分页归一化、响应封装沿用 `controllers/database/database_controller.go` 风格；请求 DTO 放 `controllers/configmgmt/api`。
5. **分层与函数纯度**：`render.go`、`variables.go`、`diff.go`、`commands.go` 不依赖 `models.DB`、不发起网络；`deploy_host.go` 只依赖 `Remote` 接口与 `spec` 结构；`ansible_exec.go` 的进程执行抽象为 `CommandRunner` 接口（真实实现用 `exec.CommandContext`）。Service 文件负责 DB 事务与组装。
6. **事务/并发**：预览落库（任务 + 主机）用事务；确认/回滚用条件 UPDATE 检查 `RowsAffected`；版本号唯一索引冲突转中文提示；异步任务结束后更新汇总计数与状态；服务启动时把遗留 `running` 的 task/run 标为 `failed`（「服务重启导致任务中断」）。
7. **权限与数据范围**：`Actor{UserId,UserName,IsSuperAdmin}` 从 `gin.Context` 构造；非超管的主机选择/下发必须在服务层按 `ops_user_instance_auth` 校验（复用 `instance.UserInstanceAuth{UserId}` 的 `GetUserInstances()` 或自写等价查询，注意返回主机 ID 集合 + 分组展开）；超管 `userId == controllers.AdminUserId (1)`；下发任务/Ansible 执行记录的列表/详情强制 `operator_id = 当前用户` 过滤（超管除外）。所有身份/操作人字段忽略请求体。
8. **敏感信息**：`varset_service` 保存敏感值用 `utils.EncryptPassword`，读取时 `utils.DecryptKey` 只在内存使用；所有 DTO 掩码；`middleware/log.go` 为 `/api/config/varset/` 增加请求体脱敏（解析 `vars[]` 中 `sensitive==true` 的 `value` 替换为 `******` 后再写 `sys_log`；解析失败则整体不记录请求体或只记录占位，避免泄露）；确保错误消息不含变量值/密文/密钥。
9. **SSH 助手**：在 `utils/ssh_util.go` 新增 `NewSSHClient(info *HostInfo) (*ssh.Client, error)`，把认证构造逻辑与 `TestConnect` 一致（解密凭证、密钥/密码、10s 超时、`ssh.InsecureIgnoreHostKey()`），`TestConnect` 可改为调用它以复用（行为不变）；`configmgmt/remote.go` 使用它。`utils/sftp_util.go` 可按需复用 `NewSftpClient` 做备份清理（或给 `Remote` 加 `List/Remove`）。
10. **命令/路径安全**：白名单集中 `commands.go`；所有路径参数先校验再 `shellQuote`；命令只由服务端拼接；`use_sudo` 前缀 `sudo -n `；严禁把用户自定义命令或内容经 shell 解释（内容走 stdin）；临时文件名用 `crypto/rand`；日志中不输出命令的 stdin 内容。
11. **Ansible 进程**：最小环境变量；`exec.CommandContext` 不经 shell；进程组超时/取消 kill；`limitedBuffer` 256KB；输出先掩码再入库；`--check` 仅由 `check_mode` 控制；不提供任意 CLI 透传；临时目录 `0700`、文件 `0600`、`defer RemoveAll`；命令参数与 inventory 生成放在可在无 DB 环境测试的纯函数里。
12. **菜单种子**：`InitConfigMenu()` 在 `main.go` 中位于 `systemService.SyncRolePolicies()` 之前；按名称幂等、回填 request_url；授管理员角色 + 拥有父菜单的角色；`sys_menu.name` 全局唯一（表中 48 个名称已避开现有种子名称）。
13. **审计**：`models.UriModule` 对 `/api/config/*` 自动归为 `config`；建议 `models/sys_log.go` 的 `postOperType` 增加 `execute/confirm/publish/rollback/version/save/preview` 等末段分类（可选，不阻塞）；`sensitiveUriKeywords` 补 `/api/config`（使这类操作计入敏感操作统计），按项目现有约定评审。
14. **可选依赖升级**：`go.mod` 把 `gopkg.in/yaml.v3` 从 indirect 提升为直接 require（版本保持 v3.0.1；无需新下载）。不要引入 pongo2。

### 14.2 前端

1. 页面文件真实存在且与菜单 `Component` 完全一致：`config/template/index`、`config/variable/index`、`config/binding/index`、`config/deploy/index`、`config/ansible/index`（后缀 `.vue`）。
2. 按钮用 `v-auths`（与项目一致），危险操作二次确认；状态刷新与轮询按 13.1。
3. API 全放 `src/api/config/index.ts`，统一 POST。
4. 编辑器复用 `vue-codemirror`（已在依赖中）；diff 行渲染用等宽字体与低饱和语义底色，遵循 UNSLOP（无渐变/发光/彩虹/emoji、4px 网格、全角标点）。
5. 敏感值：变量集详情/编辑只展示 `******` 与「已设置」标记；编辑提交 `******` 表示保留；不在前端做任何本地存储（localStorage/sessionStorage）变量明文。
6. Ansible 环境不可用时的禁用态与提示文案必须与后端 `status.message` 一致来源；执行前必须先看预览（前端流程控制）；`check_mode` 开启时在结果详情标注「Check 模式」。
7. 目标选择器复用 `target/options`，不直接调用主机管理接口，避免要求用户额外拥有主机页面权限。

---

## 15. 测试点与验收标准

### 15.1 无外网 / 无数据库单测设计（本期验证重点）

所有核心逻辑拆成不依赖 `models.DB`、不发网络请求的纯函数或接口注入：

| 测试文件 | 被测内容（示例用例） |
| --- | --- |
| `render_test.go` | 变量替换、`host.*` 内建、空白裁剪 `{{- -}}`、转义 `\{{`、过滤器 upper/lower/trim/quote/json/default、未闭合 `{{` 报错定位、未知过滤器、未声明变量、重复保存时 `ExtractVariables`；全表驱动 |
| `variables_test.go` | 变量定义校验（名称正则、重名、类型、默认值类型、敏感与默认值互斥）；`ResolveVariables` 优先级 default < varset < override < host；必填缺失/类型不符/覆盖敏感变量报错；`MaskSensitive`（长值优先替换、空值忽略、短值说明）；`VarSet` 序列化/掩码转换 |
| `diff_test.go` | 内容完全相同、纯新增/纯删除/修改、多 hunk 上下文 3 行、末尾无换行、10000 行上限；变量定义 added/removed/changed、顺序变化不算变更、类型/必填/敏感/默认值变化 |
| `commands_test.go` | 路径合法/非法（相对路径、`..`、末尾 `/`、空格、换行、超长、禁止前缀 `/etc/shadow`/`/etc/sudoers`/`/root/.ssh/`）；`file_mode`、属主/属组正则；validate/reload 白名单通过样本与拒绝样本（`nginx -t; rm -rf /`、`systemctl restart x && id`、命令内含 `|`/`$()`/反引号、自带 `sudo` 被拒）；`use_sudo` 前缀；`shellQuote` 转义；`BuildSteps` 生成命令顺序/占位符 |
| `deploy_host_test.go` | 用 `fakeRemote`（记录命令序列、可脚本化每步输出/退出码/错误）：成功路径顺序（test→cp→tee→chmod→chown→mv→validate→reload→备份轮转）；无原文件（`had_original='0'`）时失败自动 `rm`；validate 失败 → 恢复备份（或删除新文件）、未 reload、`rolled_back='1'`；reload 失败 → 恢复备份 + 再 reload 旧配置；backup/write/replace 失败清理临时文件；渲染哈希不一致直接失败且不发起任何远端命令；输出截断；`use_sudo` 时命令前缀正确；超时/取消路径 |
| `ansible_exec_test.go` | `BuildAnsibleArgs`（含/不含 `--check`、变量文件、inventory、文件顺序）；`BuildInventoryYAML`（密码含引号/特殊字符安全序列化、key 文件路径、`ansible_ssh_common_args`、不包含任何明文密钥于日志）；`MinimalEnv`（不含 `DB_DSN`/`JWT_SECRET`/`RSA_PRIVATE_KEY`，含必要项）；`ValidatePlaybookYAML`（合法 play 列表、非列表、缺 `hosts`、非法 YAML）；`ValidateExtraVars`（非对象、敏感变量名覆盖被拒、大小限制）；`ParsePlayRecap`（样本输出→结构化）；`MaskOutput`；用 `fakeRunner` 模拟成功/退出码非 0/超时/取消，断言状态与输出截断 |
| `menu_seed_test.go` | 种子条数 = 48（1 目录 + 5 页面 + 42 按钮）、名称/Key/perms/URL 唯一、M/C/F 结构约束、页面有 Path/Component、按钮 Path/Component 留空、URL 均以 `/api/config/` 开头且 Method=POST（仿 `services/ticket/menu_seed_test.go`，不访问 DB） |
| `ids_test.go` | `CanonicalIDs`/`ContainsID` 边界（`1` 不匹配 `11`、去重、空） |

运行方式（无需外网、无需数据库）：

```bash
cd ops-go
go test ./services/configmgmt/ -run 'TestRender|TestResolve|TestMask|TestDiff|TestCommands|TestDeployHost|TestAnsible|TestMenuSeed|TestIDs' -v
go build ./... && go vet ./...
cd ../ops-go-ui && npm run build
```

（说明：现有项目的部分包在 `init()` 中会尝试连接数据库——`models` 包 `init()` 调用 `InitDB`；若 `DB_AUTOINIT=off` 可跳过建表连接，参考 `AGENTS.md` 的 `DB_AUTOINIT=off`。`services/configmgmt` 的纯函数测试应尽量不 import `models`，把模型常量和纯函数分层，保证测试可在无 DB 环境执行；若必须 import `models`，用 `DB_AUTOINIT=off go test ...`。实现时把纯函数类型定义在 `services/configmgmt` 内，避免单测依赖 `models` 包初始化。）

### 15.2 接口/联调测试点（需运行环境与真实主机）

| 类别 | 用例 |
| --- | --- |
| 模板 | 新建→保存新版本→发布→回滚旧版本；版本 diff 内容/变量；未发布版本不能下发；停用模板后不能新预览；删除被配置项引用的模板被拒；模板语法/未声明变量/敏感默认值校验报错准确 |
| 渲染 | 来源优先级（默认<变量集<覆盖<host.*）；必填缺失拦截；类型错误；`host.*` 无示例主机报错；敏感变量预览/详情均为 `******`；掩码不泄露原值（响应/日志/db 快照检查）；`\{{` 转义；`{%` 当普通文本 |
| 变量集 | 敏感值保存后接口只回 `******`、`sys_log.params` 中已被替换为 `******`；编辑回传 `******` 保持密文不变；空串清空；停用变量集不能新预览；删除被配置项引用的变量集被拒 |
| 权限/数据范围 | 非超管选择未授权主机→预览被拒并提示主机名；授权分组后可见并可下发；`target/options` 只返回授权范围；普通用户看不到他人的下发任务/Ansible 执行记录（列表与详情）；超管全量；修改请求体里的 operator 字段无效；同主机无可用凭证时预览阶段报错 |
| 下发预览/确认 | 预览不产生远端变更（目标文件时间戳/内容不变）；确认后 CAS 防重复（并发两次 confirm 仅一次成功）；确认前修改变量集敏感值/非敏感值 → 确认执行时哈希不一致被拒并提示重新预览；确认前修改模板（发布新版本）不影响已预览任务（版本快照）；确认前撤销主机授权 → 执行前校验失败且不产生远端操作 |
| 下发执行 | 真实主机（如 nginx）：首次写入（`had_original='0'`）、再次下发（有备份、`mv` 原子替换）、validate `nginx -t` 通过、reload 成功；`file_mode` 生效；`use_sudo=1` 在免密 sudo 主机成功、无免密 sudo 时快速失败不挂起；属主/属组生效；备份保留 N 份轮转；临时文件清理干净 |
| 失败回滚 | 构造校验失败（错误路径 `nginx -t -c /不存在` 或用临时测试路径+`false` 不属于白名单则用 `nginx -t` 指向坏配置）：确认远端恢复为旧内容、reload 未执行、主机 `rolled_back='1'`；reload 失败（配置合法但 reload 命令失败场景，如服务不存在）→ 恢复旧文件并 best-effort reload，主机 failed；恢复失败路径（备份被手工删除）→ `rolled_back='0'` 且 `rollback_error` 可读 |
| 手工回滚 | 对成功/部分失败任务发起回滚：成功主机恢复备份并 reload、回滚主机行 success、原任务主机行 `rolled_back='1'`；对 `preview/running/failed` 或已发起过回滚的任务拒绝；原文件不存在的主机回滚为删除文件；回滚后再次下发可正常进行 |
| 并发/幂等 | 并发 confirm、并发 rollback、并发保存版本（唯一索引冲突给可读提示）、服务重启后遗留 running 任务被标失败 |
| Ansible | 未安装环境：status `available=false`，execute 拒绝并给出安装/环境变量提示，Playbook 管理/预览可用；已安装环境：check 模式（`--check`）不改目标机；正常执行成功/失败退出码、超时（设置极小超时触发 timeout 并确认进程被杀）、取消（取消后状态 cancelled、临时目录被清理）；密码/密钥两类目标认证；目标机缺 Python 的错误输出保存并在页面提示；输出超过 256KB 截断标记；敏感变量值在 output 里被 `******` 替换；并发上限排队；`inventory.yml`/`extra_vars.json` 用 `0600` 并在结束后删除；请求日志中无敏感值 |
| Ansible 版本 | 保存版本 YAML 校验（缺 hosts、非法 YAML、非列表拒绝）；版本 diff 内容 + default_vars；发布/回滚动作类型；删除有运行中 run 的 Playbook 被拒 |
| 菜单/权限 | 启动后 48 条种子齐全、URL 与路由逐条一致、重复启动幂等；管理员角色自动获得；`SyncRolePolicies` 后授权角色可调对应接口、未授权 403；按钮显隐与权限点一致 |
| 双驱动 | 关键链路（模板/变量集/配置项/下发预览确认/Ansible run 落库）在 MySQL 与 PostgreSQL 各走一遍（重点：`longtext` 映射、标志列字符串、分页、唯一索引冲突、`LOWER LIKE` 查询、`created_at` 时间比较） |
| 前端 | 五页面打开无报错、轮询在终态停止、弹框关闭后定时器清理；敏感值不回显；`npm run build` 通过；构建产物不含明文测试变量 |

### 15.3 验收标准

- [ ] 10 张表 AutoMigrate 成功（MySQL/PG），`MigrateTables` 已注册，DDL 快照已补。
- [ ] 模板/变量集/配置项/Playbook 的 CRUD、版本保存、发布/回滚（按版本号自动判定）、版本 diff（内容+变量）可用。
- [ ] 渲染预览正确展示变量来源与默认值，未知/必填/类型错误可读；敏感值在所有接口、快照、日志、输出中均为掩码（含 `sys_log` 请求体）。
- [ ] 配下发：预览不落远端；确认后按「备份→临时文件→原子替换→校验→重载」执行；校验/重载失败自动回滚；手工回滚可用且每任务仅一次；并发重复确认/回滚安全。
- [ ] 主机授权与凭证在预览/确认双校验；非超管仅可操作授权主机；任务/执行记录仅本人与超管可见。
- [ ] Ansible：控制节点缺失时给出清晰依赖提示并禁用执行；可用时支持 check 模式、超时、取消、输出限制与掩码、执行记录与 `PLAY RECAP` 摘要；目标机无需 Ansible。
- [ ] 命令白名单、路径限制、禁止前缀、`sudo -n`、shell 引号与 stdin 传入内容全部生效。
- [ ] 48 条菜单/按钮种子与 47 个接口一致；角色最小授权可用；未授权 403。
- [ ] 15.1 的纯函数/`fakeRemote`/`fakeRunner` 单测全部通过（无外网、无 DB）；`go build ./...`、`go vet ./...`、前端 `npm run build` 通过；真实主机与 Ansible 环境按 15.2 手工验收通过。

---

## 16. 分期范围

### 本期（P0，按本文档实施）

1. **基础设施**：10 张表 + AutoMigrate + DDL 快照补录；`utils.NewSSHClient`；`middleware/log.go` 变量集请求体脱敏；`InitConfigMenu`（48 条种子）；47 个静态 POST 接口。
2. **模板**：受限渲染引擎（`{{ }}` + 6 个过滤器 + 转义/裁剪）、变量定义/类型/敏感规则、渲染预览（来源表）、模板 + 不可变版本 + 发布/回滚（自动判定）+ 变更记录 + 内容/变量 diff。
3. **变量集**：CRUD/启停/下拉；敏感值加密存储、掩码回显、`******` 保持语义。
4. **配置下发**：配置项 CRUD；预览（目标授权/凭证解析/逐主机渲染/哈希/命令步骤）→ 确认（CAS + 异步 + 重渲染哈希比对）→ 执行（备份、stdin 写临时文件、chmod/chown、原子替换、白名单校验/重载、失败自动回滚、备份轮转、输出截断）；手工回滚任务；下发记录/详情/任务与记录归属数据范围。
5. **Ansible**：Playbook + 不可变版本 + 发布/回滚 + YAML 校验 + 版本 diff；环境检测（`ANSIBLE_PLAYBOOK_BIN`/PATH，60s 缓存）；执行预览；执行（临时目录隔离、YAML inventory、最小环境、无 shell 调用、超时/进程组杀、取消、输出限制与敏感掩码、`PLAY RECAP` 摘要）；执行记录/详情；未安装依赖的清晰降级提示。
6. **前端**：5 个页面 + 编辑器/预览/diff/执行弹框/详情抽屉 + API 层 + 类型 + 字典；UNSLOP 视觉约定。
7. **测试**：15.1 全部纯函数与 fake 实现单测；真实环境按 15.2 手工验收。
8. **联动**：仅落 `ticket_id` 字段与导出服务方法约定，**不修改 ticket 代码、不自动执行审批联动**。

### 后续（P1/P2）

1. **工单审批联动**：ticket 增加 `config_deploy` / `ansible` 执行器枚举与注册；工单类型执行器配置（bindingId/playbookId）；审批通过后自动预览/确认并回写 `biz_type/biz_id` 与完成状态；可选「配置发布必须走工单」策略。
2. **通知与漂移检测**：复用 `services/monitor` 通知渠道发出下发失败/回滚通知；定时按配置项渲染并比对远端文件哈希，发现配置漂移写入监控告警事件（复用 `ops_monitor_alert_event` 按 `source=config` 区分）或仅展示；超时/失败通知。
3. **同步增强**：定时同步（ticker/调度）、失败主机一键重试、多配置项批量编排、删除/目录同步、二进制文件。
4. **模板增强**：完整 Jinja2（pongo2 + 只读内存 loader 禁用 include/extend，按模板 `engine` 字段启用）、模板片段复用；变量集分组/环境绑定；PostgreSQL/MySQL 之外的结构化配置解析（JSON/YAML 合并）。
5. **Ansible 增强**：become 密码（`ansible_become_password`，需安全存储）、vendor 集合/requirements、`--limit/--tags` 白名单透传、回调插件解析更精确的 host 级结果、执行队列可见进度、输出下载/导出。
6. **运维增强**：SELinux `restorecon` 选项、备份文件下载/清理策略、备份存储目录可配置、配置项导入/导出、变更历史独立页签（`ops_config_template_change` 列表接口）、发布审批人限制。

---

## 17. 风险与注意事项

1. **高权限执行面**：Ansible Playbook 本质上是任意命令执行；配置下发的校验/重载命令也具备服务重启能力。必须严格区分「编辑」「发布」「执行」「确认下发」「回滚」权限点，危险动作二次确认，全部记入执行记录与 `sys_log`。不要把 `config:ansible:edit` 授予不可信角色。
2. **敏感值进入日志的路径**：`sys_log` 记录请求/响应体是本项目既有行为。必须实现变量集请求体脱敏（4.5/14.1 第 8 条），并且任何接口不得返回明文；Ansible 输出需对已知敏感值掩码，但仍建议 Playbook 使用 `no_log`。变量集保存的密文依赖项目 RSA/AES 配置，换密钥/丢密钥会导致历史敏感变量不可解密。
3. **Ansible 依赖与目标机 Python**：控制节点未装 ansible 时执行会失败（设计上快速失败 + 清晰提示）；目标机无 Python 时模块任务失败（建议 `raw`/任务编排）；两类报错必须在 UI 上可读。不自动安装任何软件。
4. **`sudo -n` 与权限**：使用 sudo 时目标机必须为登录用户配置免密 sudo；命令前缀 `sudo -n` 避免挂起。不支持 sudo 密码（会出现在参数/日志中，安全风险）。
5. **原子替换与 SELinux/容器挂载**：`mv` 同目录替换对普通文件生效；若目标文件是挂载点/硬链接/需要 SELinux 上下文，替换可能不满足预期（本期不处理 `restorecon`，写入后续增强并在文档/页面提示）。
6. **备份保留与磁盘**：备份文件与目标同目录，默认保留 5 份，长期下发会占用磁盘；`backup_enabled='0'` 时失败无法自动恢复原内容（预览弹框警告）。回滚依赖备份文件仍存在，手工清理备份后回滚会失败并给出可读提示。
7. **TOCTOU**：预览到确认之间模板内容不可变（版本行），变量集可能变化 → 用重渲染哈希比对拦截；目标主机/凭证在确认时重新校验授权与可用性；主机列表以预览快照为准。
8. **模板引擎边界**：`{% if %}`/`{% for %}` 不支持，需在界面明确提示，避免用户按 Jinja2 预期写模板；`\{{` 转义与 `{{-` 裁剪需在帮助文案中说明。变量值与「变量集」混淆时按 6.3 的优先级解释并展示来源表。
9. **掩码副作用**：敏感值掩码使用精确子串替换，过短的值可能误掩码预览/输出中的无关文本（只影响展示文本，不影响真实写入/执行）；`render_hash` 与真实写入使用未掩码内容。
10. **PG 兼容**：严禁 `JSON_*` 函数、MySQL 专有函数与反引号；`longtext` 已由 `pgdialect` 映射；标志列传字符串；手写 SQL 别名用小写 snake_case；唯一索引冲突处理（并发保存版本）在两种驱动行为一致（均返回唯一约束错误）。
11. **单测环境**：`models` 包 `init()` 会尝试连 DB；纯函数测试放在不 import `models` 的层级（`state.go`/`ids.go` 可只含常量与函数，模型引用只在 service 层），必要时用 `DB_AUTOINIT=off` 运行；15.1 的 fake 测试不依赖真实 SSH/Ansible/DB。
12. **数据归属与菜单授权**：页面按钮散布在多个页面（如 `config:deploy:preview` 在配置项页、`config:target:options` 在配置项页、`config:var:options` 在变量集页、`config:ansible:execute` 在 Ansible 页），授权时需按 12.1 矩阵一并勾选；流程配置/执行预览缺按钮权限会 403（与工单模块同样的注意点）。执行记录数据范围按 `operator_id` 过滤。
13. **命名冲突**：新种子名称已避开现有菜单；`/api/config` 前缀当前无其他路由使用（`routers/router.go` 无 config 分组）；前端 `views/config`、`api/config` 目录此前不存在；实现时先 grep 确认。
14. **重启中断**：异步任务（下发、Ansible）运行期间服务重启会导致未完成；启动时标记为 failed 并提示；不自动续跑，需要用户重新预览/执行。

---

## 附录 A：关键实现参考片段

```go
// services/configmgmt/render.go 语法扫描（示意，非完整实现）
// {{ path }}  {{ path | filter | filter("arg") }}  {{- path -}}  \{{ 其余原样
// path: [A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*
// 过滤器白名单: upper, lower, trim, quote, json, default("literal")
```

```go
// services/configmgmt/ids.go
func CanonicalIDs(ids []int) string // 去重、升序、",1,2,"
func ContainsID(canonical string, id int) bool // 以 ","+strconv.Itoa(id)+"," 精确匹配

// services/configmgmt/deploy_host.go（签名示意）
type Remote interface {
    Run(ctx context.Context, cmd string, stdin []byte) (output string, exitCode int, err error)
    List(ctx context.Context, dir string) ([]string, error) // 备份轮转用（SSH 会话可走 sftp 子系统或内部 ls；fake 可测）
    Remove(ctx context.Context, path string) error
    Close() error
}
func DeployToHost(ctx context.Context, remote Remote, spec HostSpec, content []byte, renderHash string) HostResult
// spec: remotePath, fileMode, owner, group, useSudo, backupEnabled, backupKeep, validateCmd, reloadCmd, timeout
```

```go
// services/configmgmt/ansible_exec.go（签名示意，依赖注入便于测试）
type CommandRunner interface {
    Run(ctx context.Context, bin string, args []string, env []string, dir string) (output []byte, exitCode int, timedOut bool, err error)
}
func ValidatePlaybookYAML(content string) error // yaml.v3：[]map[string]any，hosts 非空
func BuildInventoryYAML(hosts []AnsibleTarget) ([]byte, error)
func BuildAnsibleArgs(invPath, varsPath, playbookPath string, checkMode bool) []string
func MinimalAnsibleEnv(tmpDir string) []string
func ParsePlayRecap(output string) []PlayRecapHost
func MaskSensitiveText(text string, secrets []string) string
```

## 附录 B：前端 API 方法清单（`ops-go-ui/src/api/config/index.ts`）

```ts
useConfigApi() => {
  // 目标与环境
  getTargetOptions, getAnsibleStatus,
  // 配置模板
  getTemplatePage, getTemplateDetail, addTemplate, editTemplate, deleteTemplate,
  saveTemplateVersion, getTemplateVersionList, getTemplateVersionDetail, getTemplateVersionDiff,
  publishTemplateVersion, previewTemplateRender, getTemplateOptions,
  // 变量集
  getVarSetPage, getVarSetDetail, addVarSet, editVarSet, deleteVarSet, toggleVarSet, getVarSetOptions,
  // 配置项
  getBindingPage, getBindingDetail, addBinding, editBinding, deleteBinding, toggleBinding,
  // 下发
  previewDeploy, confirmDeploy, getDeployPage, getDeployDetail, rollbackDeploy,
  // Ansible
  getAnsiblePage, getAnsibleDetail, addAnsible, editAnsible, deleteAnsible,
  saveAnsibleVersion, getAnsibleVersionList, getAnsibleVersionDetail, getAnsibleVersionDiff,
  publishAnsibleVersion, previewAnsibleExecute, executeAnsible,
  getAnsibleRunPage, getAnsibleRunDetail, cancelAnsibleRun,
}
```

每个方法对应第 11 节接口路径，`method: 'post'`，入参为对象。
