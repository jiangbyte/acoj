-- 竞赛公告 + 提问答疑
-- docker exec -i mysql mysql -uroot -p... --default-character-set=utf8mb4 acoj_gozero < this.sql
USE acoj_gozero;
SET NAMES utf8mb4;

CREATE TABLE IF NOT EXISTS oj_contest_announcement (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    contest_id BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '竞赛ID',
    title      VARCHAR(200)    NOT NULL DEFAULT '' COMMENT '标题',
    content    MEDIUMTEXT      NOT NULL COMMENT '正文',
    status     TINYINT         NOT NULL DEFAULT 0 COMMENT '0草稿 1已发布',
    publish_at DATETIME(3)     NULL COMMENT '发布时间',
    created_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
    updated_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
    created_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_oj_ca_contest_status_pub (contest_id, status, publish_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 竞赛公告';

CREATE TABLE IF NOT EXISTS oj_contest_question (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    contest_id    BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '竞赛ID',
    user_id       BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '提问用户',
    title         VARCHAR(200)    NOT NULL DEFAULT '' COMMENT '标题',
    content       MEDIUMTEXT      NOT NULL COMMENT '提问正文',
    reply_content MEDIUMTEXT      NOT NULL COMMENT '回复正文',
    replied_by    BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '回复人',
    replied_at    DATETIME(3)     NULL COMMENT '回复时间',
    status        TINYINT         NOT NULL DEFAULT 0 COMMENT '0待回复 1已回复',
    is_public     TINYINT         NOT NULL DEFAULT 0 COMMENT '0仅提问者 1公开答疑',
    created_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_oj_cq_contest_public_created (contest_id, is_public, created_at),
    KEY idx_oj_cq_contest_user (contest_id, user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='OJ 竞赛提问答疑';
