-- 竞赛相似检测：批次 + 内部 run
-- docker exec -i mysql mysql -uroot -p... --default-character-set=utf8mb4 acoj_gozero < this.sql
USE acoj_gozero;
SET NAMES utf8mb4;

CREATE TABLE IF NOT EXISTS oj_contest_similarity_batch (
    id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    contest_id     BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '竞赛ID',
    problem_id     BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '题目ID，0=全赛',
    status         VARCHAR(16)     NOT NULL DEFAULT 'pending' COMMENT 'pending|running|done|failed',
    threshold      DOUBLE          NOT NULL DEFAULT 0.3 COMMENT '引擎阈值',
    run_total      INT             NOT NULL DEFAULT 0 COMMENT '内部 run 总数',
    run_done       INT             NOT NULL DEFAULT 0 COMMENT '已完成 run 数',
    run_failed     INT             NOT NULL DEFAULT 0 COMMENT '失败 run 数',
    pair_count     INT             NOT NULL DEFAULT 0 COMMENT '合并可疑对数',
    max_similarity DOUBLE          NOT NULL DEFAULT 0 COMMENT '最高相似度',
    message        VARCHAR(1000)   NOT NULL DEFAULT '' COMMENT '摘要/跳过说明',
    created_by     BIGINT UNSIGNED NOT NULL DEFAULT 0,
    created_at     DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at     DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_oj_sim_batch_contest_created (contest_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 竞赛查重批次';

CREATE TABLE IF NOT EXISTS oj_contest_similarity_run (
    id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    batch_id        BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '批次ID',
    contest_id      BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '竞赛ID',
    problem_id      BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '题目ID',
    language        VARCHAR(16)     NOT NULL DEFAULT '' COMMENT '引擎语言',
    status          VARCHAR(16)     NOT NULL DEFAULT 'pending' COMMENT 'pending|running|done|failed',
    job_id          VARCHAR(64)     NOT NULL DEFAULT '' COMMENT 'light-similarity job/run id',
    result_dir      VARCHAR(512)    NOT NULL DEFAULT '' COMMENT 'ACOJ 本地结果目录',
    pair_count      INT             NOT NULL DEFAULT 0,
    max_similarity  DOUBLE          NOT NULL DEFAULT 0,
    summary_json    MEDIUMTEXT      NOT NULL COMMENT '任务摘要 JSON',
    error_message   VARCHAR(1000)   NOT NULL DEFAULT '',
    created_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_oj_sim_run_batch (batch_id),
    KEY idx_oj_sim_run_contest_problem_lang (contest_id, problem_id, language)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 竞赛查重内部 run';
