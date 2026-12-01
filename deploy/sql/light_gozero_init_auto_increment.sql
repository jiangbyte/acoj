-- light_gozero 初始化脚本（BIGINT UNSIGNED AUTO_INCREMENT 主键）
-- 空引用约定：根节点/缺省外键为 0
CREATE DATABASE IF NOT EXISTS light_gozero DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE light_gozero;

DROP TABLE IF EXISTS sys_oper_log;
DROP TABLE IF EXISTS sys_login_log;
DROP TABLE IF EXISTS sys_password_history;
DROP TABLE IF EXISTS biz_password_history;
DROP TABLE IF EXISTS sys_user_shortcut;
DROP TABLE IF EXISTS sys_notice;
DROP TABLE IF EXISTS sys_dict;
DROP TABLE IF EXISTS sys_config;
DROP TABLE IF EXISTS rel_role_orgs;
DROP TABLE IF EXISTS rel_role_resources;
DROP TABLE IF EXISTS rel_user_role;
DROP TABLE IF EXISTS sys_resources;
DROP TABLE IF EXISTS sys_role;
DROP TABLE IF EXISTS sys_user;
DROP TABLE IF EXISTS biz_user;
DROP TABLE IF EXISTS sys_org;

CREATE TABLE sys_org (
    id          BIGINT UNSIGNED       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    parent_id   BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '父组织ID',
    name        VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '组织名称',
    code        VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '组织编码',
    sort        INT          NOT NULL DEFAULT 0 COMMENT '排序',
    status      TINYINT      NOT NULL DEFAULT 1 COMMENT '状态：1启用 0停用',
    created_by  BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '创建人ID',
    updated_by  BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '更新人ID',
    created_at  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_sys_org_code (code),
    KEY idx_sys_org_parent (parent_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统组织表';

CREATE TABLE sys_user (
    id                    BIGINT UNSIGNED       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    org_id                BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '所属组织ID',
    username              VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '登录用户名',
    password_hash         VARCHAR(100) NOT NULL DEFAULT '' COMMENT '密码哈希',
    nickname              VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '昵称',
    status                TINYINT      NOT NULL DEFAULT 1 COMMENT '状态：1启用 0停用',
    fail_count            INT          NOT NULL DEFAULT 0 COMMENT '连续登录失败次数',
    locked_until          DATETIME(3)  NULL DEFAULT NULL COMMENT '锁定截止时间',
    password_changed_at   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '最近改密时间',
    must_change_password  TINYINT      NOT NULL DEFAULT 0 COMMENT '是否强制改密：1是 0否',
    created_by            BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '创建人ID',
    updated_by            BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '更新人ID',
    created_at            DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at            DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_sys_user_username (username),
    KEY idx_sys_user_org (org_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统用户表';

CREATE TABLE sys_role (
    id         BIGINT UNSIGNED       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    name       VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '角色名称',
    code       VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '角色编码',
    data_scope TINYINT      NOT NULL DEFAULT 5 COMMENT '数据范围：1本人 2本部门 3本部门及以下 4指定部门 5全局',
    remark     VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
    status     TINYINT      NOT NULL DEFAULT 1 COMMENT '状态：1启用 0停用',
    created_by BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '创建人ID',
    updated_by BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '更新人ID',
    created_at DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_sys_role_code (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统角色表';

CREATE TABLE sys_resources (
    id             BIGINT UNSIGNED       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    parent_id      BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '父资源ID',
    name           VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '资源名称/侧栏标题',
    type           VARCHAR(16)  NOT NULL DEFAULT '' COMMENT '类型：directory/menu/button',
    perm_code      VARCHAR(128) NULL DEFAULT NULL COMMENT '权限码',
    path           VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'Vue路由path',
    component_path VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'Vue组件路径',
    redirect       VARCHAR(255) NOT NULL DEFAULT '' COMMENT '目录重定向',
    route_name     VARCHAR(64)  NOT NULL DEFAULT '' COMMENT 'Vue Router name',
    icon           VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '菜单图标',
    hidden         TINYINT      NOT NULL DEFAULT 0 COMMENT '是否隐藏',
    keep_alive     TINYINT      NOT NULL DEFAULT 0 COMMENT '是否缓存',
    affix          TINYINT      NOT NULL DEFAULT 0 COMMENT '是否固钉',
    sort           INT          NOT NULL DEFAULT 0 COMMENT '排序',
    status         TINYINT      NOT NULL DEFAULT 1 COMMENT '状态',
    created_by     BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '创建人ID',
    updated_by     BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '更新人ID',
    created_at     DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at     DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_sys_resources_perm_code (perm_code),
    KEY idx_sys_resources_parent (parent_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统资源表';

CREATE TABLE rel_user_role (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    user_id    BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
    role_id    BIGINT UNSIGNED NOT NULL COMMENT '角色ID',
    created_by BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人ID',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_rel_user_role (user_id, role_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户角色关联表';

CREATE TABLE rel_role_resources (
    id            BIGINT UNSIGNED       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    role_id       BIGINT UNSIGNED       NOT NULL COMMENT '角色ID',
    resource_id   BIGINT UNSIGNED       NOT NULL COMMENT '资源ID',
    resource_type VARCHAR(16)  NOT NULL DEFAULT '' COMMENT '资源类型：directory/menu/button，后续可扩展业务类型',
    created_by    BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '创建人ID',
    created_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_rel_role_resources (role_id, resource_id),
    KEY idx_rel_role_res_type (role_id, resource_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色资源关联表';

CREATE TABLE rel_role_orgs (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    role_id    BIGINT UNSIGNED NOT NULL COMMENT '角色ID',
    org_id     BIGINT UNSIGNED NOT NULL COMMENT '组织ID',
    created_by BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人ID',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_rel_role_orgs (role_id, org_id),
    KEY idx_rel_role_orgs_org (org_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色指定部门关联表';

CREATE TABLE sys_config (
    id           BIGINT UNSIGNED       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    config_key   VARCHAR(128) NOT NULL COMMENT '配置键',
    config_value VARCHAR(512) NOT NULL DEFAULT '' COMMENT '配置值',
    value_type   VARCHAR(16)  NOT NULL DEFAULT 'string' COMMENT '值类型：string/int/bool/json',
    group_name   VARCHAR(32)  NOT NULL DEFAULT '' COMMENT '分组：auth/captcha',
    remark       VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
    status       TINYINT      NOT NULL DEFAULT 1 COMMENT '状态：1启用 0停用',
    created_by   BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '创建人ID',
    updated_by   BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '更新人ID',
    created_at   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_sys_config_key (config_key),
    KEY idx_sys_config_group (group_name, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统动态配置表';

CREATE TABLE sys_dict (
    id         BIGINT UNSIGNED       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    parent_id  BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '父ID：0为字典类型，否则为类型ID',
    dict_code  VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '字典编码；类型唯一，项冗余父编码',
    label      VARCHAR(128) NOT NULL DEFAULT '' COMMENT '类型名称或项标签',
    value      VARCHAR(128) NOT NULL DEFAULT '' COMMENT '类型固定空串；项取值',
    sort       INT          NOT NULL DEFAULT 0 COMMENT '排序',
    status     TINYINT      NOT NULL DEFAULT 1 COMMENT '状态：1启用 0停用',
    remark     VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
    created_by BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '创建人ID',
    updated_by BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '更新人ID',
    created_at DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_sys_dict_code_value (dict_code, value),
    KEY idx_sys_dict_parent (parent_id),
    KEY idx_sys_dict_code (dict_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统字典（类型与项同表）';

CREATE TABLE sys_notice (
    id         BIGINT UNSIGNED       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    title      VARCHAR(200) NOT NULL DEFAULT '' COMMENT '标题',
    content    TEXT         NOT NULL COMMENT '正文',
    type       TINYINT      NOT NULL DEFAULT 1 COMMENT '类型：1通知 2公告',
    status     TINYINT      NOT NULL DEFAULT 0 COMMENT '状态：0草稿 1已发布',
    sort       INT          NOT NULL DEFAULT 0 COMMENT '排序',
    publish_at DATETIME(3)  NULL COMMENT '发布时间',
    remark     VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
    created_by BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '创建人ID',
    updated_by BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '更新人ID',
    created_at DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    PRIMARY KEY (id),
    KEY idx_sys_notice_status_publish (status, publish_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='通知公告';

CREATE TABLE sys_user_shortcut (
    id          BIGINT UNSIGNED       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    user_id     BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '所属用户ID',
    resource_id BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '菜单资源ID（名称/路径/图标跟资源走）',
    sort        INT          NOT NULL DEFAULT 0 COMMENT '排序',
    created_by  BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '创建人ID',
    updated_by  BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '更新人ID',
    created_at  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_user_shortcut_resource (user_id, resource_id),
    KEY idx_user_shortcut_user_sort (user_id, sort)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户工作台快捷入口';

CREATE TABLE biz_user (
    id                    BIGINT UNSIGNED       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    username              VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '登录用户名',
    password_hash         VARCHAR(100) NOT NULL DEFAULT '' COMMENT '密码哈希',
    nickname              VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '昵称',
    status                TINYINT      NOT NULL DEFAULT 1 COMMENT '状态：1启用 0停用',
    fail_count            INT          NOT NULL DEFAULT 0 COMMENT '连续登录失败次数',
    locked_until          DATETIME(3)  NULL DEFAULT NULL COMMENT '锁定截止时间',
    password_changed_at   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '最近改密时间',
    must_change_password  TINYINT      NOT NULL DEFAULT 0 COMMENT '是否强制改密：1是 0否',
    created_by            BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '创建人ID',
    updated_by            BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '更新人ID',
    created_at            DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at            DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_biz_user_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='业务门户用户表';

CREATE TABLE biz_password_history (
    id            BIGINT UNSIGNED       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    user_id       BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '门户用户ID',
    password_hash VARCHAR(100) NOT NULL COMMENT '历史密码哈希',
    created_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_biz_pwd_hist_user (user_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='业务门户用户密码历史表';


CREATE TABLE sys_password_history (
    id            BIGINT UNSIGNED       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    user_id       BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '用户ID',
    password_hash VARCHAR(100) NOT NULL COMMENT '历史密码哈希',
    created_at    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_pwd_hist_user (user_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='密码历史表';

CREATE TABLE sys_login_log (
    id         BIGINT UNSIGNED       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    user_id    BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '用户ID，失败时可能为0',
    username   VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '登录用户名',
    ip         VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '客户端IP',
    user_agent VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'User-Agent',
    result     VARCHAR(16)  NOT NULL DEFAULT '' COMMENT '结果：success/fail/locked/logout',
    message    VARCHAR(255) NOT NULL DEFAULT '' COMMENT '说明',
    created_at DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_login_log_time (created_at),
    KEY idx_login_log_user (username, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='登录审计日志';

CREATE TABLE sys_oper_log (
    id          BIGINT UNSIGNED       NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    user_id     BIGINT UNSIGNED       NOT NULL DEFAULT 0 COMMENT '操作人ID',
    username    VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '操作人用户名',
    module      VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '模块',
    action      VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '动作',
    method      VARCHAR(16)  NOT NULL DEFAULT '' COMMENT 'HTTP方法',
    path        VARCHAR(255) NOT NULL DEFAULT '' COMMENT '请求路径',
    req_body    VARCHAR(2000) NOT NULL DEFAULT '' COMMENT '请求摘要（已脱敏）',
    ip          VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '客户端IP',
    latency_ms  INT          NOT NULL DEFAULT 0 COMMENT '耗时毫秒',
    result      VARCHAR(16)  NOT NULL DEFAULT '' COMMENT '结果：success/fail',
    message     VARCHAR(512) NOT NULL DEFAULT '' COMMENT '说明（可读摘要）',
    created_at  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_oper_log_time (created_at),
    KEY idx_oper_log_user (user_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='操作审计日志';

SET @org_id = 1;
SET @user_id = 1;
SET @role_id = 1;
SET @sys = 0;
SET @dir_system = 10;
SET @dir_security = 11;
SET @menu_security_config = 12;
SET @btn_security_config_p = 13;
SET @btn_security_config_u = 14;
SET @menu_org = 15;
SET @menu_user = 16;
SET @menu_biz_user = 17;
SET @menu_role = 18;
SET @menu_res = 19;
SET @btn_biz_user_c = 20;
SET @btn_biz_user_u = 21;
SET @btn_biz_user_d = 22;
SET @btn_biz_user_dt = 23;
SET @btn_biz_user_p = 24;
SET @btn_org_c = 25;
SET @btn_org_u = 26;
SET @btn_org_d = 27;
SET @btn_org_dt = 28;
SET @btn_org_p = 29;
SET @btn_org_t = 30;
SET @btn_user_c = 31;
SET @btn_user_u = 32;
SET @btn_user_d = 33;
SET @btn_user_dt = 34;
SET @btn_user_p = 35;
SET @btn_user_br = 36;
SET @btn_user_ur = 37;
SET @btn_user_rs = 38;
SET @btn_role_c = 39;
SET @btn_role_u = 40;
SET @btn_role_d = 41;
SET @btn_role_dt = 42;
SET @btn_role_p = 43;
SET @btn_role_br = 44;
SET @btn_role_ur = 45;
SET @btn_res_c = 46;
SET @btn_res_u = 47;
SET @btn_res_d = 48;
SET @btn_res_dt = 49;
SET @btn_res_p = 50;
SET @btn_res_l = 51;
SET @btn_res_t = 52;
SET @menu_audit_login = 53;
SET @btn_audit_login = 54;
SET @btn_audit_oper = 55;
SET @menu_audit_oper = 56;
SET @btn_audit_login_export = 91;
SET @btn_audit_oper_export = 92;
SET @menu_session = 57;
SET @btn_session_page = 58;
SET @btn_session_stats = 59;
SET @btn_session_tokens = 60;
SET @btn_session_kick = 61;
SET @menu_config = 62;
SET @btn_config_p = 63;
SET @btn_config_dt = 64;
SET @btn_config_u = 65;
SET @menu_dict = 66;
SET @btn_dict_c = 67;
SET @btn_dict_u = 68;
SET @btn_dict_d = 69;
SET @btn_dict_dt = 70;
SET @btn_dict_p = 71;
SET @menu_notice = 72;
SET @btn_notice_c = 73;
SET @btn_notice_u = 74;
SET @btn_notice_d = 75;
SET @btn_notice_dt = 76;
SET @btn_notice_p = 77;
SET @notice_welcome = 78;
SET @notice_maintain = 79;
SET @cfg_token_ttl = 80;
SET @cfg_max_fail = 81;
SET @cfg_lock_min = 82;
SET @cfg_pwd_min = 83;
SET @cfg_pwd_expire = 84;
SET @cfg_pwd_hist = 85;
SET @cfg_cap_ttl = 86;
SET @cfg_cap_len = 87;
SET @cfg_pwd_complex = 88;
SET @cfg_idle_ttl = 89;
SET @cfg_max_sess = 90;
SET @rel_ur = 89;

INSERT INTO sys_org (id, parent_id, name, code, sort, status, created_by, updated_by) VALUES
(@org_id, 0, '默认组织', 'default', 0, 1, @sys, @sys);

INSERT INTO sys_user (id, org_id, username, password_hash, nickname, status, fail_count, locked_until, password_changed_at, must_change_password, created_by, updated_by) VALUES
(@user_id, @org_id, 'superadmin', '$2a$10$h82iSyCZiOwJV9EbIq5awOd3zdB6WGMR8MHfgtzQoBTIpxymvz6zK', '超级管理员', 1, 0, NULL, NOW(3), 0, @sys, @sys);

INSERT INTO sys_role (id, name, code, data_scope, remark, status, created_by, updated_by) VALUES
(@role_id, '超级管理员', 'super_admin', 5, '拥有全部权限', 1, @sys, @sys);

INSERT INTO sys_resources
(id, parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
VALUES
(@dir_system, 0, '系统管理', 'directory', NULL, '/system', '', '/system/org', 'System', 'setting-two', 0, 0, 0, 1, 1, @sys, @sys),
(@dir_security, 0, '网络安全', 'directory', NULL, '/security', '', '/security/config', 'Security', 'protect', 0, 0, 0, 2, 1, @sys, @sys),
(@menu_org, @dir_system, '组织管理', 'menu', NULL, 'org', 'org/index', '', 'SystemOrg', 'building-one', 0, 1, 0, 1, 1, @sys, @sys),
(@menu_user, @dir_system, '用户管理', 'menu', NULL, 'user', 'user/index', '', 'SystemUser', 'user', 0, 1, 0, 2, 1, @sys, @sys),
(@menu_biz_user, @dir_system, '门户用户', 'menu', NULL, 'biz/user', 'biz/user/index', '', 'BizUser', 'peoples', 0, 1, 0, 3, 1, @sys, @sys),
(@menu_role, @dir_system, '角色管理', 'menu', NULL, 'role', 'role/index', '', 'SystemRole', 'peoples', 0, 1, 0, 4, 1, @sys, @sys),
(@menu_res, @dir_system, '资源管理', 'menu', NULL, 'resource', 'resource/index', '', 'SystemResource', 'building-one', 0, 1, 0, 5, 1, @sys, @sys),
(@menu_config, @dir_system, '系统配置', 'menu', NULL, 'config', 'config/index', '', 'SystemConfig', 'tool', 0, 1, 0, 6, 1, @sys, @sys),
(@menu_dict, @dir_system, '字典管理', 'menu', NULL, 'dict', 'dict/index', '', 'SystemDict', 'book-open', 0, 1, 0, 7, 1, @sys, @sys),
(@menu_notice, @dir_system, '通知公告', 'menu', NULL, 'notice', 'notice/index', '', 'SystemNotice', 'volume-notice', 0, 1, 0, 8, 1, @sys, @sys),
(@menu_security_config, @dir_security, '安全配置', 'menu', NULL, 'config', 'security/config/index', '', 'SecurityConfig', 'protect', 0, 1, 0, 1, 1, @sys, @sys),
(@menu_session, @dir_security, '会话管理', 'menu', NULL, 'session', 'security/session/index', '', 'SecuritySession', 'connection', 0, 1, 0, 2, 1, @sys, @sys),
(@menu_audit_login, @dir_security, '登录日志', 'menu', NULL, 'login-log', 'audit/login/index', '', 'SecurityLoginLog', 'file-search', 0, 1, 0, 3, 1, @sys, @sys),
(@menu_audit_oper, @dir_security, '操作日志', 'menu', NULL, 'oper-log', 'audit/oper/index', '', 'SecurityOperLog', 'file-search', 0, 1, 0, 4, 1, @sys, @sys),
(@btn_security_config_p, @menu_security_config, '安全配置分页', 'button', 'system:security_config:page', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_security_config_u, @menu_security_config, '安全配置更新', 'button', 'system:security_config:update', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_session_page, @menu_session, '会话分页', 'button', 'system:session:page', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_session_stats, @menu_session, '会话统计', 'button', 'system:session:stats', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_session_tokens, @menu_session, '会话令牌', 'button', 'system:session:tokens', '', '', '', '', '', 1, 0, 0, 3, 1, @sys, @sys),
(@btn_session_kick, @menu_session, '会话强退', 'button', 'system:session:kick', '', '', '', '', '', 1, 0, 0, 4, 1, @sys, @sys),
(@btn_org_c,  @menu_org, '组织创建', 'button', 'system:org:create', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_org_u,  @menu_org, '组织更新', 'button', 'system:org:update', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_org_d,  @menu_org, '组织删除', 'button', 'system:org:delete', '', '', '', '', '', 1, 0, 0, 3, 1, @sys, @sys),
(@btn_org_dt, @menu_org, '组织详情', 'button', 'system:org:detail', '', '', '', '', '', 1, 0, 0, 4, 1, @sys, @sys),
(@btn_org_p,  @menu_org, '组织分页', 'button', 'system:org:page', '', '', '', '', '', 1, 0, 0, 5, 1, @sys, @sys),
(@btn_org_t,  @menu_org, '组织树', 'button', 'system:org:tree', '', '', '', '', '', 1, 0, 0, 6, 1, @sys, @sys),
(@btn_user_c,  @menu_user, '用户创建', 'button', 'system:user:create', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_user_u,  @menu_user, '用户更新', 'button', 'system:user:update', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_user_d,  @menu_user, '用户删除', 'button', 'system:user:delete', '', '', '', '', '', 1, 0, 0, 3, 1, @sys, @sys),
(@btn_user_dt, @menu_user, '用户详情', 'button', 'system:user:detail', '', '', '', '', '', 1, 0, 0, 4, 1, @sys, @sys),
(@btn_user_p,  @menu_user, '用户分页', 'button', 'system:user:page', '', '', '', '', '', 1, 0, 0, 5, 1, @sys, @sys),
(@btn_user_br, @menu_user, '用户绑角色', 'button', 'system:user:bind_roles', '', '', '', '', '', 1, 0, 0, 6, 1, @sys, @sys),
(@btn_user_ur, @menu_user, '用户解绑角色', 'button', 'system:user:unbind_roles', '', '', '', '', '', 1, 0, 0, 7, 1, @sys, @sys),
(@btn_user_rs, @menu_user, '用户资源', 'button', 'system:user:resources', '', '', '', '', '', 1, 0, 0, 8, 1, @sys, @sys),
(@btn_biz_user_c,  @menu_biz_user, '门户用户创建', 'button', 'biz:user:create', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_biz_user_u,  @menu_biz_user, '门户用户更新', 'button', 'biz:user:update', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_biz_user_d,  @menu_biz_user, '门户用户删除', 'button', 'biz:user:delete', '', '', '', '', '', 1, 0, 0, 3, 1, @sys, @sys),
(@btn_biz_user_dt, @menu_biz_user, '门户用户详情', 'button', 'biz:user:detail', '', '', '', '', '', 1, 0, 0, 4, 1, @sys, @sys),
(@btn_biz_user_p,  @menu_biz_user, '门户用户分页', 'button', 'biz:user:page', '', '', '', '', '', 1, 0, 0, 5, 1, @sys, @sys),
(@btn_role_c,  @menu_role, '角色创建', 'button', 'system:role:create', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_role_u,  @menu_role, '角色更新', 'button', 'system:role:update', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_role_d,  @menu_role, '角色删除', 'button', 'system:role:delete', '', '', '', '', '', 1, 0, 0, 3, 1, @sys, @sys),
(@btn_role_dt, @menu_role, '角色详情', 'button', 'system:role:detail', '', '', '', '', '', 1, 0, 0, 4, 1, @sys, @sys),
(@btn_role_p,  @menu_role, '角色分页', 'button', 'system:role:page', '', '', '', '', '', 1, 0, 0, 5, 1, @sys, @sys),
(@btn_role_br, @menu_role, '角色绑资源', 'button', 'system:role:bind_resources', '', '', '', '', '', 1, 0, 0, 6, 1, @sys, @sys),
(@btn_role_ur, @menu_role, '角色解绑资源', 'button', 'system:role:unbind_resources', '', '', '', '', '', 1, 0, 0, 7, 1, @sys, @sys),
(@btn_res_c,  @menu_res, '资源创建', 'button', 'system:resource:create', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_res_u,  @menu_res, '资源更新', 'button', 'system:resource:update', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_res_d,  @menu_res, '资源删除', 'button', 'system:resource:delete', '', '', '', '', '', 1, 0, 0, 3, 1, @sys, @sys),
(@btn_res_dt, @menu_res, '资源详情', 'button', 'system:resource:detail', '', '', '', '', '', 1, 0, 0, 4, 1, @sys, @sys),
(@btn_res_p,  @menu_res, '资源分页', 'button', 'system:resource:page', '', '', '', '', '', 1, 0, 0, 5, 1, @sys, @sys),
(@btn_res_l,  @menu_res, '资源列表', 'button', 'system:resource:list', '', '', '', '', '', 1, 0, 0, 6, 1, @sys, @sys),
(@btn_res_t,  @menu_res, '资源树', 'button', 'system:resource:tree', '', '', '', '', '', 1, 0, 0, 7, 1, @sys, @sys),
(@btn_audit_login, @menu_audit_login, '登录日志分页', 'button', 'system:audit:login_page', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_audit_login_export, @menu_audit_login, '登录日志导出', 'button', 'system:audit:login_export', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_audit_oper, @menu_audit_oper, '操作日志分页', 'button', 'system:audit:oper_page', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_audit_oper_export, @menu_audit_oper, '操作日志导出', 'button', 'system:audit:oper_export', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_config_p,  @menu_config, '配置分页', 'button', 'system:config:page', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_config_dt, @menu_config, '配置详情', 'button', 'system:config:detail', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_config_u,  @menu_config, '配置更新', 'button', 'system:config:update', '', '', '', '', '', 1, 0, 0, 3, 1, @sys, @sys),
(@btn_dict_c,  @menu_dict, '字典创建', 'button', 'system:dict:create', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_dict_u,  @menu_dict, '字典更新', 'button', 'system:dict:update', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_dict_d,  @menu_dict, '字典删除', 'button', 'system:dict:delete', '', '', '', '', '', 1, 0, 0, 3, 1, @sys, @sys),
(@btn_dict_dt, @menu_dict, '字典详情', 'button', 'system:dict:detail', '', '', '', '', '', 1, 0, 0, 4, 1, @sys, @sys),
(@btn_dict_p,  @menu_dict, '字典分页', 'button', 'system:dict:page', '', '', '', '', '', 1, 0, 0, 5, 1, @sys, @sys),
(@btn_notice_c,  @menu_notice, '公告创建', 'button', 'system:notice:create', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_notice_u,  @menu_notice, '公告更新', 'button', 'system:notice:update', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_notice_d,  @menu_notice, '公告删除', 'button', 'system:notice:delete', '', '', '', '', '', 1, 0, 0, 3, 1, @sys, @sys),
(@btn_notice_dt, @menu_notice, '公告详情', 'button', 'system:notice:detail', '', '', '', '', '', 1, 0, 0, 4, 1, @sys, @sys),
(@btn_notice_p,  @menu_notice, '公告分页', 'button', 'system:notice:page', '', '', '', '', '', 1, 0, 0, 5, 1, @sys, @sys);

INSERT INTO sys_notice (id, title, content, type, status, sort, publish_at, remark, created_by, updated_by) VALUES
(@notice_welcome, '欢迎使用 light-gozero', '本系统已内置组织、用户、角色、资源、字典、配置与通知公告等基础能力，可按业务继续扩展。', 2, 1, 1, NOW(3), '', @sys, @sys),
(@notice_maintain, '系统维护通知', '计划于业务低峰期进行例行维护，届时可能短暂中断服务，请提前做好安排。', 1, 1, 2, NOW(3), '', @sys, @sys);

INSERT INTO sys_config (id, config_key, config_value, value_type, group_name, remark, status, created_by, updated_by) VALUES
(@cfg_token_ttl, 'auth.token_ttl_seconds', '86400', 'int', 'auth', '会话 Token 有效期（秒）', 1, @sys, @sys),
(@cfg_idle_ttl, 'auth.idle_timeout_seconds', '1800', 'int', 'auth', '会话空闲超时（秒），0 表示关闭', 1, @sys, @sys),
(@cfg_max_sess, 'auth.max_concurrent_sessions', '5', 'int', 'auth', '单账号最大并发会话数，0 表示不限制', 1, @sys, @sys),
(@cfg_max_fail, 'auth.max_fail_attempts', '5', 'int', 'auth', '连续登录失败锁定阈值', 1, @sys, @sys),
(@cfg_lock_min, 'auth.lock_minutes', '30', 'int', 'auth', '账号锁定时长（分钟）', 1, @sys, @sys),
(@cfg_pwd_min, 'auth.password_min_len', '8', 'int', 'auth', '密码最小长度', 1, @sys, @sys),
(@cfg_pwd_complex, 'auth.password_complexity_enabled', 'true', 'bool', 'auth', '是否开启密码复杂度（大小写+数字+特殊字符）', 1, @sys, @sys),
(@cfg_pwd_expire, 'auth.password_expire_days', '90', 'int', 'auth', '密码过期天数，0 表示不过期', 1, @sys, @sys),
(@cfg_pwd_hist, 'auth.password_history_count', '5', 'int', 'auth', '禁止复用的历史密码条数', 1, @sys, @sys),
(@cfg_cap_ttl, 'captcha.ttl_seconds', '120', 'int', 'captcha', '验证码有效期（秒）', 1, @sys, @sys),
(@cfg_cap_len, 'captcha.length', '4', 'int', 'captcha', '验证码位数', 1, @sys, @sys);

INSERT INTO rel_user_role (id, user_id, role_id, created_by) VALUES (@rel_ur, @user_id, @role_id, @sys);

INSERT INTO rel_role_resources (role_id, resource_id, resource_type, created_by)
SELECT @role_id, id, type, @sys FROM sys_resources;
