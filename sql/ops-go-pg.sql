-- Ops-Go PostgreSQL 初始化 DDL（由 cmd/pgdump 导出，共 68 张表）
-- 生成时间: 2026-12-21 11:26:44（2026-12-21 由 cmd/pgdump 从线上 PG 运行库重导出（41→58 张表）：新增工单/审批流程 7 张表及运行库已存在的资产发现/证书任务/数据库运维/组合告警等表，并同步 sys_login_log 口令特征列、ops_monitor_alert_event.group_rule_id 等此前快照缺失项；同名旧表结构以本次导出为准；2026-12-21 按 W8 手工同步：ops_ticket.content 保持 text（模型 longtext 经 pgdialect 映射为 text），idx_record_ticket / idx_comment_ticket 改为 (ticket_id, created_at) 复合索引，运行库尚未 AutoMigrate、待重启后以 pgdump 复核；2026-12-22 手工补入配置管理 10 张表（ops_config_* 7 张、ops_ansible_* 3 张）：线上 PG 运行库尚未重启迁移、无这些表，以当前模型在本地临时 PG 16 库 AutoMigrate 后经 cmd/pgdump 导出合入，模型 longtext 字段按既有约定写为 text）
-- 执行: psql -v ON_ERROR_STOP=1 -U <user> -d <dbname> -f ops-go-pg.sql
-- 说明: 应用启动时 GORM AutoMigrate 也会建表，本文件供全新环境一键初始化

SET client_min_messages = warning;

DROP TABLE IF EXISTS "casbin_rule" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "casbin_rule_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "casbin_rule" (
    "id" bigint NOT NULL,
    "ptype" character varying(100),
    "v0" character varying(100),
    "v1" character varying(100),
    "v2" character varying(100),
    "v3" character varying(100),
    "v4" character varying(100),
    "v5" character varying(100)
);
ALTER SEQUENCE "casbin_rule_id_seq" OWNED BY "casbin_rule"."id";
ALTER TABLE "casbin_rule" ALTER COLUMN "id" SET DEFAULT nextval('casbin_rule_id_seq'::regclass);
CREATE UNIQUE INDEX idx_casbin_rule ON public.casbin_rule USING btree (ptype, v0, v1, v2, v3, v4, v5);

DROP TABLE IF EXISTS "ops_ansible_playbook" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_ansible_playbook_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_ansible_playbook" (
    "name" character varying(64) NOT NULL,
    "description" character varying(500),
    "enabled" character varying(1) DEFAULT '1'::character varying NOT NULL,
    "published_version_id" integer DEFAULT 0 NOT NULL,
    "published_at" timestamp with time zone,
    "published_by" character varying(32),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_ansible_playbook_id_seq" OWNED BY "ops_ansible_playbook"."id";
ALTER TABLE "ops_ansible_playbook" ALTER COLUMN "id" SET DEFAULT nextval('ops_ansible_playbook_id_seq'::regclass);
COMMENT ON COLUMN "ops_ansible_playbook"."name" IS 'Playbook名';
COMMENT ON COLUMN "ops_ansible_playbook"."description" IS '说明';
COMMENT ON COLUMN "ops_ansible_playbook"."enabled" IS '启用状态（1 启用 0 停用）';
COMMENT ON COLUMN "ops_ansible_playbook"."published_version_id" IS '当前发布版本ID';
COMMENT ON COLUMN "ops_ansible_playbook"."published_at" IS '最近发布时间';
COMMENT ON COLUMN "ops_ansible_playbook"."published_by" IS '最近发布人用户名';
COMMENT ON COLUMN "ops_ansible_playbook"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_ansible_playbook"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_ansible_playbook"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_ansible_playbook"."remark" IS '备注';

DROP TABLE IF EXISTS "ops_ansible_playbook_version" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_ansible_playbook_version_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_ansible_playbook_version" (
    "playbook_id" integer NOT NULL,
    "version_no" integer NOT NULL,
    "content" text NOT NULL,
    "default_vars" text,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_ansible_playbook_version_id_seq" OWNED BY "ops_ansible_playbook_version"."id";
ALTER TABLE "ops_ansible_playbook_version" ALTER COLUMN "id" SET DEFAULT nextval('ops_ansible_playbook_version_id_seq'::regclass);
COMMENT ON COLUMN "ops_ansible_playbook_version"."playbook_id" IS 'Playbook ID';
COMMENT ON COLUMN "ops_ansible_playbook_version"."version_no" IS '版本号';
COMMENT ON COLUMN "ops_ansible_playbook_version"."content" IS 'YAML内容';
COMMENT ON COLUMN "ops_ansible_playbook_version"."default_vars" IS '默认变量JSON对象（非敏感）';
COMMENT ON COLUMN "ops_ansible_playbook_version"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_ansible_playbook_version"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_ansible_playbook_version"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_ansible_playbook_version"."remark" IS '备注';
CREATE INDEX idx_apv_playbook ON public.ops_ansible_playbook_version USING btree (playbook_id);
CREATE UNIQUE INDEX uk_apv_playbook_version ON public.ops_ansible_playbook_version USING btree (playbook_id, version_no);

DROP TABLE IF EXISTS "ops_ansible_run" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_ansible_run_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_ansible_run" (
    "run_no" character varying(32) NOT NULL,
    "playbook_id" integer NOT NULL,
    "playbook_version_id" integer NOT NULL,
    "version_no" integer NOT NULL,
    "ticket_id" integer DEFAULT 0 NOT NULL,
    "check_mode" character varying(1) DEFAULT '0'::character varying NOT NULL,
    "target_type" character varying(8) NOT NULL,
    "target_ids" character varying(1000) NOT NULL,
    "var_set_id" integer DEFAULT 0 NOT NULL,
    "extra_vars" text,
    "vars_snapshot" text,
    "timeout" integer DEFAULT 300 NOT NULL,
    "status" character varying(16) DEFAULT 'pending'::character varying NOT NULL,
    "exit_code" integer DEFAULT 0 NOT NULL,
    "output" text,
    "output_truncated" character varying(1) DEFAULT '0'::character varying NOT NULL,
    "host_summary" text,
    "error" character varying(1000),
    "operator_id" integer NOT NULL,
    "operator_name" character varying(32) NOT NULL,
    "started_at" timestamp with time zone,
    "finished_at" timestamp with time zone,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_ansible_run_id_seq" OWNED BY "ops_ansible_run"."id";
ALTER TABLE "ops_ansible_run" ALTER COLUMN "id" SET DEFAULT nextval('ops_ansible_run_id_seq'::regclass);
COMMENT ON COLUMN "ops_ansible_run"."run_no" IS '执行号 AR<YYYYMMDD>-<id六位>';
COMMENT ON COLUMN "ops_ansible_run"."playbook_id" IS 'Playbook ID';
COMMENT ON COLUMN "ops_ansible_run"."playbook_version_id" IS '版本ID';
COMMENT ON COLUMN "ops_ansible_run"."version_no" IS '版本号快照';
COMMENT ON COLUMN "ops_ansible_run"."ticket_id" IS '关联工单ID（预留）';
COMMENT ON COLUMN "ops_ansible_run"."check_mode" IS 'check模式（1 是 0 否）';
COMMENT ON COLUMN "ops_ansible_run"."target_type" IS 'host/group';
COMMENT ON COLUMN "ops_ansible_run"."target_ids" IS '规范化目标ID串';
COMMENT ON COLUMN "ops_ansible_run"."var_set_id" IS '变量集ID';
COMMENT ON COLUMN "ops_ansible_run"."extra_vars" IS '本次extraVars JSON（仅非敏感）';
COMMENT ON COLUMN "ops_ansible_run"."vars_snapshot" IS '合并后的变量快照（掩码）';
COMMENT ON COLUMN "ops_ansible_run"."timeout" IS '超时秒（10-3600）';
COMMENT ON COLUMN "ops_ansible_run"."status" IS '执行状态';
COMMENT ON COLUMN "ops_ansible_run"."exit_code" IS '进程退出码';
COMMENT ON COLUMN "ops_ansible_run"."output" IS '合并输出（截断≤256KB，已掩码）';
COMMENT ON COLUMN "ops_ansible_run"."output_truncated" IS '输出是否截断（1 是 0 否）';
COMMENT ON COLUMN "ops_ansible_run"."host_summary" IS 'PLAY RECAP 摘要JSON';
COMMENT ON COLUMN "ops_ansible_run"."error" IS '失败/超时/取消原因';
COMMENT ON COLUMN "ops_ansible_run"."operator_id" IS '操作人ID';
COMMENT ON COLUMN "ops_ansible_run"."operator_name" IS '操作人用户名';
COMMENT ON COLUMN "ops_ansible_run"."started_at" IS '开始';
COMMENT ON COLUMN "ops_ansible_run"."finished_at" IS '结束';
COMMENT ON COLUMN "ops_ansible_run"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_ansible_run"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_ansible_run"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_ansible_run"."remark" IS '备注';
CREATE INDEX idx_ar_playbook ON public.ops_ansible_run USING btree (playbook_id);
CREATE INDEX idx_ar_status ON public.ops_ansible_run USING btree (status);
CREATE UNIQUE INDEX uk_ansible_run_no ON public.ops_ansible_run USING btree (run_no);

DROP TABLE IF EXISTS "ops_asset_discovery_result" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_asset_discovery_result_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_asset_discovery_result" (
    "task_id" bigint NOT NULL,
    "ip" character varying(64),
    "model_type" character varying(32),
    "name" character varying(128),
    "status" character varying(16) DEFAULT 'new'::character varying,
    "detail" text,
    "asset_id" integer DEFAULT 0,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_asset_discovery_result_id_seq" OWNED BY "ops_asset_discovery_result"."id";
ALTER TABLE "ops_asset_discovery_result" ALTER COLUMN "id" SET DEFAULT nextval('ops_asset_discovery_result_id_seq'::regclass);
COMMENT ON COLUMN "ops_asset_discovery_result"."task_id" IS '发现任务ID';
COMMENT ON COLUMN "ops_asset_discovery_result"."ip" IS '发现的IP';
COMMENT ON COLUMN "ops_asset_discovery_result"."model_type" IS '推测资产模型类型';
COMMENT ON COLUMN "ops_asset_discovery_result"."name" IS '资产名称';
COMMENT ON COLUMN "ops_asset_discovery_result"."status" IS '结果状态 new/updated/skipped/imported';
COMMENT ON COLUMN "ops_asset_discovery_result"."detail" IS '发现详情（JSON）';
COMMENT ON COLUMN "ops_asset_discovery_result"."asset_id" IS '导入后的资产ID（0 表示未导入）';
COMMENT ON COLUMN "ops_asset_discovery_result"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_asset_discovery_result"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_asset_discovery_result"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_asset_discovery_result"."remark" IS '备注';
CREATE INDEX idx_ops_asset_discovery_result_ip ON public.ops_asset_discovery_result USING btree (ip);
CREATE INDEX idx_ops_asset_discovery_result_task_id ON public.ops_asset_discovery_result USING btree (task_id);

DROP TABLE IF EXISTS "ops_asset_discovery_task" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_asset_discovery_task_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_asset_discovery_task" (
    "source" character varying(16) NOT NULL,
    "target_config" text,
    "status" character varying(16) DEFAULT 'running'::character varying,
    "found_count" integer DEFAULT 0,
    "started_at" bigint DEFAULT 0,
    "finished_at" bigint DEFAULT 0,
    "error" character varying(1000),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_asset_discovery_task_id_seq" OWNED BY "ops_asset_discovery_task"."id";
ALTER TABLE "ops_asset_discovery_task" ALTER COLUMN "id" SET DEFAULT nextval('ops_asset_discovery_task_id_seq'::regclass);
COMMENT ON COLUMN "ops_asset_discovery_task"."source" IS '发现来源 ssh/network/snmp';
COMMENT ON COLUMN "ops_asset_discovery_task"."target_config" IS '发现目标配置（JSON，敏感字段需掩码返回）';
COMMENT ON COLUMN "ops_asset_discovery_task"."status" IS '任务状态';
COMMENT ON COLUMN "ops_asset_discovery_task"."found_count" IS '发现结果数';
COMMENT ON COLUMN "ops_asset_discovery_task"."started_at" IS '开始时间(Unix秒)';
COMMENT ON COLUMN "ops_asset_discovery_task"."finished_at" IS '结束时间(Unix秒)';
COMMENT ON COLUMN "ops_asset_discovery_task"."error" IS '部分失败信息';
COMMENT ON COLUMN "ops_asset_discovery_task"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_asset_discovery_task"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_asset_discovery_task"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_asset_discovery_task"."remark" IS '备注';

DROP TABLE IF EXISTS "ops_cert_alert_rule" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_cert_alert_rule_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_cert_alert_rule" (
    "name" character varying(128) NOT NULL,
    "model_types" character varying(128),
    "warning_days" integer DEFAULT 30,
    "severity" smallint DEFAULT 2,
    "cooldown_sec" integer DEFAULT 86400,
    "silence_until" bigint DEFAULT 0,
    "muted" character varying(1) DEFAULT '0'::character varying,
    "channel_ids" character varying(255),
    "enabled" character varying(1) DEFAULT '1'::character varying,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_cert_alert_rule_id_seq" OWNED BY "ops_cert_alert_rule"."id";
ALTER TABLE "ops_cert_alert_rule" ALTER COLUMN "id" SET DEFAULT nextval('ops_cert_alert_rule_id_seq'::regclass);
COMMENT ON COLUMN "ops_cert_alert_rule"."name" IS '规则名称';
COMMENT ON COLUMN "ops_cert_alert_rule"."model_types" IS '监控的资产模型类型(逗号分隔，如 ssl,domain；空为所有含到期时间的资产)';
COMMENT ON COLUMN "ops_cert_alert_rule"."warning_days" IS '剩余天数小于等于该值触发预警';
COMMENT ON COLUMN "ops_cert_alert_rule"."severity" IS '级别（1 紧急 2 警告 3 提醒）；已过期一律按紧急';
COMMENT ON COLUMN "ops_cert_alert_rule"."cooldown_sec" IS '重复提醒冷却(秒)，证书类默认一天一次';
COMMENT ON COLUMN "ops_cert_alert_rule"."silence_until" IS '静默截止时间(Unix秒)，0 表示不静默';
COMMENT ON COLUMN "ops_cert_alert_rule"."muted" IS '静音（1 只记录事件不通知 0 正常）';
COMMENT ON COLUMN "ops_cert_alert_rule"."channel_ids" IS '通知渠道ID列表(逗号分隔)';
COMMENT ON COLUMN "ops_cert_alert_rule"."enabled" IS '启用状态（1 启用 0 停用）';
COMMENT ON COLUMN "ops_cert_alert_rule"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_cert_alert_rule"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_cert_alert_rule"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_cert_alert_rule"."remark" IS '备注';

DROP TABLE IF EXISTS "ops_cert_deploy_task" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_cert_deploy_task_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_cert_deploy_task" (
    "asset_id" bigint NOT NULL,
    "target_instance_id" integer NOT NULL,
    "cert_path" character varying(512) NOT NULL,
    "key_path" character varying(512) NOT NULL,
    "remote_cert_path" character varying(512) NOT NULL,
    "remote_key_path" character varying(512) NOT NULL,
    "reload_command" character varying(512),
    "preview_commands" text,
    "status" character varying(16) DEFAULT 'preview'::character varying,
    "operator" character varying(32),
    "error" character varying(1000),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_cert_deploy_task_id_seq" OWNED BY "ops_cert_deploy_task"."id";
ALTER TABLE "ops_cert_deploy_task" ALTER COLUMN "id" SET DEFAULT nextval('ops_cert_deploy_task_id_seq'::regclass);
COMMENT ON COLUMN "ops_cert_deploy_task"."asset_id" IS 'SSL资产ID';
COMMENT ON COLUMN "ops_cert_deploy_task"."target_instance_id" IS '目标主机ID';
COMMENT ON COLUMN "ops_cert_deploy_task"."cert_path" IS '本地证书相对路径';
COMMENT ON COLUMN "ops_cert_deploy_task"."key_path" IS '本地私钥相对路径';
COMMENT ON COLUMN "ops_cert_deploy_task"."remote_cert_path" IS '远端证书路径';
COMMENT ON COLUMN "ops_cert_deploy_task"."remote_key_path" IS '远端私钥路径';
COMMENT ON COLUMN "ops_cert_deploy_task"."reload_command" IS '重载命令(白名单)';
COMMENT ON COLUMN "ops_cert_deploy_task"."preview_commands" IS '预览命令列表(JSON)';
COMMENT ON COLUMN "ops_cert_deploy_task"."status" IS '任务状态';
COMMENT ON COLUMN "ops_cert_deploy_task"."operator" IS '操作人ID';
COMMENT ON COLUMN "ops_cert_deploy_task"."error" IS '失败原因';
COMMENT ON COLUMN "ops_cert_deploy_task"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_cert_deploy_task"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_cert_deploy_task"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_cert_deploy_task"."remark" IS '备注';
CREATE INDEX idx_ops_cert_deploy_task_asset_id ON public.ops_cert_deploy_task USING btree (asset_id);

DROP TABLE IF EXISTS "ops_cert_issue_task" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_cert_issue_task_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_cert_issue_task" (
    "domains" character varying(512) NOT NULL,
    "provider" character varying(32) NOT NULL,
    "email" character varying(128),
    "status" character varying(16) DEFAULT 'pending'::character varying,
    "cert_path" character varying(512),
    "key_path" character varying(512),
    "not_before" bigint DEFAULT 0,
    "expired_at" bigint DEFAULT 0,
    "error" character varying(1000),
    "asset_id" integer DEFAULT 0,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_cert_issue_task_id_seq" OWNED BY "ops_cert_issue_task"."id";
ALTER TABLE "ops_cert_issue_task" ALTER COLUMN "id" SET DEFAULT nextval('ops_cert_issue_task_id_seq'::regclass);
COMMENT ON COLUMN "ops_cert_issue_task"."domains" IS '域名列表(逗号分隔)';
COMMENT ON COLUMN "ops_cert_issue_task"."provider" IS 'DNS provider cloudflare/aliyun';
COMMENT ON COLUMN "ops_cert_issue_task"."email" IS 'ACME 账户邮箱';
COMMENT ON COLUMN "ops_cert_issue_task"."status" IS '任务状态';
COMMENT ON COLUMN "ops_cert_issue_task"."cert_path" IS '证书相对路径(不存内容)';
COMMENT ON COLUMN "ops_cert_issue_task"."key_path" IS '私钥相对路径(不存内容)';
COMMENT ON COLUMN "ops_cert_issue_task"."not_before" IS '生效时间(Unix秒)';
COMMENT ON COLUMN "ops_cert_issue_task"."expired_at" IS '到期时间(Unix秒)';
COMMENT ON COLUMN "ops_cert_issue_task"."error" IS '失败原因';
COMMENT ON COLUMN "ops_cert_issue_task"."asset_id" IS '关联SSL资产ID';
COMMENT ON COLUMN "ops_cert_issue_task"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_cert_issue_task"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_cert_issue_task"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_cert_issue_task"."remark" IS '备注';

DROP TABLE IF EXISTS "ops_cmdb_asset" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_cmdb_asset_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_cmdb_asset" (
    "model_type" character varying(32) NOT NULL,
    "name" character varying(128) NOT NULL,
    "sn" character varying(128),
    "ip" character varying(64),
    "status" smallint DEFAULT 1,
    "owner" character varying(64),
    "provider" character varying(128),
    "location" character varying(128),
    "expired_at" timestamp with time zone,
    "attrs" text,
    "source" character varying(32) DEFAULT 'manual'::character varying,
    "instance_id" integer DEFAULT 0,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_cmdb_asset_id_seq" OWNED BY "ops_cmdb_asset"."id";
ALTER TABLE "ops_cmdb_asset" ALTER COLUMN "id" SET DEFAULT nextval('ops_cmdb_asset_id_seq'::regclass);
COMMENT ON COLUMN "ops_cmdb_asset"."model_type" IS '资产模型类型';
COMMENT ON COLUMN "ops_cmdb_asset"."name" IS '资产名称';
COMMENT ON COLUMN "ops_cmdb_asset"."sn" IS '资产编号';
COMMENT ON COLUMN "ops_cmdb_asset"."ip" IS 'IP地址（域名/证书可为空）';
COMMENT ON COLUMN "ops_cmdb_asset"."status" IS '生命周期（1采购 2上架 3运行 4维护 5退役）';
COMMENT ON COLUMN "ops_cmdb_asset"."owner" IS '负责人';
COMMENT ON COLUMN "ops_cmdb_asset"."provider" IS '供应商/云厂商';
COMMENT ON COLUMN "ops_cmdb_asset"."location" IS '机房/区域';
COMMENT ON COLUMN "ops_cmdb_asset"."expired_at" IS '到期时间（域名/证书）';
COMMENT ON COLUMN "ops_cmdb_asset"."attrs" IS '模型专属属性（JSON字符串）';
COMMENT ON COLUMN "ops_cmdb_asset"."source" IS '来源（manual 手动 import 主机导入）';
COMMENT ON COLUMN "ops_cmdb_asset"."instance_id" IS '来源主机ID（导入资产，0 表示无）';
COMMENT ON COLUMN "ops_cmdb_asset"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_cmdb_asset"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_cmdb_asset"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_cmdb_asset"."remark" IS '备注';
CREATE INDEX idx_cmdb_asset_ip ON public.ops_cmdb_asset USING btree (ip);
CREATE UNIQUE INDEX uk_cmdb_asset_model_name ON public.ops_cmdb_asset USING btree (model_type, name);

DROP TABLE IF EXISTS "ops_cmdb_asset_tag" CASCADE;
CREATE TABLE "ops_cmdb_asset_tag" (
    "asset_id" integer NOT NULL,
    "tag_id" integer NOT NULL
);
COMMENT ON COLUMN "ops_cmdb_asset_tag"."asset_id" IS '资产ID';
COMMENT ON COLUMN "ops_cmdb_asset_tag"."tag_id" IS '标签ID';
CREATE UNIQUE INDEX uk_cmdb_asset_tag ON public.ops_cmdb_asset_tag USING btree (asset_id, tag_id);

DROP TABLE IF EXISTS "ops_cmdb_change_log" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_cmdb_change_log_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_cmdb_change_log" (
    "asset_id" integer NOT NULL,
    "action" character varying(32) NOT NULL,
    "detail" character varying(1000),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_cmdb_change_log_id_seq" OWNED BY "ops_cmdb_change_log"."id";
ALTER TABLE "ops_cmdb_change_log" ALTER COLUMN "id" SET DEFAULT nextval('ops_cmdb_change_log_id_seq'::regclass);
COMMENT ON COLUMN "ops_cmdb_change_log"."asset_id" IS '资产ID';
COMMENT ON COLUMN "ops_cmdb_change_log"."action" IS '动作（create/update/status/import/relation/tag/delete）';
COMMENT ON COLUMN "ops_cmdb_change_log"."detail" IS '变更摘要';
COMMENT ON COLUMN "ops_cmdb_change_log"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_cmdb_change_log"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_cmdb_change_log"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_cmdb_change_log"."remark" IS '备注';
CREATE INDEX idx_cmdb_changelog_asset ON public.ops_cmdb_change_log USING btree (asset_id);

DROP TABLE IF EXISTS "ops_cmdb_relation" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_cmdb_relation_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_cmdb_relation" (
    "source_id" integer NOT NULL,
    "target_id" integer NOT NULL,
    "relation_type" character varying(32) NOT NULL,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_cmdb_relation_id_seq" OWNED BY "ops_cmdb_relation"."id";
ALTER TABLE "ops_cmdb_relation" ALTER COLUMN "id" SET DEFAULT nextval('ops_cmdb_relation_id_seq'::regclass);
COMMENT ON COLUMN "ops_cmdb_relation"."source_id" IS '源资产ID';
COMMENT ON COLUMN "ops_cmdb_relation"."target_id" IS '目标资产ID';
COMMENT ON COLUMN "ops_cmdb_relation"."relation_type" IS '关系类型';
COMMENT ON COLUMN "ops_cmdb_relation"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_cmdb_relation"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_cmdb_relation"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_cmdb_relation"."remark" IS '备注';
CREATE INDEX idx_cmdb_relation_source ON public.ops_cmdb_relation USING btree (source_id);
CREATE INDEX idx_cmdb_relation_target ON public.ops_cmdb_relation USING btree (target_id);
CREATE UNIQUE INDEX uk_cmdb_relation ON public.ops_cmdb_relation USING btree (source_id, target_id, relation_type);

DROP TABLE IF EXISTS "ops_cmdb_subnet" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_cmdb_subnet_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_cmdb_subnet" (
    "name" character varying(64) NOT NULL,
    "cidr" character varying(64) NOT NULL,
    "gateway" character varying(64),
    "vlan" character varying(32),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_cmdb_subnet_id_seq" OWNED BY "ops_cmdb_subnet"."id";
ALTER TABLE "ops_cmdb_subnet" ALTER COLUMN "id" SET DEFAULT nextval('ops_cmdb_subnet_id_seq'::regclass);
COMMENT ON COLUMN "ops_cmdb_subnet"."name" IS '网段名称';
COMMENT ON COLUMN "ops_cmdb_subnet"."cidr" IS 'CIDR，如 10.0.1.0/24';
COMMENT ON COLUMN "ops_cmdb_subnet"."gateway" IS '网关';
COMMENT ON COLUMN "ops_cmdb_subnet"."vlan" IS 'VLAN';
COMMENT ON COLUMN "ops_cmdb_subnet"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_cmdb_subnet"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_cmdb_subnet"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_cmdb_subnet"."remark" IS '备注';
CREATE UNIQUE INDEX uk_cmdb_subnet_name ON public.ops_cmdb_subnet USING btree (name);

DROP TABLE IF EXISTS "ops_cmdb_tag" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_cmdb_tag_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_cmdb_tag" (
    "name" character varying(64) NOT NULL,
    "color" character varying(32),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_cmdb_tag_id_seq" OWNED BY "ops_cmdb_tag"."id";
ALTER TABLE "ops_cmdb_tag" ALTER COLUMN "id" SET DEFAULT nextval('ops_cmdb_tag_id_seq'::regclass);
COMMENT ON COLUMN "ops_cmdb_tag"."name" IS '标签名称';
COMMENT ON COLUMN "ops_cmdb_tag"."color" IS '展示颜色';
COMMENT ON COLUMN "ops_cmdb_tag"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_cmdb_tag"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_cmdb_tag"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_cmdb_tag"."remark" IS '备注';
CREATE UNIQUE INDEX uk_cmdb_tag_name ON public.ops_cmdb_tag USING btree (name);

DROP TABLE IF EXISTS "ops_command_block_log" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_command_block_log_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_command_block_log" (
    "id" bigint NOT NULL,
    "session_id" character varying(64),
    "channel" smallint DEFAULT 1,
    "user_id" bigint,
    "user_name" character varying(32),
    "instance_id" bigint,
    "instance_name" character varying(32),
    "instance_ip" character varying(32),
    "key_user" character varying(32),
    "command" character varying(1000),
    "normalized" character varying(1000),
    "rule_id" bigint,
    "rule_name" character varying(64),
    "created_at" timestamp with time zone NOT NULL
);
ALTER SEQUENCE "ops_command_block_log_id_seq" OWNED BY "ops_command_block_log"."id";
ALTER TABLE "ops_command_block_log" ALTER COLUMN "id" SET DEFAULT nextval('ops_command_block_log_id_seq'::regclass);
COMMENT ON COLUMN "ops_command_block_log"."session_id" IS '会话ID';
COMMENT ON COLUMN "ops_command_block_log"."channel" IS '接入渠道 1 SSH堡垒机 2 Web终端';
COMMENT ON COLUMN "ops_command_block_log"."user_id" IS '平台用户ID';
COMMENT ON COLUMN "ops_command_block_log"."user_name" IS '平台登录名';
COMMENT ON COLUMN "ops_command_block_log"."instance_id" IS '主机ID';
COMMENT ON COLUMN "ops_command_block_log"."instance_name" IS '主机名称';
COMMENT ON COLUMN "ops_command_block_log"."instance_ip" IS '主机IP';
COMMENT ON COLUMN "ops_command_block_log"."key_user" IS '远端登录账号';
COMMENT ON COLUMN "ops_command_block_log"."command" IS '被拦截的命令原文';
COMMENT ON COLUMN "ops_command_block_log"."normalized" IS '归一化后命中规则的形态';
COMMENT ON COLUMN "ops_command_block_log"."rule_id" IS '命中的规则ID';
COMMENT ON COLUMN "ops_command_block_log"."rule_name" IS '命中的规则名称';
COMMENT ON COLUMN "ops_command_block_log"."created_at" IS '拦截时间';
CREATE INDEX idx_ops_command_block_log_created_at ON public.ops_command_block_log USING btree (created_at);
CREATE INDEX idx_ops_command_block_log_instance_id ON public.ops_command_block_log USING btree (instance_id);
CREATE INDEX idx_ops_command_block_log_rule_id ON public.ops_command_block_log USING btree (rule_id);
CREATE INDEX idx_ops_command_block_log_session_id ON public.ops_command_block_log USING btree (session_id);
CREATE INDEX idx_ops_command_block_log_user_id ON public.ops_command_block_log USING btree (user_id);

DROP TABLE IF EXISTS "ops_config_binding" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_config_binding_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_config_binding" (
    "name" character varying(64) NOT NULL,
    "template_id" integer NOT NULL,
    "var_set_id" integer DEFAULT 0 NOT NULL,
    "target_type" character varying(8) DEFAULT 'host'::character varying NOT NULL,
    "target_ids" character varying(1000) NOT NULL,
    "remote_path" character varying(512) NOT NULL,
    "file_mode" character varying(8) DEFAULT '0644'::character varying NOT NULL,
    "file_owner" character varying(32) NOT NULL,
    "file_group" character varying(32) NOT NULL,
    "use_sudo" character varying(1) DEFAULT '0'::character varying NOT NULL,
    "backup_enabled" character varying(1) DEFAULT '1'::character varying NOT NULL,
    "backup_keep" integer DEFAULT 5 NOT NULL,
    "validate_cmd" character varying(512) NOT NULL,
    "reload_cmd" character varying(512) NOT NULL,
    "timeout" integer DEFAULT 120 NOT NULL,
    "description" character varying(500),
    "enabled" character varying(1) DEFAULT '1'::character varying NOT NULL,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_config_binding_id_seq" OWNED BY "ops_config_binding"."id";
ALTER TABLE "ops_config_binding" ALTER COLUMN "id" SET DEFAULT nextval('ops_config_binding_id_seq'::regclass);
COMMENT ON COLUMN "ops_config_binding"."name" IS '配置项名';
COMMENT ON COLUMN "ops_config_binding"."template_id" IS '模板ID';
COMMENT ON COLUMN "ops_config_binding"."var_set_id" IS '变量集ID（0 不使用）';
COMMENT ON COLUMN "ops_config_binding"."target_type" IS '目标类型 host/group';
COMMENT ON COLUMN "ops_config_binding"."target_ids" IS '规范化目标ID串（,1,5,）';
COMMENT ON COLUMN "ops_config_binding"."remote_path" IS '远端文件绝对路径';
COMMENT ON COLUMN "ops_config_binding"."file_mode" IS '文件权限';
COMMENT ON COLUMN "ops_config_binding"."file_owner" IS '属主（空=不改）';
COMMENT ON COLUMN "ops_config_binding"."file_group" IS '属组（空=不改）';
COMMENT ON COLUMN "ops_config_binding"."use_sudo" IS '使用 sudo -n（1 是 0 否）';
COMMENT ON COLUMN "ops_config_binding"."backup_enabled" IS '替换前备份（1 是 0 否）';
COMMENT ON COLUMN "ops_config_binding"."backup_keep" IS '备份保留份数';
COMMENT ON COLUMN "ops_config_binding"."validate_cmd" IS '校验命令（白名单）';
COMMENT ON COLUMN "ops_config_binding"."reload_cmd" IS '重载命令（白名单）';
COMMENT ON COLUMN "ops_config_binding"."timeout" IS '单主机超时秒';
COMMENT ON COLUMN "ops_config_binding"."description" IS '说明';
COMMENT ON COLUMN "ops_config_binding"."enabled" IS '启用状态（1 启用 0 停用）';
COMMENT ON COLUMN "ops_config_binding"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_config_binding"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_config_binding"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_config_binding"."remark" IS '备注';
CREATE INDEX idx_config_binding_enabled ON public.ops_config_binding USING btree (enabled);
CREATE INDEX idx_config_binding_template ON public.ops_config_binding USING btree (template_id);

DROP TABLE IF EXISTS "ops_config_deploy_host" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_config_deploy_host_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_config_deploy_host" (
    "task_id" integer NOT NULL,
    "instance_id" integer NOT NULL,
    "instance_name" character varying(64) NOT NULL,
    "instance_ip" character varying(64) NOT NULL,
    "port" integer DEFAULT 22 NOT NULL,
    "key_id" integer DEFAULT 0 NOT NULL,
    "key_name" character varying(64),
    "key_user" character varying(64),
    "status" character varying(16) DEFAULT 'pending'::character varying NOT NULL,
    "stage" character varying(16) NOT NULL,
    "rendered_preview" text,
    "render_hash" character varying(64),
    "vars_snapshot" text,
    "commands_preview" text,
    "backup_path" character varying(512),
    "had_original" character varying(1) DEFAULT '0'::character varying NOT NULL,
    "rolled_back" character varying(1) DEFAULT '0'::character varying NOT NULL,
    "rollback_error" character varying(1000),
    "error" character varying(1000),
    "output" text,
    "duration_ms" bigint DEFAULT 0 NOT NULL,
    "started_at" timestamp with time zone,
    "finished_at" timestamp with time zone,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_config_deploy_host_id_seq" OWNED BY "ops_config_deploy_host"."id";
ALTER TABLE "ops_config_deploy_host" ALTER COLUMN "id" SET DEFAULT nextval('ops_config_deploy_host_id_seq'::regclass);
COMMENT ON COLUMN "ops_config_deploy_host"."task_id" IS '任务ID';
COMMENT ON COLUMN "ops_config_deploy_host"."instance_id" IS '主机ID';
COMMENT ON COLUMN "ops_config_deploy_host"."instance_name" IS '主机名快照';
COMMENT ON COLUMN "ops_config_deploy_host"."instance_ip" IS 'IP快照';
COMMENT ON COLUMN "ops_config_deploy_host"."port" IS 'SSH端口';
COMMENT ON COLUMN "ops_config_deploy_host"."key_id" IS '凭证ID';
COMMENT ON COLUMN "ops_config_deploy_host"."key_name" IS '凭证名';
COMMENT ON COLUMN "ops_config_deploy_host"."key_user" IS '登录用户';
COMMENT ON COLUMN "ops_config_deploy_host"."status" IS '主机状态';
COMMENT ON COLUMN "ops_config_deploy_host"."stage" IS '最后所处阶段';
COMMENT ON COLUMN "ops_config_deploy_host"."rendered_preview" IS '掩码后的渲染内容';
COMMENT ON COLUMN "ops_config_deploy_host"."render_hash" IS '真实渲染内容sha256';
COMMENT ON COLUMN "ops_config_deploy_host"."vars_snapshot" IS '该主机掩码变量快照JSON';
COMMENT ON COLUMN "ops_config_deploy_host"."commands_preview" IS '命令步骤预览JSON';
COMMENT ON COLUMN "ops_config_deploy_host"."backup_path" IS '备份文件路径';
COMMENT ON COLUMN "ops_config_deploy_host"."had_original" IS '替换前原文件是否存在（1 是 0 否）';
COMMENT ON COLUMN "ops_config_deploy_host"."rolled_back" IS '是否已回滚成功（1 是 0 否）';
COMMENT ON COLUMN "ops_config_deploy_host"."rollback_error" IS '回滚失败原因';
COMMENT ON COLUMN "ops_config_deploy_host"."error" IS '失败原因（含阶段）';
COMMENT ON COLUMN "ops_config_deploy_host"."output" IS '步骤输出汇总（截断）';
COMMENT ON COLUMN "ops_config_deploy_host"."duration_ms" IS '耗时毫秒';
COMMENT ON COLUMN "ops_config_deploy_host"."started_at" IS '开始';
COMMENT ON COLUMN "ops_config_deploy_host"."finished_at" IS '结束';
COMMENT ON COLUMN "ops_config_deploy_host"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_config_deploy_host"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_config_deploy_host"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_config_deploy_host"."remark" IS '备注';
CREATE INDEX idx_dh_task ON public.ops_config_deploy_host USING btree (task_id);
CREATE UNIQUE INDEX uk_dh_task_instance ON public.ops_config_deploy_host USING btree (task_id, instance_id);

DROP TABLE IF EXISTS "ops_config_deploy_task" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_config_deploy_task_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_config_deploy_task" (
    "task_no" character varying(32) NOT NULL,
    "action" character varying(16) DEFAULT 'deploy'::character varying NOT NULL,
    "source_task_id" integer DEFAULT 0 NOT NULL,
    "binding_id" integer DEFAULT 0 NOT NULL,
    "template_id" integer NOT NULL,
    "template_version_id" integer NOT NULL,
    "template_version_no" integer NOT NULL,
    "ticket_id" integer DEFAULT 0 NOT NULL,
    "spec_snapshot" text NOT NULL,
    "vars_snapshot" text NOT NULL,
    "status" character varying(16) DEFAULT 'preview'::character varying NOT NULL,
    "total_hosts" integer DEFAULT 0 NOT NULL,
    "success_hosts" integer DEFAULT 0 NOT NULL,
    "fail_hosts" integer DEFAULT 0 NOT NULL,
    "rollback_started" character varying(1) DEFAULT '0'::character varying NOT NULL,
    "operator_id" integer NOT NULL,
    "operator_name" character varying(32) NOT NULL,
    "error" character varying(1000),
    "started_at" timestamp with time zone,
    "finished_at" timestamp with time zone,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_config_deploy_task_id_seq" OWNED BY "ops_config_deploy_task"."id";
ALTER TABLE "ops_config_deploy_task" ALTER COLUMN "id" SET DEFAULT nextval('ops_config_deploy_task_id_seq'::regclass);
COMMENT ON COLUMN "ops_config_deploy_task"."task_no" IS '任务号 CD<YYYYMMDD>-<id六位>';
COMMENT ON COLUMN "ops_config_deploy_task"."action" IS 'deploy 下发 / rollback 回滚';
COMMENT ON COLUMN "ops_config_deploy_task"."source_task_id" IS '回滚任务指向原下发任务ID';
COMMENT ON COLUMN "ops_config_deploy_task"."binding_id" IS '来源配置项ID';
COMMENT ON COLUMN "ops_config_deploy_task"."template_id" IS '模板ID';
COMMENT ON COLUMN "ops_config_deploy_task"."template_version_id" IS '使用的模板版本ID';
COMMENT ON COLUMN "ops_config_deploy_task"."template_version_no" IS '版本号快照';
COMMENT ON COLUMN "ops_config_deploy_task"."ticket_id" IS '关联工单ID（预留）';
COMMENT ON COLUMN "ops_config_deploy_task"."spec_snapshot" IS '配置快照JSON';
COMMENT ON COLUMN "ops_config_deploy_task"."vars_snapshot" IS '掩码后的变量快照JSON';
COMMENT ON COLUMN "ops_config_deploy_task"."status" IS '任务状态';
COMMENT ON COLUMN "ops_config_deploy_task"."total_hosts" IS '目标主机数';
COMMENT ON COLUMN "ops_config_deploy_task"."success_hosts" IS '成功数';
COMMENT ON COLUMN "ops_config_deploy_task"."fail_hosts" IS '失败数';
COMMENT ON COLUMN "ops_config_deploy_task"."rollback_started" IS '是否已发起回滚（1 是 0 否）';
COMMENT ON COLUMN "ops_config_deploy_task"."operator_id" IS '操作人ID';
COMMENT ON COLUMN "ops_config_deploy_task"."operator_name" IS '操作人用户名';
COMMENT ON COLUMN "ops_config_deploy_task"."error" IS '任务级失败原因';
COMMENT ON COLUMN "ops_config_deploy_task"."started_at" IS '执行开始';
COMMENT ON COLUMN "ops_config_deploy_task"."finished_at" IS '执行结束';
COMMENT ON COLUMN "ops_config_deploy_task"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_config_deploy_task"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_config_deploy_task"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_config_deploy_task"."remark" IS '备注';
CREATE INDEX idx_cdt_binding ON public.ops_config_deploy_task USING btree (binding_id);
CREATE INDEX idx_cdt_source ON public.ops_config_deploy_task USING btree (source_task_id);
CREATE INDEX idx_cdt_status ON public.ops_config_deploy_task USING btree (status);
CREATE UNIQUE INDEX uk_config_deploy_task_no ON public.ops_config_deploy_task USING btree (task_no);

DROP TABLE IF EXISTS "ops_config_template" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_config_template_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_config_template" (
    "name" character varying(64) NOT NULL,
    "category" character varying(32) NOT NULL,
    "description" character varying(500),
    "enabled" character varying(1) DEFAULT '1'::character varying NOT NULL,
    "published_version_id" integer DEFAULT 0 NOT NULL,
    "published_at" timestamp with time zone,
    "published_by" character varying(32),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_config_template_id_seq" OWNED BY "ops_config_template"."id";
ALTER TABLE "ops_config_template" ALTER COLUMN "id" SET DEFAULT nextval('ops_config_template_id_seq'::regclass);
COMMENT ON COLUMN "ops_config_template"."name" IS '模板名';
COMMENT ON COLUMN "ops_config_template"."category" IS '分类';
COMMENT ON COLUMN "ops_config_template"."description" IS '说明';
COMMENT ON COLUMN "ops_config_template"."enabled" IS '启用状态（1 启用 0 停用）';
COMMENT ON COLUMN "ops_config_template"."published_version_id" IS '当前发布版本ID';
COMMENT ON COLUMN "ops_config_template"."published_at" IS '最近发布时间';
COMMENT ON COLUMN "ops_config_template"."published_by" IS '最近发布人用户名';
COMMENT ON COLUMN "ops_config_template"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_config_template"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_config_template"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_config_template"."remark" IS '备注';
CREATE INDEX idx_config_template_enabled ON public.ops_config_template USING btree (enabled);

DROP TABLE IF EXISTS "ops_config_template_change" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_config_template_change_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_config_template_change" (
    "template_id" integer NOT NULL,
    "action" character varying(16) NOT NULL,
    "from_version_id" integer DEFAULT 0 NOT NULL,
    "from_version_no" integer DEFAULT 0 NOT NULL,
    "to_version_id" integer NOT NULL,
    "to_version_no" integer NOT NULL,
    "operator_id" integer NOT NULL,
    "operator_name" character varying(32) NOT NULL,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_config_template_change_id_seq" OWNED BY "ops_config_template_change"."id";
ALTER TABLE "ops_config_template_change" ALTER COLUMN "id" SET DEFAULT nextval('ops_config_template_change_id_seq'::regclass);
COMMENT ON COLUMN "ops_config_template_change"."template_id" IS '模板ID';
COMMENT ON COLUMN "ops_config_template_change"."action" IS 'publish 发布 / rollback 回滚';
COMMENT ON COLUMN "ops_config_template_change"."from_version_id" IS '原发布版本ID';
COMMENT ON COLUMN "ops_config_template_change"."from_version_no" IS '原发布版本号';
COMMENT ON COLUMN "ops_config_template_change"."to_version_id" IS '新发布版本ID';
COMMENT ON COLUMN "ops_config_template_change"."to_version_no" IS '新发布版本号';
COMMENT ON COLUMN "ops_config_template_change"."operator_id" IS '操作人ID';
COMMENT ON COLUMN "ops_config_template_change"."operator_name" IS '操作人用户名';
COMMENT ON COLUMN "ops_config_template_change"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_config_template_change"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_config_template_change"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_config_template_change"."remark" IS '备注';

DROP TABLE IF EXISTS "ops_config_template_version" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_config_template_version_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_config_template_version" (
    "template_id" integer NOT NULL,
    "version_no" integer NOT NULL,
    "content" text NOT NULL,
    "variable_defs" text,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_config_template_version_id_seq" OWNED BY "ops_config_template_version"."id";
ALTER TABLE "ops_config_template_version" ALTER COLUMN "id" SET DEFAULT nextval('ops_config_template_version_id_seq'::regclass);
COMMENT ON COLUMN "ops_config_template_version"."template_id" IS '模板ID';
COMMENT ON COLUMN "ops_config_template_version"."version_no" IS '版本号';
COMMENT ON COLUMN "ops_config_template_version"."content" IS '模板内容';
COMMENT ON COLUMN "ops_config_template_version"."variable_defs" IS '变量定义JSON';
COMMENT ON COLUMN "ops_config_template_version"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_config_template_version"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_config_template_version"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_config_template_version"."remark" IS '备注';
CREATE INDEX idx_ctv_template ON public.ops_config_template_version USING btree (template_id);
CREATE UNIQUE INDEX uk_ctv_template_version ON public.ops_config_template_version USING btree (template_id, version_no);

DROP TABLE IF EXISTS "ops_config_var_set" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_config_var_set_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_config_var_set" (
    "name" character varying(64) NOT NULL,
    "description" character varying(500),
    "vars" text,
    "enabled" character varying(1) DEFAULT '1'::character varying NOT NULL,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_config_var_set_id_seq" OWNED BY "ops_config_var_set"."id";
ALTER TABLE "ops_config_var_set" ALTER COLUMN "id" SET DEFAULT nextval('ops_config_var_set_id_seq'::regclass);
COMMENT ON COLUMN "ops_config_var_set"."name" IS '变量集名';
COMMENT ON COLUMN "ops_config_var_set"."description" IS '说明';
COMMENT ON COLUMN "ops_config_var_set"."vars" IS '变量JSON数组（敏感值为密文）';
COMMENT ON COLUMN "ops_config_var_set"."enabled" IS '启用状态（1 启用 0 停用）';
COMMENT ON COLUMN "ops_config_var_set"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_config_var_set"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_config_var_set"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_config_var_set"."remark" IS '备注';
CREATE INDEX idx_config_varset_enabled ON public.ops_config_var_set USING btree (enabled);

DROP TABLE IF EXISTS "ops_dangerous_command" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_dangerous_command_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_dangerous_command" (
    "name" character varying(64) NOT NULL,
    "pattern" character varying(255) NOT NULL,
    "match_type" smallint DEFAULT 1,
    "description" character varying(255),
    "is_enabled" smallint DEFAULT 1,
    "is_builtin" smallint DEFAULT 0,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_dangerous_command_id_seq" OWNED BY "ops_dangerous_command"."id";
ALTER TABLE "ops_dangerous_command" ALTER COLUMN "id" SET DEFAULT nextval('ops_dangerous_command_id_seq'::regclass);
COMMENT ON COLUMN "ops_dangerous_command"."name" IS '规则名称';
COMMENT ON COLUMN "ops_dangerous_command"."pattern" IS '匹配模式';
COMMENT ON COLUMN "ops_dangerous_command"."match_type" IS '匹配类型 1精确匹配 2前缀匹配 3正则匹配';
COMMENT ON COLUMN "ops_dangerous_command"."description" IS '描述说明';
COMMENT ON COLUMN "ops_dangerous_command"."is_enabled" IS '是否启用 0禁用 1启用';
COMMENT ON COLUMN "ops_dangerous_command"."is_builtin" IS '是否内置 0自定义 1内置';
COMMENT ON COLUMN "ops_dangerous_command"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_dangerous_command"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_dangerous_command"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_dangerous_command"."remark" IS '备注';

DROP TABLE IF EXISTS "ops_db_backup_policy" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_db_backup_policy_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_db_backup_policy" (
    "instance_id" bigint NOT NULL,
    "interval_sec" integer DEFAULT 3600 NOT NULL,
    "retain_days" integer DEFAULT 7 NOT NULL,
    "enabled" character varying(1) DEFAULT '1'::character varying,
    "last_run_at" bigint DEFAULT 0,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_db_backup_policy_id_seq" OWNED BY "ops_db_backup_policy"."id";
ALTER TABLE "ops_db_backup_policy" ALTER COLUMN "id" SET DEFAULT nextval('ops_db_backup_policy_id_seq'::regclass);
COMMENT ON COLUMN "ops_db_backup_policy"."instance_id" IS '数据库实例ID';
COMMENT ON COLUMN "ops_db_backup_policy"."interval_sec" IS '备份间隔(秒)';
COMMENT ON COLUMN "ops_db_backup_policy"."retain_days" IS '备份保留天数';
COMMENT ON COLUMN "ops_db_backup_policy"."enabled" IS '启用状态（1 启用 0 停用）';
COMMENT ON COLUMN "ops_db_backup_policy"."last_run_at" IS '上次备份时间(Unix秒)';
COMMENT ON COLUMN "ops_db_backup_policy"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_db_backup_policy"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_db_backup_policy"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_db_backup_policy"."remark" IS '备注';
CREATE INDEX idx_ops_db_backup_policy_instance_id ON public.ops_db_backup_policy USING btree (instance_id);

DROP TABLE IF EXISTS "ops_db_backup_record" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_db_backup_record_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_db_backup_record" (
    "instance_id" bigint NOT NULL,
    "instance_name" character varying(128),
    "db_type" character varying(16),
    "file_name" character varying(255) NOT NULL,
    "file_path" character varying(512) NOT NULL,
    "size_bytes" bigint DEFAULT 0,
    "status" character varying(16) DEFAULT 'running'::character varying,
    "duration_ms" bigint DEFAULT 0,
    "error_message" character varying(500),
    "operator" character varying(32),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_db_backup_record_id_seq" OWNED BY "ops_db_backup_record"."id";
ALTER TABLE "ops_db_backup_record" ALTER COLUMN "id" SET DEFAULT nextval('ops_db_backup_record_id_seq'::regclass);
COMMENT ON COLUMN "ops_db_backup_record"."instance_id" IS '数据库实例ID';
COMMENT ON COLUMN "ops_db_backup_record"."instance_name" IS '实例名称（快照）';
COMMENT ON COLUMN "ops_db_backup_record"."db_type" IS '数据库类型';
COMMENT ON COLUMN "ops_db_backup_record"."file_name" IS '备份文件名';
COMMENT ON COLUMN "ops_db_backup_record"."file_path" IS '备份文件绝对路径';
COMMENT ON COLUMN "ops_db_backup_record"."size_bytes" IS '压缩后大小(字节)';
COMMENT ON COLUMN "ops_db_backup_record"."status" IS '备份状态';
COMMENT ON COLUMN "ops_db_backup_record"."duration_ms" IS '耗时(毫秒)';
COMMENT ON COLUMN "ops_db_backup_record"."error_message" IS '失败原因';
COMMENT ON COLUMN "ops_db_backup_record"."operator" IS '触发人（手动备份时）';
COMMENT ON COLUMN "ops_db_backup_record"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_db_backup_record"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_db_backup_record"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_db_backup_record"."remark" IS '备注';
CREATE INDEX idx_ops_db_backup_record_instance_id ON public.ops_db_backup_record USING btree (instance_id);

DROP TABLE IF EXISTS "ops_db_instance" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_db_instance_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_db_instance" (
    "name" character varying(128) NOT NULL,
    "type" character varying(16) NOT NULL,
    "host" character varying(128) NOT NULL,
    "port" integer NOT NULL,
    "database_name" character varying(128),
    "username" character varying(128),
    "password" character varying(1024),
    "options" character varying(512),
    "enabled" character varying(1) DEFAULT '1'::character varying,
    "status" character varying(16) DEFAULT 'unknown'::character varying,
    "last_check_at" bigint DEFAULT 0,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_db_instance_id_seq" OWNED BY "ops_db_instance"."id";
ALTER TABLE "ops_db_instance" ALTER COLUMN "id" SET DEFAULT nextval('ops_db_instance_id_seq'::regclass);
COMMENT ON COLUMN "ops_db_instance"."name" IS '实例名称';
COMMENT ON COLUMN "ops_db_instance"."type" IS '类型 mysql/postgres/redis';
COMMENT ON COLUMN "ops_db_instance"."host" IS '主机地址';
COMMENT ON COLUMN "ops_db_instance"."port" IS '端口';
COMMENT ON COLUMN "ops_db_instance"."database_name" IS '库名（redis 可留空）';
COMMENT ON COLUMN "ops_db_instance"."username" IS '用户名（redis 可留空）';
COMMENT ON COLUMN "ops_db_instance"."password" IS '加密后的密码，严禁下发前端';
COMMENT ON COLUMN "ops_db_instance"."options" IS '扩展参数（JSON：sslmode 等）';
COMMENT ON COLUMN "ops_db_instance"."enabled" IS '启用状态（1 启用 0 停用）';
COMMENT ON COLUMN "ops_db_instance"."status" IS '最近连通性';
COMMENT ON COLUMN "ops_db_instance"."last_check_at" IS '最近连通性检查时间(Unix秒)';
COMMENT ON COLUMN "ops_db_instance"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_db_instance"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_db_instance"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_db_instance"."remark" IS '备注';
CREATE UNIQUE INDEX uk_db_instance_name ON public.ops_db_instance USING btree (name);

DROP TABLE IF EXISTS "ops_db_metric" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_db_metric_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_db_metric" (
    "instance_id" bigint NOT NULL,
    "connections" numeric(18,2) DEFAULT 0,
    "qps" numeric(18,2) DEFAULT 0,
    "slow_queries" numeric(18,2) DEFAULT 0,
    "repl_delay_sec" numeric(18,2) DEFAULT '-1'::integer,
    "role" character varying(16),
    "status" character varying(16) DEFAULT 'ok'::character varying,
    "error_message" character varying(500),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_db_metric_id_seq" OWNED BY "ops_db_metric"."id";
ALTER TABLE "ops_db_metric" ALTER COLUMN "id" SET DEFAULT nextval('ops_db_metric_id_seq'::regclass);
COMMENT ON COLUMN "ops_db_metric"."instance_id" IS '数据库实例ID';
COMMENT ON COLUMN "ops_db_metric"."connections" IS '当前连接数';
COMMENT ON COLUMN "ops_db_metric"."qps" IS '每秒查询数';
COMMENT ON COLUMN "ops_db_metric"."slow_queries" IS '慢查询累计/计数';
COMMENT ON COLUMN "ops_db_metric"."repl_delay_sec" IS '主从延迟秒（-1 表示不可用）';
COMMENT ON COLUMN "ops_db_metric"."role" IS '角色 master/slave/standalone';
COMMENT ON COLUMN "ops_db_metric"."status" IS '采集状态 ok/error';
COMMENT ON COLUMN "ops_db_metric"."error_message" IS '采集失败原因';
COMMENT ON COLUMN "ops_db_metric"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_db_metric"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_db_metric"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_db_metric"."remark" IS '备注';
CREATE INDEX idx_ops_db_metric_instance_id ON public.ops_db_metric USING btree (instance_id);

DROP TABLE IF EXISTS "ops_db_query_log" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_db_query_log_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_db_query_log" (
    "instance_id" bigint NOT NULL,
    "instance_name" character varying(128),
    "db_type" character varying(16),
    "sql_text" text,
    "rows_count" integer DEFAULT 0,
    "duration_ms" bigint DEFAULT 0,
    "success" character varying(1) DEFAULT '1'::character varying,
    "error_message" character varying(500),
    "operator" character varying(32),
    "allow_write" character varying(1) DEFAULT '0'::character varying,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_db_query_log_id_seq" OWNED BY "ops_db_query_log"."id";
ALTER TABLE "ops_db_query_log" ALTER COLUMN "id" SET DEFAULT nextval('ops_db_query_log_id_seq'::regclass);
COMMENT ON COLUMN "ops_db_query_log"."instance_id" IS '实例ID';
COMMENT ON COLUMN "ops_db_query_log"."instance_name" IS '实例名称（快照）';
COMMENT ON COLUMN "ops_db_query_log"."db_type" IS '数据库类型';
COMMENT ON COLUMN "ops_db_query_log"."sql_text" IS '执行的语句';
COMMENT ON COLUMN "ops_db_query_log"."rows_count" IS '返回行数';
COMMENT ON COLUMN "ops_db_query_log"."duration_ms" IS '耗时(毫秒)';
COMMENT ON COLUMN "ops_db_query_log"."success" IS '是否成功（1 成功 0 失败）';
COMMENT ON COLUMN "ops_db_query_log"."error_message" IS '失败或被拒原因';
COMMENT ON COLUMN "ops_db_query_log"."operator" IS '操作人ID';
COMMENT ON COLUMN "ops_db_query_log"."allow_write" IS '是否允许写操作';
COMMENT ON COLUMN "ops_db_query_log"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_db_query_log"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_db_query_log"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_db_query_log"."remark" IS '备注';
CREATE INDEX idx_ops_db_query_log_instance_id ON public.ops_db_query_log USING btree (instance_id);

DROP TABLE IF EXISTS "ops_execution_hosts" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_execution_hosts_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_execution_hosts" (
    "id" bigint NOT NULL,
    "execution_id" bigint NOT NULL,
    "step_exec_id" integer DEFAULT 0,
    "instance_id" bigint NOT NULL,
    "instance_name" character varying(32) NOT NULL,
    "instance_ip" character varying(32) NOT NULL,
    "key_id" bigint NOT NULL,
    "key_name" character varying(32) NOT NULL,
    "key_user" character varying(32) NOT NULL,
    "status" smallint DEFAULT 1,
    "result" text,
    "error_msg" text,
    "started_at" timestamp with time zone,
    "finished_at" timestamp with time zone,
    "duration" integer DEFAULT 0,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone
);
ALTER SEQUENCE "ops_execution_hosts_id_seq" OWNED BY "ops_execution_hosts"."id";
ALTER TABLE "ops_execution_hosts" ALTER COLUMN "id" SET DEFAULT nextval('ops_execution_hosts_id_seq'::regclass);
COMMENT ON COLUMN "ops_execution_hosts"."execution_id" IS '执行记录ID';
COMMENT ON COLUMN "ops_execution_hosts"."step_exec_id" IS '编排步骤执行ID 0=非编排';
COMMENT ON COLUMN "ops_execution_hosts"."instance_id" IS '主机ID';
COMMENT ON COLUMN "ops_execution_hosts"."instance_name" IS '主机名称';
COMMENT ON COLUMN "ops_execution_hosts"."instance_ip" IS '主机IP';
COMMENT ON COLUMN "ops_execution_hosts"."key_id" IS '凭证ID';
COMMENT ON COLUMN "ops_execution_hosts"."key_name" IS '凭证名称';
COMMENT ON COLUMN "ops_execution_hosts"."key_user" IS '登录用户';
COMMENT ON COLUMN "ops_execution_hosts"."status" IS '状态 1待执行 2执行中 3成功 4失败 5超时 6跳过';
COMMENT ON COLUMN "ops_execution_hosts"."result" IS '执行结果输出';
COMMENT ON COLUMN "ops_execution_hosts"."error_msg" IS '错误信息';
COMMENT ON COLUMN "ops_execution_hosts"."started_at" IS '开始时间';
COMMENT ON COLUMN "ops_execution_hosts"."finished_at" IS '结束时间';
COMMENT ON COLUMN "ops_execution_hosts"."duration" IS '执行耗时(毫秒)';
CREATE INDEX idx_ops_execution_hosts_execution_id ON public.ops_execution_hosts USING btree (execution_id);
CREATE INDEX idx_ops_execution_hosts_instance_id ON public.ops_execution_hosts USING btree (instance_id);

DROP TABLE IF EXISTS "ops_group" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_group_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_group" (
    "name" character varying(32) NOT NULL,
    "parent_id" integer DEFAULT 0,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_group_id_seq" OWNED BY "ops_group"."id";
ALTER TABLE "ops_group" ALTER COLUMN "id" SET DEFAULT nextval('ops_group_id_seq'::regclass);
COMMENT ON COLUMN "ops_group"."name" IS '名称';
COMMENT ON COLUMN "ops_group"."parent_id" IS '父级ID';
COMMENT ON COLUMN "ops_group"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_group"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_group"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_group"."remark" IS '备注';

DROP TABLE IF EXISTS "ops_instance" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_instance_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_instance" (
    "instance_id" character varying(32) NOT NULL,
    "name" character varying(32) NOT NULL,
    "cpu" integer NOT NULL,
    "mem_mb" integer NOT NULL,
    "disk_gb" integer NOT NULL,
    "ip" character varying(32) NOT NULL,
    "os" character varying(32) NOT NULL,
    "status" character varying(1) DEFAULT '1'::character varying,
    "online_status" character varying(1) DEFAULT '0'::character varying,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_instance_id_seq" OWNED BY "ops_instance"."id";
ALTER TABLE "ops_instance" ALTER COLUMN "id" SET DEFAULT nextval('ops_instance_id_seq'::regclass);
COMMENT ON COLUMN "ops_instance"."instance_id" IS '实例ID';
COMMENT ON COLUMN "ops_instance"."name" IS '主机名称';
COMMENT ON COLUMN "ops_instance"."cpu" IS 'CPU核数';
COMMENT ON COLUMN "ops_instance"."mem_mb" IS '内存大小(MB)';
COMMENT ON COLUMN "ops_instance"."disk_gb" IS '磁盘大小(GB)';
COMMENT ON COLUMN "ops_instance"."ip" IS 'IP地址';
COMMENT ON COLUMN "ops_instance"."os" IS '操作系统';
COMMENT ON COLUMN "ops_instance"."status" IS '状态（1 正常 0 禁用）';
COMMENT ON COLUMN "ops_instance"."online_status" IS '在线状态（1 在线 0 离线）';
COMMENT ON COLUMN "ops_instance"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_instance"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_instance"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_instance"."remark" IS '备注';

DROP TABLE IF EXISTS "ops_instance_group" CASCADE;
CREATE TABLE "ops_instance_group" (
    "instance_id" bigint NOT NULL,
    "group_id" bigint NOT NULL
);
COMMENT ON COLUMN "ops_instance_group"."instance_id" IS '实例ID';
COMMENT ON COLUMN "ops_instance_group"."group_id" IS '分组ID';

DROP TABLE IF EXISTS "ops_instance_keys" CASCADE;
CREATE TABLE "ops_instance_keys" (
    "instance_id" integer NOT NULL,
    "key_id" integer NOT NULL
);
COMMENT ON COLUMN "ops_instance_keys"."instance_id" IS '主机ID';
COMMENT ON COLUMN "ops_instance_keys"."key_id" IS '密钥ID';
CREATE INDEX idx_instance_id_key_id ON public.ops_instance_keys USING btree (instance_id, key_id);

DROP TABLE IF EXISTS "ops_key" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_key_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_key" (
    "name" character varying(128) NOT NULL,
    "user" character varying(128) NOT NULL,
    "credentials" text NOT NULL,
    "status" character varying(1) DEFAULT '1'::character varying,
    "protocol" character varying(16) NOT NULL,
    "port" integer NOT NULL,
    "type" integer NOT NULL,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_key_id_seq" OWNED BY "ops_key"."id";
ALTER TABLE "ops_key" ALTER COLUMN "id" SET DEFAULT nextval('ops_key_id_seq'::regclass);
COMMENT ON COLUMN "ops_key"."name" IS '名称';
COMMENT ON COLUMN "ops_key"."user" IS '登录用户';
COMMENT ON COLUMN "ops_key"."credentials" IS '登录凭证';
COMMENT ON COLUMN "ops_key"."status" IS '状态（1 正常 0 禁用）';
COMMENT ON COLUMN "ops_key"."protocol" IS '协议: SSH or RDP';
COMMENT ON COLUMN "ops_key"."port" IS '端口';
COMMENT ON COLUMN "ops_key"."type" IS '类型: 1 密码 2 秘钥';
COMMENT ON COLUMN "ops_key"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_key"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_key"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_key"."remark" IS '备注';
CREATE UNIQUE INDEX uk_name ON public.ops_key USING btree (name);

DROP TABLE IF EXISTS "ops_log_alert_rule" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_log_alert_rule_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_log_alert_rule" (
    "name" character varying(128) NOT NULL,
    "selector" character varying(512),
    "host" character varying(64),
    "source" character varying(64),
    "keyword" character varying(255),
    "level" character varying(16),
    "window_sec" integer DEFAULT 300,
    "threshold" integer DEFAULT 10,
    "severity" smallint DEFAULT 2,
    "cooldown_sec" integer DEFAULT 300,
    "silence_until" bigint DEFAULT 0,
    "muted" character varying(1) DEFAULT '0'::character varying,
    "channel_ids" character varying(255),
    "group_by_host" character varying(1) DEFAULT '1'::character varying,
    "enabled" character varying(1) DEFAULT '1'::character varying,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_log_alert_rule_id_seq" OWNED BY "ops_log_alert_rule"."id";
ALTER TABLE "ops_log_alert_rule" ALTER COLUMN "id" SET DEFAULT nextval('ops_log_alert_rule_id_seq'::regclass);
COMMENT ON COLUMN "ops_log_alert_rule"."name" IS '规则名称';
COMMENT ON COLUMN "ops_log_alert_rule"."selector" IS '流选择器，如 {job="ops_log",host="10.0.0.1"}，为空按下方条件自动生成';
COMMENT ON COLUMN "ops_log_alert_rule"."host" IS '主机过滤（空为全部主机）';
COMMENT ON COLUMN "ops_log_alert_rule"."source" IS '业务来源标签过滤';
COMMENT ON COLUMN "ops_log_alert_rule"."keyword" IS '关键字过滤（生成 |= 过滤器）';
COMMENT ON COLUMN "ops_log_alert_rule"."level" IS '级别过滤，如 ERROR/WARN，为空不过滤';
COMMENT ON COLUMN "ops_log_alert_rule"."window_sec" IS '统计时间窗(秒)';
COMMENT ON COLUMN "ops_log_alert_rule"."threshold" IS '窗口内命中条数阈值';
COMMENT ON COLUMN "ops_log_alert_rule"."severity" IS '级别（1 紧急 2 警告 3 提醒）';
COMMENT ON COLUMN "ops_log_alert_rule"."cooldown_sec" IS '重复告警冷却(秒)';
COMMENT ON COLUMN "ops_log_alert_rule"."silence_until" IS '静默截止时间(Unix秒)，0 表示不静默';
COMMENT ON COLUMN "ops_log_alert_rule"."muted" IS '静音（1 只记录事件不通知 0 正常）';
COMMENT ON COLUMN "ops_log_alert_rule"."channel_ids" IS '通知渠道ID列表(逗号分隔)';
COMMENT ON COLUMN "ops_log_alert_rule"."group_by_host" IS '按主机分别告警（1 是 0 汇总）';
COMMENT ON COLUMN "ops_log_alert_rule"."enabled" IS '启用状态（1 启用 0 停用）';
COMMENT ON COLUMN "ops_log_alert_rule"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_log_alert_rule"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_log_alert_rule"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_log_alert_rule"."remark" IS '备注';

DROP TABLE IF EXISTS "ops_log_source" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_log_source_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_log_source" (
    "name" character varying(128) NOT NULL,
    "instance_id" integer NOT NULL,
    "instance_name" character varying(32) NOT NULL,
    "instance_ip" character varying(32) NOT NULL,
    "key_id" integer DEFAULT 0,
    "path" character varying(512) NOT NULL,
    "job" character varying(64) DEFAULT 'ops_log'::character varying,
    "source" character varying(64),
    "labels" character varying(512),
    "level_regex" character varying(255),
    "enabled" character varying(1) DEFAULT '1'::character varying,
    "interval_sec" integer DEFAULT 15,
    "timeout_sec" integer DEFAULT 20,
    "max_bytes" integer DEFAULT 0,
    "back_bytes" integer DEFAULT 0,
    "last_inode" bigint DEFAULT 0,
    "last_pos" bigint DEFAULT 0,
    "last_file" character varying(512),
    "last_lines" integer DEFAULT 0,
    "last_drop" bigint DEFAULT 0,
    "last_collect_at" timestamp with time zone,
    "last_status" smallint DEFAULT 0,
    "last_error" character varying(500),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_log_source_id_seq" OWNED BY "ops_log_source"."id";
ALTER TABLE "ops_log_source" ALTER COLUMN "id" SET DEFAULT nextval('ops_log_source_id_seq'::regclass);
COMMENT ON COLUMN "ops_log_source"."name" IS '采集任务名称';
COMMENT ON COLUMN "ops_log_source"."instance_id" IS '主机ID';
COMMENT ON COLUMN "ops_log_source"."instance_name" IS '主机名称';
COMMENT ON COLUMN "ops_log_source"."instance_ip" IS '主机IP';
COMMENT ON COLUMN "ops_log_source"."key_id" IS '采集凭证ID（0 自动选择）';
COMMENT ON COLUMN "ops_log_source"."path" IS '日志文件路径，支持 * ? 通配符';
COMMENT ON COLUMN "ops_log_source"."job" IS 'Loki job 标签';
COMMENT ON COLUMN "ops_log_source"."source" IS '业务来源标签，如 nginx/access';
COMMENT ON COLUMN "ops_log_source"."labels" IS '附加标签(JSON 对象)';
COMMENT ON COLUMN "ops_log_source"."level_regex" IS '级别提取正则（需包含捕获组），为空时用内置 ERROR/WARN/INFO 识别';
COMMENT ON COLUMN "ops_log_source"."enabled" IS '采集开关（1 启用 0 停用）';
COMMENT ON COLUMN "ops_log_source"."interval_sec" IS '采集间隔(秒)';
COMMENT ON COLUMN "ops_log_source"."timeout_sec" IS '单次拉取超时(秒)';
COMMENT ON COLUMN "ops_log_source"."max_bytes" IS '单轮最大拉取字节(0 用全局默认)';
COMMENT ON COLUMN "ops_log_source"."back_bytes" IS '首次接入回溯字节(0 用全局默认)';
COMMENT ON COLUMN "ops_log_source"."last_inode" IS '上次读取的文件 inode，用于识别轮转';
COMMENT ON COLUMN "ops_log_source"."last_pos" IS '下次读取的起始字节偏移';
COMMENT ON COLUMN "ops_log_source"."last_file" IS '上次实际读取的文件';
COMMENT ON COLUMN "ops_log_source"."last_lines" IS '上次采集行数';
COMMENT ON COLUMN "ops_log_source"."last_drop" IS '上次因限速丢弃的字节数';
COMMENT ON COLUMN "ops_log_source"."last_collect_at" IS '最近采集成功时间';
COMMENT ON COLUMN "ops_log_source"."last_status" IS '采集状态（0 未采集 1 成功 2 失败）';
COMMENT ON COLUMN "ops_log_source"."last_error" IS '最近采集失败原因';
COMMENT ON COLUMN "ops_log_source"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_log_source"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_log_source"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_log_source"."remark" IS '备注';
CREATE INDEX idx_log_source_instance ON public.ops_log_source USING btree (instance_id);

DROP TABLE IF EXISTS "ops_monitor_alert_event" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_monitor_alert_event_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_monitor_alert_event" (
    "id" bigint NOT NULL,
    "rule_id" bigint NOT NULL,
    "rule_name" character varying(128),
    "fingerprint" character varying(64) NOT NULL,
    "instance_ip" character varying(32),
    "labels" character varying(512),
    "value" numeric(18,4),
    "threshold" numeric(18,4),
    "severity" smallint DEFAULT 2,
    "status" smallint DEFAULT 1,
    "pending_since" timestamp with time zone,
    "fired_at" timestamp with time zone,
    "resolved_at" timestamp with time zone,
    "last_notify_at" timestamp with time zone,
    "notify_count" integer DEFAULT 0,
    "suppressed" integer DEFAULT 0,
    "summary" character varying(512),
    "source" character varying(16) DEFAULT 'monitor'::character varying,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "group_rule_id" bigint DEFAULT 0
);
ALTER SEQUENCE "ops_monitor_alert_event_id_seq" OWNED BY "ops_monitor_alert_event"."id";
ALTER TABLE "ops_monitor_alert_event" ALTER COLUMN "id" SET DEFAULT nextval('ops_monitor_alert_event_id_seq'::regclass);
COMMENT ON COLUMN "ops_monitor_alert_event"."rule_id" IS '规则ID';
COMMENT ON COLUMN "ops_monitor_alert_event"."rule_name" IS '规则名称（快照）';
COMMENT ON COLUMN "ops_monitor_alert_event"."fingerprint" IS '序列指纹（规则ID+标签集）';
COMMENT ON COLUMN "ops_monitor_alert_event"."instance_ip" IS '触发主机IP';
COMMENT ON COLUMN "ops_monitor_alert_event"."labels" IS '触发时的标签集';
COMMENT ON COLUMN "ops_monitor_alert_event"."value" IS '触发值';
COMMENT ON COLUMN "ops_monitor_alert_event"."threshold" IS '阈值（快照）';
COMMENT ON COLUMN "ops_monitor_alert_event"."severity" IS '级别（1 紧急 2 警告 3 提醒）';
COMMENT ON COLUMN "ops_monitor_alert_event"."status" IS '状态（1 待确认 2 告警中 3 已恢复）';
COMMENT ON COLUMN "ops_monitor_alert_event"."pending_since" IS '进入待确认时间';
COMMENT ON COLUMN "ops_monitor_alert_event"."fired_at" IS '触发时间';
COMMENT ON COLUMN "ops_monitor_alert_event"."resolved_at" IS '恢复时间';
COMMENT ON COLUMN "ops_monitor_alert_event"."last_notify_at" IS '最近通知时间（冷却判定依据）';
COMMENT ON COLUMN "ops_monitor_alert_event"."notify_count" IS '累计通知次数';
COMMENT ON COLUMN "ops_monitor_alert_event"."suppressed" IS '累计被冷却/静默抑制的次数';
COMMENT ON COLUMN "ops_monitor_alert_event"."summary" IS '告警摘要';
COMMENT ON COLUMN "ops_monitor_alert_event"."source" IS '告警来源（monitor 指标 log 日志）';
COMMENT ON COLUMN "ops_monitor_alert_event"."group_rule_id" IS '组合规则ID（0 表示普通规则触发）';
CREATE INDEX idx_ops_monitor_alert_event_fingerprint ON public.ops_monitor_alert_event USING btree (fingerprint);
CREATE INDEX idx_ops_monitor_alert_event_group_rule_id ON public.ops_monitor_alert_event USING btree (group_rule_id);
CREATE INDEX idx_ops_monitor_alert_event_last_notify_at ON public.ops_monitor_alert_event USING btree (last_notify_at);
CREATE INDEX idx_ops_monitor_alert_event_rule_id ON public.ops_monitor_alert_event USING btree (rule_id);
CREATE INDEX idx_ops_monitor_alert_event_source ON public.ops_monitor_alert_event USING btree (source);
CREATE INDEX idx_ops_monitor_alert_event_status ON public.ops_monitor_alert_event USING btree (status);

DROP TABLE IF EXISTS "ops_monitor_group_rule" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_monitor_group_rule_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_monitor_group_rule" (
    "name" character varying(128) NOT NULL,
    "logic" character varying(4) DEFAULT 'AND'::character varying,
    "rule_ids" character varying(512) NOT NULL,
    "severity" smallint DEFAULT 2,
    "for_sec" integer DEFAULT 0,
    "cooldown_sec" integer DEFAULT 300,
    "silence_until" bigint DEFAULT 0,
    "muted" character varying(1) DEFAULT '0'::character varying,
    "channel_ids" character varying(255),
    "enabled" character varying(1) DEFAULT '1'::character varying,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_monitor_group_rule_id_seq" OWNED BY "ops_monitor_group_rule"."id";
ALTER TABLE "ops_monitor_group_rule" ALTER COLUMN "id" SET DEFAULT nextval('ops_monitor_group_rule_id_seq'::regclass);
COMMENT ON COLUMN "ops_monitor_group_rule"."name" IS '组合规则名称';
COMMENT ON COLUMN "ops_monitor_group_rule"."logic" IS '聚合逻辑 AND 或 OR';
COMMENT ON COLUMN "ops_monitor_group_rule"."rule_ids" IS '子规则ID列表(逗号分隔,2-10个)';
COMMENT ON COLUMN "ops_monitor_group_rule"."severity" IS '组合告警级别(覆盖子规则)';
COMMENT ON COLUMN "ops_monitor_group_rule"."for_sec" IS '组合持续时长(秒)';
COMMENT ON COLUMN "ops_monitor_group_rule"."cooldown_sec" IS '重复告警冷却(秒)';
COMMENT ON COLUMN "ops_monitor_group_rule"."silence_until" IS '静默截止时间(Unix秒)，0 表示不静默';
COMMENT ON COLUMN "ops_monitor_group_rule"."muted" IS '静音（1 只记录事件不通知 0 正常）';
COMMENT ON COLUMN "ops_monitor_group_rule"."channel_ids" IS '通知渠道ID列表(逗号分隔)';
COMMENT ON COLUMN "ops_monitor_group_rule"."enabled" IS '启用状态（1 启用 0 停用）';
COMMENT ON COLUMN "ops_monitor_group_rule"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_monitor_group_rule"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_monitor_group_rule"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_monitor_group_rule"."remark" IS '备注';

DROP TABLE IF EXISTS "ops_monitor_notify_channel" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_monitor_notify_channel_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_monitor_notify_channel" (
    "name" character varying(128) NOT NULL,
    "type" smallint DEFAULT 1,
    "url" character varying(512) NOT NULL,
    "secret" character varying(255),
    "headers" text,
    "enabled" character varying(1) DEFAULT '1'::character varying,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_monitor_notify_channel_id_seq" OWNED BY "ops_monitor_notify_channel"."id";
ALTER TABLE "ops_monitor_notify_channel" ALTER COLUMN "id" SET DEFAULT nextval('ops_monitor_notify_channel_id_seq'::regclass);
COMMENT ON COLUMN "ops_monitor_notify_channel"."name" IS '渠道名称';
COMMENT ON COLUMN "ops_monitor_notify_channel"."type" IS '类型（1 Webhook 2 邮件 3 钉钉 4 企业微信 5 飞书）';
COMMENT ON COLUMN "ops_monitor_notify_channel"."url" IS '回调地址（邮件渠道存收件人，逗号分隔）';
COMMENT ON COLUMN "ops_monitor_notify_channel"."secret" IS 'HMAC-SHA256 签名密钥';
COMMENT ON COLUMN "ops_monitor_notify_channel"."headers" IS '自定义请求头（JSON 对象）';
COMMENT ON COLUMN "ops_monitor_notify_channel"."enabled" IS '启用状态（1 启用 0 停用）';
COMMENT ON COLUMN "ops_monitor_notify_channel"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_monitor_notify_channel"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_monitor_notify_channel"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_monitor_notify_channel"."remark" IS '备注';

DROP TABLE IF EXISTS "ops_monitor_notify_log" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_monitor_notify_log_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_monitor_notify_log" (
    "id" bigint NOT NULL,
    "event_id" bigint,
    "rule_id" bigint,
    "channel_id" bigint,
    "channel_name" character varying(128),
    "recovered" smallint DEFAULT 0,
    "payload" text,
    "status_code" integer,
    "response_body" character varying(1024),
    "attempt" integer DEFAULT 1,
    "success" smallint DEFAULT 0,
    "error_msg" character varying(512),
    "created_at" timestamp with time zone
);
ALTER SEQUENCE "ops_monitor_notify_log_id_seq" OWNED BY "ops_monitor_notify_log"."id";
ALTER TABLE "ops_monitor_notify_log" ALTER COLUMN "id" SET DEFAULT nextval('ops_monitor_notify_log_id_seq'::regclass);
COMMENT ON COLUMN "ops_monitor_notify_log"."event_id" IS '告警事件ID';
COMMENT ON COLUMN "ops_monitor_notify_log"."rule_id" IS '规则ID';
COMMENT ON COLUMN "ops_monitor_notify_log"."channel_id" IS '渠道ID';
COMMENT ON COLUMN "ops_monitor_notify_log"."channel_name" IS '渠道名称（快照）';
COMMENT ON COLUMN "ops_monitor_notify_log"."recovered" IS '事件类型（0 告警触发 1 告警恢复）';
COMMENT ON COLUMN "ops_monitor_notify_log"."payload" IS '请求体';
COMMENT ON COLUMN "ops_monitor_notify_log"."status_code" IS 'HTTP 响应码';
COMMENT ON COLUMN "ops_monitor_notify_log"."response_body" IS '响应体（截断）';
COMMENT ON COLUMN "ops_monitor_notify_log"."attempt" IS '第几次尝试';
COMMENT ON COLUMN "ops_monitor_notify_log"."success" IS '是否成功（1 成功 0 失败）';
COMMENT ON COLUMN "ops_monitor_notify_log"."error_msg" IS '失败原因';
CREATE INDEX idx_ops_monitor_notify_log_channel_id ON public.ops_monitor_notify_log USING btree (channel_id);
CREATE INDEX idx_ops_monitor_notify_log_event_id ON public.ops_monitor_notify_log USING btree (event_id);
CREATE INDEX idx_ops_monitor_notify_log_rule_id ON public.ops_monitor_notify_log USING btree (rule_id);

DROP TABLE IF EXISTS "ops_monitor_rule" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_monitor_rule_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_monitor_rule" (
    "name" character varying(128) NOT NULL,
    "metric" character varying(64),
    "prom_ql" character varying(512) NOT NULL,
    "operator" character varying(4) DEFAULT '>'::character varying,
    "threshold" numeric(18,4) DEFAULT 0,
    "severity" smallint DEFAULT 2,
    "for_sec" integer DEFAULT 0,
    "cooldown_sec" integer DEFAULT 300,
    "silence_until" bigint DEFAULT 0,
    "muted" character varying(1) DEFAULT '0'::character varying,
    "channel_ids" character varying(255),
    "enabled" character varying(1) DEFAULT '1'::character varying,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_monitor_rule_id_seq" OWNED BY "ops_monitor_rule"."id";
ALTER TABLE "ops_monitor_rule" ALTER COLUMN "id" SET DEFAULT nextval('ops_monitor_rule_id_seq'::regclass);
COMMENT ON COLUMN "ops_monitor_rule"."name" IS '规则名称';
COMMENT ON COLUMN "ops_monitor_rule"."metric" IS '指标名称（展示用）';
COMMENT ON COLUMN "ops_monitor_rule"."prom_ql" IS 'PromQL 表达式，可用 {{instance}} 占位按主机展开';
COMMENT ON COLUMN "ops_monitor_rule"."operator" IS '比较符（> >= < <= == !=），PromQL 未写比较时生效';
COMMENT ON COLUMN "ops_monitor_rule"."threshold" IS '阈值';
COMMENT ON COLUMN "ops_monitor_rule"."severity" IS '级别（1 紧急 2 警告 3 提醒）';
COMMENT ON COLUMN "ops_monitor_rule"."for_sec" IS '持续时长(秒)后才触发';
COMMENT ON COLUMN "ops_monitor_rule"."cooldown_sec" IS '重复告警冷却(秒)';
COMMENT ON COLUMN "ops_monitor_rule"."silence_until" IS '静默截止时间(Unix秒)，0 表示不静默';
COMMENT ON COLUMN "ops_monitor_rule"."muted" IS '静音（1 只记录事件不通知 0 正常）';
COMMENT ON COLUMN "ops_monitor_rule"."channel_ids" IS '通知渠道ID列表(逗号分隔)';
COMMENT ON COLUMN "ops_monitor_rule"."enabled" IS '启用状态（1 启用 0 停用）';
COMMENT ON COLUMN "ops_monitor_rule"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_monitor_rule"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_monitor_rule"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_monitor_rule"."remark" IS '备注';

DROP TABLE IF EXISTS "ops_monitor_target" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_monitor_target_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_monitor_target" (
    "instance_id" integer NOT NULL,
    "instance_name" character varying(32) NOT NULL,
    "instance_ip" character varying(32) NOT NULL,
    "key_id" integer DEFAULT 0,
    "enabled" character varying(1) DEFAULT '1'::character varying,
    "interval_sec" integer DEFAULT 60,
    "timeout_sec" integer DEFAULT 15,
    "last_collect_at" timestamp with time zone,
    "last_status" smallint DEFAULT 0,
    "last_error" character varying(500),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_monitor_target_id_seq" OWNED BY "ops_monitor_target"."id";
ALTER TABLE "ops_monitor_target" ALTER COLUMN "id" SET DEFAULT nextval('ops_monitor_target_id_seq'::regclass);
COMMENT ON COLUMN "ops_monitor_target"."instance_id" IS '主机ID';
COMMENT ON COLUMN "ops_monitor_target"."instance_name" IS '主机名称';
COMMENT ON COLUMN "ops_monitor_target"."instance_ip" IS 'IP地址';
COMMENT ON COLUMN "ops_monitor_target"."key_id" IS '采集凭证ID（0 自动选择）';
COMMENT ON COLUMN "ops_monitor_target"."enabled" IS '采集开关（1 启用 0 停用）';
COMMENT ON COLUMN "ops_monitor_target"."interval_sec" IS '采集间隔(秒)';
COMMENT ON COLUMN "ops_monitor_target"."timeout_sec" IS '采集超时(秒)';
COMMENT ON COLUMN "ops_monitor_target"."last_collect_at" IS '最近采集成功时间';
COMMENT ON COLUMN "ops_monitor_target"."last_status" IS '采集状态（0 未采集 1 成功 2 失败）';
COMMENT ON COLUMN "ops_monitor_target"."last_error" IS '最近采集失败原因';
COMMENT ON COLUMN "ops_monitor_target"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_monitor_target"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_monitor_target"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_monitor_target"."remark" IS '备注';
CREATE INDEX idx_monitor_target_instance ON public.ops_monitor_target USING btree (instance_id);

DROP TABLE IF EXISTS "ops_pipeline_steps" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_pipeline_steps_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_pipeline_steps" (
    "pipeline_id" integer NOT NULL,
    "step_name" character varying(128) NOT NULL,
    "template_id" integer NOT NULL,
    "step_order" integer DEFAULT 0,
    "parent_step_id" integer DEFAULT 0,
    "condition" character varying(255),
    "on_failure" smallint DEFAULT 1,
    "retry_count" integer DEFAULT 0,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_pipeline_steps_id_seq" OWNED BY "ops_pipeline_steps"."id";
ALTER TABLE "ops_pipeline_steps" ALTER COLUMN "id" SET DEFAULT nextval('ops_pipeline_steps_id_seq'::regclass);
COMMENT ON COLUMN "ops_pipeline_steps"."pipeline_id" IS '编排ID';
COMMENT ON COLUMN "ops_pipeline_steps"."step_name" IS '步骤名称';
COMMENT ON COLUMN "ops_pipeline_steps"."template_id" IS '任务模板ID';
COMMENT ON COLUMN "ops_pipeline_steps"."step_order" IS '执行顺序';
COMMENT ON COLUMN "ops_pipeline_steps"."parent_step_id" IS '父步骤ID 0=顶层';
COMMENT ON COLUMN "ops_pipeline_steps"."condition" IS '执行条件';
COMMENT ON COLUMN "ops_pipeline_steps"."on_failure" IS '失败策略 1终止 2跳过 3重试';
COMMENT ON COLUMN "ops_pipeline_steps"."retry_count" IS '重试次数';
COMMENT ON COLUMN "ops_pipeline_steps"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_pipeline_steps"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_pipeline_steps"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_pipeline_steps"."remark" IS '备注';
CREATE INDEX idx_ops_pipeline_steps_pipeline_id ON public.ops_pipeline_steps USING btree (pipeline_id);

DROP TABLE IF EXISTS "ops_script" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_script_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_script" (
    "name" character varying(128) NOT NULL,
    "content" text,
    "type" character varying(20) DEFAULT 'bash'::character varying,
    "remark" character varying(500),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying
);
ALTER SEQUENCE "ops_script_id_seq" OWNED BY "ops_script"."id";
ALTER TABLE "ops_script" ALTER COLUMN "id" SET DEFAULT nextval('ops_script_id_seq'::regclass);
COMMENT ON COLUMN "ops_script"."name" IS '脚本名称';
COMMENT ON COLUMN "ops_script"."content" IS '脚本内容';
COMMENT ON COLUMN "ops_script"."type" IS '脚本类型';
COMMENT ON COLUMN "ops_script"."remark" IS '备注';
COMMENT ON COLUMN "ops_script"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_script"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_script"."del_flag" IS '删除标识（0正常 1 已删除）';

DROP TABLE IF EXISTS "ops_session_record" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_session_record_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_session_record" (
    "id" bigint NOT NULL,
    "session_id" character varying(64) NOT NULL,
    "user_id" bigint NOT NULL,
    "instance_id" bigint NOT NULL,
    "instance_name" character varying(32) NOT NULL,
    "instance_ip" character varying(32) NOT NULL,
    "key_id" bigint NOT NULL,
    "key_name" character varying(32) NOT NULL,
    "key_user" character varying(32) NOT NULL,
    "start_time" timestamp with time zone NOT NULL,
    "end_time" timestamp with time zone,
    "duration" bigint DEFAULT 0,
    "status" smallint DEFAULT 1,
    "recording_file" character varying(255),
    "file_size" bigint DEFAULT 0,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone
);
ALTER SEQUENCE "ops_session_record_id_seq" OWNED BY "ops_session_record"."id";
ALTER TABLE "ops_session_record" ALTER COLUMN "id" SET DEFAULT nextval('ops_session_record_id_seq'::regclass);
COMMENT ON COLUMN "ops_session_record"."session_id" IS '会话ID';
COMMENT ON COLUMN "ops_session_record"."user_id" IS '用户ID';
COMMENT ON COLUMN "ops_session_record"."instance_id" IS '主机ID';
COMMENT ON COLUMN "ops_session_record"."instance_name" IS '主机名称';
COMMENT ON COLUMN "ops_session_record"."instance_ip" IS '主机IP';
COMMENT ON COLUMN "ops_session_record"."key_id" IS '凭证ID';
COMMENT ON COLUMN "ops_session_record"."key_name" IS '凭证名称';
COMMENT ON COLUMN "ops_session_record"."key_user" IS '登录用户';
COMMENT ON COLUMN "ops_session_record"."start_time" IS '开始时间';
COMMENT ON COLUMN "ops_session_record"."end_time" IS '结束时间';
COMMENT ON COLUMN "ops_session_record"."duration" IS '会话时长（秒）';
COMMENT ON COLUMN "ops_session_record"."status" IS '状态（1 进行中 2 已结束 3 异常中断）';
COMMENT ON COLUMN "ops_session_record"."recording_file" IS '录像文件路径';
COMMENT ON COLUMN "ops_session_record"."file_size" IS '文件大小（字节）';
CREATE INDEX idx_ops_session_record_instance_id ON public.ops_session_record USING btree (instance_id);
CREATE UNIQUE INDEX idx_ops_session_record_session_id ON public.ops_session_record USING btree (session_id);
CREATE INDEX idx_ops_session_record_start_time ON public.ops_session_record USING btree (start_time);
CREATE INDEX idx_ops_session_record_user_id ON public.ops_session_record USING btree (user_id);

DROP TABLE IF EXISTS "ops_step_executions" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_step_executions_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_step_executions" (
    "id" bigint NOT NULL,
    "execution_id" bigint NOT NULL,
    "step_id" bigint NOT NULL,
    "step_name" character varying(128) NOT NULL,
    "template_id" bigint NOT NULL,
    "status" smallint DEFAULT 1,
    "started_at" timestamp with time zone,
    "finished_at" timestamp with time zone,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone
);
ALTER SEQUENCE "ops_step_executions_id_seq" OWNED BY "ops_step_executions"."id";
ALTER TABLE "ops_step_executions" ALTER COLUMN "id" SET DEFAULT nextval('ops_step_executions_id_seq'::regclass);
COMMENT ON COLUMN "ops_step_executions"."execution_id" IS '执行记录ID';
COMMENT ON COLUMN "ops_step_executions"."step_id" IS '编排步骤ID';
COMMENT ON COLUMN "ops_step_executions"."step_name" IS '步骤名称';
COMMENT ON COLUMN "ops_step_executions"."template_id" IS '任务模板ID';
COMMENT ON COLUMN "ops_step_executions"."status" IS '状态 1待执行 2执行中 3成功 4失败 5跳过';
COMMENT ON COLUMN "ops_step_executions"."started_at" IS '开始时间';
COMMENT ON COLUMN "ops_step_executions"."finished_at" IS '结束时间';
CREATE INDEX idx_ops_step_executions_execution_id ON public.ops_step_executions USING btree (execution_id);

DROP TABLE IF EXISTS "ops_task_executions" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_task_executions_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_task_executions" (
    "id" bigint NOT NULL,
    "execution_no" character varying(64) NOT NULL,
    "name" character varying(128) NOT NULL,
    "type" smallint NOT NULL,
    "source_id" integer,
    "user_id" bigint NOT NULL,
    "user_name" character varying(32) NOT NULL,
    "status" smallint DEFAULT 1,
    "total_hosts" integer DEFAULT 0,
    "success_hosts" integer DEFAULT 0,
    "fail_hosts" integer DEFAULT 0,
    "timeout" integer DEFAULT 300,
    "content" text,
    "script_lang" character varying(32),
    "src_path" character varying(512),
    "dest_path" character varying(512),
    "started_at" timestamp with time zone,
    "finished_at" timestamp with time zone,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone
);
ALTER SEQUENCE "ops_task_executions_id_seq" OWNED BY "ops_task_executions"."id";
ALTER TABLE "ops_task_executions" ALTER COLUMN "id" SET DEFAULT nextval('ops_task_executions_id_seq'::regclass);
COMMENT ON COLUMN "ops_task_executions"."execution_no" IS '执行编号';
COMMENT ON COLUMN "ops_task_executions"."name" IS '执行名称';
COMMENT ON COLUMN "ops_task_executions"."type" IS '类型 1快速命令 2快速脚本 3快速文件 4模板执行 5编排执行';
COMMENT ON COLUMN "ops_task_executions"."source_id" IS '来源ID 模板ID/编排ID';
COMMENT ON COLUMN "ops_task_executions"."user_id" IS '执行人ID';
COMMENT ON COLUMN "ops_task_executions"."user_name" IS '执行人用户名';
COMMENT ON COLUMN "ops_task_executions"."status" IS '状态 1待执行 2执行中 3已完成 4部分失败 5全部失败 6已取消';
COMMENT ON COLUMN "ops_task_executions"."total_hosts" IS '目标主机数';
COMMENT ON COLUMN "ops_task_executions"."success_hosts" IS '成功主机数';
COMMENT ON COLUMN "ops_task_executions"."fail_hosts" IS '失败主机数';
COMMENT ON COLUMN "ops_task_executions"."timeout" IS '超时时间(秒)';
COMMENT ON COLUMN "ops_task_executions"."content" IS '执行内容(快速执行时保存)';
COMMENT ON COLUMN "ops_task_executions"."script_lang" IS '脚本语言';
COMMENT ON COLUMN "ops_task_executions"."src_path" IS '源文件路径';
COMMENT ON COLUMN "ops_task_executions"."dest_path" IS '目标文件路径';
COMMENT ON COLUMN "ops_task_executions"."started_at" IS '开始时间';
COMMENT ON COLUMN "ops_task_executions"."finished_at" IS '结束时间';
CREATE UNIQUE INDEX idx_ops_task_executions_execution_no ON public.ops_task_executions USING btree (execution_no);
CREATE INDEX idx_ops_task_executions_user_id ON public.ops_task_executions USING btree (user_id);

DROP TABLE IF EXISTS "ops_task_pipelines" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_task_pipelines_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_task_pipelines" (
    "name" character varying(128) NOT NULL,
    "description" character varying(255),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_task_pipelines_id_seq" OWNED BY "ops_task_pipelines"."id";
ALTER TABLE "ops_task_pipelines" ALTER COLUMN "id" SET DEFAULT nextval('ops_task_pipelines_id_seq'::regclass);
COMMENT ON COLUMN "ops_task_pipelines"."name" IS '编排名称';
COMMENT ON COLUMN "ops_task_pipelines"."description" IS '描述';
COMMENT ON COLUMN "ops_task_pipelines"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_task_pipelines"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_task_pipelines"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_task_pipelines"."remark" IS '备注';

DROP TABLE IF EXISTS "ops_task_templates" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_task_templates_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_task_templates" (
    "name" character varying(128) NOT NULL,
    "type" smallint NOT NULL,
    "content" text,
    "script_lang" character varying(32),
    "src_path" character varying(512),
    "dest_path" character varying(512),
    "timeout" integer DEFAULT 300,
    "key_id" integer DEFAULT 0,
    "description" character varying(255),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_task_templates_id_seq" OWNED BY "ops_task_templates"."id";
ALTER TABLE "ops_task_templates" ALTER COLUMN "id" SET DEFAULT nextval('ops_task_templates_id_seq'::regclass);
COMMENT ON COLUMN "ops_task_templates"."name" IS '模板名称';
COMMENT ON COLUMN "ops_task_templates"."type" IS '任务类型 1执行命令 2执行脚本 3分发文件';
COMMENT ON COLUMN "ops_task_templates"."content" IS '命令内容/脚本内容';
COMMENT ON COLUMN "ops_task_templates"."script_lang" IS '脚本语言 shell/python';
COMMENT ON COLUMN "ops_task_templates"."src_path" IS '源文件路径';
COMMENT ON COLUMN "ops_task_templates"."dest_path" IS '目标路径';
COMMENT ON COLUMN "ops_task_templates"."timeout" IS '超时时间(秒)';
COMMENT ON COLUMN "ops_task_templates"."key_id" IS '凭证ID 0自动选择';
COMMENT ON COLUMN "ops_task_templates"."description" IS '描述';
COMMENT ON COLUMN "ops_task_templates"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_task_templates"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_task_templates"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_task_templates"."remark" IS '备注';

DROP TABLE IF EXISTS "ops_ticket" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_ticket_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_ticket" (
    "ticket_no" character varying(32) NOT NULL,
    "type_id" integer NOT NULL,
    "type_name" character varying(64) NOT NULL,
    "title" character varying(128) NOT NULL,
    "content" text,
    "extra" text,
    "priority" character varying(8) DEFAULT 'normal'::character varying NOT NULL,
    "status" character varying(16) DEFAULT 'draft'::character varying NOT NULL,
    "applicant_id" integer NOT NULL,
    "applicant_name" character varying(32) NOT NULL,
    "flow_id" integer DEFAULT 0 NOT NULL,
    "flow_name" character varying(64),
    "round" integer DEFAULT 0 NOT NULL,
    "current_node_id" integer DEFAULT 0 NOT NULL,
    "current_node_seq" integer DEFAULT 0 NOT NULL,
    "submitted_at" timestamp with time zone,
    "approved_at" timestamp with time zone,
    "exec_started_at" timestamp with time zone,
    "completed_at" timestamp with time zone,
    "closed_at" timestamp with time zone,
    "cancelled_at" timestamp with time zone,
    "due_at" timestamp with time zone,
    "sla_hours" integer DEFAULT 0 NOT NULL,
    "need_execute" character varying(1) DEFAULT '1'::character varying NOT NULL,
    "allow_self_approve" character varying(1) DEFAULT '0'::character varying NOT NULL,
    "result" character varying(1000),
    "biz_type" character varying(32),
    "biz_id" character varying(64),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_ticket_id_seq" OWNED BY "ops_ticket"."id";
ALTER TABLE "ops_ticket" ALTER COLUMN "id" SET DEFAULT nextval('ops_ticket_id_seq'::regclass);
COMMENT ON COLUMN "ops_ticket"."ticket_no" IS '工单号';
COMMENT ON COLUMN "ops_ticket"."type_id" IS '类型ID';
COMMENT ON COLUMN "ops_ticket"."type_name" IS '类型名快照';
COMMENT ON COLUMN "ops_ticket"."title" IS '标题';
COMMENT ON COLUMN "ops_ticket"."content" IS '申请说明/详情';
COMMENT ON COLUMN "ops_ticket"."extra" IS '扩展字段JSON';
COMMENT ON COLUMN "ops_ticket"."priority" IS '优先级（low/normal/high/urgent）';
COMMENT ON COLUMN "ops_ticket"."status" IS '状态';
COMMENT ON COLUMN "ops_ticket"."applicant_id" IS '申请人用户ID';
COMMENT ON COLUMN "ops_ticket"."applicant_name" IS '申请人用户名快照';
COMMENT ON COLUMN "ops_ticket"."flow_id" IS '提交时绑定的流程ID';
COMMENT ON COLUMN "ops_ticket"."flow_name" IS '流程名快照';
COMMENT ON COLUMN "ops_ticket"."round" IS '审批轮次';
COMMENT ON COLUMN "ops_ticket"."current_node_id" IS '当前激活审批节点实例ID';
COMMENT ON COLUMN "ops_ticket"."current_node_seq" IS '当前节点序号';
COMMENT ON COLUMN "ops_ticket"."submitted_at" IS '最近一次提交时间';
COMMENT ON COLUMN "ops_ticket"."approved_at" IS '全部审批通过时间';
COMMENT ON COLUMN "ops_ticket"."exec_started_at" IS '开始执行时间';
COMMENT ON COLUMN "ops_ticket"."completed_at" IS '完成时间';
COMMENT ON COLUMN "ops_ticket"."closed_at" IS '关闭时间';
COMMENT ON COLUMN "ops_ticket"."cancelled_at" IS '取消时间';
COMMENT ON COLUMN "ops_ticket"."due_at" IS 'SLA截止时间';
COMMENT ON COLUMN "ops_ticket"."sla_hours" IS '提交时的类型SLA快照';
COMMENT ON COLUMN "ops_ticket"."need_execute" IS '提交时的类型need_execute快照';
COMMENT ON COLUMN "ops_ticket"."allow_self_approve" IS '提交时的类型allow_self_approve快照';
COMMENT ON COLUMN "ops_ticket"."result" IS '最终结果/执行结果说明';
COMMENT ON COLUMN "ops_ticket"."biz_type" IS '关联业务类型（预留）';
COMMENT ON COLUMN "ops_ticket"."biz_id" IS '关联业务主键（预留）';
COMMENT ON COLUMN "ops_ticket"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_ticket"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_ticket"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_ticket"."remark" IS '备注';
CREATE INDEX idx_ticket_applicant ON public.ops_ticket USING btree (applicant_id, status);
CREATE INDEX idx_ticket_completed ON public.ops_ticket USING btree (completed_at);
CREATE INDEX idx_ticket_created ON public.ops_ticket USING btree (created_at);
CREATE INDEX idx_ticket_due ON public.ops_ticket USING btree (status, due_at);
CREATE INDEX idx_ticket_status ON public.ops_ticket USING btree (status);
CREATE INDEX idx_ticket_type ON public.ops_ticket USING btree (type_id);
CREATE UNIQUE INDEX uk_ticket_no ON public.ops_ticket USING btree (ticket_no);

DROP TABLE IF EXISTS "ops_ticket_approval_node" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_ticket_approval_node_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_ticket_approval_node" (
    "ticket_id" integer NOT NULL,
    "round" integer NOT NULL,
    "seq" integer NOT NULL,
    "name" character varying(64) NOT NULL,
    "approve_mode" character varying(8) DEFAULT 'any'::character varying NOT NULL,
    "approver_type" character varying(8) NOT NULL,
    "approver_ids" character varying(1000) NOT NULL,
    "status" character varying(16) DEFAULT 'waiting'::character varying NOT NULL,
    "approver_id" integer DEFAULT 0 NOT NULL,
    "approver_name" character varying(32),
    "comment" character varying(1000),
    "acted_at" timestamp with time zone,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_ticket_approval_node_id_seq" OWNED BY "ops_ticket_approval_node"."id";
ALTER TABLE "ops_ticket_approval_node" ALTER COLUMN "id" SET DEFAULT nextval('ops_ticket_approval_node_id_seq'::regclass);
COMMENT ON COLUMN "ops_ticket_approval_node"."ticket_id" IS '工单ID';
COMMENT ON COLUMN "ops_ticket_approval_node"."round" IS '所属审批轮次';
COMMENT ON COLUMN "ops_ticket_approval_node"."seq" IS '本轮顺序';
COMMENT ON COLUMN "ops_ticket_approval_node"."name" IS '节点名快照';
COMMENT ON COLUMN "ops_ticket_approval_node"."approve_mode" IS '审批模式快照（any）';
COMMENT ON COLUMN "ops_ticket_approval_node"."approver_type" IS '审批人类型快照（user/role）';
COMMENT ON COLUMN "ops_ticket_approval_node"."approver_ids" IS '审批人ID串快照';
COMMENT ON COLUMN "ops_ticket_approval_node"."status" IS '节点状态';
COMMENT ON COLUMN "ops_ticket_approval_node"."approver_id" IS '实际处理人ID';
COMMENT ON COLUMN "ops_ticket_approval_node"."approver_name" IS '实际处理人用户名';
COMMENT ON COLUMN "ops_ticket_approval_node"."comment" IS '审批意见';
COMMENT ON COLUMN "ops_ticket_approval_node"."acted_at" IS '处理时间';
COMMENT ON COLUMN "ops_ticket_approval_node"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_ticket_approval_node"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_ticket_approval_node"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_ticket_approval_node"."remark" IS '备注';
CREATE INDEX idx_node_status ON public.ops_ticket_approval_node USING btree (status);
CREATE INDEX idx_node_ticket_status ON public.ops_ticket_approval_node USING btree (ticket_id, status);
CREATE UNIQUE INDEX uk_node_ticket_round_seq ON public.ops_ticket_approval_node USING btree (ticket_id, round, seq);

DROP TABLE IF EXISTS "ops_ticket_comment" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_ticket_comment_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_ticket_comment" (
    "ticket_id" integer NOT NULL,
    "user_id" integer NOT NULL,
    "user_name" character varying(32) NOT NULL,
    "content" character varying(2000) NOT NULL,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_ticket_comment_id_seq" OWNED BY "ops_ticket_comment"."id";
ALTER TABLE "ops_ticket_comment" ALTER COLUMN "id" SET DEFAULT nextval('ops_ticket_comment_id_seq'::regclass);
COMMENT ON COLUMN "ops_ticket_comment"."ticket_id" IS '工单ID';
COMMENT ON COLUMN "ops_ticket_comment"."user_id" IS '评论人ID';
COMMENT ON COLUMN "ops_ticket_comment"."user_name" IS '评论人用户名';
COMMENT ON COLUMN "ops_ticket_comment"."content" IS '内容';
COMMENT ON COLUMN "ops_ticket_comment"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_ticket_comment"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_ticket_comment"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_ticket_comment"."remark" IS '备注';
CREATE INDEX idx_comment_ticket ON public.ops_ticket_comment USING btree (ticket_id, created_at);

DROP TABLE IF EXISTS "ops_ticket_flow" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_ticket_flow_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_ticket_flow" (
    "name" character varying(64) NOT NULL,
    "description" character varying(500),
    "enabled" character varying(1) DEFAULT '1'::character varying NOT NULL,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_ticket_flow_id_seq" OWNED BY "ops_ticket_flow"."id";
ALTER TABLE "ops_ticket_flow" ALTER COLUMN "id" SET DEFAULT nextval('ops_ticket_flow_id_seq'::regclass);
COMMENT ON COLUMN "ops_ticket_flow"."name" IS '流程名称';
COMMENT ON COLUMN "ops_ticket_flow"."description" IS '说明';
COMMENT ON COLUMN "ops_ticket_flow"."enabled" IS '启用状态（1 启用 0 停用）';
COMMENT ON COLUMN "ops_ticket_flow"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_ticket_flow"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_ticket_flow"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_ticket_flow"."remark" IS '备注';

DROP TABLE IF EXISTS "ops_ticket_flow_node" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_ticket_flow_node_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_ticket_flow_node" (
    "flow_id" integer NOT NULL,
    "seq" integer NOT NULL,
    "name" character varying(64) NOT NULL,
    "approver_type" character varying(8) NOT NULL,
    "approver_ids" character varying(1000) NOT NULL,
    "approve_mode" character varying(8) DEFAULT 'any'::character varying NOT NULL,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_ticket_flow_node_id_seq" OWNED BY "ops_ticket_flow_node"."id";
ALTER TABLE "ops_ticket_flow_node" ALTER COLUMN "id" SET DEFAULT nextval('ops_ticket_flow_node_id_seq'::regclass);
COMMENT ON COLUMN "ops_ticket_flow_node"."flow_id" IS '所属流程ID';
COMMENT ON COLUMN "ops_ticket_flow_node"."seq" IS '串行顺序（1..n）';
COMMENT ON COLUMN "ops_ticket_flow_node"."name" IS '节点名称';
COMMENT ON COLUMN "ops_ticket_flow_node"."approver_type" IS '审批人类型（user/role）';
COMMENT ON COLUMN "ops_ticket_flow_node"."approver_ids" IS '规范化审批人ID串（,1,5,）';
COMMENT ON COLUMN "ops_ticket_flow_node"."approve_mode" IS '审批模式（any 或签）';
COMMENT ON COLUMN "ops_ticket_flow_node"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_ticket_flow_node"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_ticket_flow_node"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_ticket_flow_node"."remark" IS '备注';
CREATE INDEX idx_flow_node_flow ON public.ops_ticket_flow_node USING btree (flow_id);
CREATE UNIQUE INDEX uk_flow_node_seq ON public.ops_ticket_flow_node USING btree (flow_id, seq);

DROP TABLE IF EXISTS "ops_ticket_record" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_ticket_record_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_ticket_record" (
    "ticket_id" integer NOT NULL,
    "round" integer DEFAULT 0 NOT NULL,
    "node_id" integer DEFAULT 0 NOT NULL,
    "node_name" character varying(64),
    "action" character varying(24) NOT NULL,
    "from_status" character varying(16),
    "to_status" character varying(16),
    "operator_id" integer NOT NULL,
    "operator_name" character varying(32) NOT NULL,
    "comment" character varying(1000),
    "dedup_key" character varying(64) NOT NULL,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_ticket_record_id_seq" OWNED BY "ops_ticket_record"."id";
ALTER TABLE "ops_ticket_record" ALTER COLUMN "id" SET DEFAULT nextval('ops_ticket_record_id_seq'::regclass);
COMMENT ON COLUMN "ops_ticket_record"."ticket_id" IS '工单ID';
COMMENT ON COLUMN "ops_ticket_record"."round" IS '审批轮次';
COMMENT ON COLUMN "ops_ticket_record"."node_id" IS '审批节点实例ID（工单级动作为0）';
COMMENT ON COLUMN "ops_ticket_record"."node_name" IS '节点名快照';
COMMENT ON COLUMN "ops_ticket_record"."action" IS '动作';
COMMENT ON COLUMN "ops_ticket_record"."from_status" IS '动作前工单状态';
COMMENT ON COLUMN "ops_ticket_record"."to_status" IS '动作后工单状态';
COMMENT ON COLUMN "ops_ticket_record"."operator_id" IS '操作人ID';
COMMENT ON COLUMN "ops_ticket_record"."operator_name" IS '操作人用户名';
COMMENT ON COLUMN "ops_ticket_record"."comment" IS '意见/原因';
COMMENT ON COLUMN "ops_ticket_record"."dedup_key" IS '幂等键';
COMMENT ON COLUMN "ops_ticket_record"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_ticket_record"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_ticket_record"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_ticket_record"."remark" IS '备注';
CREATE INDEX idx_record_operator ON public.ops_ticket_record USING btree (operator_id, action);
CREATE INDEX idx_record_ticket ON public.ops_ticket_record USING btree (ticket_id, created_at);
CREATE UNIQUE INDEX uk_record_dedup ON public.ops_ticket_record USING btree (dedup_key);

DROP TABLE IF EXISTS "ops_ticket_type" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "ops_ticket_type_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "ops_ticket_type" (
    "code" character varying(32) NOT NULL,
    "name" character varying(64) NOT NULL,
    "description" character varying(500),
    "icon" character varying(64),
    "need_execute" character varying(1) DEFAULT '1'::character varying NOT NULL,
    "allow_self_approve" character varying(1) DEFAULT '0'::character varying NOT NULL,
    "executor" character varying(32) DEFAULT 'none'::character varying NOT NULL,
    "exec_config" text,
    "sla_hours" integer DEFAULT 0 NOT NULL,
    "flow_id" integer DEFAULT 0 NOT NULL,
    "sort" integer DEFAULT 1 NOT NULL,
    "enabled" character varying(1) DEFAULT '1'::character varying NOT NULL,
    "builtin" character varying(1) DEFAULT '0'::character varying NOT NULL,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "ops_ticket_type_id_seq" OWNED BY "ops_ticket_type"."id";
ALTER TABLE "ops_ticket_type" ALTER COLUMN "id" SET DEFAULT nextval('ops_ticket_type_id_seq'::regclass);
COMMENT ON COLUMN "ops_ticket_type"."code" IS '类型编码';
COMMENT ON COLUMN "ops_ticket_type"."name" IS '显示名';
COMMENT ON COLUMN "ops_ticket_type"."description" IS '说明';
COMMENT ON COLUMN "ops_ticket_type"."icon" IS '展示图标';
COMMENT ON COLUMN "ops_ticket_type"."need_execute" IS '审批通过后需执行（1 是 0 否）';
COMMENT ON COLUMN "ops_ticket_type"."allow_self_approve" IS '允许申请人自审（1 是 0 否）';
COMMENT ON COLUMN "ops_ticket_type"."executor" IS '执行器标识（预留）';
COMMENT ON COLUMN "ops_ticket_type"."exec_config" IS '执行器参数JSON（预留，仅保存）';
COMMENT ON COLUMN "ops_ticket_type"."sla_hours" IS 'SLA时限（小时，0不限）';
COMMENT ON COLUMN "ops_ticket_type"."flow_id" IS '绑定审批流程ID';
COMMENT ON COLUMN "ops_ticket_type"."sort" IS '排序（升序）';
COMMENT ON COLUMN "ops_ticket_type"."enabled" IS '启用状态（1 启用 0 停用）';
COMMENT ON COLUMN "ops_ticket_type"."builtin" IS '内置类型（1 是 0 否）';
COMMENT ON COLUMN "ops_ticket_type"."create_by" IS '创建人ID';
COMMENT ON COLUMN "ops_ticket_type"."update_by" IS '修改人ID';
COMMENT ON COLUMN "ops_ticket_type"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "ops_ticket_type"."remark" IS '备注';
CREATE INDEX idx_ticket_type_enabled ON public.ops_ticket_type USING btree (enabled, sort);
CREATE UNIQUE INDEX uk_ticket_type_code ON public.ops_ticket_type USING btree (code);

DROP TABLE IF EXISTS "ops_user_instance_auth" CASCADE;
CREATE TABLE "ops_user_instance_auth" (
    "user_id" integer NOT NULL,
    "instance_id" integer,
    "group_id" integer,
    "auth_type" integer NOT NULL,
    "del_flag" character varying(1) DEFAULT '0'::character varying
);
COMMENT ON COLUMN "ops_user_instance_auth"."user_id" IS '用户ID';
COMMENT ON COLUMN "ops_user_instance_auth"."instance_id" IS '主机ID';
COMMENT ON COLUMN "ops_user_instance_auth"."group_id" IS '分组ID';
COMMENT ON COLUMN "ops_user_instance_auth"."auth_type" IS '类型: 1 主机 2 分组';
COMMENT ON COLUMN "ops_user_instance_auth"."del_flag" IS '删除标识（0正常 1 已删除）';

DROP TABLE IF EXISTS "ops_user_instance_key_auth" CASCADE;
CREATE TABLE "ops_user_instance_key_auth" (
    "user_id" integer NOT NULL,
    "instance_id" integer NOT NULL,
    "group_id" integer NOT NULL,
    "key_id" integer NOT NULL,
    "auth_type" integer NOT NULL,
    "del_flag" character varying(1) DEFAULT '0'::character varying
);
COMMENT ON COLUMN "ops_user_instance_key_auth"."user_id" IS '用户ID';
COMMENT ON COLUMN "ops_user_instance_key_auth"."instance_id" IS '主机ID';
COMMENT ON COLUMN "ops_user_instance_key_auth"."group_id" IS '主机分组ID';
COMMENT ON COLUMN "ops_user_instance_key_auth"."key_id" IS '密钥ID';
COMMENT ON COLUMN "ops_user_instance_key_auth"."auth_type" IS '授权类型（1 主机 2 主机组）';
COMMENT ON COLUMN "ops_user_instance_key_auth"."del_flag" IS '删除标识（0正常 1 已删除）';

DROP TABLE IF EXISTS "sys_dept" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "sys_dept_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "sys_dept" (
    "name" character varying(32) NOT NULL,
    "parent_id" bigint,
    "order_num" integer,
    "status" boolean DEFAULT false,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "sys_dept_id_seq" OWNED BY "sys_dept"."id";
ALTER TABLE "sys_dept" ALTER COLUMN "id" SET DEFAULT nextval('sys_dept_id_seq'::regclass);
COMMENT ON COLUMN "sys_dept"."name" IS '部门名称';
COMMENT ON COLUMN "sys_dept"."parent_id" IS '父级ID';
COMMENT ON COLUMN "sys_dept"."order_num" IS '排序';
COMMENT ON COLUMN "sys_dept"."status" IS '状态（true正常 false停用）';
COMMENT ON COLUMN "sys_dept"."create_by" IS '创建人ID';
COMMENT ON COLUMN "sys_dept"."update_by" IS '修改人ID';
COMMENT ON COLUMN "sys_dept"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "sys_dept"."remark" IS '备注';

DROP TABLE IF EXISTS "sys_log" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "sys_log_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "sys_log" (
    "dept_id" bigint,
    "create_user" character varying(16),
    "method" character varying(8),
    "request_uri" character varying(255),
    "params" text,
    "resp" text,
    "ip_addr" character varying(20),
    "status_code" character(8),
    "cost_time_ms" bigint,
    "oper_module" character varying(32),
    "oper_type" character varying(32),
    "sensitive" character varying(1) DEFAULT '0'::character varying,
    "biz_code" character varying(16),
    "biz_msg" character varying(255),
    "user_agent" character varying(512),
    "operate_at" character varying(20),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "sys_log_id_seq" OWNED BY "sys_log"."id";
ALTER TABLE "sys_log" ALTER COLUMN "id" SET DEFAULT nextval('sys_log_id_seq'::regclass);
COMMENT ON COLUMN "sys_log"."dept_id" IS '创建人部门';
COMMENT ON COLUMN "sys_log"."create_user" IS '创建人用户名';
COMMENT ON COLUMN "sys_log"."method" IS '请求方法';
COMMENT ON COLUMN "sys_log"."request_uri" IS '请求地址';
COMMENT ON COLUMN "sys_log"."params" IS '请求参数';
COMMENT ON COLUMN "sys_log"."resp" IS 'resp';
COMMENT ON COLUMN "sys_log"."ip_addr" IS '请求IP';
COMMENT ON COLUMN "sys_log"."status_code" IS '响应状态码';
COMMENT ON COLUMN "sys_log"."cost_time_ms" IS '响应耗时';
COMMENT ON COLUMN "sys_log"."oper_module" IS '操作模块';
COMMENT ON COLUMN "sys_log"."oper_type" IS '操作类型（query/add/edit/delete/grant/other）';
COMMENT ON COLUMN "sys_log"."sensitive" IS '敏感操作（1 是 0 否）';
COMMENT ON COLUMN "sys_log"."biz_code" IS '业务返回码';
COMMENT ON COLUMN "sys_log"."biz_msg" IS '业务返回信息';
COMMENT ON COLUMN "sys_log"."user_agent" IS '客户端UA';
COMMENT ON COLUMN "sys_log"."operate_at" IS '操作时间(格式化)';
COMMENT ON COLUMN "sys_log"."create_by" IS '创建人ID';
COMMENT ON COLUMN "sys_log"."update_by" IS '修改人ID';
COMMENT ON COLUMN "sys_log"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "sys_log"."remark" IS '备注';
CREATE INDEX idx_sys_log_oper_module ON public.sys_log USING btree (oper_module);
CREATE INDEX idx_sys_log_oper_type ON public.sys_log USING btree (oper_type);
CREATE INDEX idx_sys_log_sensitive ON public.sys_log USING btree (sensitive);

DROP TABLE IF EXISTS "sys_login_log" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "sys_login_log_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "sys_login_log" (
    "id" bigint NOT NULL,
    "user_name" character varying(64),
    "user_id" integer DEFAULT 0,
    "result" smallint DEFAULT 0,
    "reason" character varying(255),
    "ip_addr" character varying(64),
    "location" character varying(128),
    "user_agent" character varying(512),
    "browser" character varying(64),
    "os" character varying(64),
    "platform" character varying(32),
    "dept_id" integer DEFAULT 0,
    "created_at" timestamp with time zone,
    "pwd_length" integer DEFAULT 0,
    "pwd_flags" character varying(128)
);
ALTER SEQUENCE "sys_login_log_id_seq" OWNED BY "sys_login_log"."id";
ALTER TABLE "sys_login_log" ALTER COLUMN "id" SET DEFAULT nextval('sys_login_log_id_seq'::regclass);
COMMENT ON COLUMN "sys_login_log"."user_name" IS '登录用户名';
COMMENT ON COLUMN "sys_login_log"."user_id" IS '用户ID（用户不存在时为0）';
COMMENT ON COLUMN "sys_login_log"."result" IS '结果（0 失败 1 成功 2 登出 3 待验证）';
COMMENT ON COLUMN "sys_login_log"."reason" IS '失败原因';
COMMENT ON COLUMN "sys_login_log"."ip_addr" IS '来源IP';
COMMENT ON COLUMN "sys_login_log"."location" IS '来源IP归属（预留）';
COMMENT ON COLUMN "sys_login_log"."user_agent" IS '客户端UA';
COMMENT ON COLUMN "sys_login_log"."browser" IS '浏览器';
COMMENT ON COLUMN "sys_login_log"."os" IS '操作系统';
COMMENT ON COLUMN "sys_login_log"."platform" IS '登录端（web/bastion）';
COMMENT ON COLUMN "sys_login_log"."dept_id" IS '部门ID';
COMMENT ON COLUMN "sys_login_log"."created_at" IS '登录时间';
COMMENT ON COLUMN "sys_login_log"."pwd_length" IS '本次提交口令的字符数（仅失败记录，明文不入库）';
COMMENT ON COLUMN "sys_login_log"."pwd_flags" IS '口令特征标记（首尾含空格/含全角字符等，不可还原为明文）';
CREATE INDEX idx_sys_login_log_created_at ON public.sys_login_log USING btree (created_at);
CREATE INDEX idx_sys_login_log_ip_addr ON public.sys_login_log USING btree (ip_addr);
CREATE INDEX idx_sys_login_log_result ON public.sys_login_log USING btree (result);
CREATE INDEX idx_sys_login_log_user_name ON public.sys_login_log USING btree (user_name);

DROP TABLE IF EXISTS "sys_menu" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "sys_menu_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "sys_menu" (
    "name" character varying(64) NOT NULL,
    "parent_id" integer,
    "order_num" integer,
    "path" character varying(200),
    "component" character varying(255),
    "is_affix" boolean,
    "is_iframe" boolean,
    "is_link" boolean,
    "keep_alive" boolean,
    "type" character(1),
    "is_hide" boolean,
    "status" boolean DEFAULT false,
    "url" character varying(128) DEFAULT NULL::character varying,
    "perms" character varying(100),
    "icon" character varying(100),
    "request_url" character varying(100),
    "request_method" character varying(10),
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "sys_menu_id_seq" OWNED BY "sys_menu"."id";
ALTER TABLE "sys_menu" ALTER COLUMN "id" SET DEFAULT nextval('sys_menu_id_seq'::regclass);
COMMENT ON COLUMN "sys_menu"."name" IS '菜单名称';
COMMENT ON COLUMN "sys_menu"."parent_id" IS '父菜单ID';
COMMENT ON COLUMN "sys_menu"."order_num" IS '显示顺序';
COMMENT ON COLUMN "sys_menu"."path" IS '路由地址';
COMMENT ON COLUMN "sys_menu"."component" IS '组件路径';
COMMENT ON COLUMN "sys_menu"."is_affix" IS '是否固定（1 是 0 否）';
COMMENT ON COLUMN "sys_menu"."is_iframe" IS '是否为内链（1是 0否）';
COMMENT ON COLUMN "sys_menu"."is_link" IS '是否为外链（1是 0否）';
COMMENT ON COLUMN "sys_menu"."keep_alive" IS '是否缓存（true缓存 false不缓存）';
COMMENT ON COLUMN "sys_menu"."type" IS '菜单类型（M目录 C菜单 F按钮）';
COMMENT ON COLUMN "sys_menu"."is_hide" IS '是否隐藏（1隐藏 0显示）';
COMMENT ON COLUMN "sys_menu"."status" IS '菜单状态（1正常 0停用）';
COMMENT ON COLUMN "sys_menu"."url" IS '外链地址';
COMMENT ON COLUMN "sys_menu"."perms" IS '权限标识';
COMMENT ON COLUMN "sys_menu"."icon" IS '菜单图标';
COMMENT ON COLUMN "sys_menu"."request_url" IS '接口请求地址';
COMMENT ON COLUMN "sys_menu"."request_method" IS '接口请求方法';
COMMENT ON COLUMN "sys_menu"."create_by" IS '创建人ID';
COMMENT ON COLUMN "sys_menu"."update_by" IS '修改人ID';
COMMENT ON COLUMN "sys_menu"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "sys_menu"."remark" IS '备注';

DROP TABLE IF EXISTS "sys_role" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "sys_role_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "sys_role" (
    "name" character varying(255) NOT NULL,
    "order_num" integer DEFAULT 1,
    "status" character varying(1) DEFAULT '1'::character varying,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "sys_role_id_seq" OWNED BY "sys_role"."id";
ALTER TABLE "sys_role" ALTER COLUMN "id" SET DEFAULT nextval('sys_role_id_seq'::regclass);
COMMENT ON COLUMN "sys_role"."name" IS '角色名称';
COMMENT ON COLUMN "sys_role"."order_num" IS '排序';
COMMENT ON COLUMN "sys_role"."status" IS '状态（0：禁用，1：正常）';
COMMENT ON COLUMN "sys_role"."create_by" IS '创建人ID';
COMMENT ON COLUMN "sys_role"."update_by" IS '修改人ID';
COMMENT ON COLUMN "sys_role"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "sys_role"."remark" IS '备注';

DROP TABLE IF EXISTS "sys_role_menu" CASCADE;
CREATE TABLE "sys_role_menu" (
    "role_id" integer NOT NULL,
    "menu_id" integer NOT NULL
);

DROP TABLE IF EXISTS "sys_user" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "sys_user_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "sys_user" (
    "dept_id" bigint NOT NULL,
    "user_name" character varying(32) NOT NULL,
    "nick_name" character varying(32),
    "email" character varying(64),
    "phone" character varying(16),
    "sex" smallint,
    "avatar" character varying(255),
    "password" character varying(512) NOT NULL,
    "status" character varying(1) DEFAULT '0'::character varying,
    "login_ip" character varying(128),
    "login_date" timestamp with time zone,
    "totp_secret" character varying(512),
    "totp_enabled" smallint DEFAULT 0,
    "recovery_codes" text,
    "id" bigint NOT NULL,
    "created_at" timestamp with time zone,
    "updated_at" timestamp with time zone,
    "create_by" character varying(32),
    "update_by" character varying(32),
    "del_flag" character varying(1) DEFAULT '0'::character varying,
    "remark" character varying(500)
);
ALTER SEQUENCE "sys_user_id_seq" OWNED BY "sys_user"."id";
ALTER TABLE "sys_user" ALTER COLUMN "id" SET DEFAULT nextval('sys_user_id_seq'::regclass);
COMMENT ON COLUMN "sys_user"."dept_id" IS '部门ID';
COMMENT ON COLUMN "sys_user"."user_name" IS '用户名';
COMMENT ON COLUMN "sys_user"."nick_name" IS '昵称';
COMMENT ON COLUMN "sys_user"."email" IS '邮箱';
COMMENT ON COLUMN "sys_user"."phone" IS '电话';
COMMENT ON COLUMN "sys_user"."sex" IS '性别（0男 1女 2未知）';
COMMENT ON COLUMN "sys_user"."avatar" IS '头像地址';
COMMENT ON COLUMN "sys_user"."password" IS '密码';
COMMENT ON COLUMN "sys_user"."status" IS '帐号状态（1正常 0停用）';
COMMENT ON COLUMN "sys_user"."login_ip" IS '登录IP';
COMMENT ON COLUMN "sys_user"."login_date" IS '登录时间';
COMMENT ON COLUMN "sys_user"."totp_secret" IS 'TOTP密钥（加密存储）';
COMMENT ON COLUMN "sys_user"."totp_enabled" IS 'MFA状态（0未绑定 1已启用）';
COMMENT ON COLUMN "sys_user"."recovery_codes" IS '一次性恢复码（bcrypt哈希JSON数组）';
COMMENT ON COLUMN "sys_user"."create_by" IS '创建人ID';
COMMENT ON COLUMN "sys_user"."update_by" IS '修改人ID';
COMMENT ON COLUMN "sys_user"."del_flag" IS '删除标识（0正常 1 已删除）';
COMMENT ON COLUMN "sys_user"."remark" IS '备注';

DROP TABLE IF EXISTS "sys_user_role" CASCADE;
CREATE TABLE "sys_user_role" (
    "user_id" bigint NOT NULL,
    "role_id" bigint NOT NULL
);
COMMENT ON COLUMN "sys_user_role"."user_id" IS '用户ID';
COMMENT ON COLUMN "sys_user_role"."role_id" IS '角色ID';

DROP TABLE IF EXISTS "sys_user_token" CASCADE;
CREATE SEQUENCE IF NOT EXISTS "sys_user_token_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;
CREATE TABLE "sys_user_token" (
    "id" bigint NOT NULL,
    "user_id" bigint,
    "token" text,
    "created_at" timestamp with time zone,
    "expire_at" timestamp with time zone
);
ALTER SEQUENCE "sys_user_token_id_seq" OWNED BY "sys_user_token"."id";
ALTER TABLE "sys_user_token" ALTER COLUMN "id" SET DEFAULT nextval('sys_user_token_id_seq'::regclass);

-- 主键 / 唯一约束
ALTER TABLE "casbin_rule" ADD CONSTRAINT "casbin_rule_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_ansible_playbook" ADD CONSTRAINT "ops_ansible_playbook_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_ansible_playbook_version" ADD CONSTRAINT "ops_ansible_playbook_version_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_ansible_run" ADD CONSTRAINT "ops_ansible_run_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_asset_discovery_result" ADD CONSTRAINT "ops_asset_discovery_result_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_asset_discovery_task" ADD CONSTRAINT "ops_asset_discovery_task_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_cert_alert_rule" ADD CONSTRAINT "ops_cert_alert_rule_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_cert_deploy_task" ADD CONSTRAINT "ops_cert_deploy_task_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_cert_issue_task" ADD CONSTRAINT "ops_cert_issue_task_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_cmdb_asset" ADD CONSTRAINT "ops_cmdb_asset_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_cmdb_change_log" ADD CONSTRAINT "ops_cmdb_change_log_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_cmdb_relation" ADD CONSTRAINT "ops_cmdb_relation_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_cmdb_subnet" ADD CONSTRAINT "ops_cmdb_subnet_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_cmdb_tag" ADD CONSTRAINT "ops_cmdb_tag_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_command_block_log" ADD CONSTRAINT "ops_command_block_log_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_config_binding" ADD CONSTRAINT "ops_config_binding_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_config_deploy_host" ADD CONSTRAINT "ops_config_deploy_host_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_config_deploy_task" ADD CONSTRAINT "ops_config_deploy_task_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_config_template" ADD CONSTRAINT "ops_config_template_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_config_template_change" ADD CONSTRAINT "ops_config_template_change_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_config_template_version" ADD CONSTRAINT "ops_config_template_version_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_config_var_set" ADD CONSTRAINT "ops_config_var_set_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_dangerous_command" ADD CONSTRAINT "ops_dangerous_command_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_db_backup_policy" ADD CONSTRAINT "ops_db_backup_policy_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_db_backup_record" ADD CONSTRAINT "ops_db_backup_record_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_db_instance" ADD CONSTRAINT "ops_db_instance_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_db_metric" ADD CONSTRAINT "ops_db_metric_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_db_query_log" ADD CONSTRAINT "ops_db_query_log_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_execution_hosts" ADD CONSTRAINT "ops_execution_hosts_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_group" ADD CONSTRAINT "ops_group_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_group" ADD CONSTRAINT "uni_ops_group_name" UNIQUE (name);
ALTER TABLE "ops_instance" ADD CONSTRAINT "ops_instance_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_instance" ADD CONSTRAINT "uni_ops_instance_name" UNIQUE (name);
ALTER TABLE "ops_key" ADD CONSTRAINT "ops_key_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_log_alert_rule" ADD CONSTRAINT "ops_log_alert_rule_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_log_source" ADD CONSTRAINT "ops_log_source_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_monitor_alert_event" ADD CONSTRAINT "ops_monitor_alert_event_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_monitor_group_rule" ADD CONSTRAINT "ops_monitor_group_rule_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_monitor_notify_channel" ADD CONSTRAINT "ops_monitor_notify_channel_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_monitor_notify_log" ADD CONSTRAINT "ops_monitor_notify_log_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_monitor_rule" ADD CONSTRAINT "ops_monitor_rule_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_monitor_target" ADD CONSTRAINT "ops_monitor_target_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_pipeline_steps" ADD CONSTRAINT "ops_pipeline_steps_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_script" ADD CONSTRAINT "ops_script_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_session_record" ADD CONSTRAINT "ops_session_record_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_step_executions" ADD CONSTRAINT "ops_step_executions_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_task_executions" ADD CONSTRAINT "ops_task_executions_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_task_pipelines" ADD CONSTRAINT "ops_task_pipelines_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_task_templates" ADD CONSTRAINT "ops_task_templates_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_ticket" ADD CONSTRAINT "ops_ticket_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_ticket_approval_node" ADD CONSTRAINT "ops_ticket_approval_node_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_ticket_comment" ADD CONSTRAINT "ops_ticket_comment_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_ticket_flow" ADD CONSTRAINT "ops_ticket_flow_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_ticket_flow_node" ADD CONSTRAINT "ops_ticket_flow_node_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_ticket_record" ADD CONSTRAINT "ops_ticket_record_pkey" PRIMARY KEY (id);
ALTER TABLE "ops_ticket_type" ADD CONSTRAINT "ops_ticket_type_pkey" PRIMARY KEY (id);
ALTER TABLE "sys_dept" ADD CONSTRAINT "sys_dept_pkey" PRIMARY KEY (id);
ALTER TABLE "sys_dept" ADD CONSTRAINT "uni_sys_dept_name" UNIQUE (name);
ALTER TABLE "sys_log" ADD CONSTRAINT "sys_log_pkey" PRIMARY KEY (id);
ALTER TABLE "sys_login_log" ADD CONSTRAINT "sys_login_log_pkey" PRIMARY KEY (id);
ALTER TABLE "sys_menu" ADD CONSTRAINT "sys_menu_pkey" PRIMARY KEY (id);
ALTER TABLE "sys_menu" ADD CONSTRAINT "uni_sys_menu_name" UNIQUE (name);
ALTER TABLE "sys_role" ADD CONSTRAINT "sys_role_pkey" PRIMARY KEY (id);
ALTER TABLE "sys_user" ADD CONSTRAINT "sys_user_pkey" PRIMARY KEY (id);
ALTER TABLE "sys_user" ADD CONSTRAINT "uni_sys_user_user_name" UNIQUE (user_name);
ALTER TABLE "sys_user_token" ADD CONSTRAINT "sys_user_token_pkey" PRIMARY KEY (id);

-- 外键约束
ALTER TABLE "ops_pipeline_steps" ADD CONSTRAINT "fk_ops_task_pipelines_steps" FOREIGN KEY (pipeline_id) REFERENCES ops_task_pipelines(id);
