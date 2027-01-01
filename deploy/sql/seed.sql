-- Platform bootstrap rows for an empty database.
INSERT INTO sys_org (id, parent_id, name, code, sort, status, created_by, updated_by) VALUES
(1, 0, '默认组织', 'default', 0, 1, 0, 0);

INSERT INTO sys_user (id, org_id, username, password_hash, nickname, status, fail_count, locked_until, password_changed_at, must_change_password, created_by, updated_by) VALUES
(1, 1, 'superadmin', '$2a$10$h82iSyCZiOwJV9EbIq5awOd3zdB6WGMR8MHfgtzQoBTIpxymvz6zK', '超级管理员', 1, 0, NULL, CURRENT_TIMESTAMP(3), 0, 0, 0);

INSERT INTO sys_role (id, name, code, data_scope, remark, status, created_by, updated_by) VALUES
(1, '超级管理员', 'super_admin', 5, '拥有全部权限', 1, 0, 0),
(2, '系统管理员', 'sys_admin', 5, '业务与组织用户管理（三员）', 1, 0, 0),
(3, '安全管理员', 'sec_admin', 5, '安全配置与会话管控（三员）', 1, 0, 0),
(4, '审计管理员', 'audit_admin', 5, '审计查询导出与完整性（三员）', 1, 0, 0);

INSERT INTO sys_resources
(id, parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
VALUES
(9, 0, '组织权限', 'directory', NULL, '/access', '', '/access/org', 'Access', 'permissions', 0, 0, 0, 1, 1, 0, 0),
(10, 0, '系统管理', 'directory', NULL, '/system', '', '/system/config', 'System', 'setting-two', 0, 0, 0, 2, 1, 0, 0),
(11, 0, '安全审计', 'directory', NULL, '/security', '', '/security/session', 'Security', 'protect', 0, 0, 0, 5, 1, 0, 0),
(15, 9, '组织管理', 'menu', NULL, 'org', 'org/index', '', 'SystemOrg', 'building-one', 0, 1, 0, 1, 1, 0, 0),
(16, 9, '用户管理', 'menu', NULL, 'user', 'user/index', '', 'SystemUser', 'user', 0, 1, 0, 2, 1, 0, 0),
(17, 9, '门户用户', 'menu', NULL, 'biz/user', 'biz/user/index', '', 'BizUser', 'peoples', 0, 1, 0, 3, 1, 0, 0),
(18, 9, '角色管理', 'menu', NULL, 'role', 'role/index', '', 'SystemRole', 'peoples', 0, 1, 0, 4, 1, 0, 0),
(19, 9, '资源管理', 'menu', NULL, 'resource', 'resource/index', '', 'SystemResource', 'building-one', 0, 1, 0, 5, 1, 0, 0),
(62, 10, '系统配置', 'menu', NULL, 'config', 'config/index', '', 'SystemConfig', 'tool', 0, 1, 0, 1, 1, 0, 0),
(66, 10, '字典管理', 'menu', NULL, 'dict', 'dict/index', '', 'SystemDict', 'book-open', 0, 1, 0, 2, 1, 0, 0),
(72, 10, '通知公告', 'menu', NULL, 'notice', 'notice/index', '', 'SystemNotice', 'volume-notice', 0, 1, 0, 3, 1, 0, 0),
(57, 11, '会话管理', 'menu', NULL, 'session', 'security/session/index', '', 'SecuritySession', 'connection', 0, 1, 0, 1, 1, 0, 0),
(53, 11, '登录日志', 'menu', NULL, 'login-log', 'audit/login/index', '', 'SecurityLoginLog', 'file-search', 0, 1, 0, 2, 1, 0, 0),
(56, 11, '操作日志', 'menu', NULL, 'oper-log', 'audit/oper/index', '', 'SecurityOperLog', 'file-search', 0, 1, 0, 3, 1, 0, 0),
(13, 62, '安全配置分页', 'button', 'system:security_config:page', '', '', '', '', '', 1, 0, 0, 4, 1, 0, 0),
(14, 62, '安全配置更新', 'button', 'system:security_config:update', '', '', '', '', '', 1, 0, 0, 5, 1, 0, 0),
(58, 57, '会话分页', 'button', 'system:session:page', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(59, 57, '会话统计', 'button', 'system:session:stats', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(60, 57, '会话令牌', 'button', 'system:session:tokens', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(61, 57, '会话强退', 'button', 'system:session:kick', '', '', '', '', '', 1, 0, 0, 4, 1, 0, 0),
(25,  15, '组织创建', 'button', 'system:org:create', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(26,  15, '组织更新', 'button', 'system:org:update', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(27,  15, '组织删除', 'button', 'system:org:delete', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(28, 15, '组织详情', 'button', 'system:org:detail', '', '', '', '', '', 1, 0, 0, 4, 1, 0, 0),
(29,  15, '组织分页', 'button', 'system:org:page', '', '', '', '', '', 1, 0, 0, 5, 1, 0, 0),
(30,  15, '组织树', 'button', 'system:org:tree', '', '', '', '', '', 1, 0, 0, 6, 1, 0, 0),
(31,  16, '用户创建', 'button', 'system:user:create', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(32,  16, '用户更新', 'button', 'system:user:update', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(33,  16, '用户删除', 'button', 'system:user:delete', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(34, 16, '用户详情', 'button', 'system:user:detail', '', '', '', '', '', 1, 0, 0, 4, 1, 0, 0),
(35,  16, '用户分页', 'button', 'system:user:page', '', '', '', '', '', 1, 0, 0, 5, 1, 0, 0),
(36, 16, '用户绑角色', 'button', 'system:user:bind_roles', '', '', '', '', '', 1, 0, 0, 6, 1, 0, 0),
(37, 16, '用户解绑角色', 'button', 'system:user:unbind_roles', '', '', '', '', '', 1, 0, 0, 7, 1, 0, 0),
(38, 16, '用户资源', 'button', 'system:user:resources', '', '', '', '', '', 1, 0, 0, 8, 1, 0, 0),
(236, 16, '解锁用户', 'button', 'system:user:unlock', '', '', '', '', '', 1, 0, 0, 9, 1, 0, 0),
(20,  17, '门户用户创建', 'button', 'biz:user:create', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(21,  17, '门户用户更新', 'button', 'biz:user:update', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(22,  17, '门户用户删除', 'button', 'biz:user:delete', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(23, 17, '门户用户详情', 'button', 'biz:user:detail', '', '', '', '', '', 1, 0, 0, 4, 1, 0, 0),
(24,  17, '门户用户分页', 'button', 'biz:user:page', '', '', '', '', '', 1, 0, 0, 5, 1, 0, 0),
(39,  18, '角色创建', 'button', 'system:role:create', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(40,  18, '角色更新', 'button', 'system:role:update', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(41,  18, '角色删除', 'button', 'system:role:delete', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(42, 18, '角色详情', 'button', 'system:role:detail', '', '', '', '', '', 1, 0, 0, 4, 1, 0, 0),
(43,  18, '角色分页', 'button', 'system:role:page', '', '', '', '', '', 1, 0, 0, 5, 1, 0, 0),
(44, 18, '角色绑资源', 'button', 'system:role:bind_resources', '', '', '', '', '', 1, 0, 0, 6, 1, 0, 0),
(45, 18, '角色解绑资源', 'button', 'system:role:unbind_resources', '', '', '', '', '', 1, 0, 0, 7, 1, 0, 0),
(46,  19, '资源创建', 'button', 'system:resource:create', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(47,  19, '资源更新', 'button', 'system:resource:update', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(48,  19, '资源删除', 'button', 'system:resource:delete', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(49, 19, '资源详情', 'button', 'system:resource:detail', '', '', '', '', '', 1, 0, 0, 4, 1, 0, 0),
(50,  19, '资源分页', 'button', 'system:resource:page', '', '', '', '', '', 1, 0, 0, 5, 1, 0, 0),
(51,  19, '资源列表', 'button', 'system:resource:list', '', '', '', '', '', 1, 0, 0, 6, 1, 0, 0),
(52,  19, '资源树', 'button', 'system:resource:tree', '', '', '', '', '', 1, 0, 0, 7, 1, 0, 0),
(54, 53, '登录日志分页', 'button', 'system:audit:login_page', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(91, 53, '登录日志导出', 'button', 'system:audit:login_export', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(55, 56, '操作日志分页', 'button', 'system:audit:oper_page', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(92, 56, '操作日志导出', 'button', 'system:audit:oper_export', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(237, 56, '审计完整性', 'button', 'system:audit:integrity', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(63,  62, '配置分页', 'button', 'system:config:page', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(64, 62, '配置详情', 'button', 'system:config:detail', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(65,  62, '配置更新', 'button', 'system:config:update', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(67,  66, '字典创建', 'button', 'system:dict:create', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(68,  66, '字典更新', 'button', 'system:dict:update', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(69,  66, '字典删除', 'button', 'system:dict:delete', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(70, 66, '字典详情', 'button', 'system:dict:detail', '', '', '', '', '', 1, 0, 0, 4, 1, 0, 0),
(71,  66, '字典分页', 'button', 'system:dict:page', '', '', '', '', '', 1, 0, 0, 5, 1, 0, 0),
(73,  72, '公告创建', 'button', 'system:notice:create', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(74,  72, '公告更新', 'button', 'system:notice:update', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(75,  72, '公告删除', 'button', 'system:notice:delete', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(76, 72, '公告详情', 'button', 'system:notice:detail', '', '', '', '', '', 1, 0, 0, 4, 1, 0, 0),
(77,  72, '公告分页', 'button', 'system:notice:page', '', '', '', '', '', 1, 0, 0, 5, 1, 0, 0);

INSERT INTO sys_resources
(id, parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
VALUES
(300, 0, '在线判题', 'directory', NULL, '/oj', '', '/oj/problem', 'Oj', 'code', 0, 0, 0, 3, 1, 0, 0),
(301, 300, '题目管理', 'menu', NULL, 'problem', 'biz/oj/problem/index', '', 'OjProblem', 'book-open', 0, 1, 0, 1, 1, 0, 0),
(302, 300, '提交记录', 'menu', NULL, 'submission', 'biz/oj/submission/index', '', 'OjSubmission', 'file-search', 0, 1, 0, 2, 1, 0, 0),
(330, 300, '分类管理', 'menu', NULL, 'category', 'biz/oj/category/index', '', 'OjCategory', 'folder-open', 0, 1, 0, 3, 1, 0, 0),
(331, 300, '标签管理', 'menu', NULL, 'tag', 'biz/oj/tag/index', '', 'OjTag', 'tag', 0, 1, 0, 4, 1, 0, 0),
(310, 301, '题目创建', 'button', 'oj:problem:create', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(311, 301, '题目更新', 'button', 'oj:problem:update', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(312, 301, '题目删除', 'button', 'oj:problem:delete', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(313, 301, '题目详情', 'button', 'oj:problem:detail', '', '', '', '', '', 1, 0, 0, 4, 1, 0, 0),
(314, 301, '题目分页', 'button', 'oj:problem:page', '', '', '', '', '', 1, 0, 0, 5, 1, 0, 0),
(315, 301, '题目导入', 'button', 'oj:problem:import', '', '', '', '', '', 1, 0, 0, 6, 1, 0, 0),
(316, 301, '测例分页', 'button', 'oj:testcase:page', '', '', '', '', '', 1, 0, 0, 7, 1, 0, 0),
(317, 301, '测例上传', 'button', 'oj:testcase:upload', '', '', '', '', '', 1, 0, 0, 8, 1, 0, 0),
(318, 301, '测例删除', 'button', 'oj:testcase:delete', '', '', '', '', '', 1, 0, 0, 9, 1, 0, 0),
(319, 301, '测例同步', 'button', 'oj:testcase:sync', '', '', '', '', '', 1, 0, 0, 10, 1, 0, 0),
(320, 302, '提交分页', 'button', 'oj:submission:page', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(321, 302, '提交详情', 'button', 'oj:submission:detail', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(322, 302, '提交重测', 'button', 'oj:submission:rejudge', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(332, 330, '分类创建', 'button', 'oj:category:create', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(333, 330, '分类更新', 'button', 'oj:category:update', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(334, 330, '分类删除', 'button', 'oj:category:delete', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(335, 330, '分类分页', 'button', 'oj:category:page', '', '', '', '', '', 1, 0, 0, 4, 1, 0, 0),
(336, 331, '标签创建', 'button', 'oj:tag:create', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(337, 331, '标签更新', 'button', 'oj:tag:update', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(338, 331, '标签删除', 'button', 'oj:tag:delete', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(339, 331, '标签分页', 'button', 'oj:tag:page', '', '', '', '', '', 1, 0, 0, 4, 1, 0, 0),
(340, 300, '竞赛管理', 'menu', NULL, 'contest', 'biz/oj/contest/index', '', 'OjContest', 'trophy', 0, 1, 0, 5, 1, 0, 0),
(341, 340, '竞赛分页', 'button', 'oj:contest:page', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(342, 340, '竞赛详情', 'button', 'oj:contest:detail', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(343, 340, '竞赛创建', 'button', 'oj:contest:create', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(344, 340, '竞赛更新', 'button', 'oj:contest:update', '', '', '', '', '', 1, 0, 0, 4, 1, 0, 0),
(345, 340, '竞赛发布', 'button', 'oj:contest:publish', '', '', '', '', '', 1, 0, 0, 5, 1, 0, 0),
(346, 340, '竞赛组题', 'button', 'oj:contest:problem-bind', '', '', '', '', '', 1, 0, 0, 6, 1, 0, 0),
(347, 340, '竞赛报名管理', 'button', 'oj:contest:registration', '', '', '', '', '', 1, 0, 0, 7, 1, 0, 0),
(348, 340, '竞赛榜单', 'button', 'oj:contest:rank', '', '', '', '', '', 1, 0, 0, 8, 1, 0, 0),
(349, 340, '竞赛结束', 'button', 'oj:contest:end', '', '', '', '', '', 1, 0, 0, 9, 1, 0, 0),
(350, 340, '竞赛删除', 'button', 'oj:contest:delete', '', '', '', '', '', 1, 0, 0, 10, 1, 0, 0);

INSERT INTO sys_resources
(id, parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
VALUES
(400, 0, '运维管理', 'directory', NULL, '/ops', '', '/ops/file', 'Ops', 'server', 0, 0, 0, 4, 1, 0, 0),
(230, 400, '文件管理', 'menu', NULL, 'file', 'file/index', '', 'SystemFile', 'folder-open', 0, 1, 0, 1, 1, 0, 0),
(401, 400, '沙箱节点', 'menu', NULL, 'sandbox', 'ops/sandbox/index', '', 'OpsSandbox', 'cpu', 0, 1, 0, 2, 1, 0, 0),
(402, 400, '相似节点', 'menu', NULL, 'similarity', 'ops/similarity/index', '', 'OpsSimilarity', 'copy', 0, 1, 0, 3, 1, 0, 0),
(403, 400, '系统运营', 'menu', NULL, 'system', 'ops/system/index', '', 'OpsSystem', 'monitor', 0, 1, 0, 4, 1, 0, 0),
(231, 230, '文件上传', 'button', 'system:file:upload', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(232, 230, '文件分页', 'button', 'system:file:page', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(233, 230, '文件详情', 'button', 'system:file:detail', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(234, 230, '文件删除', 'button', 'system:file:delete', '', '', '', '', '', 1, 0, 0, 4, 1, 0, 0),
(235, 230, '文件下载链接', 'button', 'system:file:download_url', '', '', '', '', '', 1, 0, 0, 5, 1, 0, 0),
(410, 401, '沙箱节点查看', 'button', 'ops:sandbox:nodes', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(411, 401, '沙箱队列查看', 'button', 'ops:sandbox:queue', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(412, 401, '沙箱概览查看', 'button', 'ops:sandbox:overview', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(413, 402, '相似节点查看', 'button', 'ops:similarity:nodes', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(414, 402, '查重队列查看', 'button', 'ops:similarity:queue', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(415, 402, '查重失败率查看', 'button', 'ops:similarity:metric', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(416, 403, '跨服务健康查看', 'button', 'ops:system:overview', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(417, 403, '告警分页查看', 'button', 'ops:system:alert_page', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(418, 403, '告警确认', 'button', 'ops:system:alert_ack', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0);

INSERT INTO sys_notice (id, title, content, type, status, sort, publish_at, remark, created_by, updated_by) VALUES
(78, '欢迎使用 acoj', '本系统已内置组织、用户、角色、资源、字典、配置与通知公告等基础能力，可按业务继续扩展。', 2, 1, 1, CURRENT_TIMESTAMP(3), '', 0, 0),
(79, '系统维护通知', '计划于业务低峰期进行例行维护，届时可能短暂中断服务，请提前做好安排。', 1, 1, 2, CURRENT_TIMESTAMP(3), '', 0, 0);

INSERT INTO sys_config (id, config_key, config_value, value_type, group_name, remark, status, created_by, updated_by) VALUES
(80, 'auth.token_ttl_seconds', '86400', 'int', 'auth', '会话 Token 有效期（秒）', 1, 0, 0),
(89, 'auth.idle_timeout_seconds', '1800', 'int', 'auth', '会话空闲超时（秒），0 表示关闭', 1, 0, 0),
(90, 'auth.max_concurrent_sessions', '5', 'int', 'auth', '单账号最大并发会话数，0 表示不限制', 1, 0, 0),
(81, 'auth.max_fail_attempts', '5', 'int', 'auth', '连续登录失败锁定阈值', 1, 0, 0),
(82, 'auth.lock_minutes', '30', 'int', 'auth', '账号锁定时长（分钟）', 1, 0, 0),
(83, 'auth.password_min_len', '8', 'int', 'auth', '密码最小长度', 1, 0, 0),
(88, 'auth.password_complexity_enabled', 'true', 'bool', 'auth', '是否开启密码复杂度（大小写+数字+特殊字符）', 1, 0, 0),
(84, 'auth.password_expire_days', '90', 'int', 'auth', '密码过期天数，0 表示不过期', 1, 0, 0),
(85, 'auth.password_history_count', '5', 'int', 'auth', '禁止复用的历史密码条数', 1, 0, 0),
(86, 'captcha.ttl_seconds', '120', 'int', 'captcha', '验证码有效期（秒）', 1, 0, 0),
(87, 'captcha.length', '4', 'int', 'captcha', '验证码位数', 1, 0, 0),
(91, 'otp.email_ttl_seconds', '300', 'int', 'otp', '邮件验证码有效期（秒）', 1, 0, 0),
(92, 'otp.email_length', '6', 'int', 'otp', '邮件验证码位数', 1, 0, 0),
(93, 'otp.send_interval_seconds', '60', 'int', 'otp', '同一目标发码最小间隔（秒）', 1, 0, 0),
(94, 'auth.session_bind_ip', 'true', 'bool', 'auth', '会话是否绑定登录 IP', 1, 0, 0),
(95, 'auth.session_bind_ua', 'false', 'bool', 'auth', '会话是否绑定 User-Agent', 1, 0, 0),
(96, 'audit.read_enabled', 'true', 'bool', 'audit', '是否记录敏感只读操作审计', 1, 0, 0),
(231, 'audit.enabled', 'true', 'bool', 'audit', '是否记录操作审计', 1, 0, 0),
(232, 'audit.login.enabled', 'true', 'bool', 'audit', '是否记录登录与退出审计', 1, 0, 0),
(233, 'audit.params.enabled', 'true', 'bool', 'audit', '是否记录脱敏后的请求参数', 1, 0, 0),
(234, 'audit.param.max_length', '2000', 'int', 'audit', '审计请求参数最大长度', 1, 0, 0),
(201, 'ratelimit.period_seconds', '60', 'int', 'ratelimit', '公开接口限流周期（秒）', 1, 0, 0),
(202, 'ratelimit.b.login_quota', '20', 'int', 'ratelimit', 'B端登录/发码/找回周期配额', 1, 0, 0),
(203, 'ratelimit.b.captcha_quota', '60', 'int', 'ratelimit', 'B端图形验证码周期配额', 1, 0, 0),
(204, 'ratelimit.b.public_key_quota', '60', 'int', 'ratelimit', 'B端公钥周期配额', 1, 0, 0),
(205, 'ratelimit.c.login_quota', '20', 'int', 'ratelimit', 'C端登录/注册/发码/找回周期配额', 1, 0, 0),
(206, 'ratelimit.c.captcha_quota', '60', 'int', 'ratelimit', 'C端图形验证码周期配额', 1, 0, 0),
(207, 'ratelimit.c.public_key_quota', '60', 'int', 'ratelimit', 'C端公钥周期配额', 1, 0, 0),
(208, 'storage.provider', 'local', 'string', 'storage', '对象存储驱动：local|s3', 1, 0, 0),
(209, 'storage.access_mode', 'private', 'string', 'storage', '访问模式：private|public', 1, 0, 0),
(210, 'storage.public_base_url', '', 'string', 'storage', '公开访问基址（AccessMode=public 时必填 https）', 1, 0, 0),
(211, 'storage.chunk_size_bytes', '8388608', 'int', 'storage', '分片大小（字节）', 1, 0, 0),
(212, 'storage.max_object_bytes', '34359738368', 'int', 'storage', '单对象大小上限（字节）', 1, 0, 0),
(213, 'storage.upload_expire_seconds', '86400', 'int', 'storage', '上传会话过期（秒）', 1, 0, 0),
(214, 'storage.integrity.full_content_hash', 'false', 'bool', 'storage', '是否计算整文件 content SHA-256', 1, 0, 0),
(220, 'storage.local.root', './data/storage', 'string', 'storage', '本地存储根目录', 1, 0, 0),
(215, 'storage.s3.endpoint', '', 'string', 'storage', 'S3 兼容 Endpoint', 1, 0, 0),
(216, 'storage.s3.region', 'us-east-1', 'string', 'storage', 'S3 Region', 1, 0, 0),
(217, 'storage.s3.bucket', 'acoj', 'string', 'storage', 'S3 Bucket', 1, 0, 0),
(221, 'storage.s3.access_key', '', 'string', 'storage', 'S3 AccessKey', 1, 0, 0),
(222, 'storage.s3.secret_key', '', 'string', 'storage', 'S3 SecretKey', 1, 0, 0),
(218, 'storage.s3.force_path_style', 'true', 'bool', 'storage', 'S3 是否强制 path-style', 1, 0, 0),
(219, 'storage.s3.presign_expire_seconds', '900', 'int', 'storage', 'S3 预签名过期（秒）', 1, 0, 0),
(223, 'storage.allowed_extensions', 'jpg,jpeg,png,gif,webp,bmp,pdf,txt,csv,doc,docx,xls,xlsx,ppt,pptx,zip,7z,mp3,mp4', 'string', 'storage', '允许上传的文件扩展名（逗号分隔；* 表示不限制扩展名）', 1, 0, 0),
(224, 'mail.mode', 'stub', 'string', 'mail', '邮件通道：stub|smtp', 1, 0, 0),
(225, 'mail.host', '', 'string', 'mail', 'SMTP 主机', 1, 0, 0),
(226, 'mail.port', '465', 'int', 'mail', 'SMTP 端口', 1, 0, 0),
(227, 'mail.username', '', 'string', 'mail', 'SMTP 用户名', 1, 0, 0),
(228, 'mail.password', '', 'string', 'mail', 'SMTP 密码', 1, 0, 0),
(229, 'mail.from', '', 'string', 'mail', '发件人地址', 1, 0, 0),
(230, 'mail.ssl', 'true', 'bool', 'mail', '是否启用 SMTP SSL', 1, 0, 0);

INSERT INTO rel_user_role (id, user_id, role_id, created_by) VALUES (89, 1, 1, 0);

INSERT INTO rel_role_resources (role_id, resource_id, resource_type, created_by)
SELECT 1, id, type, 0 FROM sys_resources;

INSERT INTO rel_role_resources (role_id, resource_id, resource_type, created_by)
SELECT 4, id, type, 0
FROM sys_resources
WHERE (
    perm_code LIKE 'system:audit:%'
    OR name LIKE '%审计%'
    OR name LIKE '%日志%'
);

INSERT INTO rel_role_resources (role_id, resource_id, resource_type, created_by)
SELECT 3, id, type, 0
FROM sys_resources
WHERE (
    perm_code LIKE 'system:security_config:%'
    OR perm_code LIKE 'system:session:%'
    OR perm_code = 'system:user:unlock'
    OR perm_code LIKE 'system:config:%'
);

INSERT INTO rel_role_resources (role_id, resource_id, resource_type, created_by)
SELECT 2, id, type, 0
FROM sys_resources
WHERE (
    perm_code LIKE 'system:org:%'
    OR perm_code LIKE 'system:user:%'
    OR perm_code LIKE 'system:role:%'
    OR perm_code LIKE 'system:resource:%'
    OR perm_code LIKE 'system:dict:%'
    OR perm_code LIKE 'system:notice:%'
    OR perm_code LIKE 'biz:user:%'
    OR perm_code LIKE 'system:shortcut:%'
)
AND perm_code <> 'system:user:unlock';

-- Seed IDs are explicit. Advance each identity past the last seeded row.
DO $$
DECLARE t text;
BEGIN
    FOR t IN SELECT c.relname
             FROM pg_class c
             JOIN pg_namespace n ON n.oid = c.relnamespace
             WHERE n.nspname = 'public' AND c.relkind = 'r'
               AND pg_get_serial_sequence(format('%I.%I', n.nspname, c.relname), 'id') IS NOT NULL
    LOOP
        EXECUTE format('SELECT setval(pg_get_serial_sequence(%L, %L), COALESCE(max(id), 0) + 1, false) FROM %I', t, 'id', t);
    END LOOP;
END $$;
