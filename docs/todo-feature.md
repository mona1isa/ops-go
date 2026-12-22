# Ops-Go 待添加功能清单

> 基于现有功能（主机管理、SSH堡垒机、Web Terminal、SFTP、批量执行、会话审计、RBAC等）的运维开发角度分析

---

## P0 - 核心运维能力缺失

### 1. 监控告警系统（后端闭环，前端面板与通知渠道、多条件组合告警均已完成）

- [x] 主机指标采集（CPU/内存/磁盘/网络流量，通过 SSH 执行采集脚本或 Agent）
  - 已实现：`ops-go/services/monitor/collector_service.go` + `datasource/assets/collect.sh`（SSH 下发采集脚本），模型 `models/ops_monitor_target.go`，`main.go` 启动采集协程
- [x] 指标时序存储（Prometheus / InfluxDB / VictoriaMetrics）
  - 已实现：仅 Prometheus 方案（`datasource/prometheus_client.go`、`pushgateway.go`，通过 `PROMETHEUS_URL` 环境变量配置）；不支持 InfluxDB/VictoriaMetrics
- [x] 实时监控面板（Grafana 集成或自研 ECharts 面板）
  - 后端查询 API：`controllers/monitor/monitor_controllers.go`（metrics/status|overview|hosts|instant|range）、`services/monitor/metric_service.go`
  - 已实现（自研面板）：前端 `ops-go-ui/src/views/monitor/` 下 dashboard/target/rule/event/channel 五个页面 + `src/api/monitor/index.ts`；菜单种子 `services/monitor/menu_seed.go` 组件路径已对齐；已通过 `npm run build` 部署到 `/var/www/ops/web`（nginx :1080）
- [x] 告警规则引擎（阈值告警、趋势告警、多条件组合）
  - 已实现：阈值+比较符+持续时长（ForSec）+PromQL（`services/monitor/alert_evaluator.go`、`models/ops_monitor_rule.go`）
  - 已实现（2026-12-01）：多条件组合告警——独立 `ops_monitor_group_rule` 规则表引用多条普通规则，按 AND/OR 按主机聚合；`alert_evaluator.go` 抽出 `queryHits` 并复用统一事件状态机（独立指纹空间，查询失败主机不误判恢复）；服务层 `services/monitor/group_rule_service.go`、Controller/路由 `/api/monitor/group-rule/*`、前端 `ops-go-ui/src/views/monitor/groupRule/`（含试算），菜单种子与单测齐全。普通告警路径零改动。
- [x] 告警通知渠道（邮件、钉钉、企业微信、飞书、Webhook）
  - 已实现（2026-10-20）：Webhook（`services/monitor/webhook/notifier.go`，HMAC 签名、重试、`ops_monitor_notify_log` 落库）
  - 钉钉/企业微信/飞书机器人：`services/monitor/robot/robot.go`（markdown/卡片消息、钉钉 timestamp+sign 加签、飞书 X-Lark-Signature 签名、响应体 errcode/code 业务码判定、官方域名白名单防 SSRF、禁止重定向、每次重试重新签名）；渠道复用 `url`=机器人地址、`secret`=加签密钥（企微不使用）
  - 邮件：`services/monitor/mail/`（`config.go` SMTP 参数 JSON 存 `headers` 列、收件人存 `url` 列，零新增表字段；`sender.go` 标准库自管会话，支持 SSL(465)/STARTTLS/明文 + AUTH PLAIN/LOGIN，中文主题 RFC2047）
  - 分派入口 `services/monitor/notifier_service.go` sendToChannel/TestSend 按 `channel.Type` switch，监控与日志告警共用；`channel_service.go` 按类型校验（机器人 https+官方域名、邮件 SMTP 配置与收件人试解析），SMTP 密码与 secret 同样掩码回显、编辑留掩码则保留原值
  - 前端：`ops-go-ui/src/views/monitor/channel/dict.ts` 公共类型字典（替换 4 处硬编码），`dialog.vue` 按类型条件渲染表单（邮件 SMTP 主机/端口/账号/密码/发件人/认证/加密 + 收件人），`index.vue` 收件人列展示；日志告警规则去除「仅 Webhook」禁用与提示
  - 单测：`robot/robot_test.go`（三家消息体/签名参数与头/业务码重试/域名白名单，httptest 自签 TLS）、`mail/sender_test.go`（假 SMTP 服务器全流程/认证失败停止重试/配置解析与掩码还原）
  - 飞书为新增类型常量 `ChannelTypeFeishu=5`（todo 原「完全没有」已补齐）
- [~] 告警收敛/静默/升级策略
  - 已实现：指纹去重（单序列单事件）、冷却 CooldownSec、静默 SilenceUntil、规则静音 Muted
  - 缺口：告警升级策略（全库无 escalation）——**2026-10-23 决定：暂无计划实施**

### 2. 日志中心（前后端已闭环，Loki 已接入本机并完成真机采集验证）

> 主要作用：集中采集/存储/检索各主机日志，排错从「SSH 逐台 tail」变为「界面统一搜索」。
> 与监控告警互补：指标回答"出事了"（What），日志回答"为什么"（Why），是可观测性闭环的另一半。

- [x] 远程日志采集（选定方案 B：复用堡垒机 SSH 通道定时增量拉取，目标机不装 Agent）
  - 已实现：`ops-go/services/logs/collector_service.go`（下发脚本 + inode/位点续读 + 轮转跟随 + 单轮字节上限 + 并发与失败退避），采集源模型 `models/ops_log_source.go`，`main.go` 启动采集协程（默认 15 秒间隔、并发 5）
  - 增量脚本：`services/logs/datasource/assets/tail.sh`（纯 sh，无 jq/python 依赖，首行 `OPS_META` 元信息 + 原始字节），输出解析 `services/logs/datasource/tail_payload.go`（半行回退、通配符取最新文件）
  - 采集源管理界面：`ops-go-ui/src/views/logs/source/`（增删改查、启停、手动拉取、重置位点、凭证联动）
  - 已验证（2026-10-16 真机）：主机 47.101.39.88 / root 凭证，`/var/log/secure` 首轮 78 行、`/var/log/messages` 首轮回溯 111 行均写入 Loki，检索回查命中，位点推进到 `pos=372971552 inode=939563`；`/var/log/syslog` 不存在时返回可读原因「日志文件不存在」。验证用临时采集源已删除，`ops_log_source` 现为空，正式使用需在界面新建采集源
- [x] 日志存储（选型 Loki，与已用 Prometheus 生态同源，Ops-Go 只做对接）
  - 已实现：`services/logs/datasource/loki_client.go`（push / query_range / query / labels / label-values / ready），`LOKI_URL`、`LOKI_TOKEN` 环境变量配置；指标采样点按「秒」解码，流日志按「纳秒」解码；写入被时间窗口拒绝时自动钳制重推（见文末修复 2）
  - 说明：ES / ClickHouse 未对接（按选型不做）
- [x] 日志查询与分析（类 Kibana 界面）
  - 后端：`services/logs/query_service.go`（条件转 LogQL、流选择器与行过滤器校验、时间窗上限 24h、`count_over_time` 直方图、标签取值下拉），控制器 `controllers/logs/log_controller.go`，路由 `routers/logs_router.go`，菜单种子 `services/logs/menu_seed.go`
  - 前端：`ops-go-ui/src/views/logs/query/index.vue` —— 按来源/主机/业务标签/级别/时间/关键字（含排除）过滤、多关键字高亮、时间分布直方图（ECharts）、实时 tail（3 秒轮询增量去重 + 自动滚动）、CSV 导出
  - API 层：`ops-go-ui/src/api/logs/index.ts`（覆盖全部 27 个 `/api/logs/*` 接口）
- [x] 日志上下文查看、日志告警规则
  - 上下文：`QueryService.Context` 以命中时间为界取同流前后 N 行，前端抽屉展示并可调整行数
  - 日志告警：`services/logs/alert_rule_service.go` + `alert_evaluator.go`（窗口内条数超阈值触发，按主机分组、冷却、静默、静音），规则模型 `models/ops_log_alert_rule.go`
  - 链路复用：事件写入共享表 `ops_monitor_alert_event`（新增 `source` 字段区分 `monitor`/`log`），通知直接走 `services/monitor/webhook/notifier.go`，未另起炉灶
  - 前端：`ops-go-ui/src/views/logs/alert/`（规则增删改查、启停、静默、试算、告警事件页签）
- [x] 审计日志增强（纯内部改造，不依赖日志引擎）
  - 登录日志：`models/sys_login_log.go` + `services/logs/login_log_service.go`（谁/何时/来源 IP + ip2region 归属/UA 解析出的浏览器与系统/成败与原因/登录端）
    - 口令特征列 `pwd_length`/`pwd_flags`（2026-10-26）：失败尝试记录提交口令的**字符数与输入特征**（首尾含空格/含全角字符/含不可见字符/含中文字符），用于定位「密码明明正确却登录失败」的输入法与复制粘贴问题。**明文绝对不落库**——`RecordLogin` 在起协程前就地调用 `services/logs/credential_desc.go` 的 `DescribeCredential` 算出特征并把入参清零，明文的生命周期止于该函数栈；成功与登出记录一律为空。接入点同上（Web 密码错误；堡垒机密码错误、强制 MFA 未绑定、动态码错误——密码校验通过后立即清空来源，避免把正确口令的特征也记进日志）。前端展示列在 `views/logs/login/index.vue`「口令特征」，单测 `services/logs/credential_desc_test.go`（含「特征不得含输入任意连续片段」的反向断言）
    - MFA 第二步留痕（2026-10-26 已闭环）：`services/system/mfa_service.go` 的 `MfaLogin` 在动态码/恢复码校验后无论成败都写登录日志（成功=成功记录、失败=失败记录并带原因「动态验证码错误/恢复码无效或已被使用/验证失败次数过多」），提交的动态码同样经 `DescribeCredential` 只留长度与输入特征后丢弃明文；票据已过期或定位不到账号时（`user == nil`）没有身份可留痕，不写记录。
    - 登录结果新增中间态 `LoginResultPending = 3`（待验证，2026-10-26）：第一步「密码通过，等待MFA验证」与强制策略下「需先绑定MFA」原先写成 `result=0` 的伪失败，导致每次 MFA 登录都给账号累加一次失败——`AnalyzeLogin` 的成功率被拉低，「失败 Top 账号」与「可疑账号（失败≥5）」把正常启用 MFA 的账号全部标成撞库嫌疑。现在两者落 3，`AnalyzeLogin` 的 `total` 只算有明确结果的成功+失败、成功率按 成功/(成功+失败)、登出与待验证都不参与，并新增 `pending` 计数（前端在「登录次数」卡片副文案展示）。历史数据未回溯：窗口内旧的伪失败行仍会计入失败，需要时执行 `UPDATE sys_login_log SET result=3 WHERE reason='密码通过，等待MFA验证'` 归位。
    - 接入点：`services/system/sys_user_service.go`（Web 登录：验证码错误、用户不存在、禁用、密码错误、MFA 分流、成功）、`services/system/mfa_service.go`（MFA 第二步）、`controllers/system/sys_user_controller.go`（主动登出）、`bastion/bastion.go`（堡垒机登录：IP 封禁、非中国 IP 拒绝、凭证校验）
  - 敏感操作留痕：`middleware/log.go` 在 HTTP 访问日志上补齐 `oper_module/oper_type/sensitive/biz_code/biz_msg/user_agent/operate_at`，分类与敏感关键字见 `models/sys_log.go`
  - 行为分析：`services/logs/login_log_service.go`（成功率趋势、失败 Top 账号/来源 IP、活跃账号、可疑账号=失败≥5）、`services/logs/audit_service.go`（模块分布、活跃操作人、敏感操作 Top、慢接口）
  - 前端：`ops-go-ui/src/views/logs/login/index.vue`、`views/logs/audit/index.vue`（列表 + 行为分析两个页签，共用的 Top 榜组件 `views/logs/components/top-list.vue`）
  - 缺口：UA 浏览器/系统识别为内置关键字规则，未接全量 UA 库；登录日志暂无清理策略（可按合规要求后续加保留期）

#### 实施切分（按依赖与规模排序）

1. [x] **审计日志增强** —— 独立、最小，可先行
2. [x] **日志采集 + 存储对接** —— 方案 B（SSH 拉取）+ Loki 起步
3. [x] **查询分析界面** —— 复用 monitor 前端骨架
4. [x] **上下文查看 + 日志告警** —— 告警链路复用现有 monitor 模块

> 验证记录：`go build ./...` 与 `go test ./services/logs/...` 通过（含 `datasource/log_e2e_test.go`：真实执行内置 tail.sh 验证首次拉取/增量/轮转重置/通配符/限速丢弃，以及 LogQL 构建与 Loki 往返）；`vite build` 通过。AutoMigrate 已建 `sys_login_log`、`ops_log_source`、`ops_log_alert_rule` 并为 `sys_log`、`ops_monitor_alert_event` 增列；日志中心 18 条菜单与 27 个接口在运行的后端上已注册。
> 补充用例（2026-10-16）：`services/logs/alert_rule_test.go`（规则校验/LogQL 生成/抑制原因/指纹与摘要）、`services/logs/collector_test.go`（流分组与标签注入/到期退避/shell 转义/标签规范化）、`services/logs/datasource/loki_push_test.go`（写入被拒时的时间钳制重试）。同轮修复三处：
> 1. 自定义标签此前原样下发，非法名或数字开头会被 Loki 整批拒绝、`host`/`job` 等保留标签会被顶掉，现由 `collector_service.go` 的 `reservedLabel` 与 `source_service.go` 的 `validLabelName` 双重过滤。
> 2. 实测本机 Loki 会拒绝比写入时刻早约 1 小时以上的条目（首轮回溯 8KB 老日志即触发整批 400），而写入失败会回退位点 → 每轮重复拉同一段、永久失败。现由 `loki_client.go` 解析拒绝原因中的可接受时间边界，把越界行的时间钳制后重推一次（日志正文不变），无关拒绝仍返回错误以保留「不丢数据」语义。
> 3. 远程脚本非零退出时错误原因被丢弃，界面只见 `Process exited with status 3`；现优先展示 tail.sh 的 `OPS_ERR` 原因（`collector_service.go` collectSource + `tail_payload.go`）。
>
> 界面修复（2026-10-16，`views/logs/`）：
> - 检索页筛选区底部按钮被裁——外层 `.layout-padding-view` 是定高弹性列，`el-card` 自带 `overflow:hidden` 使 `min-height:auto` 失效、卡片被压缩后内容溢出裁切，现由 `query/index.vue` 的 `.logs-query > * { flex-shrink: 0 }` + `overflow-y:auto` 解决；筛选行折行间距统一为 `row-gap` / `.el-row + .el-row` 的 10px（不再与 `el-form-item` 的 margin 叠加）。
> - 检索页筛选标签对齐——`label-width` 由 80px 调到 90px 并给 `.el-form-item__label` 加 `white-space:nowrap`（长标签折行会顶歪同排输入框），第二行栅格改为 6/6/12（md 为 8/8/16），使各行列起点与第一行 6/6/6/6 对齐；`.el-form-item` 改为 `align-items:flex-start`，避免下拉与输入框高度差造成基线错位。
> - 告警页两个表格补充空态引导（说明规则创建顺序与「试算」入口）、`getRuleData` 补 `catch`、同样加上 `.logs-alert > * { flex-shrink: 0 }`。该页此前「看不到东西」的原因是 `ops_log_alert_rule` 无启用规则（评估协程 `SELECT ... WHERE enabled = '1'` 返回 rows:0），功能本身已通。
>
> 权限同步缺口修复（2026-10-21）：日志告警页「列表为空 + 一个按钮都没有」的复查结论——功能已完成（8 条 `logs:alert*` 菜单、`logs_router.go:39-46` 八个接口、`views/logs/alert/` 页面与弹框均在），列表为空是 `ops_log_alert_rule` 确实 0 行；按钮被隐藏是因为该页所有按钮都挂 `v-auths`，而**非超管角色拿不到这些权限**。根因是两处系统性缺口，已修：
> 1. **菜单种子只授予超管角色**：`services/logs/menu_seed.go` 原 `grantLogMenuToAdmin` 只写 role 1，改为 `grantLogMenus`——新建菜单同时授予「已拥有其父菜单的角色」，即功能迭代新增的按钮会自动补给已经能打开该页面的角色（角色从未被授权该模块的不会因此获得权限）。
> 2. **Casbin 策略只随角色保存写入**：策略仅在管理员在「角色权限」页保存时由 `saveCasbinPolicy` 重建，种子后补的菜单/接口不会自动落策略，非超管即便被勾了菜单也会 403（线上 `casbin_rule` 41 条里 `/api/logs/*`、`/api/monitor/*` 为 0）。新增 `system.SyncRolePolicies()`（`services/system/role_service.go`）按 `sys_role_menu` 逐角色比对、只重写有差异的策略，`main.go` 在所有 `Init*Menu()` 之后调用。
> 3. 顺带修 `policiesOfMenus` 去重：同一 `request_url` 被页面菜单与其按钮重复引用时（线上 `/api/user/page` ×2），批量写入会报 MySQL 1869（Auto-increment 冲突）导致整批策略写入失败——首次同步时曾把 role 11/14 的旧策略删掉后写回失败，去重后重跑已恢复（role 11 回到 12 条、role 14 27 条）。
> 4. 新增运维脚本 `cmd/grantmenu`（`go run ./cmd/grantmenu -role=2`）：把日志中心整棵菜单树（含弹框依赖的 `/api/monitor/channel/options`）补授给指定角色并触发策略同步，幂等。已对线上 opsAdmin(role 2) 执行：+28 条菜单授权、+52 条策略。
>
> 证据：`go build ./...` 通过；`cmd/grantmenu` 输出「角色 2 菜单授权：新增 28 条」+「角色 2 的 Casbin 策略已同步：52 条」；只读校验 `models.Casbin.Enforcer("ops", "/api/logs/alert/{page,add,test}", "POST")` 全部 allowed=true，未授权的 u2（role 11/13/5）仍为 false；`sys_user_role` 中 user 74(ops) 现含 7 条 `logs:alert:*` 按钮 perms（前端按钮可见的判据）。单测 `services/system/role_policy_test.go`（`policiesOfMenus` 去重与跳过无址菜单、`samePolicies` 顺序无关比对）需 `.env` 可达方可运行，与本项目其他测试一致。注意：**代码改动要重启后端才生效**，本次只改了数据（enforcer 30s 自动重载，无需重启即可用）。
>
> 前端按钮权限缓存缺陷修复（2026-10-21）：admin 登录仍看不到「新增规则」按钮的根因在前端——`stores/userInfo.ts` 的 `setUserInfos()` 是「sessionStorage 里有 `userInfo` 就直接用、不再请求 `/api/user/info`」，而 `v-auths` 指令只在 `mounted` 里判一次并把元素 `removeChild`（不可恢复）。于是复用了旧标签页/旧构建留下的缓存（`authBtnList` 过期、`username` 缺失）时，超管旁路失效、按钮被永久摘掉，表现为「页面能打开、一个按钮都没有」，且管理员新授予的权限要清缓存才可见。已改：
> - `stores/userInfo.ts`：缓存仅作兜底，**每次进入都回源** `/api/user/info`；接口失败且有缓存时沿用缓存并 `console.warn`，无缓存时才抛出。`authBtnList` 加 `|| []` 兜底（此前 `perms` 为 undefined 会让指令里的 `.map` 抛错并中断整片渲染）。
> - `directive/authDirective.ts`：超管判定抽出 `isSuperAdmin`，按 `username === 'admin' || id === 1` 判断（与后端 `middleware/casbin.go:82` 的 `user.ID == AdminUserId` 对齐），并给此前没有旁路的 `v-auth`、`v-auth-all` 一并补上；`removeChild` 改为可选链，避免父节点缺失时抛错。
> - `npx vite build` 通过（dist 内已确认新指令与回源逻辑生效：`"auths"` mounted 走 `isSuperAdmin`，产物含「沿用缓存的权限」文案）。部署到线上前端目录后浏览器刷新即生效；未部署前的临时解法：关掉标签页重开，或控制台执行 `Object.keys(sessionStorage).filter(k=>k.includes('userInfo')).forEach(k=>sessionStorage.removeItem(k))` 后刷新。
>
> 运行状态（2026-10-16）：后端已重建并重启，`:8080` 提供 API、`:2222` 堡垒机、日志采集协程 15s / 日志告警评估 60s 在跑；前端 `views/logs/` 五个页面已构建部署到 `/var/www/ops/web`（nginx :1080）。回滚点：`ops-go/ops-go.bak-20261016114509`、`/var/www/ops/web.bak-20261016112947`（最新前端为 `web.bak-20261016140527`）。

### 3. 容器/K8s 管理

- [ ] Docker 主机管理（容器列表、镜像管理、日志查看）
- [ ] Kubernetes 集群管理（Node/Pod/Deployment/Service 查看与管理）
- [ ] kubectl Web Terminal
- [ ] 容器日志采集与查看
- [ ] Helm Chart 管理

---

## P1 - 重要运维场景

### 4. CI/CD 发布管理

- [ ] 应用发布流水线（对接 GitLab CI / Jenkins / GitHub Actions）
- [ ] 发布审批流程（灰度发布、蓝绿发布、滚动更新）
- [ ] 制品管理（Docker 镜像版本、构建产物归档）
- [ ] 发布回滚机制
- [ ] 环境变量/配置管理（按环境区分）

### 5. 配置管理

> 状态（2026-12-22）：验收返工项已修复并**完成部署**（后端新二进制 09:17 重启、线上 PG 由 58→68 表、配置管理 48 条菜单写入；前端已发布 `/var/www/ops/web`）。按用户决定跳过测试工程师复验（本地构建/单测/接口冒烟通过），**真实 SSH 下发/回滚、Ansible 执行等功能尚未做真人端到端复验**。返工清单见 `docs/pending-work.md`，修复明细见本文件「缺陷修复记录」2026-12-22 条目。

- [x] Ansible Playbook 集成（已有批量执行基础，可对接 Ansible）
  - 已实现（2026-12-22 部署完成）：Playbook 与不可变版本、发布/回滚、执行预览/执行/取消、`output_truncated` 与超时、依赖检测降级（设计见 `docs/config-management-design.md`）；后端 `models/ops_ansible_{playbook,playbook_version,run}.go`、`services/configmgmt/ansible_service.go`、`ansible_exec.go`、`ansible_proc_*.go`、`controllers/configmgmt/`、`routers/config_router.go`、`services/configmgmt/menu_seed.go`；前端 `ops-go-ui/src/views/config/ansible/`（含 `PlaybookEditor.vue`、`AnsibleExecuteDialog.vue`）、`src/api/config/index.ts`、`src/types/views.d.ts`。
  - 返工项（2026-12-22 已修复并部署）：执行详情缺 `targetCount`；`output_truncated` 恒 0（`LimitedBuffer` 截断标记失效）；取消与 finish 竞态；版本抽屉查看/对比按钮缺权限。详见 `docs/pending-work.md` 第 2 节与本文件「缺陷修复记录」2026-12-22 条目。
- [x] 配置文件模板管理（Jinja2 模板渲染）
  - 已实现（2026-12-22 部署完成）：模板 CRUD、变量定义与类型校验、渲染预览、模板版本与内容/变量 diff、发布；变量集 CRUD/启停与敏感值加密（`models/ops_config_template*.go`、`ops_config_var_set.go`、`services/configmgmt/{template_service,varset_service,render,variables,diff}.go`）；前端 `ops-go-ui/src/views/config/template/`、`src/views/config/variable/`。
  - 返工项（2026-12-22 已修复并部署）：变量集敏感开关切换后 `hasValue` 未重置导致提示与实际保存不一致。详见 `docs/pending-work.md` 第 2 节与本文件「缺陷修复记录」2026-12-22 条目。
- [x] 配置版本控制与对比
  - 已实现（2026-12-22 部署完成）：版本号/发布/回滚变更记录、内容行级 diff 与变量定义 diff、配置项列表返回模板版本信息（返工中）；后端 `models/ops_config_template_version.go`、`ops_config_template_change.go`、`services/configmgmt/{template_service,diff}.go`；前端 `ops-go-ui/src/views/config/components/DiffView.vue`、`TemplateEditor.vue`/`PlaybookEditor.vue` 版本抽屉。
  - 返工项（2026-12-22 已修复并部署）：`BindingRow` 缺 `templateVersionNo`/`templateEnabled`；配置项列表区分「已停用/未发布」待前端同步。详见 `docs/pending-work.md` 第 2 节与本文件「缺陷修复记录」2026-12-22 条目。
- [x] 配置下发与同步
  - 已实现（2026-12-22 部署完成）：配置项绑定与目标主机/分组展开、渲染 → 备份 → 临时文件 → 原子替换 → 校验/reload、预览确认（乐观锁）、失败自动回滚、手工回滚、执行历史与每主机结果；后端 `models/ops_config_binding.go`、`ops_config_deploy_task.go`、`ops_config_deploy_host.go`、`services/configmgmt/{binding_service,deploy_service,deploy_host,target_service,remote,commands}.go`；前端 `ops-go-ui/src/views/config/binding/`、`src/views/config/deploy/`。
  - 返工项（2026-12-22 已修复并部署）：【高】下发/回滚 `output`/`error` 未做敏感值掩码；手工回滚未复核操作人主机授权与凭证；【阻断】`models/pgdialect.go` 对无宽度 `longtext/mediumtext` 未映射为 `text`，PG 重启迁移会失败。详见 `docs/pending-work.md` 第 2 节与本文件「缺陷修复记录」2026-12-22 条目。

### 6. 资产管理 (CMDB)（已实现，自动发现除外）

- [~] 资产自动发现（SSH / 网段扫描 / SNMP 已实现；Cloud API 同步仍待办）
  - 已实现（2026-12-01）：`models/ops_asset_discovery_{task,result}.go` 两表 + `services/cmdb/discovery_*.go`：SSH 指纹采集（复用 `instance.ExecuteOnHost` + `OpsInstanceKey→OpsKey` 凭证）、网段 ICMP/端口扫描（复用 `services/instance/ipscan.go` 导出的 `ParseCIDR/ParseRange/CheckPort`，无 raw socket 权限时降级 TCP）、SNMP v2c（gosnmp v1.36，sysDescr/sysName/sysObjectID 推模型类型，community 经 `maskDiscoveryConfig` 掩码不下发）。后台任务 + 前端轮询，结果**仅预览不自动入库**，用户「导入选中」才写 CMDB（复用去重与 `writeChangeLog`，`source=discovery`）。Controller/路由 `/api/cmdb/discovery/*` 6 个静态 POST，菜单种子「资产发现」页面 + 5 按钮，前端 `views/cmdb/discovery/`，`discovery_test.go` 7 项纯函数单测通过。
  - 缺口：云 API 同步（阿里云/腾讯云 SDK + AccessKey 凭证配置）未在本次范围；ICMP 需 raw socket 权限，降级模式仅做 TCP 端口探测
- [~] 资产模型自定义（服务器、网络设备、数据库、中间件、域名、SSL证书等）
  - 已实现：预置固定六类模型（`models/ops_cmdb_asset.go` CmdbModelTypes），每类固定属性字段 schema 在前端 `src/views/cmdb/asset/schema.ts`，属性以 JSON 字符串存入 `attrs` 列
  - 缺口：不支持用户自定义模型/字段（无 EAV）
- [x] 资产关联关系拓扑图
  - 后端：`services/cmdb/relation_service.go`（Add/Delete/ListByAsset/Graph 邻域 BFS/GraphAll 全量≤300节点）、路由 `/api/cmdb/relation/*`
  - 前端：`src/views/cmdb/topology/index.vue`（ECharts graph 力导向图，模型类型筛选、图例着色、点击节点聚焦邻域并跳转资产详情抽屉）
- [x] 资产标签/分类管理
  - 后端：`services/cmdb/tag_service.go`（标签 CRUD + SetAssetTags 全量替换），模型 `ops_cmdb_tag.go`/`ops_cmdb_asset_tag.go`
  - 前端：`src/views/cmdb/tag/index.vue`（名称+颜色 CRUD）；台账列表标签筛选与 chips 展示；详情抽屉「标签」Tab
- [x] 资产生命周期（采购→上架→运行→退役）
  - 后端：`asset_service.go` Transition（1采购/2上架/3运行/4维护/5退役），每次流转写 `ops_cmdb_change_log`
  - 前端：台账「流转」弹窗（目标状态+备注）；详情抽屉「变更记录」Tab（el-timeline）
- [x] IP 地址管理 (IPAM)
  - 后端：`services/cmdb/ipam_service.go`（网段 CRUD，net.ParseCIDR 计算容量，资产 IP + 纳管主机 IP 归段得出占用明细）
  - 前端：`src/views/cmdb/ipam/index.vue`（左侧网段列表 + 右侧使用率进度条与占用明细表）

> CMDB 公共实现：模型 `ops-go/models/ops_cmdb_*.go`（6 表，AutoMigrate）；服务 `ops-go/services/cmdb/`；控制器/路由 `ops-go/controllers/cmdb/` + `routers/cmdb_router.go`（静态 POST，id 走请求体）；菜单种子 `services/cmdb/menu_seed.go`（资产管理→资产台账/资产拓扑/标签管理/IP管理，权限 `cmdb:*`）；前端 API `ops-go-ui/src/api/cmdb/index.ts`、页面 `src/views/cmdb/`、类型 `src/types/views.d.ts` RowCmdb* 系列

### 7. 数据库运维（两增量均已完成：实例管理 + SQL 执行 + 备份恢复 + 监控）

- [x] 数据库实例管理（MySQL/PostgreSQL/Redis；MongoDB 因无驱动暂不支持）
  - 已实现（2026-12-01）：`models/ops_db_instance.go`（密码字段 `json:"-"`）、`services/database/db_instance_service.go`（CRUD/加密/防二次加密/连通性测试并更新状态）、Controller/路由 `/api/database/instance/*`、前端 `views/database/instance/`（CRUD + 测试连接按钮）
- [x] SQL 执行平台（在线查询、SQL 审核）
  - 已实现（2026-12-01）：`services/database/sql_guard.go`（只读优先：拒绝写关键字含数据修改型 CTE、单语句、危险片段、LIMIT 钳制 1000 行、Redis 命令白名单）、`db_query_service.go`（按类型执行 MySQL/PostgreSQL/Redis、20s 超时、单元格截断、每次执行含被拒尝试均写 `ops_db_query_log` 审计）、Controller 用 `GetUserPerms` 对写操作二次校验（超管 id=1 放行）、前端 `views/database/query/`（Codemirror SQL 编辑器 + 结果表 + 执行历史）
  - 缺口：无（慢查询累计已在第 7 节监控增量覆盖）
- [x] 数据库备份与恢复（2026-12-01 第二增量）
  - 已实现：`models/ops_db_backup_policy.go` / `ops_db_backup_record.go`，`services/database/backup_service.go`（策略 CRUD + ticker 调度 + 逻辑导出：MySQL/PG `SELECT` 生成 INSERT、Redis `SCAN`+`DUMP` 生成 RESTORE，gzip 落 `backups/database/`、过期清理、下载路径穿越校验）；恢复只做**预览**（解析备份文件前 4000 字符），不提供一键恢复，避免危险操作。Controller/路由 `/api/database/backup/*`、前端 `views/database/backup/`（策略/记录/恢复预览）
- [x] 数据库监控（2026-12-01 第二增量）
  - 已实现：`models/ops_db_metric.go`，`services/database/monitor_service.go`（ticker 默认 60s，`DB_MONITOR_INTERVAL` 可配；MySQL `SHOW GLOBAL STATUS`+`SHOW SLAVE/REPLICA STATUS`，PG `pg_stat_activity`/`pg_stat_database`/`pg_stat_statements`/`pg_is_in_recovery`，Redis `INFO`；累计值做差算 QPS，连接数/慢查询/主从延迟落历史表），Controller/路由 `/api/database/monitor/{current,history}`，前端 `views/database/monitor/`（ECharts 趋势 + 当前值面板）

---

## P2 - 增强运维效率

### 8. 工单系统

- [x] 工单流程引擎（申请→审批→执行→确认→关闭）（2026-12-21）
  - 已实现：后端 `models/ops_ticket_*.go`（7 表，`models/setup.go` AutoMigrate 注册）、`services/ticket/`、`controllers/ticket/`、`routers/ticket_router.go`（32 个静态 POST）、`services/ticket/menu_seed.go`（33 条菜单/按钮种子）；`main.go` 在 `SyncRolePolicies` 之前调用 `InitTicketBaseData()` 与 `InitTicketMenu()`。状态机覆盖 draft/pending/approving/approved/rejected/executing/completed/closed/cancelled；创建/编辑/删除草稿、提交、多级串行审批（按用户/角色、或签、自审开关）、驳回/撤回/取消、开始执行/完成/关闭、评论与时间线。
  - 前端：`ops-go-ui/src/api/ticket/index.ts`、`ops-go-ui/src/views/ticket/{mine,todo,all,type,flow}/` 与 `ops-go-ui/src/views/ticket/components/`（详情抽屉、表单弹框、审批弹框、动作与字典）；设计口径见 `ops-go/docs/ticket-workflow-design.md` v1.1。
- [x] 工单类型（权限申请、资源申请、故障处理、变更申请）（2026-12-21）
  - 已实现：内置 4 类（`permission`/`resource`/`incident`/`change`）+ 自定义类型，支持 CRUD/启停/下拉（`services/ticket/type_service.go`、`controllers/ticket/ticket_type_controller.go`、`ops-go-ui/src/views/ticket/type/`）；`code` 创建后不可修改（内置与自定义类型一致）；默认流程「默认一级审批」与内置类型种子幂等写入。
- [x] 工单 SLA 管理（2026-12-21）
  - 已实现：类型 `sla_hours`（上限 8760 小时）在提交时写入工单 `due_at` 与快照 `sla_hours`，列表/详情返回 `overdue`/`overdueCompleted` 与「仅看超时」筛选（`services/ticket/ticket_service.go`、`state.go`）；超时数量纳入统计概览。
- [x] 工单统计与报表（2026-12-21）
  - 已实现：`/api/ticket/stats/overview`（状态/类型分布、平均审批/处理时长、超时数量）与 `/api/ticket/stats/trend`（新建按 `created_at`、完成按 `completed_at` 按天趋势，时间窗上限 366 天）；前端 `ops-go-ui/src/views/ticket/stats/`；导出报表不在本期范围。
- 验证与局限（2026-12-21）：测试证据为 `ops-go/services/ticket/*_test.go`（18 用例）与 `ops-go/services/system/sys_user_perms_test.go`，QA 复验结论「可交付」；DDL 快照 `ops-go/sql/ops-go.sql`、`ops-go/sql/ops-go-pg.sql` 已同步 7 张工单表。局限：本期未做与主机授权 / 任务执行 / SQL / 证书部署的自动执行联动（仅预留 `executor`/`exec_config` 与 `biz_type`/`biz_id`/`extra` 扩展点）；线上工单表为空，未做端到端写入流程验证；线上索引迁移将在下次重启服务时自动执行；工单审批人 / 流程配置依赖用户 / 角色查询接口权限（`/api/user/page`、`/api/role/list` 对应权限）。

### 9. 变更管理

- [ ] 变更申请与审批流程
- [ ] 变更窗口管理
- [ ] 变更影响分析
- [ ] 变更回溯与复盘

### 10. 云资源管理

- [ ] 多云统一管理（阿里云、腾讯云、AWS、华为云）
- [ ] 云资源同步（ECS/CVM/RDS/SLB 等自动同步到 CMDB）
- [ ] 云费用分析与优化建议
- [ ] 云 API 统一封装

### 11. 网络管理

- [ ] 网络设备管理（交换机/路由器/防火墙）
- [ ] 网络拓扑可视化
- [ ] DNS 管理
- [ ] CDN 管理
- [ ] 网络流量监控

### 12. SSL 证书管理

- [x] 证书到期监控与告警（2026-10-23）：扫描 CMDB 资产 `expired_at` 的定时评估器 `services/cmdb/cert_alert_evaluator.go`（间隔 `CERT_ALERT_INTERVAL` 秒，默认 3600；命中/重通知/恢复状态机复用日志告警范式，事件写入共享表 `ops_monitor_alert_event` 按 `source=cert` 区分，指纹 `cert|规则ID|资产ID` 去重，已过期一律升级为紧急）。规则模型 `models/ops_cert_alert_rule.go`（表 `ops_cert_alert_rule`，`MigrateTables` 已登记，重启后 AutoMigrate 建表），CRUD+预览服务 `services/cmdb/cert_alert_service.go`（`ExpiringAssets` 到期概览、`daysUntil` 按日历天计算剩余/已过期天数）。分层：控制器 `controllers/cmdb/cert_alert_controller.go`、请求体 `controllers/cmdb/api/cert_alert_request.go`、路由 `routers/cmdb_router.go`（`/api/cmdb/cert/rule/*`、`/cert/expiring`、`/cert/events` 全静态 POST）。评估器在 `main.go` 于 `NewCertAlertEvaluator().Start()` 后台启动。前端页面 `ops-go-ui/src/views/cmdb/certAlert/`（index.vue 三页签：到期概览 / 告警规则 CRUD+静默 / 告警事件；dialog.vue 规则新增编辑，渠道下拉复用 `getChannelOptions`、模型多选复用 `cmdb/asset/schema`），API 层 `ops-go-ui/src/api/cmdb/index.ts`，类型 `types/views.d.ts`（RowCmdbCertRuleType/RowCmdbCertExpiringType），菜单种子 `services/cmdb/menu_seed.go`（页面 `cmdb:cert:view` + 按钮 `cmdb:cert:rule:*`、`cmdb:cert:events`）。DDL 快照已手工补入 `sql/ops-go.sql`、`sql/ops-go-pg.sql`（40→41 张表）。单测 `services/cmdb/cert_alert_test.go`（7 项纯函数用例全部通过，`go build ./...`、`go vet` 干净，前端 `vite build` 通过）。真机验证待重启后端 + 部署前端后进行（需真实 admin 凭证在资产上填到期时间）。
- [x] 证书到期前 7 天提醒（2026-12-01）：现有 `WarningDays` 规则已支持，前端规则弹窗增加「设为 7 天」快捷键与"避免与 30 天规则重复通知"说明；评估器与通知链路零改动。
- [x] 证书自动签发 / 续期（Let's Encrypt / ACME，2026-12-01）：引入 `github.com/go-acme/lego/v4 v4.35.2`，DNS-01 挑战支持 Cloudflare / 阿里云（凭证只从环境变量读取：`CLOUDFLARE_DNS_API_TOKEN` / `ALICLOUD_ACCESS_KEY`+`ALICLOUD_SECRET_KEY`，不入库不下发）；`services/cmdb/cert_acme_service.go` 后台 goroutine 签发，PEM 以 0600 落 `certs/issue-<id>/`，任务表只存相对路径与有效期，可选同步创建 SSL 资产（`source=acme`，PEM 文本绝不写入资产 Attrs）；`RenewIfNeeded` 剩余 ≤30 天触发重签。模型 `ops_cert_issue_task`、路由 `/api/cmdb/cert/issue/*`、菜单按钮 4 个、单测（域名校验/PEM 有效期解析）。
- [x] 证书部署分发（2026-12-01）：`services/cmdb/cert_deploy_service.go` 生成预览命令（路径 shell 转义、reload 命令白名单），用户确认后两次 `ExecuteOnHost` 上传 cert/key（TaskTypeFile）+ 执行白名单重载命令（TaskTypeCommand）；乐观锁防重复确认，错误脱敏，私钥内容绝不出现在 API 或资产 Attrs。模型 `ops_cert_deploy_task`、路由 `/api/cmdb/cert/deploy/*`、菜单按钮 4 个、单测（命令转义/白名单）。前端 `views/cmdb/certAlert/` 新增「证书签发」「部署记录」两页签与预览确认弹窗。

---

## P3 - 锦上添花

### 13. 通知中心

- [ ] 站内消息系统
- [ ] 消息模板管理
- [ ] 多渠道推送（邮件/短信/钉钉/企微/飞书）
- [ ] 消息订阅与偏好设置

### 14. 报表与数据分析

- [ ] 运维报表（主机利用率、故障率、工单处理时效）
- [ ] 成本报表（云资源费用、硬件折旧）
- [ ] 自定义报表导出（PDF/Excel）

### 15. API 网关 / Webhook

- [ ] 对外 API 管理（API Key、限流、审计）
- [ ] Webhook 事件推送（主机上下线、告警、工单状态变更）
- [ ] 第三方系统集成接口

### 16. 安全增强

- [x] MFA/2FA 双因素认证（TOTP）（2026-10，Web 端已闭环）
  - 后端：TOTP 纯函数 `utils/totp/totp.go`（RFC 6238，含 `totp_test.go` 附录 B 向量）；`models/sys_user.go` 加 `totp_secret/totp_enabled/recovery_codes` 三列（AutoMigrate 生效，已同步 `sql/ops-go.sql`）；服务 `services/system/mfa_service.go`（绑定/确认/解绑/状态、preToken 二次验证、恢复码 bcrypt 一次性消费、`IssueLoginToken` 抽取）；`sys_user_service.go` `UserLogin` 改两步分流返回 `*api.LoginResult`
  - 接口（`routers/user_router.go`）：`POST /api/user/login/mfa`（公开，`middleware/auth.go` PublicPaths）、`GET /api/user/mfa/status`、`POST /api/user/mfa/bind/{start,confirm}`、`POST /api/user/mfa/unbind`（常规鉴权）
  - 强制策略：环境变量 `MFA_REQUIRED`（默认 false 自愿绑定；true 时未绑定用户登录后 `bindRequired` 引导至 `#/personal?tab=mfa` 强制绑定）
  - 前端：`api/login/index.ts` `signInMfa`、`api/user/mfa.ts`；登录页第二步 `views/login/component/account.vue`（动态码/恢复码切换、防爆破 5 次作废）；个人中心「MFA 设置」页签 `views/personal/index.vue`（本地 qrcodejs2 渲染 otpauth 二维码、恢复码弹窗一次性展示+复制、解绑）
  - SSH 堡垒机二次验证已完成（2026-10-21，与 Web 两步体验一致）：共享校验逻辑抽到独立包 `ops-go/mfa/authcode.go`（打破 bastion↔services/system 循环导入；`mfa_service.go` 的恢复码/动态码校验已改为委托该包）。`bastion.go` 注册 `KeyboardInteractiveHandler`（gliderlabs/ssh v0.3.8 原生支持，OpenSSH 客户端自动优先）：同一轮认证里先问 `Ops-Go bastion password:`，密码通过后已绑定 MFA 的用户紧接着追问 `MFA code (or recovery code):`（提示文案用英文，避免部分终端中文乱码），全程口令不进日志；未绑定用户按 `MFA_REQUIRED` 强制策略决定。`password` 认证方式保留为脚本/非交互客户端兜底，已绑定用户需拼接「密码+6位动态码/恢复码」（按 17/16/6 位后缀切分，先整体密码再切分）。注意：gliderlabs/x-crypto 的 `Permissions` 每次认证尝试都会重建且无 SetExtension API，跨调用阶段状态不可行，二次验证必须在单个 handler 调用内完成
  - 口令全程不落任何日志：`AuthBastionPassword`/`VerifyCode` 的失败原因只是固定文案（「密码错误」「动态验证码错误或已过期」等），不含输入片段；keyboard-interactive 的应答经回调返回、不写 prompt 日志。登录日志侧仅留存 `pwd_length`/`pwd_flags` 特征（见第 2 节）
  - 单测 `mfa/authcode_test.go` + 端到端模拟（起独立 2225 堡垒实例，x/crypto 客户端跑 7 场景：kbd 正确码/错误码/错误密码/恢复码/恢复码重放、password 纯密码拒绝/拼接通过，全部 PASS；临时实例、工具与测试用户已清理）
  - 未做：真机扫码绑定验收需真实 admin 凭证，本地 `admin123` 与线上库不符，未覆盖该交互步骤
- [ ] 登录安全（异地登录检测、设备指纹）
- [ ] 操作审计增强（命令级审计、敏感操作二次确认）
- [ ] 漏洞扫描集成

### 17. 知识库 / 文档中心

- [ ] 运维知识库（故障处理手册、操作规范）
- [ ] 常见问题 FAQ
- [ ] 文档版本管理

### 18. 主机管理增强（批量导入已完成）

- [x] 批量主机导入（Excel/CSV 模板导入）
  - 后端：`ops-go/services/instance/import_service.go`
    - 模板生成：excelize 输出 xlsx，含「主机导入」数据表（冻结首行 + 表头样式）与「填写说明」表（逐列必填与取值说明）；接口以 base64 返回，前端还原为文件下载
    - 解析：按扩展名支持 `.xlsx`（excelize）与 `.csv`（stdlib，兼容 BOM），表头不匹配直接报错提示重新下载模板
    - 校验：`validateRow` 逐行校验（名称必填/≤32 字符/与库内及文件内不重复、IP 合法 IPv4 且文件内不重复、CPU/内存/磁盘数值、系统类型与状态归一化、分组与凭证名称必须已存在），内存按 GB 转 MB 入库；单文件上限 1000 行、5MB
    - 写入：`importRow` 每行一个事务（主机 + `ops_instance_group` 分组关联 + `ops_instance_keys` 凭证关联），失败行跳过并在结果中返回行号与原因
  - 控制器/路由：`controllers/instance/instance_import_controller.go`、`controllers/instance/api/instance_import_request.go`、`routers/instance_router.go`（`POST /api/instance/import/template`、`POST /api/instance/import`）
  - 权限种子：`services/instance/menu_seed.go` InitInstanceImportMenu —— 在主机管理菜单下补「批量导入主机 instance:import」「下载导入模板 instance:import:template」两个按钮权限并授予管理员角色，`main.go` 启动时调用
  - 前端：`ops-go-ui/src/views/instance/importDialog.vue`（模板下载 + 拖拽上传 + 结果概览与失败明细表）、`views/instance/index.vue` 工具栏「批量导入」按钮、`api/instance/index.ts` 两个新接口
  - 测试：`ops-go/services/instance/import_service_test.go`（模板自解析、CSV 行解析、表头/扩展名拒绝、默认值与 GB→MB 换算、分组凭证名称解析、10 类非法输入、文件内重名与重复 IP）
- [ ] 批量导出主机清单（Excel/CSV）——**2026-10-23 决定：不做**
- [x] 批量调整分组 / 批量绑定凭证（2026-12-22）
  - 后端已有接口：`/api/group/instance/ops`（`services/instance/group_service.go` 的 `GroupInstanceOps`，add/remove）与 `/api/instance/key/bind-instances`（`services/instance/keys_service.go` 的 `BindInstances`）；本次补齐前端入口。
  - 前端：`ops-go-ui/src/views/instance/index.vue` 主机列表工具栏新增「批量调整分组」「批量绑定凭证」按钮，复用多选 `selectedHostIds`，弹窗选分组/凭证后调用上述接口；`src/api/keys/index.ts` 新增 `batchBindInstances`（`/api/instance/key/bind-instances`），分组操作复用 `groupApi.groupInstanceOps`。
  - 验证：`npx vite build`、`npx vitest run`（5 spec / 14 用例）通过；未做真实环境联调（与部署一并待确认）。

---

## 建议实施路径

```
第一阶段（补齐核心）：监控告警 → 日志中心 → 通知渠道
第二阶段（扩展场景）：CMDB资产管理 → 数据库运维 → 工单系统
第三阶段（深度集成）：CI/CD发布 → 配置管理 → 云资源管理
第四阶段（体验优化）：报表分析 → 知识库 → API网关
```

> 当前项目最核心的缺口是 **监控告警** 和 **日志中心** —— 这是运维平台的基础设施，没有可观测性就无法形成闭环。建议优先从这两个方向入手。
>
> 进度更新（2026-10-20）：通知渠道扩展已完成（邮件/钉钉/企业微信/飞书，后端 `services/monitor/robot|mail/` + 前端渠道页按类型渲染，单测通过；机器人真机验证与邮件配置待生产接入）。第一阶段仅剩 **告警增强**（多条件组合、告警升级策略）一项监控侧缺口。（2026-12-01 补记：多条件组合告警已完成，升级策略仍决定暂不实施。）
>
> 数据库初始化：`ops-go/sql/ops-go.sql` 为从运行库导出的全量 DDL（40 张表，含 CREATE DATABASE，供全新环境一键执行；含 DROP TABLE，勿在已有数据环境执行）。表结构变更后用 `cd ops-go && go run ./cmd/sqldump > sql/ops-go.sql` 重新生成（工具在 `ops-go/cmd/sqldump/`）；但 cmd/sqldump 只认 MySQL DSN，线上已切 PG，所以 PG 侧用 `go run ./cmd/pgdump -pg "<PG DSN>" > sql/ops-go-pg.sql` 重生成，MySQL 快照的新表需手写补入。（2026-12-01 待办：`sql/ops-go-pg.sql` 尚未包含组合告警新增的 `ops_monitor_group_rule` 表与 `ops_monitor_alert_event.group_rule_id` 列，需连运行库重生成 PG 快照；全新环境靠应用启动 AutoMigrate 建表不受影响。**2026-12-22 核对已解决**：PG 快照已含 `ops_monitor_group_rule` 与 `group_rule_id`，并已同步工单 7 表与配置管理 10 表，当前 PG 68 表 / MySQL 58 表；`models/pgdialect.go` 的 `longtext` 映射已修复，2026-12-22 重启后线上 AutoMigrate 已建配置管理 10 表、PG 达 68 表，详见 `docs/pending-work.md`。）
>
> 运维配套（2026-10-22）：运行日志 `ops-go/logs/ops-go.log` 已改为按天切割，配置模板 `ops-go/deploy/logrotate-ops-go`（安装到 `/etc/logrotate.d/ops-go`，由 logrotate.timer 每天 00:00 触发）。因服务是 `nohup >> ops-go.log` 启动、进程持有同一 fd，必须使用 `copytruncate`；保留 30 份，历史文件为 `ops-go.log-YYYYMMDD`，次日自动 gzip。已于运行中的进程上强制验证一次：切割后新日志仍写入同一文件。

### 已完成：三项「已写完但没接线」的静默失效（2026-12-01）

> 2026-10-26 代码盘点时列为「下一轮候选」的前两项，加上高危指令菜单权限，已于 2026-12-01 全部实施。`go build ./...`、`go test ./...` 全绿；运行时效果待部署后连真实库验证。

1. [x] **任务编排/批量执行的菜单与权限接线** —— 原 `InitTaskMenu()`（`services/instance/task_template_service.go`）全仓零调用，且 SQL 快照无 `INSERT INTO sys_menu`，全新环境没有该菜单；即使调用，4 个页面菜单也只有 `Perms` 没有 `RequestUrl`，`policiesOfMenus`（`services/system/role_service.go:373`）会跳过，非超管 `/api/task*`、`/api/script*` 全部 403。修复：新建 `services/instance/task_menu_seed.go` 表驱动种子（1 目录 + 4 页面 + 22 按钮，逐接口填 `RequestUrl/RequestMethod`），`InitTaskMenu()` 改为逐条检查 + 存量菜单回填 + 去重授权；`main.go:38` 在 `SyncRolePolicies()` 之前调用。
2. [x] **`{{instance}}` 占位符展开（方案 A：按主机多查询合并）** —— 原 `services/monitor/alert_evaluator.go:117` 把 PromQL 原样发给 Prometheus，按提示写的规则永不触发，试算也误导性返回 0 序列。修复：新建 `services/monitor/placeholder.go`，从 `ops_monitor_target` 读取启用主机 IP 去重排序后展开为多条表达式；评估器合并样本，单台查询失败不误判该主机恢复；`RuleService.Test()` 同步展开；新增 `placeholder_test.go` 单测。
3. [x] **高危指令管理菜单权限** —— 原页面菜单 `sys_menu.id=160` 无 `request_url`、授权角色数为 0，`/api/dangerousCommand/*` 6 个接口中只有 `blockLog/list` 有策略。修复：新建 `services/instance/dangerous_command_menu_seed.go`，6 个接口全部补齐 `RequestUrl/RequestMethod`，存量菜单回填并去重授权管理员。
4. [x] **前置：Casbin matcher 升级 `keyMatch2`** —— `config/casbin_rbac.conf:14` 由 `r.obj == p.obj` 改为 `keyMatch2(r.obj, p.obj)`，否则 `/rm/:id` 策略运行时永远匹配不上 `/rm/5`。已核查全部策略路径无正则元字符，并新增 `models/casbin_handler_test.go:41` 回归测试。
5. [x] **多条件组合告警（2026-12-01）** —— 独立 `ops_monitor_group_rule` 表（AND/OR 按主机聚合子规则命中），`alert_evaluator.go` 抽出 `alertRuleView` + `queryRuleSamples` 复用原状态机、组合事件用独立指纹空间；新增 `GroupRuleService`、Controller/路由 `/api/monitor/group-rule/*`、前端 `views/monitor/groupRule/`（含试算），菜单种子 + 7 个单测齐全；`go build ./...`、`go test ./...`、`npm run build` 全绿。普通告警路径零改动。

### 下一轮候选（2026-12-01 更新）

1. ~~告警增强——多条件组合告警~~ —— 已于 2026-12-01 完成，见上方第 5 项；升级策略（escalation）已于 2026-10-23 决定暂不实施。

之后再从这些里选：资产自动发现（`services/cmdb/ipam_service.go:149-207` 的 Usage 是纯 CIDR 台账算术，无 ICMP/端口/ARP/SNMP 探测）、工单/审批（注意 `ops-go-ui/src/views/pages/workflow/index.vue` 是 vue-next-admin 自带的 jsPlumb 演示页，零 `/api` 调用，不是半成品引擎）、站内消息通知中心（无 `sys_message`/inbox）、数据库运维（两增量均已完成，见第 7 节；剩余可选增强：MongoDB 支持、备份异地存储、慢查询明细下钻）、报表/PDF 导出（`views/logs/query/index.vue:542-555` 的 CSV 是前端 Blob，go.mod 无 PDF 库）。

---

## 缺陷修复记录

### 配置管理验收返工修复（2026-12-22）

**背景**：配置管理代码完成但 QA 验收结论「需返工」；额度恢复后按 `docs/pending-work.md` 第 2 节修复 7 项后端 + 4 项前端问题。以下为修复明细；**2026-12-22 已完成部署**（后端重启建表、前端发布、接口冒烟通过），按用户决定跳过测试工程师复验，第 5 节四项已标 `[x]`（真实 SSH/Ansible 端到端仍待真人复验）。

**后端修复**：

- **【阻断】`models/pgdialect.go` 无宽度 `longtext`/`mediumtext` 映射**：`pgTypeOfTag` 原 `else` 分支对无宽度标签提前 `return`，使后面的 `case "longtext","mediumtext"` 永远不可达。改为先按 `base` 统一匹配整型别名/`datetime`/`timestamp`/`longtext`/`mediumtext`（带或不带宽度），PG 下映射为 `text`。新增 `models/pgdialect_test.go` 覆盖带/不带宽度两类及整型/时间别名（含线上触发字段 `ops_config_template_version.content`、`ops_ticket.content`）。
- **敏感值掩码下发/回滚输出**：`renderForHost` 现在返回 `secrets`；`executeOneHost` 在落库前对 `res.Output/Error/RollbackError` 调用 `maskHostResult`；回滚 `ExecuteRollbackTask` 经 `resolveTaskSecrets` 按任务快照重新解析变量集得到敏感值（不落库），同样掩码后再落库/返回。敏感值只来自变量集，`host.*` 与覆盖变量不敏感，故与主机无关。新增 `TestMaskHostResult`。
- **Ansible `output_truncated` 恒 0**：`execRunner` 的输出缓冲上限由 `AnsibleOutputLimit` 改为 `AnsibleOutputLimit+1`，真实进程超限时多留 1 字节，`RunAnsibleCommand` 通过 `len(output) > limit` 识别截断并标记。新增 `TestRunAnsibleCommandRealRunnerTruncated`（真实 `sh` 输出 300KB）。
- **`AnsibleRunDetail` 缺 `targetCount`**：`controllers/configmgmt/api/config_response.go` 增加 `TargetCount int`（`targetCount`）；`RunDetail` 赋值 `len(targetIds)`，与列表口径一致。
- **`BindingRow` 缺模板发布信息**：增加 `TemplateVersionNo`/`TemplateEnabled`；`binding_service.go` 新增 `loadTemplatePublishInfo`（分别查模板与版本表，PG/MySQL 通用），列表逐行回填「已发布版本号/启用状态」。
- **手工回滚复核授权**：`Rollback` 在创建回滚任务前调用 `recheckTaskPrereqs`，按当前操作人复核目标主机授权与凭证可用性，不通过则拒绝发起。
- **Ansible 取消竞态**：`executeRun` 的 `finish` 与 `failRun` 更新统一加 `status IN ('pending','running')` 条件，避免覆盖 `RunCancel` 已写入的 `cancelled`。

**前端修复**：

- `TemplateEditor.vue`/`PlaybookEditor.vue` 版本抽屉「查看」「对比」分别补 `config:template:version-detail`/`config:template:diff`、`config:ansible:version-detail`/`config:ansible:diff`（已核对 `menu_seed.go` 权限点一致）。
- `variable/index.vue` 的 `onVarSensitiveChange` 两个方向均重置 `hasValue=false`，消除「已设置，留空不修改」提示与留空即清空的实际行为不一致。
- `binding/index.vue` 模板列优先用行字段 `templateVersionNo`（>0 显示 `vN`，`templateEnabled==='0'` 追加「已停用」；否则「未发布版本」），编辑回填改走 `templateVersionOf(row)`；`views.d.ts` 补 `templateEnabled`，`AnsibleRunDetailType` 显式补 `targetCount`。

**验证**：`DB_AUTOINIT=off go build ./...`、`DB_AUTOINIT=off go test ./services/configmgmt/ ./controllers/configmgmt/... ./models/`、`go vet ./services/configmgmt/ ./models/` 通过；前端 `npx vite build`、`npx vitest run`（5 spec / 14 用例）通过。待测试工程师复验接口/菜单权限、配置渲染与下发、敏感值掩码、Ansible 截断与取消、回滚授权后再部署。

### 第三阶段欠账清理（2026-12-22）

**背景**：按 `docs/pending-work.md` 第 3 节顺序处理第三阶段欠账（①→②→③→⑤）；④（短信/告警升级）沿用此前「暂不实施」结论，⑥/⑦/⑧/⑨ 已完成。以下均为代码层完成、本地构建/单测通过，**未部署、未真实环境联调**。

- **① 审计表保留期清理**：新增 `services/logs/audit_log_cleanup.go`，统一清理 `sys_log`、`ops_command_block_log`、`ops_db_query_log`、`ops_monitor_alert_event`、`ops_monitor_notify_log`；`AUDIT_LOG_RETENTION_DAYS` 控制（默认 180 天，<=0 关闭），按主键分批 `Pluck` 后 `DELETE ... IN`（PG/MySQL 通用），`main.go` 启动。
- **② 会话录像命令级检索**：新增 `services/instance/cast_commands.go`（asciinema v2 `.cast` 事件解析 + 用户回显输入行还原：回车成行、退格删除、ANSI 转义剔除），`SessionRecordService.SearchCommands` 按用户/实例/时间过滤并检索关键词（上限 500 条）；接口 `GET /api/session-record/search-commands`；前端 `terminal/record.vue` 加「命令检索」弹窗；单测 `cast_commands_test.go` 2 项通过。
- **③ 批量调整分组 / 批量绑定凭证**：后端接口本已存在（`/api/group/instance/ops`、`/api/instance/key/bind-instances`）；前端 `instance/index.vue` 主机列表加两个批量按钮与弹窗，`keys/index.ts` 新增 `batchBindInstances`；第 18 节该项标 `[x]`。
- **⑤ 监控采集 Windows 边界**：`services/monitor/datasource/assets/collect.sh` 增 `MINGW*|MSYS*|CYGWIN*` 分支，通过 `powershell.exe` 采集 CPU/内存/运行时长/进程数/监听端口/磁盘并输出同构 JSON；`bash -n` 语法检查通过。

**验证**：`DB_AUTOINIT=off go build ./...`、`DB_AUTOINIT=off go test ./services/instance/ ./services/configmgmt/ ./models/`、前端 `npx vite build`、`npx vitest run`（5 spec / 14 用例）通过。

### 工单/审批流程模块交付与 QA 修复（2026-12-21）

**交付**：第 8 节工单系统已按 `ops-go/docs/ticket-workflow-design.md` v1.1 实现并交付（后端 7 表、`services/ticket/`、`controllers/ticket/`、32 个静态 POST、33 条菜单种子；前端 6 个页面与共享组件），QA 复验结论「可交付」；实现范围、验证与局限见第 8 节。

**QA 修复要点**：

- **流程编辑停用校验**：`services/ticket/flow_service.go` 的 `Edit` 在流程改为停用（`enabled='0'`）时复用 `Toggle` 的停用校验（`ensureFlowCanDisable`），被启用中的工单类型引用时拒绝；编辑时事务内硬删旧节点（物理删除）再插新节点，避免模板节点保留历史 ID。
- **列表快照字段**：`controllers/ticket/api/ticket_response.go` 的 `TicketRow` 返回 `needExecute`、`allowSelfApprove`、`slaHours`，取自工单表快照而非类型当前配置；`TicketDetailResponse` 内嵌 `TicketRow`，详情与列表字段一致。
- **完成权限**：完成动作权限点为 `ticket:complete`（`services/ticket/menu_seed.go` 完成按钮与 `state.go` 的 `PermTicketComplete`），开始执行仍为 `ticket:execute`；`actions.canComplete` / `canStartExecute` 分别校验对应权限点，接口层由 Casbin 拦截。
- **复合索引**：`idx_record_ticket`、`idx_comment_ticket` 统一为 `(ticket_id, created_at)` 复合索引；`services/ticket/type_service.go` 的 `ensureTicketIndexes()`（启动时由 `InitTicketBaseData()` 调用）检测到旧单列索引后幂等删除并重建复合索引，兼容 MySQL/PostgreSQL。
- **趋势窗口与 SLA 上限**：`stats/trend` 新建趋势按 `created_at`、完成趋势按 `completed_at` 过滤/分组；时间窗上限 366 天，按 Unix 秒整数比较避免差值溢出；类型 SLA 上限 8760 小时（`services/ticket/state.go` 的 `MaxSlaHours`）。
- **类型编码不可改**：`services/ticket/type_service.go` 对所有已有类型（内置与自定义）拒绝修改 `code`，返回「类型编码创建后不可修改」。
- **工单正文列类型**：`ops_ticket.content` 为 MySQL `longtext` / PostgreSQL `text`（`models/ops_ticket.go` 的 `type:longtext` 经 `models/pgdialect.go` 映射），服务层保留 20000 字符上限校验。
- **权限点来源与角色范围**：`services/system/sys_user_service.go` 的 `GetUserPerms` 由仅返回 F 按钮改为返回 C 页面 + F 按钮权限点（M 目录不返回），供工单 `Actor.IsTicketAdmin` 判定 `ticket:all:list`，语义由 `services/system/sys_user_perms_test.go` 覆盖；工单 `LoadActor` 的角色匹配仅取启用角色（`sys_role.status='1'`）。

**验证与局限**：测试证据为 `services/ticket/*_test.go`（18 用例）与 `services/system/sys_user_perms_test.go`，QA 复验结论「可交付」；线上工单表为空，未做端到端写入流程验证；索引迁移在下次重启服务时自动执行；与主机授权/任务执行/SQL/证书部署的自动执行联动未接入，仅预留扩展点；流程审批人配置依赖 `/api/user/page`、`/api/role/list` 接口权限。

### 幽灵会话清理与 JWT 滑动续期（2026-12-04）

**幽灵会话统计纠正**（浏览器直接点 X 关闭标签页，会话卡在「进行中」）：三层防御。

- 前端：`views/sshworkbench/index.vue` 与 `views/terminal/index.vue` 在 `success` 消息里保存后端下发的 `sessionId`，`beforeunload`/`pagehide` 用 `fetch keepalive` 调 `POST /api/session-record/close-on-unload`（`controllers/instance/session_record_controller.go`），把关闭通知可靠发出；新增 `/api/session-record/close-on-unload` 路由。
- 后端心跳：`controllers/instance/websocket_controller.go` 加 30s ping/pong，pong 时 `touchSession` 刷新 `updated_at`（`WebSocketMessage` 新增 `sessionId` 字段）；连续 3 个周期无 pong 则读超时触发 `handleClose`。用 `updated_at` 而非 `start_time` 判定，避免误杀长期挂机但连接健康的会话。
- 巡检兜底：`services/instance/ghost_session_reaper.go`，`main.go` 启动，默认 30 分钟阈值（`GHOST_SESSION_TIMEOUT_MINUTES`）、1 分钟间隔（`GHOST_SESSION_REAPER_INTERVAL_MINUTES`），启动时先巡检一次；条件更新 `WHERE status=1` 防与正常关闭竞态，记为「异常中断」。
- 统计口径：`session_record_service.go` 的 `ListActiveSessions`/`GetStatistics` 加 24h 时间窗（`updated_at >= now-24h`），幽灵会话不再污染进行中数量；`GetStatistics` 顺带修复忽略 `userId` 过滤的问题。
- 另一处根因：`closeSession` 原先仅在 `Recorder != nil` 时更新 DB 状态，录制器创建失败时会话永久卡在进行中 —— 已改为无论如何都更新状态。
- 单测 `ghost_session_reaper_test.go`（sqlite 内存库）：只清理过期会话、保留健康会话、不改动已结束会话。

**JWT 滑动续期**（此前 token 固定 1 小时，活跃用户也被强制登出）：

- `middleware/auth.go` 新增 `TokenTTL=1h`（滑动窗口）、`TokenMaxLifetime=8h`（绝对上限）、`RefreshedTokenHeader="X-Refreshed-Token"`；`AuthMiddleware` 校验通过后调用 `MaybeRenewToken`。
- 续期逻辑：距首次签发超过 8h 返回 401 强制重登；剩余有效期不足 `TokenTTL/2`（30 分钟）时重签 JWT 并通过响应头下发，同时条件更新 `sys_user_token.expire_at`（`WHERE token=? AND expire_at=?` 乐观锁，防并发重复续期）。
- 关键约束：`GenerateRenewedJWT` **保留原随机 token 串与 `IssuedAt`**——保留 token 串避免触发 `IssueLoginToken` 的单用户单 token 覆盖逻辑导致多标签页互踢；保留 `IssuedAt` 保证 8 小时绝对上限不会被滑动绕过。JWT 与 DB 双重过期同步续。
- `services/system/mfa_service.go` 的 `IssueLoginToken` 硬编码 1 小时改用 `middleware.TokenTTL`；`middleware/cors.go` 的 `ExposeHeaders` 暴露续期响应头。
- 前端 `ops-go-ui/src/utils/request.ts` 响应拦截器读取 `x-refreshed-token`，存在则 `Session.set('token', ...)` 写回 cookie，用户无感。
- 单测 `middleware/token_renew_test.go`（sqlite 内存库）：剩余充足不续、剩余不足续期且 `IssuedAt`/token 串不变且 DB 延长、超 8h 拒绝、并发 5 次仅 1 次生效。

已按标准流程提交推送（后端 `9dc0c5a`、前端 `a5e7614`，develop + master 均已推 origin），`go build ./...`、`go test ./...`、`npm run build:dev` 全绿。运行时效果（真实浏览器的卸载通知、跨 30 分钟续期）待部署后验证。

### 用户管理「关联角色」列空白（2026-10-23）

根因是 PostgreSQL 的标识符大小写折叠：`services/system/sys_user_service.go` 的 `GetUserRole()` 用 MySQL 风格写法 `Select("sys_user.id AS userId, sys_role.name AS roleName, ...")`，而扫描目标 `models.SysUserRoleResult` 的标签是 `gorm:"column:userId"`。PG 会把未加引号的别名折叠成小写，驱动返回的列名是 `userid`/`rolename`，GORM 匹配不到字段，于是 17 行结果全部扫成零值，`user.ID == role.UserId` 永不成立，`RoleNames` 恒为空。MySQL 保留别名大小写，所以这个坑在 2026-10-21 切库后才暴露。

修复：别名与 `column:` 标签统一为 snake_case（`AS user_id` + `column:user_id`），两种方言都成立。顺带修正 `ops-go-ui/src/types/views.d.ts` 的 `RowUserType`（`roleName` → `roleNames`，表格列绑定的实际字段）。同一条链路也修好了个人中心 `userInfos.roleNames`（`GetUserInfo` 复用同一函数）。

可移植性约束补充：**GORM `Select` 里的列别名必须用 snake_case，并与目标结构体的 `column:` 标签一致**；`gorm` 标签是原样匹配的，加双引号保留 camelCase 别名在 PG 下能查出正确列名，但依然匹配不上小写化的标签，实测同样全零值。同类写法已全仓扫描（`AS [a-z]+[A-Z]`、`column:[a-z]+[A-Z]`），无其它残留。

回归测试 `ops-go/services/system/sys_user_role_query_test.go`：自建连接（不走 `models.InitDB`，避免测试触发 AutoMigrate）断言每行字段非零，并调用 `UserService.Page` 确认返回的 `roleNames` 非空；实测 10 行用户中 7 行带角色。反向验证过：改回 camelCase 别名该测试会失败。

### 堡垒机高危指令拦截不生效（2026-10-23）

根因：`services/instance/dangerous_command_service.go` 的规则是内存缓存 `dangerousCommandRules`，只有 `InitDangerousCommands()` 会在启动时填充，而**该函数全仓无任何调用点**（`main.go` 初始化了监控/日志/CMDB 等各项种子，唯独漏了它）。进程一重启缓存就是 nil，`CheckCommand()` 遍历空切片直接放行 —— 库里规则配得再对也没用。证据：`高危指令规则加载完成` 这行日志在 10-14 至今的全部日志（含 gzip 归档）中出现 0 次，而 `ops_dangerous_command` 表里有 15 条 `is_enabled=1 AND del_flag='0'` 的规则。

修复：`main.go` 在 `go bastion.Init()` 之前调用 `instanceService.InitDangerousCommands()`（顺带补上了同样没人调用的 `InitDangerousCommandMenu`）。重启后日志确认「高危指令规则加载完成，共 15 条」出现在「Bastion SSH server listening」之前。同时在 `bastion.go` 的拦截分支加了一行 `log.Printf`，此前命中规则只发红字不留日志，无法区分「没匹配上」和「匹配上没拦」。

两处校验入口 `bastion/bastion.go:906`（SSH :2222）与 `controllers/instance/websocket_controller.go:515`（Web 终端）共用同一缓存，一并生效。`ops` 用户 id=74（非 `AdminUserId=1`、非 `admin`），不属于管理员放行范围，排除了这个怀疑方向。

新增单测 `ops-go/services/instance/dangerous_command_service_test.go`（不依赖数据库，直接替换缓存）：钉住精确/前缀/正则三种匹配的实际语义、管理员放行、以及「空缓存全放行」这一故障表现。

#### 补齐的四个缺口（2026-10-23 同日续做）

**1. 前缀规则覆盖不到变体 → 命令归一化。** 新增 `ops-go/services/instance/command_normalize.go`，`NormalizeCommand(raw) []string` 返回一组「命中形态」，第一个元素永远是修剪后的原始串（所以精确匹配语义不被削弱）。做法：按引号感知的分词（`tokenizeTop` 记录每个 token 是否被引号包裹）→ 以 `; | & ( ) { }` 换行和 `$(` 切段 → 取每个命令位及其所有后缀 → 绝对路径替换成 basename（`/bin/rm -rf …` 也能命中 `rm`）→ 剥掉 `sudo`/`env`/`nohup`/`timeout`/`xargs`/`sh -c` 等包装命令（`wrapperValueFlags` 会连带吃掉其取值参数）→ 短选项合并出变体（`-r -f` → `-rf`）→ 跳过 `NAME=value` 赋值 → 对 `sh -c "<脚本>"` 的脚本体递归（深度上限 3，候选数上限 512）。校验入口 `CheckCommandDetailed` 改成「规则 × 候选形态」双重遍历。实测新拦得住：`rm  -rf`、`rm -r -f`、`sudo rm -rf`、`sudo -u www-data rm -rf /`、`/bin/rm -rf`、`echo x; rm -rf`、`cat a | rm -rf`、`bash -c "rm -rf /tmp/a"`、`FOO=bar rm -rf`；同时保留引号语义避免误伤：`grep "rm -rf" access.log`、`git commit -m 'fix rm -rf bug'` 仍放行（引号内不是命令位）。用户原来那条 `match_type=2` 的前缀规则不必再手改成正则。

**2. 含 `\x1b` 的输入整块透传绕过拦截 → 统一行状态机。** 新增 `ops-go/services/instance/command_guard.go`，把原先在 `bastion.go` 和 `websocket_controller.go` 各写一份、且已经漂移的两个字符级状态机抽成共享的 `LineGuard`：`Feed(data)` 返回「要转发给远端的字节」和「命中的规则列表」。遇到 ESC 序列时不再整块透传，而是用 `escapeSeqLen` 识别 CSI / OSC / DCS / SS3 / 字符集指定 / 括号粘贴的边界，**只跳过序列本身、序列之间的正文照常入缓冲并校验**（粘贴 `ESC[200~rm -rf /ESC[201~` 会被拦）；`\r`/`\n` 触发出行校验，命中就发 `0x03` 不发 `\r`；`\b`/`0x7f` 退格，`0x03`/`0x04`/`0x15` 清行，`\t` 透传；缓冲上限 `maxGuardBuffer = 4096`。两个调用点各自只剩「读 → 录制 → `Feed` → 命中回红字 → 写 `toRemote`/`stdinPipe`」，`bastion.go` 里那段 ~100 行的重复 switch 已删除。（方向键当时仍原样透传，正是这条留下了下面第 5 项的绕过，已封堵。）

**4. 拦截不落审计表 → 新增 `ops_command_block_log`。** `ops-go/models/ops_command_block_log.go`（只追加、无 `Base`/`del_flag`：session_id、channel（1=堡垒机 2=Web 终端）、user_id/user_name、instance_id/name/ip、key_user、被拦 command、命中 normalized、rule_id/rule_name、created_at），已在 `models/setup.go` 注册，AutoMigrate 建表实测 13 列。写入走旁路异步：`startBlockLogWriter()` 一个 goroutine + 容量 256 的 buffered channel，`RecordCommandBlock` 非阻塞投递、队列满时只打警告日志丢弃，**绝不阻塞会话热路径**。查询侧按分层补齐：`BlockLogList`（service）→ `BlockLogListHandler` + `api/command_block_log_request.go`（controller，支持按用户/规则名/主机/session 过滤 + 分页）→ `POST /api/dangerousCommand/blockLog/list`（router）→ `api/dangerousCommand/index.ts` 的 `getBlockLogList`。菜单 `InitDangerousBlockLogMenu()` 写入 F 型按钮权限（perms `system:dangerousCommand:blockLog`、request_url `/api/dangerousCommand/blockLog/list`、method POST）并授予管理员角色。前端 `views/dangerousCommand/index.vue` 卡片内容改成 `el-tabs`：「拦截规则」为原表格，「拦截记录」为新增页签（搜索区 + 时间/用户/渠道 tag/主机/远端账号/被拦命令/命中形态/命中规则 + 分页，切页签时才首次拉数据）。已构建并发到 `/var/www/ops/web`（`assets/js/index-f2796c91.js` 含 `blockLog/list`，站点 200）。

单测（`ops-go/services/instance/dangerous_command_service_test.go`，除审计落库外均不依赖数据库）：上述前缀变体与引号误伤、`LineGuard` 粘贴含 ESC 序列必须被拦 + 退格/Ctrl+U/Ctrl+W/Ctrl+Y、`escapeSeqLen` 边界表、`truncate` 的 UTF-8 安全回退，以及 `TestRecordCommandBlockPersists` 用唯一 session_id 标签真实走一遍异步写入再 `t.Cleanup` 删除。`go test ./services/instance/ ./services/system/ ./models/` 全绿。

**3. 非交互 `ssh ops@host:2222 "命令"`（仍未改，结论维持）。** 该路径只处理 `date`/`whoami`/未知命令，本来就不代理到远端、也碰不到任何主机，因此不构成绕过风险；改成"能执行任意命令"之前无需校验。

#### 5. 方向键召回绕过（用户实测报告）与同类「远端偷偷改行」的封堵（2026-10-23 第二次）

复现路径：`rm` 回车（单条不违规）→ 上箭头把 `rm` 召回成当前行 → 补 ` -rf /data` 回车。旧实现里 `\x1b[A` 原样转发、且不进缓冲，召回的文本由远端 readline 补上并回显（字节走输出方向，堡垒机一个都收不到），于是回车时校验的只有 ` -rf /data`，远端执行的是 `rm -rf /data`。

`LineGuard` 由此确立并贯彻一条不变量：**远端那一行永远等于 `g.buf`**。凡会让远端改动当前行而堡垒机看不见结果的输入，只能接管、吞掉、或转发后立即重打整行对齐：

- **历史召回接管**：上下箭头、`Ctrl-P`/`Ctrl-N`、F1/F2、`ESC O A/B` 不再转发。`LineGuard` 自己维护会话内历史（上限 100 条 / 单条 512 字节，被拦下的行不入历史），召回时先发 `Ctrl-A`+`Ctrl-K` 清掉当前行、再把召回内容当普通字节打给远端，于是那一行与缓冲再次相等；远端自己的 `~/.bash_history` 再也够不着。`Ctrl-R` 反向搜索无法接管成等价行为，直接吞掉。
- **PS2 续行攒批**：行尾落单反斜杠、未闭合的引号/反引号/括号、悬空的 `|`/`&&`/`>`、以 `then`/`do`/`in` 等块关键字结尾（`unfinishedCommand`）都说明远端还没执行、真正跑的是拼接后的整条命令，因此这些行照常转发回车并把片段攒进 `g.pending`（空格拼接，归一化会从每个命令位展开候选），等整条写完才校验，命中就 `Ctrl+C` 丢掉整段；`Ctrl+C` 同时作废续行状态，攒超过 8KB 转 fail-closed。
- **Alt/Meta 与未建模控制键吞掉**：`ESC`+可打印字符（M-p/M-n 历史搜索、M-d 按词删除、M-* glob 展开、M-u 大小写、M-b/M-f 按词移动、M-0 数字参数、M-(/M-) 宏）一律不转发；`Ctrl-O`（不经过回车直接执行当前行）、`Ctrl-T` 转置、`Ctrl-V` 转义插入、`Ctrl-]` 字符搜索、`Ctrl-_`/`Ctrl-?` 撤销同样吞掉；`Ctrl-X` 是前缀键，连同后一个字节一起吃掉（`^X^E` 会调出 `$EDITOR` 执行整条命令）。`Ctrl-Z`/`Ctrl-Q`/`Ctrl-S` 由远端 tty 驱动处理、不改行内容，照常转发。
- **未建模但确实会改行的序列**：`ESC[1;5D` 这类带修饰键的光标移动、F5 等函数键 → 转发后立即 `retype()` 重打整行，把远端那一行强行拉回与缓冲相等。
- **按键被 TCP 包边界切开**：`escapeSeqLen` 现在返回 `(长度, 是否收完)`，没收完的尾部存进 `g.esccarry` 等下一段拼完。旧实现把 `ESC [` 当两个普通字符入缓冲、`A` 落在下一个包里当字面量，远端收到的却是完整上箭头，屏幕与缓冲从此错位。
- **终端把回车重映射成组合键**：`ESC[13u`/`ESC[13;5u`/`ESC[27;5;13~` 这类 CSI-u / 带修饰 Fn 编码，keysym 是 10/13 就按回车处理（`seqSubmit`），否则远端已执行而堡垒机没收到任何回车。
- **超长行 fail-closed**：超过 `maxGuardBuffer` 的字节进不了缓冲，`g.overflow` 置位后回车一律拦掉（拦截原因「命令行超限」），不再拿一条被截断的、看不出问题的命令去比对规则。
- **管理员透传**：`isAdmin` 时 `Feed` 原样返回、不接管任何按键。管理员本来就不受高危规则约束，而 vim/top/less 这类全屏程序依赖方向键与 Meta 键的原始行为，接管只会破坏编辑。
- **归一化补洞（同一类绕过，与输入无关）**：shell 保留字 `then/do/in/else/elif/fi/done/esac/while/for/if/case/select/!` 后面仍然是命令位置，`walk` 过去在这里直接 `return`，导致 `if [ -f x ]; then rm -rf /`、`for f in a; do rm -rf /; done`、`! rm -rf /` 全部漏拦；另外 `joinToks` 拼接带前导空格的引号 token 会产出 `rm  -rf /data`（两个空格）匹配不上前缀规则，`add()` 现在统一 `collapseSpaces`。
- 顺带修正：`Ctrl-Y` 的字节是 `0x19`（此前误写成 `0x18`，导致 yank 失效且把 `Ctrl-X` 当成 yank 处理）。

验证：`go test ./services/instance/` 全绿（单元测试覆盖上述每一类，`-run 'TestLineGuard|TestEscapeSeqLen'`）；新增真机集成测试 `ops-go/services/instance/command_guard_pty_test.go` 用 util-linux 的 `script` 起一个**真实 readline 的 `bash -i`**（临时 HOME + 隔离 HISTFILE，无 `script` 则 skip），先在远端历史里 `history -s 'rm -rf <victim>'` 埋雷，再跑召回补参数、续行拼接、`M-p`/`^X^E`/`Ctrl-O`，以「victim 目录是否还在」断言高危命令真的没被执行；同时验证普通编辑没被搞坏（左移后插入得到 `abcdeXf`、退格得到 `typos`、中文参数原样回显）。服务已用 `./restart.sh` 重建并 `systemctl restart`（二进制 14:06，`systemctl is-active` = active）。

**其余仍开着的限制**：

- Tab 补全插入的文本、嵌套程序（`bash` 子 shell、`mysql`/`redis-cli` 等客户端、`sh <<EOF` 交给子 shell 的脚本体）里的输入、以及 `eval`/变量间接展开出的命令，都不是行编辑镜像能覆盖的范围。
- 非管理员在远端全屏程序（vim/top/less）里的方向键会被历史召回接管——这是「不放过任何看不见改行」的代价；需要这类交互时用管理员账号。
- ~~已有的「高危指令管理」页面菜单 `sys_menu.id=160` 没有 `request_url`、且 `sys_role_menu` 里授权角色数为 0，非超管角色走 Casbin 时打不开 `/api/dangerousCommand/*`（超管 `AdminUserId=1` 跳过 Casbin 所以看得见）。~~ **2026-12-01 已修复**：菜单种子补齐 6 个接口的 `RequestUrl/RequestMethod` 并回填存量记录，管理员授权后由 `SyncRolePolicies()` 自动生成策略；Casbin matcher 同步升级为 `keyMatch2` 以支持 `/rm/:id` 路径参数。
- 两个前端修复（关联角色列、拦截记录页签）都只做了接口与产物验证，**未在浏览器里目视确认**——没有可用的登录凭证。
- DDL 快照已同步新增表（2026-10-23）：`sql/ops-go-pg.sql` 由 `go run ./cmd/pgdump` 从线上 PG 库重导出，diff 确认除 `ops_command_block_log`（39→40 张表）外零变化；`sql/ops-go.sql` 因 `cmd/sqldump` 只认 MySQL DSN（线上已切 PG）无法重导出，该表按模型标签手写补入并在文件头注明，下次连到 MySQL 运行库重导出时会自动覆盖。

### 堡垒机登录口令在屏幕上回显（2026-10-23）

根因：`bastion/bastion.go` 的 `keyboardAuth()` 第一问（系统密码）调用 challenge 时把 echo 标志传成了 `true`：

```go
challenge("", "Ops-Go bastion password:", []string{"Password: "}, []bool{true})
```

SSH 协议里 keyboard-interactive 的 echo 是**服务端逐 prompt 下发**的，客户端照此决定是否显示输入（OpenSSH 据此置 `RP_ECHO`，PuTTY 同理）。传 true 等于服务端主动要求「把用户敲的口令显示到屏幕上」，密码输成明文；第二问动态码传的是 `false`，所以只有口令这一问有问题。`ssh -o PreferredAuthentications=password` 走 `passwordAuth()` 不受影响（password 方式协议上就没有回显选项），这也解释了为什么只有交互式登录看得见。

修复：口令那一问改为 `[]bool{false}`（`bastion.go:1065` 附近，附注释说明该标志的语义）。

顺带修掉同一函数里的口令明文入库：`passwordAuth()` 失败分支原来是 `log.Printf("堡垒机认证失败 - IP: %s, 用户: %s, 口令: %s, 原因: %s", ..., pass, reason)`，把用户提交的整串口令（MFA 用户还是「密码+动态码」）原样写进 `logs/ops-go.log`，而日志按天切割并保留 30 天。现改为不落口令，只落 IP/用户/原因。注：`keyboardAuth()` 的失败分支本来就没落口令，两条路径不一致，看起来是后写的 MFA 代码遵循了新约定、老分支漏改。

验证（三条独立证据）：

1. 协议层 A/B：写一次性探针用 `golang.org/x/crypto/ssh` 的 KeyboardInteractive 回调读服务端下发的 echos，重启前 `question="Password: " echo=true`，重启后 `echo=false`。探针在回调里直接返回错误中止，不做口令比对，因此不触发失败计数与 IP 封禁（`maxLoginFails=10`）。
2. 真客户端：`script` 分配 pty 后驱动 OpenSSH 客户端输入哨兵串，修复后捕获文件里哨兵串只出现 1 次（来自 script 记录的输入流），与「客户端永不回显」的 password 方式对照组完全一致；若仍在回显应出现 2 次。
3. 日志：两次探测失败后新增行是 `堡垒机认证失败 - IP: 127.0.0.1, 用户: ops, 原因: 密码错误`，重启之后再无 `口令:` 字段（`awk` 统计为 0 条）。

回归测试 `ops-go/bastion/auth_echo_test.go`：连 `127.0.0.1:${SSH_PORT:-2222}`，断言收到的每个 prompt 的 echo 都为 false，端口不可达或用户不存在（拿不到 prompt）时跳过；测试不加载 `.env`（go test 的工作目录是 `bastion/`），所以不会连库、不会触发 AutoMigrate。用户名可用 `BASTION_PROBE_USER` 覆盖，默认 `ops`。`go test ./bastion/ ./services/instance/ ./services/system/ ./models/` 全绿。

**遗留（需你决定）**：历史日志里已有 7 条明文口令泄露（`logs/ops-go.log` 3 条 + `logs/ops-go.log-20261023` 4 条，均为外部 IP 爆破 `admin`/`ops` 的尝试串，源 IP 含 110.250.38.57、220.249.114.148、211.72.69.137）。这些是审计文件，我没有擅自改写；要清理可以 `sed -i -E 's/, 口令: .*, 原因:/, 原因:/'`（口令串本身可能含逗号，所以用「口令: … 原因:」整段锚定；建议先 `cp -p` 留副本）。另外若管理员本人曾在那台机器上敲错过自己的真实密码，那条也会留在里面 —— 有这种疑虑就顺手改掉 `admin` 的登录口令。堡垒机本身已有非中国 IP 接入拒绝 + 连续失败 10 次封禁 30 分钟，爆破打不进（但会持续往日志里塞尝试串）。

### 日志页「行为分析」底部内容被裁且没有滚动条（2026-10-26）

现象：操作审计 → 行为分析 页签拉不到底部，「慢接口 Top」整块看不到，页面也不出现纵向滚动条。

根因是 flex 的自动最小尺寸：主题 `theme/app.scss` 里 `.layout-padding-view`（编译后 `.layout-container .layout-padding-view`）是定高的弹性列容器，页面内容 `el-card` 是它的 flex 子项。子项默认 `min-height: auto` 本应挡住收缩，**但 `min-height:auto` 只在 `overflow: visible` 时生效**，而 `.el-card` 自带 `overflow: hidden`，于是最小尺寸退化为 0 → 卡片被 `flex-shrink` 压缩到刚好等于容器高度 → 容器没有任何溢出，`overflow-y: auto`（页面 scoped 里那条）自然不会出滚动条 → 超出的部分由卡片自己的 `overflow: hidden` 裁掉。所以「滚动条消失」和「内容被裁」是同一个原因的两面。

同族问题此前已在 `views/logs/query/index.vue`、`views/logs/alert/index.vue` 用 `.logs-query > * { flex-shrink: 0 }` 修过（注释里写的「el-card 自带 overflow:hidden 会让 min-height:auto 失效」就是这件事），但 `views/logs/audit/index.vue` 与 `views/logs/login/index.vue` 漏了。

修复：两个页面各自加同名类（`.logs-audit`、`.logs-login`），规则为

```scss
.logs-audit {
    > * {
        flex-shrink: 0;
        min-height: max-content;
    }
}
```

只写 `flex-shrink: 0` 不够——用 Playwright + Element Plus 真实样式做的隔离复现（定高 400px 弹性列容器 + `el-card`，内容需要 894px）实测：不加规则卡片被压到 400 且容器不可滚（复现用户现象）；只加 `flex-shrink: 0` 卡片仍只有 797、底部继续被裁；再加 `min-height: max-content` 才是 894、容器可滚、滚到底后底部块完整可见。

说明：构建产物里主题规则在 `assets/css/index-69e21e4b.css`、各路由页的 scoped 规则在各自独立的 chunk（本次审计页在 `index-e9994360.css`、登录页在 `index-3e03067e.css`），路由 chunk 是运行时才注入 `<link>`，因此同权重的 `.layout-container .layout-padding-view{overflow:hidden}` 与 `.layout-padding-view[data-v]{overflow-y:auto}` 由后者胜出——已在整链复现里实测计算值为 `overflow: hidden auto`。这条修复路径成立的前提（外层确为滚动容器）由此确认。真实浏览器验收未做（需要登录凭证），已确认的是产物里 `.logs-audit>*[data-v-…]`、`.logs-login>*[data-v-…]` 两条规则都已编译进去。

---

## 运维配套：systemd 托管 ops-go 服务（2026-10-23）

目标：更新服务从「手工 `nohup` 起进程」改为 `sudo systemctl restart ops-go`。

新增文件：

- `ops-go/deploy/ops-go.service` — 单元模板。`Type=simple`、`User/Group=ubuntu`、`WorkingDirectory=/home/ubuntu/workspace/ops-go`（应用用 godotenv 从当前目录读 `.env`，堡垒机主机密钥也是相对路径 `cmd/bastion/hostkey.pem`，不设必失败）、`Restart=always` + `RestartSec=3`、`[Unit]` 里 `StartLimitIntervalSec=300`/`StartLimitBurst=5`（这两个键属于 `[Unit]`，写在 `[Service]` 会被忽略）、`After/Wants=network-online.target`（DB 与 Redis 都在远端）、`LimitNOFILE=65535`、`NoNewPrivileges=true`、`TimeoutStopSec=30`（给在跑的堡垒机会话收尾）。
- `ops-go/deploy/install-systemd.sh` — 安装/更新：构建 → `sudo cp` 单元 → `daemon-reload` → 停掉历史 nohup 实例（只认工作目录在本项目、且 cgroup 不是 `$SERVICE.service` 的进程，避免误杀同名二进制，也不和 systemd 抢同一个进程）→ `systemctl restart` → 轮询端口判活 → `systemctl enable`。`--no-enable` 跳过自启，`--status` 只看不改。

日志去向保持 `ops-go/logs/ops-go.log`：`StandardOutput/StandardError=append:<该路径>`（systemd 240+ 支持，本机 255）。不改日志中心的采集路径、不改 logrotate、也不要求日常 grep 换命令。副作用：`journalctl -u ops-go` 只剩 systemd 自身的启停事件，应用日志不进 journal。

`ops-go/restart.sh` 改为自动委派：检测到 `/etc/systemd/system/ops-go.service` 存在就走 `sudo systemctl stop/start`（仍是「构建 + 重启」语义，需要免密 sudo），否则保持原 nohup 行为。

与 logrotate 的兼容：`deploy/logrotate-ops-go` 的注释更新（原文说「服务由 restart.sh 以 nohup 启动」），并补了 dateext 同日二次强制切割会报 `destination ... already exists, skipping rotation` 的说明。`copytruncate` 继续有效——`append:` 与 `nohup >>` 都是 O_APPEND，原地截断后写入位置自动回到新文件尾，实测（`/tmp` 里 `exec 3>>f` + `: > f`）无 NUL 空洞。

验证：

1. `systemd-analyze verify deploy/ops-go.service` 零告警（唯一输出是这台机器上别的单元 `tat_agent.service` 的 `/var/run` 遗留路径提示）。
2. 首次接管：旧 nohup 实例被脚本停掉，`systemctl status` 显示 `active (running)`、`enabled`，cgroup 里只有一个 `ops-go` 进程（`ppid=1`），:8080 与 :2222 都在它名下。
3. `sudo systemctl restart ops-go` 后 API `POST /api/dangerousCommand/blockLog/list` 返回 401（服务正常、鉴权生效）、前端 :1080 返回 200、堡垒机口令回显回归测试 `go test ./bastion/` 通过。
4. `./restart.sh` 输出 `走 systemd：停止/启动 ops-go.service`，11:02:27 停止 → 11:02:36 端口就绪。

坑（都已在脚本里处理）：`Type=simple` 下 `systemctl restart` 在 fork/exec 后就返回（实测 23ms），而应用要 6~8 秒（AutoMigrate + 各服务初始化）才 bind :8080，所以 `is-active` 不能当就绪信号，脚本一律轮询端口；`.env` 里没有 `SSH_PORT` 这一行时 `grep` 退出 1，配合 `set -euo pipefail` 会让脚本在赋值那一行静默死掉（首次安装时就踩到，已改成 `read_env()` 内 `|| true` 兜底，`restart.sh` 的同类读取也补了兜底）。

回滚：`sudo systemctl disable --now ops-go && sudo rm /etc/systemd/system/ops-go.service && sudo systemctl daemon-reload`，之后 `./restart.sh` 自动退回 nohup 路径。
