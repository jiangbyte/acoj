-- One-time additive migration: existing submissions stay private.
ALTER TABLE oj_submission
    ADD COLUMN source_public TINYINT NOT NULL DEFAULT 0 COMMENT '0私密 1公开' AFTER source_code;
