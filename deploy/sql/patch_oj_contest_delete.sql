-- 竞赛批量删除权限
USE acoj_gozero;
SET NAMES utf8mb4;

SET @sys = 0;
SET @role_id = 1;
SET @menu_oj_contest = 340;
SET @btn_c_delete = 350;

INSERT INTO sys_resources
(id, parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
VALUES
(@btn_c_delete, @menu_oj_contest, '竞赛删除', 'button', 'oj:contest:delete', '', '', '', '', '', 1, 0, 0, 10, 1, @sys, @sys)
ON DUPLICATE KEY UPDATE name=VALUES(name), perm_code=VALUES(perm_code), parent_id=VALUES(parent_id), sort=VALUES(sort), updated_by=VALUES(updated_by);

INSERT INTO rel_role_resources (role_id, resource_id, resource_type, created_by)
SELECT @role_id, id, type, @sys FROM sys_resources
WHERE id = @btn_c_delete
  AND NOT EXISTS (
    SELECT 1 FROM rel_role_resources r WHERE r.role_id=@role_id AND r.resource_id=sys_resources.id
  );
