-- 在线判题：分类表、题目 category_id、目录改名、分类/标签菜单
-- 执行时请使用 utf8mb4 客户端，例如：
--   docker exec -i mysql mysql -uroot -p... --default-character-set=utf8mb4 acoj_gozero < this.sql
USE acoj_gozero;
SET NAMES utf8mb4;

-- 1. 目录改名
UPDATE sys_resources SET name = '在线判题' WHERE id = 300 AND name = 'OJ';

-- 2. 分类表
CREATE TABLE IF NOT EXISTS oj_category (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    name       VARCHAR(64)     NOT NULL DEFAULT '',
    sort       INT             NOT NULL DEFAULT 0,
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_oj_category_name (name),
    KEY idx_oj_category_sort (sort, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 题目分类';

-- 3. 题目绑定分类
SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'oj_problem' AND COLUMN_NAME = 'category_id'
);
SET @sql := IF(@col_exists = 0,
  'ALTER TABLE oj_problem ADD COLUMN category_id BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT ''分类 ID，0=未分类'' AFTER source, ADD KEY idx_oj_problem_category (category_id)',
  'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 4. 演示分类
INSERT INTO oj_category (name, sort) VALUES
('基础入门', 10),
('算法进阶', 20),
('图论专项', 30)
ON DUPLICATE KEY UPDATE sort = VALUES(sort);

-- 5. 菜单：分类管理 / 标签管理（ID 330+）
SET @sys = 0;
SET @role_id = 1;
SET @dir_oj = 300;
SET @menu_oj_category = 330;
SET @menu_oj_tag = 331;
SET @btn_cat_c = 332;
SET @btn_cat_u = 333;
SET @btn_cat_d = 334;
SET @btn_cat_p = 335;
SET @btn_tag_c = 336;
SET @btn_tag_u = 337;
SET @btn_tag_d = 338;
SET @btn_tag_p = 339;

INSERT INTO sys_resources
(id, parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
VALUES
(@menu_oj_category, @dir_oj, '分类管理', 'menu', NULL, 'category', 'biz/oj/category/index', '', 'OjCategory', 'folder-open', 0, 1, 0, 3, 1, @sys, @sys),
(@menu_oj_tag, @dir_oj, '标签管理', 'menu', NULL, 'tag', 'biz/oj/tag/index', '', 'OjTag', 'tag', 0, 1, 0, 4, 1, @sys, @sys),
(@btn_cat_c, @menu_oj_category, '分类创建', 'button', 'oj:category:create', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_cat_u, @menu_oj_category, '分类更新', 'button', 'oj:category:update', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_cat_d, @menu_oj_category, '分类删除', 'button', 'oj:category:delete', '', '', '', '', '', 1, 0, 0, 3, 1, @sys, @sys),
(@btn_cat_p, @menu_oj_category, '分类分页', 'button', 'oj:category:page', '', '', '', '', '', 1, 0, 0, 4, 1, @sys, @sys),
(@btn_tag_c, @menu_oj_tag, '标签创建', 'button', 'oj:tag:create', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_tag_u, @menu_oj_tag, '标签更新', 'button', 'oj:tag:update', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_tag_d, @menu_oj_tag, '标签删除', 'button', 'oj:tag:delete', '', '', '', '', '', 1, 0, 0, 3, 1, @sys, @sys),
(@btn_tag_p, @menu_oj_tag, '标签分页', 'button', 'oj:tag:page', '', '', '', '', '', 1, 0, 0, 4, 1, @sys, @sys)
ON DUPLICATE KEY UPDATE name=VALUES(name), perm_code=VALUES(perm_code), component_path=VALUES(component_path), path=VALUES(path), route_name=VALUES(route_name), updated_by=VALUES(updated_by);

INSERT INTO rel_role_resources (role_id, resource_id, resource_type, created_by)
SELECT @role_id, id, type, @sys FROM sys_resources
WHERE id BETWEEN 330 AND 339
  AND NOT EXISTS (
    SELECT 1 FROM rel_role_resources r WHERE r.role_id=@role_id AND r.resource_id=sys_resources.id
  );
