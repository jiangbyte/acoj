-- 竞赛可见性：公开 / 私有（与报名方式 register_type 正交）
USE acoj_gozero;
SET NAMES utf8mb4;

SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'oj_contest' AND COLUMN_NAME = 'visibility'
);
SET @sql := IF(
  @col_exists = 0,
  'ALTER TABLE oj_contest ADD COLUMN visibility TINYINT NOT NULL DEFAULT 0 COMMENT ''0公开 1私有'' AFTER register_password, ADD KEY idx_oj_contest_visibility (visibility)',
  'SELECT 1'
);
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
