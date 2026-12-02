-- 提交类型：正式测例 / 样例测试
USE acoj_gozero;

ALTER TABLE oj_submission
    ADD COLUMN submit_kind TINYINT NOT NULL DEFAULT 0 COMMENT '0正式 1样例测试' AFTER language;
