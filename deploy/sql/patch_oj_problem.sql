-- OJ 题库 / 测例 / 提交 / 判题任务
USE acoj_gozero;

CREATE TABLE IF NOT EXISTS oj_problem (
    id               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    problem_key      VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '对外题号',
    title            VARCHAR(200)    NOT NULL DEFAULT '' COMMENT '标题',
    statement_format VARCHAR(16)     NOT NULL DEFAULT 'markdown' COMMENT '题面格式：markdown|html',
    description      MEDIUMTEXT      NOT NULL COMMENT '题目描述',
    input_desc       MEDIUMTEXT      NOT NULL COMMENT '输入描述',
    output_desc      MEDIUMTEXT      NOT NULL COMMENT '输出描述',
    hint             MEDIUMTEXT      NOT NULL COMMENT '提示',
    time_limit_ms    INT             NOT NULL DEFAULT 1000 COMMENT '时限毫秒',
    memory_limit_mb  INT             NOT NULL DEFAULT 256 COMMENT '内存上限 MiB',
    output_limit_kb  INT             NOT NULL DEFAULT 16384 COMMENT '输出上限 KiB',
    difficulty       TINYINT         NOT NULL DEFAULT 1 COMMENT '难度：1入门 2普及 3提高 4省选 5NOI',
    source           VARCHAR(255)    NOT NULL DEFAULT '' COMMENT '来源',
    category_id      BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '分类 ID，0=未分类',
    allowed_languages VARCHAR(64)    NOT NULL DEFAULT '' COMMENT '允许语言，空=全部；如 c,cpp,go',
    status           TINYINT         NOT NULL DEFAULT 0 COMMENT '0草稿 1已发布 2下线',
    visibility       TINYINT         NOT NULL DEFAULT 0 COMMENT '0公开 1私有',
    spj_mode         VARCHAR(16)     NOT NULL DEFAULT 'none' COMMENT 'none|legacy|testlib',
    checker_object_key VARCHAR(512)  NOT NULL DEFAULT '' COMMENT 'SPJ 对象键（预留）',
    sync_version     BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '测例同步版本',
    synced_at        DATETIME(3)     NULL COMMENT '最近同步时间',
    submit_count     INT             NOT NULL DEFAULT 0 COMMENT '提交数',
    accept_count     INT             NOT NULL DEFAULT 0 COMMENT '通过数',
    created_by       BIGINT UNSIGNED NOT NULL DEFAULT 0,
    updated_by       BIGINT UNSIGNED NOT NULL DEFAULT 0,
    created_at       DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at       DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_oj_problem_key (problem_key),
    KEY idx_oj_problem_status (status),
    KEY idx_oj_problem_visibility (visibility),
    KEY idx_oj_problem_difficulty (difficulty),
    KEY idx_oj_problem_category (category_id),
    KEY idx_oj_problem_updated (updated_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 题目';

CREATE TABLE IF NOT EXISTS oj_problem_sample (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    problem_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
    input_text MEDIUMTEXT      NOT NULL,
    output_text MEDIUMTEXT     NOT NULL,
    sort       INT             NOT NULL DEFAULT 0,
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_oj_sample_problem (problem_id, sort)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 样例';

CREATE TABLE IF NOT EXISTS oj_problem_testcase (
    id                 BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    problem_id         BIGINT UNSIGNED NOT NULL DEFAULT 0,
    case_key           VARCHAR(64)     NOT NULL DEFAULT '',
    sort               INT             NOT NULL DEFAULT 0,
    score              INT             NOT NULL DEFAULT 0,
    enabled            TINYINT         NOT NULL DEFAULT 1,
    input_object_key   VARCHAR(512)    NOT NULL DEFAULT '',
    output_object_key  VARCHAR(512)    NOT NULL DEFAULT '',
    input_size         BIGINT UNSIGNED NOT NULL DEFAULT 0,
    output_size        BIGINT UNSIGNED NOT NULL DEFAULT 0,
    input_sha256       CHAR(64)        NOT NULL DEFAULT '',
    output_sha256      CHAR(64)        NOT NULL DEFAULT '',
    created_at         DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at         DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_oj_case_problem_key (problem_id, case_key),
    KEY idx_oj_case_problem_sort (problem_id, sort)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 正式测例元数据';

CREATE TABLE IF NOT EXISTS oj_tag (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    name       VARCHAR(64)     NOT NULL DEFAULT '',
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_oj_tag_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 标签';

CREATE TABLE IF NOT EXISTS oj_rel_problem_tag (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    problem_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
    tag_id     BIGINT UNSIGNED NOT NULL DEFAULT 0,
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_oj_rel_problem_tag (problem_id, tag_id),
    KEY idx_rel_tag_problem (tag_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='题目-标签';

CREATE TABLE IF NOT EXISTS oj_import_job (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    format        VARCHAR(16)     NOT NULL DEFAULT '',
    status        TINYINT         NOT NULL DEFAULT 0 COMMENT '0进行中 1成功 2部分失败 3失败',
    success_count INT             NOT NULL DEFAULT 0,
    fail_count    INT             NOT NULL DEFAULT 0,
    message       VARCHAR(1000)   NOT NULL DEFAULT '',
    detail_json   MEDIUMTEXT      NOT NULL,
    created_by    BIGINT UNSIGNED NOT NULL DEFAULT 0,
    created_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_oj_import_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 导入任务';

CREATE TABLE IF NOT EXISTS oj_submission (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id      BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT 'biz_user.id',
    problem_id   BIGINT UNSIGNED NOT NULL DEFAULT 0,
    language     VARCHAR(16)     NOT NULL DEFAULT '',
    submit_kind  TINYINT         NOT NULL DEFAULT 0 COMMENT '0正式 1样例测试',
    source_code  MEDIUMTEXT      NOT NULL,
    status       TINYINT         NOT NULL DEFAULT 0 COMMENT '0pending 1judging 2done',
    verdict      VARCHAR(32)     NOT NULL DEFAULT 'Pending',
    time_ms      INT             NOT NULL DEFAULT 0,
    memory_kb    INT             NOT NULL DEFAULT 0,
    pass_count   INT             NOT NULL DEFAULT 0,
    total_count  INT             NOT NULL DEFAULT 0,
    judge_message VARCHAR(1000)  NOT NULL DEFAULT '',
    created_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_oj_sub_user (user_id, created_at),
    KEY idx_oj_sub_problem (problem_id, created_at),
    KEY idx_oj_sub_user_problem (user_id, problem_id, id),
    KEY idx_oj_sub_status (status, created_at),
    KEY idx_oj_sub_verdict (verdict)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 提交';

CREATE TABLE IF NOT EXISTS oj_submission_case (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    submission_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
    case_key      VARCHAR(64)     NOT NULL DEFAULT '',
    verdict       VARCHAR(32)     NOT NULL DEFAULT '',
    time_ms       INT             NOT NULL DEFAULT 0,
    memory_kb     INT             NOT NULL DEFAULT 0,
    message       VARCHAR(500)    NOT NULL DEFAULT '',
    PRIMARY KEY (id),
    KEY idx_oj_sub_case (submission_id, case_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 提交分点结果';

CREATE TABLE IF NOT EXISTS oj_judge_task (
    id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    submission_id   BIGINT UNSIGNED NOT NULL DEFAULT 0,
    sandbox_task_id VARCHAR(64)     NOT NULL DEFAULT '',
    state           VARCHAR(16)     NOT NULL DEFAULT 'pending',
    output_dir      VARCHAR(255)    NOT NULL DEFAULT '',
    cases_file      VARCHAR(255)    NOT NULL DEFAULT '',
    message         VARCHAR(1000)   NOT NULL DEFAULT '',
    created_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uk_oj_judge_sandbox_task (sandbox_task_id),
    KEY idx_oj_judge_submission (submission_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 沙箱判题任务';

-- 菜单与按钮（ID 段 300+）
SET @sys = 0;
SET @role_id = 1; -- 超级管理员
SET @dir_oj = 300;
SET @menu_oj_problem = 301;
SET @menu_oj_submission = 302;
SET @btn_oj_p_c = 310;
SET @btn_oj_p_u = 311;
SET @btn_oj_p_d = 312;
SET @btn_oj_p_dt = 313;
SET @btn_oj_p_p = 314;
SET @btn_oj_p_import = 315;
SET @btn_oj_tc_page = 316;
SET @btn_oj_tc_upload = 317;
SET @btn_oj_tc_delete = 318;
SET @btn_oj_tc_sync = 319;
SET @btn_oj_sub_page = 320;
SET @btn_oj_sub_detail = 321;

INSERT INTO sys_resources
(id, parent_id, name, type, perm_code, path, component_path, redirect, route_name, icon, hidden, keep_alive, affix, sort, status, created_by, updated_by)
VALUES
(@dir_oj, 0, '在线判题', 'directory', NULL, '/oj', '', '/oj/problem', 'Oj', 'code', 0, 0, 0, 3, 1, @sys, @sys),
(@menu_oj_problem, @dir_oj, '题目管理', 'menu', NULL, 'problem', 'biz/oj/problem/index', '', 'OjProblem', 'book-open', 0, 1, 0, 1, 1, @sys, @sys),
(@menu_oj_submission, @dir_oj, '提交记录', 'menu', NULL, 'submission', 'biz/oj/submission/index', '', 'OjSubmission', 'file-search', 0, 1, 0, 2, 1, @sys, @sys),
(@btn_oj_p_c, @menu_oj_problem, '题目创建', 'button', 'oj:problem:create', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_oj_p_u, @menu_oj_problem, '题目更新', 'button', 'oj:problem:update', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys),
(@btn_oj_p_d, @menu_oj_problem, '题目删除', 'button', 'oj:problem:delete', '', '', '', '', '', 1, 0, 0, 3, 1, @sys, @sys),
(@btn_oj_p_dt, @menu_oj_problem, '题目详情', 'button', 'oj:problem:detail', '', '', '', '', '', 1, 0, 0, 4, 1, @sys, @sys),
(@btn_oj_p_p, @menu_oj_problem, '题目分页', 'button', 'oj:problem:page', '', '', '', '', '', 1, 0, 0, 5, 1, @sys, @sys),
(@btn_oj_p_import, @menu_oj_problem, '题目导入', 'button', 'oj:problem:import', '', '', '', '', '', 1, 0, 0, 6, 1, @sys, @sys),
(@btn_oj_tc_page, @menu_oj_problem, '测例分页', 'button', 'oj:testcase:page', '', '', '', '', '', 1, 0, 0, 7, 1, @sys, @sys),
(@btn_oj_tc_upload, @menu_oj_problem, '测例上传', 'button', 'oj:testcase:upload', '', '', '', '', '', 1, 0, 0, 8, 1, @sys, @sys),
(@btn_oj_tc_delete, @menu_oj_problem, '测例删除', 'button', 'oj:testcase:delete', '', '', '', '', '', 1, 0, 0, 9, 1, @sys, @sys),
(@btn_oj_tc_sync, @menu_oj_problem, '测例同步', 'button', 'oj:testcase:sync', '', '', '', '', '', 1, 0, 0, 10, 1, @sys, @sys),
(@btn_oj_sub_page, @menu_oj_submission, '提交分页', 'button', 'oj:submission:page', '', '', '', '', '', 1, 0, 0, 1, 1, @sys, @sys),
(@btn_oj_sub_detail, @menu_oj_submission, '提交详情', 'button', 'oj:submission:detail', '', '', '', '', '', 1, 0, 0, 2, 1, @sys, @sys)
ON DUPLICATE KEY UPDATE name=VALUES(name), perm_code=VALUES(perm_code), component_path=VALUES(component_path), updated_by=VALUES(updated_by);

INSERT INTO rel_role_resources (role_id, resource_id, resource_type, created_by)
SELECT @role_id, id, type, @sys FROM sys_resources
WHERE id BETWEEN 300 AND 321
  AND NOT EXISTS (
    SELECT 1 FROM rel_role_resources r WHERE r.role_id=@role_id AND r.resource_id=sys_resources.id
  );
