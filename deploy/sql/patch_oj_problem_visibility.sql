-- 题目可见性：公开 / 私有（与 status 正交；私有仅限竞赛等业务）
USE acoj_gozero;
SET NAMES utf8mb4;

SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'oj_problem' AND COLUMN_NAME = 'visibility'
);
SET @sql := IF(
  @col_exists = 0,
  'ALTER TABLE oj_problem ADD COLUMN visibility TINYINT NOT NULL DEFAULT 0 COMMENT ''0公开 1私有'' AFTER status, ADD KEY idx_oj_problem_visibility (visibility)',
  'SELECT 1'
);
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
