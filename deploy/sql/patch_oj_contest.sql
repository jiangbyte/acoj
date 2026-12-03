-- 竞赛闭环：表 + submission.contest_id + 菜单/权限
-- docker exec -i mysql mysql -uroot -p... --default-character-set=utf8mb4 acoj_gozero < this.sql
USE acoj_gozero;
SET NAMES utf8mb4;

-- 1. 竞赛主表
CREATE TABLE IF NOT EXISTS oj_contest (
    id                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    title             VARCHAR(200)    NOT NULL DEFAULT '' COMMENT '标题',
    mode              VARCHAR(16)     NOT NULL DEFAULT 'acm' COMMENT 'acm|oi|ioi|homework',
    description       MEDIUMTEXT      NOT NULL COMMENT '简介/规则说明',
    start_at          DATETIME(3)     NOT NULL COMMENT '开始时间',
    end_at            DATETIME(3)     NOT NULL COMMENT '结束时间',
    register_type     TINYINT         NOT NULL DEFAULT 0 COMMENT '0公开报名 1需密码',
    register_password VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '报名密码明文（简易）',
    freeze_minutes    INT             NOT NULL DEFAULT 0 COMMENT '结束前封榜分钟，0=不封',
    penalty_minutes   INT             NOT NULL DEFAULT 20 COMMENT 'ACM 每次非CE罚时分钟',
    oi_score_policy   VARCHAR(16)     NOT NULL DEFAULT 'last' COMMENT 'last|best',
    status            TINYINT         NOT NULL DEFAULT 0 COMMENT '0草稿 1已发布 2已结束',
    created_by        BIGINT UNSIGNED NOT NULL DEFAULT 0,
    updated_by        BIGINT UNSIGNED NOT NULL DEFAULT 0,
    created_at        DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at        DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_oj_contest_status_time (status, start_at, end_at),
    KEY idx_oj_contest_updated (updated_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 竞赛';

-- 2. 竞赛题目
CREATE TABLE IF NOT EXISTS oj_contest_problem (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    contest_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
    problem_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
    label      VARCHAR(8)      NOT NULL DEFAULT '' COMMENT '赛内题号 A/B/C',
    score      INT             NOT NULL DEFAULT 100 COMMENT 'OI/作业分值',
    sort       INT             NOT NULL DEFAULT 0,
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_oj_cp_contest_problem (contest_id, problem_id),
    UNIQUE KEY uk_oj_cp_contest_label (contest_id, label),
    KEY idx_oj_cp_contest_sort (contest_id, sort)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 竞赛题目';

-- 3. 报名
CREATE TABLE IF NOT EXISTS oj_contest_registration (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    contest_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
    user_id    BIGINT UNSIGNED NOT NULL DEFAULT 0,
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_oj_cr_contest_user (contest_id, user_id),
    KEY idx_oj_cr_user (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 竞赛报名';

-- 4. 提交挂竞赛
SET @col_contest := (
  SELECT COUNT(*) FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'oj_submission' AND COLUMN_NAME = 'contest_id'
);
SET @sql := IF(@col_contest = 0,
  'ALTER TABLE oj_submission ADD COLUMN contest_id BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT ''竞赛ID，0=练习'' AFTER problem_id, ADD COLUMN contest_problem_id BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT ''竞赛题目行ID'' AFTER contest_id, ADD KEY idx_oj_sub_contest_user_problem (contest_id, user_id, problem_id, created_at)',
  'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 5. 菜单与权限（挂在 /oj 下，组件 biz/oj/contest）
SET @sys = 0;
SET @role_id = 1;
SET @dir_oj = 300;
SET @menu_oj_contest = 340;
SET @btn_c_page = 341;
SET @btn_c_detail = 342;
SET @btn_c_create = 343;
SET @btn_c_update = 344;
SET @btn_c_publish = 345;
SET @btn_c_bind = 346;
SET @btn_c_reg = 347;
SET @btn_c_rank = 348;
SET @btn_c_end = 349;
SET @btn_c_delete = 350;

INSERT INTO sys_resources
(id, parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
VALUES
(@menu_oj_contest, @dir_oj, '竞赛管理', 'menu', NULL, 'contest', 'biz/oj/contest/index', '', 'OjContest', 'trophy', 0, 1, 0, 5, 1, @sys, @sys),
(@btn_c_page, @menu_oj_contest, '竞赛分页', 'button', 'oj:contest:page', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_c_detail, @menu_oj_contest, '竞赛详情', 'button', 'oj:contest:detail', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_c_create, @menu_oj_contest, '竞赛创建', 'button', 'oj:contest:create', '', '', '', '', '', 1, 0, 0, 3, 1, @sys, @sys),
(@btn_c_update, @menu_oj_contest, '竞赛更新', 'button', 'oj:contest:update', '', '', '', '', '', 1, 0, 0, 4, 1, @sys, @sys),
(@btn_c_publish, @menu_oj_contest, '竞赛发布', 'button', 'oj:contest:publish', '', '', '', '', '', 1, 0, 0, 5, 1, @sys, @sys),
(@btn_c_bind, @menu_oj_contest, '竞赛组题', 'button', 'oj:contest:problem-bind', '', '', '', '', '', 1, 0, 0, 6, 1, @sys, @sys),
(@btn_c_reg, @menu_oj_contest, '竞赛报名管理', 'button', 'oj:contest:registration', '', '', '', '', '', 1, 0, 0, 7, 1, @sys, @sys),
(@btn_c_rank, @menu_oj_contest, '竞赛榜单', 'button', 'oj:contest:rank', '', '', '', '', '', 1, 0, 0, 8, 1, @sys, @sys),
(@btn_c_end, @menu_oj_contest, '竞赛结束', 'button', 'oj:contest:end', '', '', '', '', '', 1, 0, 0, 9, 1, @sys, @sys),
(@btn_c_delete, @menu_oj_contest, '竞赛删除', 'button', 'oj:contest:delete', '', '', '', '', '', 1, 0, 0, 10, 1, @sys, @sys)
ON DUPLICATE KEY UPDATE name=VALUES(name), perm_code=VALUES(perm_code), component_path=VALUES(component_path), path=VALUES(path), route_name=VALUES(route_name), icon=VALUES(icon), sort=VALUES(sort), updated_by=VALUES(updated_by);

INSERT INTO rel_role_resources (role_id, resource_id, resource_type, created_by)
SELECT @role_id, id, type, @sys FROM sys_resources
WHERE id BETWEEN 340 AND 350
  AND NOT EXISTS (
    SELECT 1 FROM rel_role_resources r WHERE r.role_id=@role_id AND r.resource_id=sys_resources.id
  );
