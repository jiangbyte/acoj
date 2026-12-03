-- 菜单组件路径：oj/* -> biz/oj/*（HTTP/权限码不变）
UPDATE sys_resources
SET component_path = CONCAT('biz/', component_path),
    updated_at = NOW(3)
WHERE component_path IN (
    'oj/problem/index',
    'oj/submission/index',
    'oj/category/index',
    'oj/tag/index'
  );
