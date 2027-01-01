-- Add optional submit_id to sys_conversation for existing databases.
-- Safe to run more than once.

SET @col_exists := (
  SELECT COUNT(*)
  FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'sys_conversation'
    AND COLUMN_NAME = 'submit_id'
);
SET @sql := IF(
  @col_exists = 0,
  'ALTER TABLE `sys_conversation` ADD COLUMN `submit_id` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT ''绑定的提交ID'' AFTER `language`',
  'SELECT 1'
);
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @idx_exists := (
  SELECT COUNT(*)
  FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA = DATABASE()
    AND TABLE_NAME = 'sys_conversation'
    AND INDEX_NAME = 'idx_submit_id'
);
SET @sql := IF(
  @idx_exists = 0,
  'ALTER TABLE `sys_conversation` ADD INDEX `idx_submit_id` (`submit_id`)',
  'SELECT 1'
);
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
