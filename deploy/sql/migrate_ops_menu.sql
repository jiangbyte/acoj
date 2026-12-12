-- 运营目录增量迁移：新增「运营」目录与三个维护面板菜单，并绑定管理员角色（role_id=1）。
-- 已有环境执行本文件即可；全新环境由 acoj_init_auto_increment.sql 一并初始化（ID 400 起）。

INSERT INTO sys_resources
(id, parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
VALUES
(400, 0, '运营', 'directory', NULL, '/ops', '', '/ops/system', 'Ops', 'dashboard', 0, 0, 0, 4, 1, 0, 0),
(401, 400, '沙箱节点', 'menu', NULL, 'sandbox', 'ops/sandbox/index', '', 'OpsSandbox', 'cpu', 0, 1, 0, 1, 1, 0, 0),
(402, 400, '相似节点', 'menu', NULL, 'similarity', 'ops/similarity/index', '', 'OpsSimilarity', 'copy', 0, 1, 0, 2, 1, 0, 0),
(403, 400, '系统运营', 'menu', NULL, 'system', 'ops/system/index', '', 'OpsSystem', 'monitor', 0, 1, 0, 3, 1, 0, 0),
(410, 401, '沙箱节点查看', 'button', 'ops:sandbox:nodes', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(411, 401, '沙箱队列查看', 'button', 'ops:sandbox:queue', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(412, 401, '沙箱概览查看', 'button', 'ops:sandbox:overview', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(413, 402, '相似节点查看', 'button', 'ops:similarity:nodes', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(414, 402, '查重队列查看', 'button', 'ops:similarity:queue', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(415, 402, '查重失败率查看', 'button', 'ops:similarity:metric', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0),
(416, 403, '跨服务健康查看', 'button', 'ops:system:overview', '', '', '', '', '', 1, 0, 0, 1, 1, 0, 0),
(417, 403, '告警分页查看', 'button', 'ops:system:alert_page', '', '', '', '', '', 1, 0, 0, 2, 1, 0, 0),
(418, 403, '告警确认', 'button', 'ops:system:alert_ack', '', '', '', '', '', 1, 0, 0, 3, 1, 0, 0);

-- 绑定管理员角色（与初始化脚本一致：管理员拥有全部资源）。
INSERT INTO rel_role_resources (role_id, resource_id, resource_type, created_by)
SELECT 1, id, type, 0 FROM sys_resources WHERE id >= 400;
