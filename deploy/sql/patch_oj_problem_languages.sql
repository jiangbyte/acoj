-- 题目允许语言：空=全部（c/cpp/go）
USE acoj_gozero;
SET NAMES utf8mb4;

SET @col_exists := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'oj_problem' AND COLUMN_NAME = 'allowed_languages'
);
SET @sql := IF(@col_exists = 0,
  'ALTER TABLE oj_problem ADD COLUMN allowed_languages VARCHAR(64) NOT NULL DEFAULT '''' COMMENT ''允许语言，空=全部；如 c,cpp,go'' AFTER category_id',
  'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
