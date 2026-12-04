-- 竞赛门户可见：榜单 / 提交（默认开放；关闭后门户隐藏，管理端不受影响）
USE acoj_gozero;
SET NAMES utf8mb4;

SET @col_rank := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'oj_contest' AND COLUMN_NAME = 'portal_show_rank'
);
SET @sql_rank := IF(
  @col_rank = 0,
  'ALTER TABLE oj_contest ADD COLUMN portal_show_rank TINYINT NOT NULL DEFAULT 1 COMMENT ''门户可看榜单 0否 1是'' AFTER oi_score_policy',
  'SELECT 1'
);
PREPARE stmt FROM @sql_rank;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @col_sub := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'oj_contest' AND COLUMN_NAME = 'portal_show_submission'
);
SET @sql_sub := IF(
  @col_sub = 0,
  'ALTER TABLE oj_contest ADD COLUMN portal_show_submission TINYINT NOT NULL DEFAULT 1 COMMENT ''门户可看他人提交 0否 1是'' AFTER portal_show_rank',
  'SELECT 1'
);
PREPARE stmt FROM @sql_sub;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
