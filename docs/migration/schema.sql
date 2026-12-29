-- Migration Server Go v2 MySQL Schema
-- Keeps diff_record 100% compatible with existing schema and adds lightweight config tables.

CREATE DATABASE IF NOT EXISTS migration DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE migration;

CREATE TABLE IF NOT EXISTS migration_task (
    migration_key VARCHAR(64) PRIMARY KEY,
    status INT NOT NULL DEFAULT 1 COMMENT '迁移阶段(1-7)',
    description VARCHAR(512) DEFAULT '' COMMENT '描述',
    create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='迁移任务表';

CREATE TABLE IF NOT EXISTS gray_rule (
    rule_id VARCHAR(64) PRIMARY KEY,
    migration_key VARCHAR(64) NOT NULL,
    rule_type VARCHAR(32) NOT NULL COMMENT 'PERCENTAGE/WHITELIST/BLACKLIST/EXPRESSION',
    rule_value TEXT,
    enable TINYINT(1) NOT NULL DEFAULT 1,
    create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY idx_gray_migration_key (migration_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='灰度规则表';

CREATE TABLE IF NOT EXISTS diff_rule (
    rule_id VARCHAR(64) PRIMARY KEY,
    migration_key VARCHAR(64) NOT NULL,
    rule_type VARCHAR(32) NOT NULL COMMENT 'IGNORE/TOLERANCE/SCRIPT/SORT',
    field_path VARCHAR(256) NOT NULL,
    rule_value TEXT,
    enable TINYINT(1) NOT NULL DEFAULT 1,
    weight INT NOT NULL DEFAULT 0,
    create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY idx_diff_rule_migration_key (migration_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Diff规则表';

CREATE TABLE IF NOT EXISTS alert_rule (
    rule_id VARCHAR(64) PRIMARY KEY,
    migration_key VARCHAR(64) NOT NULL,
    name VARCHAR(128) NOT NULL,
    enable TINYINT(1) NOT NULL DEFAULT 1,
    channel VARCHAR(32) NOT NULL COMMENT 'FEISHU/EMAIL',
    template_key VARCHAR(64) DEFAULT '',
    receivers_json TEXT,
    create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY idx_alert_rule_migration_key (migration_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='告警规则表';

CREATE TABLE IF NOT EXISTS alert_template (
    template_key VARCHAR(64) PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    channel VARCHAR(32) NOT NULL,
    template_json MEDIUMTEXT,
    create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='告警模板表';

CREATE TABLE IF NOT EXISTS diff_record (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    migration_key VARCHAR(64) NOT NULL COMMENT '迁移任务key',
    trace_id VARCHAR(64) COMMENT '链路ID',
    old_response LONGTEXT COMMENT '旧接口响应',
    new_response LONGTEXT COMMENT '新接口响应',
    diff_results LONGTEXT COMMENT 'Diff结果(JSON)',
    has_diff TINYINT NOT NULL DEFAULT 0 COMMENT '是否有差异(0-否/1-是)',
    diff_type VARCHAR(32) COMMENT '差异类型',
    gray_param VARCHAR(512) COMMENT '灰度参数',
    old_cost_time_ms INT COMMENT '旧接口耗时(ms)',
    new_cost_time_ms INT COMMENT '新接口耗时(ms)',
    total_cost_time_ms INT COMMENT '总耗时(ms)',
    create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    old_success TINYINT DEFAULT NULL COMMENT '旧接口是否调用成功(0-否/1-是)',
    new_success TINYINT DEFAULT NULL COMMENT '新接口是否调用成功(0-否/1-是)',
    old_error_message TEXT DEFAULT NULL COMMENT '旧接口异常信息',
    new_error_message TEXT DEFAULT NULL COMMENT '新接口异常信息',
    old_request_params LONGTEXT DEFAULT NULL COMMENT '旧接口请求入参(JSON)',
    new_request_params LONGTEXT DEFAULT NULL COMMENT '新接口请求入参(JSON)',
    migration_status INT DEFAULT NULL COMMENT '当前迁移阶段(1-7)',
    gray_rules LONGTEXT DEFAULT NULL COMMENT '灰度规则(JSON)',
    gray_hit TINYINT DEFAULT NULL COMMENT '是否命中灰度规则(0-否/1-是)',
    fallback_triggered TINYINT DEFAULT NULL COMMENT '是否触发降级(0-否/1-是)',
    KEY idx_migration_key (migration_key),
    KEY idx_migration_key_create_time (migration_key, create_time),
    KEY idx_trace_id (trace_id),
    KEY idx_create_time (create_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Diff结果记录表';
