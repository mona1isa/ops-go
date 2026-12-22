# Ops-Go 运维管理系统

## 项目简介

Ops-Go 是一个基于 Go 语言（Gin + GORM）开发的企业级运维管理系统，提供主机管理、SSH 堡垒机、Web Terminal、会话录像与审计（含命令级检索）、批量任务执行、监控告警（含多条件组合告警）、日志中心、CMDB 资产管理（含自动发现）、数据库运维（实例 / SQL 查询 / 备份 / 监控）、配置管理（模板渲染 / 版本对比 / 配置下发 / Ansible Playbook）与工单审批流程等功能。系统采用前后端分离架构（Vue 3 + TypeScript + Vite + Element Plus），数据层支持 MySQL / PostgreSQL，缓存使用 Redis，可观测性数据写入 Prometheus 与 Loki；支持多种认证方式（密码 / 密钥 / MFA）和基于 Casbin 的细粒度权限控制。

### 核心特性

- 🖥️ **Web Terminal** - 浏览器直接连接 SSH，支持 xterm.js 全功能终端
- 🔐 **SSH 堡垒机** - 独立的 SSH 服务（端口 2222），支持命令行交互式操作；连续登录失败自动封禁 IP、非中国 IP 接入拒绝、来源归属地解析（ip2region）
- 🛡️ **高危指令拦截** - 实时检测并阻止危险命令执行，支持精确/前缀/正则三种匹配模式，内置 14 条防护规则，管理员豁免
- 📹 **会话录像** - 自动录制所有 SSH 会话，支持在线回放和下载，按保留天数自动清理
- 📊 **监控告警** - SSH 采集主机指标（CPU/内存/磁盘/网络）写入 Prometheus，自研 ECharts 实时面板，阈值规则评估 + 多渠道告警通知（Webhook HMAC 签名、邮件 SMTP、钉钉/企业微信/飞书机器人，失败重试、静默与冷却）；支持多条件 AND/OR 组合告警
- 📗 **日志中心** - 复用堡垒机 SSH 通道增量拉取远程日志（目标机零 Agent）写入 Loki，提供类 Kibana 检索界面（多关键字高亮、时间分布直方图、实时 tail、上下文查看、CSV 导出）与日志告警规则，告警事件与通知链路复用监控模块
- 🗂️ **CMDB 资产管理** - 六类资产模型台账、生命周期流转、标签管理、ECharts 关系拓扑图、IP 网段管理（IPAM）；支持 SSH 指纹 / 网段 ICMP+端口 / SNMP 三种自动发现（结果仅预览，确认后导入）
- 🗄️ **数据库运维** - MySQL/PostgreSQL/Redis 实例管理与连通性测试、只读优先的 SQL 查询平台（LIMIT 1000 行钳制、写操作双重授权、全量审计）、逻辑备份与定时调度、连接数/QPS/慢查询/主从复制监控趋势
- ⚙️ **配置管理** - Jinja2 风格模板渲染（含敏感变量加密与掩码）、不可变版本与内容/变量 diff、配置项绑定、预览→确认→执行（备份/原子替换/校验/reload/失败自动回滚）与手工回滚；Ansible Playbook 执行（check 模式、超时/取消、输出掩码与 PLAY RECAP 摘要）
- 📋 **工单审批流程** - 申请→审批→执行→确认→关闭状态机，多级串行审批（按用户/角色、或签、自审开关）、内置四类工单类型、SLA 超时统计与趋势报表
- ⚙️ **批量任务执行** - 脚本库、任务模板与可视化编排，支持命令/脚本/文件分发五种执行方式
- 👥 **权限管理** - 基于 Casbin 的 RBAC 权限控制，支持细粒度资源授权
- 🔑 **凭证管理** - 支持密码和密钥两种认证方式，凭证加密存储
- 📝 **审计日志** - 操作留痕（模块/类型/敏感标记/业务码/耗时）、Web 与堡垒机双通道登录日志、行为分析（成功率趋势、失败 Top 账号与来源、可疑账号识别）


---

## 项目截图

> 以下截图来自系统实际运行界面，按左侧菜单从上到下的顺序排列。

### 首页
![首页](./docs/images/首页​.png)

### 资产管理
![资产台账](./docs/images/资产管理.png)
![资产拓扑](./docs/images/资产拓扑.png)
![标签管理](./docs/images/标签管理.png)
![IP管理](./docs/images/IP管理.png)
![证书到期-告警规则](./docs/images/证书到期-告警规则.png)
![证书管理](./docs/images/证书管理.png)
![证书管理-证书签发](./docs/images/证书管理-证书签发.png)
![证书管理-部署证书](./docs/images/证书管理-部署证书.png)
![资产发现](./docs/images/资产发现.png)
![新增资产](./docs/images/新增资产.png)
![主机管理](./docs/images/主机管理.png)
![我的主机](./docs/images/我的主机.png)
![主机分组](./docs/images/主机分组.png)
![主机远程访问](./docs/images/主机远程访问.png)
![登录凭证](./docs/images/登录凭证.png)
![资产授权](./docs/images/资产授权.png)

### 任务编排
![任务编排-任务模板](./docs/images/任务编排-任务模板.png)
![任务编排-新增脚本](./docs/images/任务编排-新增脚本.png)
![任务编排-脚本管理](./docs/images/任务编排-脚本管理.png)
![任务编排-新增任务编排](./docs/images/任务编排-新增任务编排.png)
![任务执行](./docs/images/任务执行.png)
![任务编排-执行记录](./docs/images/任务编排-执行记录.png)

### 终端管理
![会话录像](./docs/images/会话录像.png)
![高危指令](./docs/images/高危指令.png)
![高危指令-拦截](./docs/images/高危指令-拦截.png)

### 监控告警
![监控告警-实时监控面板](./docs/images/监控告警-实时监控面板.png)
![监控告警-采集目标](./docs/images/监控告警-采集目标.png)
![监控告警-告警规则](./docs/images/监控告警-告警规则.png)
![监控告警-新建告警规则](./docs/images/监控告警-新建告警规则.png)
![监控告警-告警事件](./docs/images/监控告警-告警事件.png)
![监控告警-组合告警规则](./docs/images/监控告警-组合告警规则.png)
![监控告警-通知渠道](./docs/images/监控告警-通知渠道.png)

### 日志中心
![日志中心-日志检索](./docs/images/日志中心-日志检索.png)
![日志中心-采集源](./docs/images/日志中心-采集源.png)
![日志中心-日志告警](./docs/images/日志中心-日志告警.png)
![日志中心-登录日志](./docs/images/日志中心-登录日志.png)
![日志中心-操作审计](./docs/images/日志中心-操作审计.png)

### 数据库运维
![数据库运维-数据库实例](./docs/images/数据库运维-数据库实例.png)
![数据库运维-SQL查询](./docs/images/数据库运维-SQL​查询.png)
![数据库运维-备份恢复](./docs/images/数据库运维-备份恢复.png)
![数据库运维-数据库监控](./docs/images/数据库运维-数据库监控.png)

### 系统设置
![系统管理-部分管理](./docs/images/系统管理-部分管理.png)
![系统管理-系统日志](./docs/images/系统管理-系统日志.png)

### 个人中心
![个人中心](./docs/images/个人中心.png)

## 系统功能

### 1. 用户管理
- 用户增删改查
- 用户状态管理（启用/禁用）
- 用户角色分配
- 用户部门归属
- 密码修改与重置

### 2. 角色管理
- 角色增删改查
- 角色菜单权限配置
- 角色用户关联
- 角色状态管理

### 3. 菜单管理
- 树形菜单结构
- 菜单权限标识配置
- 菜单图标、排序设置
- 按钮级权限控制

### 4. 部门管理
- 树形部门结构
- 部门增删改查
- 部门状态管理

### 5. 主机管理
- 主机增删改查
- 主机规格配置（CPU、内存、磁盘）
- 主机状态管理（心跳探测在线/离线）
- 局域网主机扫描与批量录入
- 主机分组管理
- 主机凭证绑定

### 6. 凭证管理
- 凭证增删改查
- 支持密码认证和密钥认证
- 支持 SSH、RDP、VNC 协议
- 凭证加密存储（RSA 加密）
- 凭证授权管理

### 7. 主机分组
- 分组增删改查
- 分组权限授权
- 分组内主机管理

### 8. 授权管理
- 用户主机授权
- 用户凭证授权
- 主机组授权
- 凭证组授权

### 9. Web Terminal
- 浏览器 SSH 连接
- 支持多终端窗口
- 终端自适应大小
- 终端尺寸前后端同步（连接时即以实际窗口尺寸创建 PTY，实时同步窗口调整）
- 支持复制粘贴
- 会话自动录制

### 10. 会话审计
- 会话列表查询
- 会话详情查看
- 会话录像回放
- 录像文件下载
- 会话统计分析

### 11. 操作日志
- 用户操作记录
- 登录日志
- 操作类型筛选
- 时间范围查询
- 扩展留痕字段：所属模块、操作类型、敏感操作标记、业务码与业务结果、User-Agent、操作时间
- 独立的登录日志与行为分析见「31. 登录日志与行为分析」

### 12. 系统监控
- 在线用户统计
- 系统资源监控
- 会话统计

### 13. 高危指令管理
- 拦截规则增删改查
- 三种匹配模式：精确匹配、前缀匹配、正则匹配
- 内置 14 条防护规则（rm -rf /、mkfs、dd 写磁盘、fork 炸弹、shutdown 等）
- 自定义规则管理（内置规则仅允许启停，不可删除）
- 规则状态启停控制
- Web Terminal 和 SSH 堡垒机双通道实时拦截
- 超级管理员（user ID = 1）豁免拦截

### 14. 脚本管理
- 脚本库增删改查
- 支持 Shell、Python 等脚本类型
- 脚本内容在线编辑与版本管理
- 脚本与任务模板关联

### 15. 任务模板
- 模板增删改查
- 支持三种任务类型：执行命令、执行脚本、分发文件
- 可配置超时时间、执行凭证、脚本语言
- 模板与脚本库联动

### 16. 任务编排
- 可视化多步骤任务流水线编排
- 支持步骤顺序配置、父子步骤关系
- 步骤失败重试策略（重试次数、失败处理）
- 编排与模板联动执行

### 17. 任务执行
- 五种执行方式：快速命令、快速脚本、快速文件、模板执行、编排执行
- 异步并发执行，支持多主机批量操作
- 实时执行状态追踪（待执行/执行中/已完成/部分失败/全部失败/已取消）
- 单台主机执行结果详情查看
- 执行记录分页查询与时间范围筛选
- 支持手动取消正在执行的任务

### 18. SFTP 文件管理
- 远程目录浏览与文件列表查看
- 文件上传（支持大文件流式传输）
- 文件下载
- 远程文件/目录删除
- 远程文件/目录重命名
- 远程目录创建
- 严格的权限校验（非管理员需授权凭证）

### 19. 活跃会话管理
- 实时查看当前所有活跃的 SSH 堡垒机会话
- 管理员可强制终止指定会话
- 会话信息包括用户、目标主机、连接时长等

### 20. 验证码
- 登录图形验证码
- 防止暴力破解与自动化攻击

### 20.1 MFA 双因素登录（TOTP）
- 密码校验通过后进入动态码二次验证（Google Authenticator / FreeOTP / Microsoft Authenticator 兼容，RFC 6238）
- 个人中心扫码或手动输入密钥绑定，成功后一次性下发 10 个恢复码（防手机丢失锁死，每个仅可用一次）
- 环境变量 `MFA_REQUIRED` 控制强制策略：默认关闭为自愿绑定，开启后未绑定用户登录会被引导至绑定页
- preToken 二次验证含 5 次失败作废防爆破；密钥加密落库，恢复码 bcrypt 哈希存储

### 21. 监控采集
- 采集目标管理（增删改查、启停、手动/自动同步纳管主机）
- SSH 定时下发采集脚本，采集 CPU、内存、磁盘、网络指标
- 指标经 Pushgateway 写入 Prometheus 时序存储
- 采集间隔、超时、并发可通过环境变量配置

### 22. 实时监控面板
- 自研 ECharts 面板：监控总览、单机指标实时曲线
- Prometheus 即时查询（instant）与区间查询（range）API
- 数据源连通状态检测（metrics/status）

### 23. 告警规则与事件
- 阈值告警：比较符 + 持续时长（ForSec），支持自定义 PromQL 表达式
- 规则试算（Test）、启停控制、规则静音（Muted）
- 告警收敛：指纹去重、冷却时间（CooldownSec）、静默期（SilenceUntil）
- 告警事件列表与详情、事件确认（Ack）、删除

### 24. 通知渠道
- Webhook 渠道：HMAC 签名、失败重试、通知日志落库（ops_monitor_notify_log）
- 邮件渠道：SMTP 投递（SSL 465 / STARTTLS / 明文，AUTH PLAIN / LOGIN，中文主题 RFC2047 编码），SMTP 参数存渠道表 headers 列、收件人存 url 列，密码掩码回显
- 钉钉 / 企业微信 / 飞书机器人：markdown / 交互卡片消息，钉钉 timestamp+sign 加签、飞书 X-Lark-Signature 签名，响应体业务码（errcode/code）判定，地址强制官方域名白名单防 SSRF，每次重试重新签名
- 渠道测试发送与启停管理；监控与日志告警共用同一套渠道与通知链路

### 25. CMDB 资产台账
- 预置六类资产模型：服务器、网络设备、数据库、中间件、域名、SSL 证书
- 各模型固定属性表单（JSON 存储），资产增删改查与详情抽屉
- 资产生命周期流转（采购→上架→运行→维护→退役），每次流转记录变更日志
- 一键从纳管主机（ops_instance）导入为服务器资产

### 26. CMDB 拓扑 / 标签 / IP 管理
- 资产关联关系维护与 ECharts 力导向拓扑图（邻域聚焦 / 全量视图 ≤300 节点）
- 标签 CRUD、资产打标全量替换、台账标签筛选与 chips 展示
- IPAM 网段管理：CIDR 容量计算，资产 IP 与纳管主机 IP 自动归段，使用率与占用明细

### 26.1 证书生命周期管理
- 到期提醒：现有告警规则 `WarningDays` 设为 7 即实现到期前 7 天多渠道提醒（前端提供快捷设置，避免与 30 天规则重复通知）
- ACME 自动签发 / 续期：lego v4 + DNS-01（Cloudflare / 阿里云），凭证只从环境变量读取，PEM 以 0600 落盘，任务表只存路径与有效期；剩余 ≤30 天可触发续期
- SSH 辅助部署：生成上传与 reload 命令预览（路径 shell 转义、命令白名单），管理员确认后经 SSH 上传证书/私钥并重载服务；私钥内容不出现在任何接口响应中

### 27. 日志采集源
- 采集源增删改查、启停、手动立即拉取、位点重置
- 复用堡垒机 SSH 通道下发纯 sh 增量脚本（目标机无需安装 Agent，无 jq/python 依赖）
- inode + 位点续读、日志轮转跟随、通配符取最新文件、单轮字节上限与首轮回溯量可配
- 采集失败退避重试，失败原因回显到界面（文件不存在 / 不可读 / 超时 / 限速丢弃）
- 自定义标签注入前做合法性校验，非法名与 `job`/`host`/`level` 等保留标签被过滤，避免整批写入被拒

### 28. 日志存储与检索（Loki）
- 采集结果按级别与标签分组写入 Loki（`LOKI_URL` 配置，可选 Token 与 TLS 跳过校验）
- 写入被时间窗口拒绝时自动解析可接受边界、钳制时间重推一次，避免位点永久卡死
- 条件转 LogQL：按来源/主机/业务标签/级别/关键字（含排除）过滤，流选择器与行过滤器双重校验
- 检索界面：多关键字高亮、时间分布直方图（自动/1m/5m/15m/1h 步长）、实时 tail（3 秒增量去重 + 自动滚动）、CSV 导出
- 上下文查看：以命中行为界取同流前后 N 行，行数可调

### 29. 日志告警
- 规则条件：窗口内命中条数 ≥ 阈值，支持按主机分别评估或全量汇总
- 规则试算（不落库不通知）、启停、静默期、规则静音、冷却时间
- 事件写入与监控告警共享的 `ops_monitor_alert_event` 表（按 `source` 区分），通知链路复用 Webhook 渠道
- 告警事件页签：级别/状态/主机/时间范围筛选与事件详情

### 30. 堡垒机登录安全
- 同一来源 IP 连续登录失败 10 次自动封禁 30 分钟（`bastion.go` 中常量，封禁期内直接拒绝握手）
- 非中国 IP 接入拒绝（IPv6 暂放行），依赖内置 `data/ip2region.xdb` 归属地库
- 用户不存在/禁用、密码错误、凭证校验失败等分别记录失败原因
- 每次接入与拒绝均写入登录日志，含来源 IP、归属地、UA 解析出的浏览器与系统、成败与原因

### 31. 登录日志与行为分析
- Web 登录与堡垒机接入双通道留痕（`sys_login_log`）：账号、来源 IP 与归属地、UA、成败与失败原因、登录端
- 主动登出同样记录，便于还原完整会话链路
- 行为分析：登录成功率趋势、失败 Top 账号与来源 IP、活跃账号排行、可疑账号识别（失败 ≥5 次）

### 32. 操作审计分析
- 按所属模块、操作类型、敏感标记、时间范围检索操作留痕
- 行为概览：区间内操作总量、失败数、敏感操作数
- Top 榜：模块分布、活跃操作人、敏感操作接口排行
- 慢接口统计：按 URI 聚合平均/最大耗时与调用次数（分析窗口默认 24 小时，最长 30 天）

### 33. 多条件组合告警
- 组合规则引用 2-10 条普通规则，按 AND（全部命中）/ OR（任一命中）在同一主机上聚合触发
- 独立 `ops_monitor_group_rule` 表，复用既有告警状态机（pending/firing/resolve），组合事件使用独立指纹空间
- 查询失败的主机整体跳过本轮，不误判恢复；支持试算、静默、静音与多渠道通知

### 34. 数据库实例与 SQL 查询
- 实例管理：MySQL / PostgreSQL / Redis，密码加密存储（接口不下发），连通性测试与状态跟踪
- SQL 查询：只读优先，拒绝写关键字（含数据修改型 CTE）与多语句、危险片段拦截、LIMIT 1000 行钳制、20s 超时
- 写操作需请求声明 `allowWrite` **且** 用户具备 `database:query:write` 权限（超管放行）
- 每次执行（含被拒尝试）写 `ops_db_query_log` 审计；Redis 使用只读命令白名单

### 35. 数据库备份与恢复
- 备份策略：实例、间隔、保留天数、启停；后台 ticker 调度与过期清理
- 逻辑导出：MySQL/PG 生成 INSERT 语句，Redis `SCAN` + `DUMP` 生成 RESTORE 命令，gzip 落盘
- 备份记录管理、下载（路径穿越校验）；恢复仅提供预览，不自动执行危险恢复

### 36. 数据库监控
- 定时采集连接数、QPS（累计值做差）、慢查询、主从延迟与角色，落 `ops_db_metric` 历史表
- MySQL `SHOW GLOBAL STATUS` / PG `pg_stat_*` / Redis `INFO`，采集失败按 error 状态落库不中断其他实例
- 前端 ECharts 展示当前值与趋势；`DB_MONITOR_INTERVAL` / `DB_BACKUP_INTERVAL` 可配置

### 37. 资产自动发现
- SSH 指纹：复用纳管主机凭证与 SSH 通道采集 hostname / CPU / 内存 / OS / 网卡
- 网段扫描：CIDR / 范围 / 单 IP 解析，ICMP + 常用端口探测（无 raw socket 权限时降级为 TCP）
- SNMP v2c：gosnmp 查询 sysDescr / sysName / sysObjectID 推测资产类型，community 全程掩码下发
- 后台任务 + 前端轮询；发现结果**仅预览不自动入库**，用户确认后导入 CMDB（复用查重与变更日志）

### 38. 配置管理
- 配置模板：Jinja2 风格 `{{ 变量 }}` 占位 + 6 个过滤器、变量定义与类型校验、受限渲染预览（展示变量来源与默认值）；敏感变量仅在变量集加密存储，渲染/快照/输出全程掩码
- 模板版本：不可变版本、发布/回滚（按版本号自动判定）、内容行级 diff 与变量定义 diff、变更记录
- 配置项：绑定模板与变量集、目标主机/分组展开、远程路径/权限/属主、校验与重载命令配置
- 配置下发：预览（逐主机渲染 + 授权/凭证校验 + 哈希 + 命令步骤，不产生远端变更）→ 确认（CAS 抢锁 + 重渲染哈希比对防 TOCTOU）→ 异步执行（备份 → stdin 写临时文件 → chmod/chown → 原子替换 → 校验/reload → 失败自动回滚 → 备份轮转）
- 手工回滚：每任务仅一次，回滚前复核当前操作人主机授权与凭证；下发/回滚输出写库前统一掩码
- Ansible Playbook：Playbook 与不可变版本、发布/回滚、YAML 校验、执行预览（inventory/extraVars 临时目录隔离，进程组杀）；check 模式、超时、取消、输出限制与敏感掩码、PLAY RECAP 摘要；控制节点未安装 ansible 时给出清晰降级提示
- 48 条菜单/按钮种子、47 个静态 POST 接口（详见 `docs/config-management-design.md`）

### 39. 工单审批流程
- 流程引擎：申请→审批→执行→确认→关闭，状态机覆盖 draft/pending/approving/approved/rejected/executing/completed/closed/cancelled
- 多级串行审批：按用户/角色指定审批人、或签、自审开关；驳回/撤回/取消、评论与时间线
- 工单类型：内置权限申请/资源申请/故障处理/变更申请四类 + 自定义类型，CRUD/启停；`code` 创建后不可修改
- SLA 管理：类型 `sla_hours`（上限 8760 小时）在提交时写入 `due_at`，列表/详情返回超时标记与「仅看超时」筛选
- 统计报表：状态/类型分布、平均审批/处理时长、超时数量与按天趋势（窗口上限 366 天）；设计口径见 `docs/ticket-workflow-design.md`

### 40. 会话录像命令检索
- 解析 asciinema v2 `.cast` 事件流，还原用户输入命令行（回车成行、退格删除、ANSI 转义剔除）
- `GET /api/session-record/search-commands`：按用户/实例/时间过滤的已完成会话中检索命令关键字，结果上限 500 条

### 41. 审计数据与批量操作增强
- 审计表保留期清理：`sys_log`、`ops_command_block_log`、`ops_db_query_log`、`ops_monitor_alert_event`、`ops_monitor_notify_log` 统一按 `AUDIT_LOG_RETENTION_DAYS`（默认 180 天，0 永久保留）分批清理，PG/MySQL 通用
- 主机批量调整分组 / 批量绑定凭证：复用 `/api/group/instance/ops` 与 `/api/instance/key/bind-instances`
- 监控采集脚本新增 Windows 分支（Git Bash / MSYS2 / Cygwin 下经 `powershell.exe` 采集）

---

## 未来规划

> 当前迭代重点：可观测性链路（指标 + 日志 + 告警 + 多渠道通知）已全部闭环；多条件组合告警、数据库运维（实例 + SQL 执行 + 备份 + 监控）、资产自动发现（SSH / 网段 / SNMP）、配置管理（模板 / 变量 / 下发 / Ansible）、工单审批流程均已交付。升级策略 escalation 已决定暂不实施，后续按下列优先级扩展场景。

### 本轮已闭环（2026-12-22）
- [x] 配置管理验收返工：下发/回滚敏感值掩码、Ansible 截断标记与取消竞态、模板发布信息、回滚授权复核等 11 项
- [x] 配置管理与工单上线：后端 68 表、配置管理 48 条菜单种子、工单 33 条菜单种子，前端已发布
- [x] 第三阶段欠账：审计表保留期清理、录像命令级检索、批量调整分组/绑定凭证、监控采集 Windows 分支

### 本轮已闭环（2026-12-01）
- [x] 任务编排/批量执行菜单与按钮权限接线（新增表驱动种子，存量菜单回填 `request_url`，非超管可执行）
- [x] 告警规则 `{{instance}}` 占位符按启用采集目标展开（评估与试算一致，方案 A：按主机多查询合并）
- [x] 高危指令管理菜单全接口权限补齐，Casbin matcher 升级 `keyMatch2`（支持 `/rm/:id` 路径参数）
- [x] 多条件组合告警（AND/OR 聚合子规则，独立事件指纹空间）
- [x] 数据库运维两增量（实例管理 + SQL 执行平台 + 备份恢复 + 数据库监控）
- [x] 资产自动发现（SSH 指纹 / 网段 ICMP+端口 / SNMP，结果预览后导入）
- [x] 修复删除发现任务时空指针 panic；菜单图标存量回填；前端下拉与端口联动修复

### 短期规划 (v1.1)
- [x] 局域网主机扫描与批量录入
- [x] 批量主机导入（Excel/CSV 模板导入）
- [x] 主机状态自动检测（心跳/在线状态）
- [x] 文件上传下载（SFTP）
- [x] 录像自动清理策略
- [x] 危险命令拦截
- [x] 脚本库与任务执行
- [x] 任务模板与编排
- [x] 活跃会话管理与强制下线
- [x] 监控告警系统（采集 / Prometheus 存储 / 面板 / 规则 / Webhook 通知）
- [x] CMDB 资产管理（台账 / 拓扑 / 标签 / IPAM）
- [x] 日志中心（SSH 增量采集 / Loki 存储 / 检索界面 / 日志告警）
- [x] 审计日志增强（登录日志、敏感操作留痕、行为分析）
- [x] 通知渠道扩展（邮件 / 钉钉 / 企业微信 / 飞书，2026-10-20）

### 中期规划 (v1.2)
- [x] 告警增强：多条件组合告警（升级策略 escalation 暂不实施）
- [x] 日志与登录日志保留期清理策略（按合规要求配置保留天数；`LOGIN_LOG_RETENTION_DAYS` / `AUDIT_LOG_RETENTION_DAYS`，默认 180 天）
- [ ] 日志采集增强：容器标准输出 / systemd journal 来源、更多级别解析规则
- [ ] 主机指标采集扩展（进程、端口、磁盘 IO 明细、自定义指标）
- [x] 命令审计规则（会话录像命令级检索，见 40；正则匹配敏感命令告警仍待办）
- [x] 操作审批流程（工单审批流程，见 39）
- [ ] 定时任务 / Cron 作业调度
- [ ] 录像对象存储（OSS/S3）
- [ ] RDP/VNC 协议支持
- [x] 多因素认证（MFA/2FA）— Web 端 TOTP 双因素已实现（`utils/totp/`、`services/system/mfa_service.go`，环境变量 `MFA_REQUIRED` 控制强制策略；SSH 堡垒机二次验证待后续）
- [ ] 登录安全增强（异地登录检测、设备指纹、全量 UA 识别库）

### 长期规划 (v2.0)
- [ ] 容器与 Kubernetes 集群管理（Docker 主机、Node/Pod/Deployment 查看与管理、kubectl Web Terminal、Helm）
- [ ] CI/CD 发布管理（流水线对接、灰度/蓝绿、制品与回滚）
- [x] 配置管理（Ansible Playbook 集成、模板渲染、配置版本对比与下发）
- [x] 数据库运维（实例管理、SQL 执行与审核、备份恢复、数据库监控）
- [x] 操作工单系统（申请-审批-执行闭环、SLA 与报表）
- [ ] 云资源管理（多云纳管、资源同步到 CMDB、费用分析）
- [ ] 网络与证书管理（网络设备、网络拓扑、DNS/CDN；SSL 证书到期监控与 ACME 自动续签已完成，见 26.1）
- [ ] 通知中心与报表分析（站内消息、消息模板、运维/成本报表、PDF/Excel 导出）
- [ ] 对外 API 网关与 Webhook 事件推送（API Key、限流、审计）
- [~] 资产自动发现（SSH / 网段 / SNMP 已完成；Cloud API 同步待办）
- [ ] CMDB 自定义模型与字段（当前为预置六类固定 schema）
- [ ] 多租户支持
- [ ] 高可用部署（多实例 + 负载均衡）
- [ ] 知识库 / 文档中心
- [x] Prometheus 监控集成（指标存储与查询已接入；Grafana 集成可选）


---

## 技术栈

### 后端
| 技术 | 版本 | 说明 |
|------|------|------|
| Go | 1.24+ | 编程语言 |
| Gin | 1.10+ | Web 框架 |
| GORM | 1.31+ | ORM 框架 |
| MySQL | 5.7+ | 关系型数据库 |
| Redis | 5.0+ | 缓存数据库 |
| Casbin | 2.x | 权限控制 |
| JWT | 3.x | 身份认证 |
| WebSocket | - | 实时通信 |
| gliderlabs/ssh | 0.3+ | SSH 服务器 |

### 外部依赖（可观测性，可选）
| 组件 | 说明 |
|------|------|
| Prometheus | 指标时序存储与查询（面板、告警评估数据源） |
| Pushgateway | 采集结果写入端（指标分组 `ops_node`） |
| Loki | 日志存储与检索引擎（`/loki/api/v1/*` push 与 query_range），日志中心必需 |

### 内置数据依赖
| 文件 | 说明 |
|------|------|
| `data/ip2region.xdb` | IP 归属地库（约 10MB），启动时整体载入内存；用于登录日志归属地解析与堡垒机「非中国 IP 拒绝」策略 |


### 前端
| 技术 | 版本 | 说明 |
|------|------|------|
| Vue | 3.2+ | 前端框架 |
| TypeScript | 5.0+ | 类型支持 |
| Vite | 4.x | 构建工具 |
| Element Plus | 2.3+ | UI 组件库 |
| Pinia | 2.x | 状态管理 |
| Vue Router | 4.x | 路由管理 |
| xterm.js | 5.x | 终端模拟器 |
| Axios | 1.x | HTTP 客户端 |
| Echarts | 5.x | 图表库 |

---

## 环境要求

### 开发环境
- Go 1.24+
- Node.js 16+
- MySQL 5.7+
- Redis 5.0+

### 生产环境
- Go 1.24+
- MySQL 5.7+ / 8.0+
- Redis 6.0+
- Prometheus + Pushgateway（启用监控告警功能时需要）
- Loki（启用日志中心时需要；未配置时采集与检索界面会提示数据源不可用）
- `data/ip2region.xdb`（登录日志归属地与堡垒机地域策略需要）


### 操作系统支持
- Linux (推荐 CentOS 7+, Ubuntu 18.04+)
- macOS
- Windows (开发测试)

---
---

## 快速开始

### 1. 克隆项目

```bash
# 克隆后端项目
git clone https://github.com/mona1isa/ops-go.git
cd ops-go

# 克隆前端项目（与后端同级目录）
git clone https://github.com/mona1isa/ops-go-ui.git
```

### 2. 数据库准备

方式一：一键执行初始化 DDL（推荐，含全部表的建表语句）

```bash
# MySQL：sql/ops-go.sql 由 ops-go/cmd/sqldump 从运行库导出（58 张表），
#        含 CREATE DATABASE + DROP TABLE IF EXISTS + CREATE TABLE，仅适用于全新环境
mysql -u<user> -p < sql/ops-go.sql

# PostgreSQL：sql/ops-go-pg.sql 由 ops-go/cmd/pgdump 从运行库导出（68 张表）
psql "$DB_DSN" -f sql/ops-go-pg.sql
```

> 已有数据的环境请勿直接执行上述 DDL（含 DROP TABLE）；表结构变更后用 `cmd/sqldump` / `cmd/pgdump` 重新生成快照。全新环境也可跳过 DDL，交由应用启动时的 AutoMigrate 建表。

方式二：手工建库，交由应用启动时 GORM AutoMigrate 自动建表

```sql
-- 创建数据库
CREATE DATABASE `ops-go` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;

-- 创建用户（可选）
CREATE USER 'ops_go'@'%' IDENTIFIED BY 'your_password';
GRANT ALL PRIVILEGES ON `ops-go`.* TO 'ops_go'@'%';
FLUSH PRIVILEGES;
```

> 重新生成 DDL（表结构变更后同步本文件）：
> ```bash
> cd ops-go && go run ./cmd/sqldump > ../sql/ops-go.sql
> ```

### 3. 后端配置

```bash
# 复制环境变量配置文件
cp .env.example .env

# 编辑配置文件
vim .env
```

`.env` 配置说明：

```env
# 数据库配置（MySQL 与 PostgreSQL 双驱动）
# DB_DRIVER 未设置时按 DSN 形式自动识别，默认仍走 MySQL
DB_DRIVER=mysql
DB_DSN=ops_go:your_password@tcp(127.0.0.1:3306)/ops_go?charset=utf8mb4&parseTime=True&loc=Asia%2FShanghai

# 使用 PostgreSQL 时改为：
# DB_DRIVER=postgres
# DB_DSN=postgres://user:password@127.0.0.1:5432/ops_go?sslmode=disable&timezone=Asia/Shanghai

# Web 服务端口
APP_PORT=8080

# Redis 配置
REDIS_ADDRESS=127.0.0.1:6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_POOL_SIZE=10
REDIS_MIN_IDLE_CONN=5

# JWT 配置
JWT_ISSUER=https://ops-go.com
JWT_SECRET=your-jwt-secret-change-me

# 登录图形验证码（默认关闭，需显式开启）
CAPTCHA_ENABLED=false

# MFA/TOTP 双因素强制策略（false=自愿绑定，true=未绑定用户登录后强制跳转绑定页）
MFA_REQUIRED=false

# 会话录像保留天数（超期由后台清理协程删除）
RECORDING_RETENTION_DAYS=30

# 审计日志保留天数（sys_log / 高危指令拦截 / SQL 审计 / 告警事件 / 通知记录，
# 默认 180 天；0 或负数表示永久保留）
AUDIT_LOG_RETENTION_DAYS=180

# 配置管理 / Ansible（可选）
# ANSIBLE_PLAYBOOK_BIN=                        # ansible-playbook 可执行文件路径，未设置时从 PATH 查找
# CONFIG_TMP_DIR=                              # Ansible 临时目录根路径，默认系统临时目录

# 监控告警（可选，未配置时使用默认地址）
PROMETHEUS_URL=http://localhost:9090      # 面板查询与告警评估数据源
PUSHGATEWAY_URL=http://localhost:9091     # 采集结果写入端
# PROMETHEUS_TOKEN=                        # Prometheus 只读接口 Bearer Token（可选）
# PUSHGATEWAY_TOKEN=                       # Pushgateway Bearer Token（可选）
# PROMETHEUS_INSECURE_SKIP_VERIFY=false    # 自建证书场景跳过校验
# MONITOR_COLLECT_INTERVAL=60              # 采集轮询间隔（秒）
# MONITOR_COLLECT_TIMEOUT=15               # 单机采集超时（秒）
# MONITOR_CONCURRENCY=20                   # 采集并发上限
# MONITOR_EVAL_INTERVAL=30                 # 告警规则评估间隔（秒）
# MONITOR_PUSH_TIMEOUT=10                  # 写入 Pushgateway 超时（秒）
# MONITOR_QUERY_TIMEOUT=15                 # Prometheus 查询超时（秒）
# WEBHOOK_TIMEOUT=10                       # 通知渠道 HTTP 超时（秒）

# 日志中心（可选，未配置时使用默认地址）
LOKI_URL=http://localhost:3100            # 日志存储与检索引擎
# LOKI_TOKEN=                              # Loki Bearer Token（可选）
# LOKI_TIMEOUT=15                          # Loki 请求超时（秒）
# LOKI_INSECURE_SKIP_VERIFY=false          # 自建证书场景跳过校验
# LOG_COLLECT_INTERVAL=15                  # 日志采集轮询间隔（秒）
# LOG_COLLECT_CONCURRENCY=5                # 同时拉取的采集源上限
# LOG_COLLECT_TIMEOUT=20                   # 单源拉取超时（秒）
# LOG_COLLECT_MAX_BYTES=524288             # 单源单轮拉取字节上限
# LOG_COLLECT_INITIAL_BACK=65536           # 首轮无位点时的回溯字节数
# LOG_ALERT_INTERVAL=60                    # 日志告警规则评估间隔（秒）
```

### 4. 后端启动

```bash
# 安装依赖
go mod tidy

# 开发模式启动
go run main.go

# 或编译后启动
go build -o ops-go
./ops-go
```

启动成功后：
- Web API 服务运行在 `http://localhost:8080`
- SSH 堡垒机服务运行在 `ssh://localhost:2222`

同时会自动拉起以下后台协程与菜单种子（无需额外配置，未部署 Prometheus/Loki 时对应模块仅提示数据源不可用，不影响其他功能）：

| 后台任务 | 默认间隔 | 说明 |
|----------|----------|------|
| 主机健康检查 | - | 纳管主机在线状态探测 |
| 会话录像清理 | 24h | 按 `RECORDING_RETENTION_DAYS` 清理过期录像 |
| 登录日志清理 | 24h | 按 `LOGIN_LOG_RETENTION_DAYS` 清理过期登录日志 |
| 审计日志清理 | 24h | 按 `AUDIT_LOG_RETENTION_DAYS` 清理 5 张审计表 |
| 主机指标采集 | 60s | SSH 下发采集脚本 → Pushgateway → Prometheus |
| 指标告警评估 | 30s | 规则评估、事件收敛与 Webhook 通知 |
| 日志采集 | 15s | SSH 增量拉取 → Loki，并发上限 5 |
| 日志告警评估 | 60s | 窗口条数阈值评估，事件与监控共享同一张表 |
| 数据库监控采集 | 5m | 连接数/QPS/慢查询/主从延迟趋势落库 |
| 数据库备份调度 | 5m | 按策略执行逻辑备份与过期清理 |
| 菜单种子 | 启动时 | 自动写入监控告警、CMDB、日志中心、任务编排、高危指令、配置管理、工单等菜单与按钮权限（Casbin） |


### 5. 前端配置

```bash
# 进入前端目录
cd ../ops-go-ui

# 安装依赖
npm install
# 或使用 pnpm
pnpm install

# 开发模式启动（默认端口 1080）
npm run dev
```

### 6. 创建管理员账户

首次启动后，需要手动创建管理员账户：

```sql
-- 连接数据库
USE `ops-go`;

-- 创建管理员用户（密码: admin123）
INSERT INTO sys_user (user_name, nick_name, password, status, created_at, updated_at)
VALUES ('admin', '系统管理员', '$2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z5EHsM8lE9lBOsl7iAt6Z5EH', '1', NOW(), NOW());

-- 创建管理员角色
INSERT INTO sys_role (role_name, role_code, status, created_at, updated_at)
VALUES ('管理员', 'admin', '1', NOW(), NOW());

-- 关联用户角色
INSERT INTO sys_user_role (user_id, role_id, created_at)
SELECT u.id, r.id, NOW() FROM sys_user u, sys_role r WHERE u.user_name = 'admin' AND r.role_code = 'admin';
```

---

## 部署指南

### Docker 部署

```bash
# 构建后端镜像
docker build -t ops-go:latest .

# 运行容器
docker run -d \
  --name ops-go \
  -p 8080:8080 \
  -p 2222:2222 \
  -v /path/to/.env:/app/.env \
  -v /path/to/recordings:/app/recordings \
  ops-go:latest
```

### Docker Compose 部署

创建 `docker-compose.yml`：

```yaml
version: '3.8'

services:
  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: root_password
      MYSQL_DATABASE: ops_go
    volumes:
      - mysql_data:/var/lib/mysql
    ports:
      - "3306:3306"

  redis:
    image: redis:6-alpine
    ports:
      - "6379:6379"

  # 监控告警所需（可选，启用监控模块时保留）
  prometheus:
    image: prom/prometheus:latest
    ports:
      - "9090:9090"
    volumes:
      - ./prometheus/prometheus.yml:/etc/prometheus/prometheus.yml
      - prometheus_data:/prometheus

  pushgateway:
    image: prom/pushgateway:latest
    ports:
      - "9091:9091"

  # 日志中心所需（可选，启用日志模块时保留）
  loki:
    image: grafana/loki:latest
    command: -config.file=/etc/loki/local-config.yaml
    ports:
      - "3100:3100"
    volumes:
      - loki_data:/loki


  backend:
    image: ops-go:latest
    depends_on:
      - mysql
      - redis
    ports:
      - "8080:8080"
      - "2222:2222"
    volumes:
      - ./.env:/app/.env
      - ./recordings:/app/recordings

  frontend:
    image: nginx:alpine
    ports:
      - "80:80"
    volumes:
      - ./ops-go-ui/dist:/usr/share/nginx/html
      - ./nginx.conf:/etc/nginx/nginx.conf

volumes:
  mysql_data:
  prometheus_data:
  loki_data:
```

启动：
```bash
docker-compose up -d
```

### 生产环境配置建议

1. **数据库**
   - 使用 MySQL 8.0+
   - 开启慢查询日志
   - 配置主从复制

2. **Redis**
   - 设置访问密码
   - 配置持久化（AOF/RDB）

3. **应用**
   - 使用 Nginx 反向代理
   - 配置 HTTPS
   - 启用 Gzip 压缩
   - 按需收紧跨域来源：`middleware/cors.go` 中 `AllowOrigins` 当前为 `*`，生产环境应改为具体域名列表

4. **安全**
   - 修改默认端口
   - 配置防火墙规则
   - 定期备份数据库
   - 定期更新依赖
   - `.env` 含数据库/Redis 口令与 `JWT_SECRET`，请勿提交到仓库（建议 `git rm --cached .env` 后仅保留 `.env.example`）
   - 凭证加密的 RSA 私钥目前硬编码在 `utils/rsa_util.go`，上线前应替换为独立密钥并改为外部注入

---

## 开发指南

### 项目结构

```
ops-go/
├── bastion/              # SSH 堡垒机模块
│   └── bastion.go        # SSH 服务器实现（登录失败封禁、地域策略、会话接管）
├── cmd/                  # 命令行工具
│   ├── bastion/
│   │   └── hostkey.pem   # SSH 主机密钥
│   ├── sqldump/          # 从运行库导出 MySQL 全量 DDL（go run ./cmd/sqldump > sql/ops-go.sql）
│   └── pgdump/           # 从运行库导出 PostgreSQL 全量 DDL（go run ./cmd/pgdump -pg "<DSN>" > sql/ops-go-pg.sql）
├── config/               # 配置文件（Redis/Casbin 模型与策略）
├── controllers/          # 控制器层
│   ├── instance/         # 实例相关接口（主机、凭证、终端、SFTP、脚本、任务、会话等）
│   │   └── api/          # 请求/响应 DTO
│   ├── monitor/          # 监控接口（采集目标、告警规则、事件、通知渠道、指标查询）
│   ├── logs/             # 日志中心接口（检索/直方图/上下文、采集源、日志告警、登录日志、操作审计）
│   ├── cmdb/             # CMDB 接口（资产、标签、关系、网段）
│   ├── configmgmt/       # 配置管理接口（模板/变量集/配置项/Playbook/下发/Ansible）
│   │   └── api/          # 请求/响应 DTO
│   ├── ticket/           # 工单接口（类型/流程/实例/审批/统计）
│   │   └── api/          # 请求/响应 DTO
│   └── system/           # 系统相关接口（用户、角色、菜单、部门、日志等）
│       └── api/          # 请求/响应 DTO
├── data/                 # 内置数据文件（ip2region.xdb IP 归属地库）
├── middleware/           # 中间件
│   ├── auth.go           # JWT 认证
│   ├── casbin.go         # 权限校验
│   ├── cors.go           # 跨域处理
│   └── log.go            # 操作留痕（模块/类型/敏感标记/业务码/耗时）
├── models/               # 数据模型（GORM 实体，AutoMigrate 自动建表）
├── recordings/           # 会话录像存储（按日期归档）
├── routers/              # 路由配置（monitor_router / logs_router / cmdb_router 等）
├── services/             # 业务逻辑层
│   ├── instance/         # 实例服务（主机、SFTP、任务引擎、会话、健康检查、录像清理等）
│   ├── monitor/          # 监控服务（采集、Prometheus 数据源、规则评估、通知分派）
│   │   ├── datasource/   # Prometheus / Pushgateway 客户端
│   │   ├── webhook/      # Webhook 通知发送（签名、重试、落库）
│   │   ├── robot/        # 钉钉/企微/飞书机器人（消息构造、加签、域名白名单、业务码判定）
│   │   └── mail/         # 邮件 SMTP（配置解析与掩码、自管会话 SSL/STARTTLS、PLAIN/LOGIN）
│   ├── logs/             # 日志中心服务（采集源、检索、日志告警、登录日志、操作审计、菜单种子）
│   │   └── datasource/   # Loki 客户端、LogQL 构建、tail.sh 脚本与输出解析
│   ├── cmdb/             # CMDB 服务（资产、标签、关系拓扑、IPAM、菜单种子）
│   ├── configmgmt/       # 配置管理服务（模板渲染、变量/敏感掩码、下发/回滚状态机、Ansible、菜单种子）
│   ├── ticket/           # 工单服务（流程引擎、审批、SLA、统计、菜单种子）
│   └── system/           # 系统服务（用户、角色、菜单、部门、日志等）
├── sql/                  # 数据库初始化 DDL（ops-go.sql 为 MySQL 58 表 / ops-go-pg.sql 为 PG 68 表）
├── utils/                # 工具函数（RSA 加密、SFTP 客户端、ip2region 归属地查询等）
├── .env                  # 环境变量配置
├── go.mod                # Go 模块定义
├── go.sum                # 依赖校验
├── install.sh            # 一键安装脚本
└── main.go               # 程序入口（启动后台协程与菜单种子）
```

### 添加新功能模块

1. **创建数据模型** (`models/xxx.go`)
```go
type Xxx struct {
    ID   uint   `gorm:"primaryKey" json:"id"`
    Name string `gorm:"type:varchar(100)" json:"name"`
    models.Base
}
```

2. **创建服务层** (`services/xxx_service.go`)
```go
type XxxService struct{}

func (s *XxxService) GetList() ([]Xxx, error) {
    // 业务逻辑
}
```

3. **创建控制器** (`controllers/xxx_controller.go`)
```go
type XxxController struct{}

func (c *XxxController) List(ctx *gin.Context) {
    // 处理请求
}
```

4. **注册路由** (`routers/xxx_router.go`)
```go
func (r *XxxRouter) Setup(api *gin.RouterGroup) {
    group := api.Group("/xxx")
    {
        group.GET("/list", controller.List)
    }
}
```

### API 开发规范

1. **响应格式**
```json
{
  "code": 200,
  "msg": "success",
  "data": {}
}
```

2. **分页格式**
```json
{
  "code": 200,
  "msg": "success",
  "data": {
    "data": [],
    "total": 100
  }
}
```

3. **错误处理**
```go
if err != nil {
    ctx.JSON(http.StatusOK, gin.H{
        "code": 500,
        "msg":  err.Error(),
    })
    return
}
```

---

## 系统访问

### Web 界面

| 地址 | 说明 |
|------|------|
| http://localhost:1080 | 前端开发地址 |
| http://localhost:8080 | 后端 API 地址 |

默认管理员账户：
- 用户名：`admin`
- 密码：`admin123`（需手动创建，参考上文）

### SSH 堡垒机

```bash
# 连接堡垒机
ssh -p 2222 admin@localhost

# 堡垒机命令
L        # 查看主机列表
R        # 刷新主机列表
<IP/ID>  # 连接指定主机
H        # 显示帮助
C        # 清屏
exit     # 退出
```

### API 接口

| 模块 | 路径 | 说明 |
|------|------|------|
| 用户 | `/api/user/*` | 用户管理 |
| 角色 | `/api/role/*` | 角色管理 |
| 菜单 | `/api/menu/*` | 菜单管理 |
| 部门 | `/api/dept/*` | 部门管理 |
| 主机 | `/api/instance/*` | 主机管理 |
| 凭证 | `/api/key/*` | 凭证管理 |
| 分组 | `/api/group/*` | 分组管理 |
| 授权 | `/api/auth/*` | 授权管理 |
| 会话 | `/api/session-record/*` | 会话审计 |
| 日志 | `/api/log/*` | 操作日志 |
| 活跃会话 | `/api/active-sessions/*` | 活跃会话管理 |
| 高危指令 | `/api/dangerous-command/*` | 高危指令规则管理 |
| 脚本 | `/api/script/*` | 脚本库管理 |
| 任务模板 | `/api/task-template/*` | 任务模板管理 |
| 任务编排 | `/api/task-pipeline/*` | 任务编排管理 |
| 任务执行 | `/api/task-execution/*` | 任务执行与记录 |
| 文件管理 | `/api/sftp/*` | SFTP 文件操作 |
| 验证码 | `/api/captcha/*` | 图形验证码 |
| MFA 双因素 | `/api/user/login/mfa`、`/api/user/mfa/*` | TOTP 二次验证与绑定/解绑/状态 |
| 监控采集 | `/api/monitor/target/*` | 采集目标管理 |
| 告警规则 | `/api/monitor/rule/*` | 规则管理、静默、试算 |
| 告警事件 | `/api/monitor/event/*` | 事件查询与确认 |
| 通知渠道 | `/api/monitor/channel/*` | Webhook/邮件/钉钉/企微/飞书渠道管理 |
| 指标查询 | `/api/monitor/metrics/*` | 总览/即时/区间查询 |
| 资产台账 | `/api/cmdb/asset/*` | 资产管理与生命周期流转 |
| 资产标签 | `/api/cmdb/tag/*` | 标签管理与打标 |
| 资产拓扑 | `/api/cmdb/relation/*` | 关联关系与拓扑图 |
| IP 管理 | `/api/cmdb/subnet/*` | 网段与 IP 占用 |
| 日志检索 | `/api/logs/query`、`/api/logs/histogram`、`/api/logs/context` | 日志查询、时间分布、上下文 |
| 日志标签 | `/api/logs/labels`、`/api/logs/label-values` | 检索条件下拉取值 |
| 日志数据源 | `/api/logs/status` | Loki 连通状态 |
| 日志采集源 | `/api/logs/source/*` | 采集源管理、手动拉取、位点重置 |
| 日志告警 | `/api/logs/alert/*` | 规则管理、静默、试算、告警事件 |
| 登录日志 | `/api/logs/login/*` | 登录日志与行为分析 |
| 操作审计 | `/api/logs/audit/*` | 操作留痕查询与审计分析 |
| 录像命令检索 | `/api/session-record/search-commands` | 解析 `.cast` 检索会话命令 |
| 配置管理 | `/api/config/*` | 模板/变量集/配置项/Playbook 管理、版本、下发/回滚、Ansible 执行（47 个 POST） |
| 工单 | `/api/ticket/*` | 工单类型/流程/实例 CRUD、审批流转、评论、统计（32 个 POST） |

---

## 常见问题

### 1. 数据库连接失败
**问题**: `Error 1045 (28000): Access denied`

**解决方案**:
- 检查数据库用户名和密码
- 检查数据库用户权限
- 确认 `.env` 文件中的 `DB_DSN` 配置正确

### 2. Redis 连接失败
**问题**: `dial tcp 127.0.0.1:6379: connect: connection refused`

**解决方案**:
- 确认 Redis 服务已启动
- 检查 `REDIS_ADDRESS` 配置
- 如有密码，确认 `REDIS_PASSWORD` 配置

### 3. JWT Token 无效
**问题**: `token is expired` 或 `signature is invalid`

**解决方案**:
- 检查 `JWT_SECRET` 配置是否一致
- Token 有效期默认为 2 小时，请重新登录
- 确认系统时间正确

### 4. SSH 堡垒机无法连接
**问题**: SSH 连接被拒绝

**解决方案**:
- 确认堡垒机服务已启动（端口 2222）
- 检查防火墙是否放行 2222 端口
- 确认用户已创建且状态为启用

### 5. Web Terminal 无法连接
**问题**: WebSocket 连接失败

**解决方案**:
- 检查浏览器控制台错误信息
- 确认后端 WebSocket 服务正常
- 如使用 Nginx，需配置 WebSocket 代理：
```nginx
location /ws {
    proxy_pass http://backend;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
}
```

### 6. 终端内容不换行 / 行宽异常
**问题**: 输入长文本时不自动换行，在同一行重复覆盖显示

**解决方案**:
- 确认前后端均已部署最新版本（终端尺寸同步功能需要前后端同步更新）
- 检查浏览器 DevTools → Network → WS，确认 WebSocket 连接 URL 中包含 `cols` 和 `rows` 参数
- 确认 SSH 连接成功后前端发送了 `resize` 类型消息
- 如使用 Nginx 反向代理，确保 WebSocket 连接 URL 中的查询参数被正确传递

### 7. 录像回放失败
**问题**: 录像加载失败或播放异常

**解决方案**:
- 检查 `recordings` 目录权限
- 确认录像文件格式正确（asciinema v2）
- 查看浏览器控制台错误信息

### 8. 权限校验失败
**问题**: `Permission denied`

**解决方案**:
- 检查用户角色配置
- 确认 Casbin 规则已正确配置
- 查看 `casbin_rule` 表中的权限规则

### 9. 监控/日志页面提示数据源不可用
**问题**: 面板显示 Prometheus 不可用，或日志检索页顶部提示「日志数据源不可用」

**解决方案**:
- 确认 `PROMETHEUS_URL` / `PUSHGATEWAY_URL` / `LOKI_URL` 指向实际地址，且服务已启动
- 自建证书或走内网 HTTPS 时设置 `PROMETHEUS_INSECURE_SKIP_VERIFY=true` / `LOKI_INSECURE_SKIP_VERIFY=true`
- 需要鉴权时配置 `PROMETHEUS_TOKEN` / `PUSHGATEWAY_TOKEN` / `LOKI_TOKEN`
- 数据源不可用不影响主机、终端、任务等其他模块，采集协程会在恢复后自动继续

### 10. 日志采集不到数据
**问题**: 采集源显示已启用，但检索界面无数据

**解决方案**:
- 在「采集源」页点击「立即拉取」查看返回原因（文件不存在 / 不可读 / 超时）
- 读取 `/var/log/*` 通常需要 root 凭证或将采集账号加入 `adm` 组
- 首次拉取只回溯 `LOG_COLLECT_INITIAL_BACK`（默认 64KB）内容，历史日志较少时属正常
- 确认目标机与堡垒机之间 SSH 通道可用（同主机管理里的凭证与网络策略）
- 本机 Loki 会拒绝过旧的日志条目，采集端已做时间钳制重试，若仍失败请查看后端日志中的 `写入日志失败` 原因

---

## 性能优化

### 后端优化

1. **数据库**
   - 添加必要的索引
   - 使用连接池
   - 开启查询缓存

2. **Redis**
   - 缓存热点数据
   - 合理设置过期时间

3. **应用**
   - 使用 Goroutine 处理并发
   - 合理配置 GOMAXPROCS

### 前端优化

1. **构建优化**
   - 代码分割
   - Tree Shaking
   - Gzip 压缩

2. **运行时优化**
   - 组件懒加载
   - 虚拟滚动
   - 图片懒加载

---

## 安全建议

1. **密码安全**
   - 使用强密码
   - 定期更换密码
   - 启用密码复杂度校验

2. **网络安全**
   - 使用 HTTPS
   - 配置 CORS 白名单
   - 启用访问日志

3. **数据安全**
   - 敏感数据加密存储
   - 定期备份数据库
   - 配置访问控制

4. **会话安全**
   - 设置合理的 Token 过期时间
   - 登录失败次数限制
   - 敏感操作二次验证

---

## 贡献指南

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 提交 Pull Request

### 代码规范

- Go: 遵循 [Effective Go](https://golang.org/doc/effective_go)
- Vue: 遵循 [Vue Style Guide](https://vuejs.org/style-guide/)
- 提交信息遵循 [Conventional Commits](https://www.conventionalcommits.org/)

---

## 许可证

本项目基于 [MIT](LICENSE) 许可证开源。

---

## 联系方式

- Issues: [GitHub Issues](https://github.com/mona1isa/ops-go/issues)
- 作者: Zhany_v

---

## 致谢

感谢以下开源项目：

- [Gin](https://github.com/gin-gonic/gin)
- [GORM](https://gorm.io/)
- [Vue.js](https://vuejs.org/)
- [Element Plus](https://element-plus.org/)
- [xterm.js](https://xtermjs.org/)
- [asciinema-player](https://github.com/asciinema/asciinema-player)
