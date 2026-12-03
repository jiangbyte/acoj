-- 提交重测按钮权限
USE acoj_gozero;
SET NAMES utf8mb4;

SET @sys = 1;
SET @role_id = 1;
SET @menu_oj_submission = (
  SELECT id FROM sys_resources WHERE path = 'submission' AND component_path = 'biz/oj/submission/index' LIMIT 1
);
SET @btn_oj_sub_rejudge = 322;

INSERT INTO sys_resources
(id, parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
SELECT @btn_oj_sub_rejudge, @menu_oj_submission, '提交重测', 'button', 'oj:submission:rejudge', '', '', '', '', '', 1, 0, 0, 3, 1, @sys, @sys
WHERE @menu_oj_submission IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM sys_resources WHERE id = @btn_oj_sub_rejudge);

INSERT INTO rel_role_resources (role_id, resource_id, resource_type, created_by)
SELECT @role_id, @btn_oj_sub_rejudge, 'button', @sys
WHERE @menu_oj_submission IS NOT NULL
  AND NOT EXISTS (
    SELECT 1 FROM rel_role_resources r
    WHERE r.role_id = @role_id AND r.resource_id = @btn_oj_sub_rejudge
  );
