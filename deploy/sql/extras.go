package schema

const extrasSQL = `
CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_org_code ON sys_org (code);
CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_user_username ON sys_user (username);
CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_user_email ON sys_user (email);
CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_role_code ON sys_role (code);
CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_resources_perm_code ON sys_resources (perm_code);
CREATE UNIQUE INDEX IF NOT EXISTS uk_rel_user_role ON rel_user_role (user_id, role_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_rel_role_resources ON rel_role_resources (role_id, resource_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_rel_role_orgs ON rel_role_orgs (role_id, org_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_config_key ON sys_config (config_key);
CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_dict_code_value ON sys_dict (dict_code, value);
CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_file_object_key ON sys_file (object_key);
CREATE UNIQUE INDEX IF NOT EXISTS uk_biz_file_object_key ON biz_file (object_key);
CREATE UNIQUE INDEX IF NOT EXISTS uk_sys_file_upload_id ON sys_file_upload (upload_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_biz_file_upload_id ON biz_file_upload (upload_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_user_shortcut_resource ON sys_user_shortcut (user_id, resource_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_biz_user_username ON biz_user (username);
CREATE UNIQUE INDEX IF NOT EXISTS uk_biz_user_email ON biz_user (email);
CREATE UNIQUE INDEX IF NOT EXISTS uk_oj_problem_key ON oj_problem (problem_key);
CREATE UNIQUE INDEX IF NOT EXISTS uk_oj_category_name ON oj_category (name);
CREATE UNIQUE INDEX IF NOT EXISTS uk_oj_case_problem_key ON oj_problem_testcase (problem_id, case_key);
CREATE UNIQUE INDEX IF NOT EXISTS uk_oj_tag_name ON oj_tag (name);
CREATE UNIQUE INDEX IF NOT EXISTS uk_oj_rel_problem_tag ON oj_rel_problem_tag (problem_id, tag_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_oj_cp_contest_problem ON oj_contest_problem (contest_id, problem_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_oj_cp_contest_label ON oj_contest_problem (contest_id, label);
CREATE UNIQUE INDEX IF NOT EXISTS uk_oj_cr_contest_user ON oj_contest_registration (contest_id, user_id);
CREATE UNIQUE INDEX IF NOT EXISTS uk_oj_judge_sandbox_task ON oj_judge_task (sandbox_task_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_oj_submission_request ON oj_submission (user_id, request_id);
CREATE UNIQUE INDEX IF NOT EXISTS similarity_request ON oj_contest_similarity_batch (created_by, request_id);

CREATE INDEX IF NOT EXISTS idx_sys_org_parent ON sys_org (parent_id);
CREATE INDEX IF NOT EXISTS idx_sys_user_org ON sys_user (org_id);
CREATE INDEX IF NOT EXISTS idx_sys_resources_parent ON sys_resources (parent_id);
CREATE INDEX IF NOT EXISTS idx_rel_role_res_type ON rel_role_resources (role_id, resource_type);
CREATE INDEX IF NOT EXISTS idx_rel_role_orgs_org ON rel_role_orgs (org_id);
CREATE INDEX IF NOT EXISTS idx_sys_config_group ON sys_config (group_name, status);
CREATE INDEX IF NOT EXISTS idx_sys_dict_parent ON sys_dict (parent_id);
CREATE INDEX IF NOT EXISTS idx_sys_dict_code ON sys_dict (dict_code);
CREATE INDEX IF NOT EXISTS idx_sys_notice_side_status_publish ON sys_notice (side, status, publish_at);
CREATE INDEX IF NOT EXISTS idx_sys_file_created_by ON sys_file (created_by);
CREATE INDEX IF NOT EXISTS idx_sys_file_biz ON sys_file (biz_type, biz_id);
CREATE INDEX IF NOT EXISTS idx_sys_file_created_at ON sys_file (created_at);
CREATE INDEX IF NOT EXISTS idx_biz_file_created_by ON biz_file (created_by);
CREATE INDEX IF NOT EXISTS idx_biz_file_biz ON biz_file (biz_type, biz_id);
CREATE INDEX IF NOT EXISTS idx_biz_file_created_at ON biz_file (created_at);
CREATE INDEX IF NOT EXISTS idx_sys_file_upload_owner ON sys_file_upload (created_by, status);
CREATE INDEX IF NOT EXISTS idx_sys_file_upload_expire ON sys_file_upload (expire_at);
CREATE INDEX IF NOT EXISTS idx_biz_file_upload_owner ON biz_file_upload (created_by, status);
CREATE INDEX IF NOT EXISTS idx_biz_file_upload_expire ON biz_file_upload (expire_at);
CREATE INDEX IF NOT EXISTS idx_user_shortcut_user_sort ON sys_user_shortcut (user_id, sort);
CREATE INDEX IF NOT EXISTS idx_biz_pwd_hist_user ON biz_password_history (user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_pwd_hist_user ON sys_password_history (user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_login_log_time ON sys_login_log (created_at);
CREATE INDEX IF NOT EXISTS idx_login_log_user ON sys_login_log (username, created_at);
CREATE INDEX IF NOT EXISTS idx_audit_outbox_claim ON sys_audit_outbox (status, finalized, next_retry_at);
CREATE INDEX IF NOT EXISTS idx_audit_outbox_lease ON sys_audit_outbox (locked_until);
CREATE INDEX IF NOT EXISTS idx_oper_log_time ON sys_oper_log (created_at);
CREATE INDEX IF NOT EXISTS idx_oper_log_user ON sys_oper_log (user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_oj_problem_status ON oj_problem (status);
CREATE INDEX IF NOT EXISTS idx_oj_problem_visibility ON oj_problem (visibility);
CREATE INDEX IF NOT EXISTS idx_oj_problem_difficulty ON oj_problem (difficulty);
CREATE INDEX IF NOT EXISTS idx_oj_problem_category ON oj_problem (category_id);
CREATE INDEX IF NOT EXISTS idx_oj_problem_updated ON oj_problem (updated_at);
CREATE INDEX IF NOT EXISTS idx_oj_category_sort ON oj_category (sort, id);
CREATE INDEX IF NOT EXISTS idx_oj_sample_problem ON oj_problem_sample (problem_id, sort);
CREATE INDEX IF NOT EXISTS idx_oj_case_problem_sort ON oj_problem_testcase (problem_id, sort);
CREATE INDEX IF NOT EXISTS idx_rel_tag_problem ON oj_rel_problem_tag (tag_id);
CREATE INDEX IF NOT EXISTS idx_oj_import_created ON oj_import_job (created_at);
CREATE INDEX IF NOT EXISTS idx_oj_sub_user ON oj_submission (user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_oj_sub_problem ON oj_submission (problem_id, created_at);
CREATE INDEX IF NOT EXISTS idx_oj_sub_user_problem ON oj_submission (user_id, problem_id, id);
CREATE INDEX IF NOT EXISTS idx_oj_sub_status ON oj_submission (status, created_at);
CREATE INDEX IF NOT EXISTS idx_oj_sub_verdict ON oj_submission (verdict);
CREATE INDEX IF NOT EXISTS idx_oj_sub_contest_user_problem ON oj_submission (contest_id, user_id, problem_id, created_at);
CREATE INDEX IF NOT EXISTS idx_oj_contest_status_time ON oj_contest (status, start_at, end_at);
CREATE INDEX IF NOT EXISTS idx_oj_contest_visibility ON oj_contest (visibility);
CREATE INDEX IF NOT EXISTS idx_oj_contest_updated ON oj_contest (updated_at);
CREATE INDEX IF NOT EXISTS idx_oj_cp_contest_sort ON oj_contest_problem (contest_id, sort);
CREATE INDEX IF NOT EXISTS idx_oj_cr_user ON oj_contest_registration (user_id);
CREATE INDEX IF NOT EXISTS idx_oj_sub_case ON oj_submission_case (submission_id, case_key);
CREATE INDEX IF NOT EXISTS idx_oj_judge_submission ON oj_judge_task (submission_id);
CREATE INDEX IF NOT EXISTS idx_oj_ca_contest_status_pub ON oj_contest_announcement (contest_id, status, publish_at);
CREATE INDEX IF NOT EXISTS idx_oj_cq_contest_public_created ON oj_contest_question (contest_id, is_public, created_at);
CREATE INDEX IF NOT EXISTS idx_oj_cq_contest_user ON oj_contest_question (contest_id, user_id);
CREATE INDEX IF NOT EXISTS idx_oj_sim_batch_contest_created ON oj_contest_similarity_batch (contest_id, created_at);
CREATE INDEX IF NOT EXISTS idx_oj_sim_run_batch ON oj_contest_similarity_run (batch_id);
CREATE INDEX IF NOT EXISTS idx_oj_sim_run_contest_problem_lang ON oj_contest_similarity_run (contest_id, problem_id, language);

CREATE INDEX IF NOT EXISTS idx_submission_pending ON oj_submission (id) WHERE status = 0;
CREATE INDEX IF NOT EXISTS idx_submission_user_created ON oj_submission (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_submission_judge_lease ON oj_submission (judge_lease_until, id) WHERE status = 1;
CREATE UNIQUE INDEX IF NOT EXISTS sandbox_job_id ON oj_submission (sandbox_job_id) WHERE sandbox_job_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS similarity_dispatch ON oj_contest_similarity_run (due_at) WHERE due_at IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS similarity_job ON oj_contest_similarity_run (job_id) WHERE source_dir <> '';

DO $$
DECLARE r record;
BEGIN
    FOR r IN
        SELECT n.nspname, c.relname, con.conname
        FROM pg_constraint con
        JOIN pg_class c ON c.oid = con.conrelid
        JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE con.contype = 'f' AND n.nspname = current_schema()
    LOOP
        EXECUTE format('ALTER TABLE %I.%I DROP CONSTRAINT %I', r.nspname, r.relname, r.conname);
    END LOOP;
    FOR r IN
        SELECT n.nspname, c.relname, t.tgname
        FROM pg_trigger t
        JOIN pg_class c ON c.oid = t.tgrelid
        JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE NOT t.tgisinternal AND n.nspname = current_schema()
    LOOP
        EXECUTE format('DROP TRIGGER IF EXISTS %I ON %I.%I', r.tgname, r.nspname, r.relname);
    END LOOP;
END $$;

DROP FUNCTION IF EXISTS touch_updated_at();
`

const commentsSQL = `
COMMENT ON TABLE sys_org IS '后台组织树及组织状态';
COMMENT ON TABLE sys_user IS '后台账号、认证凭据和生命周期状态';
COMMENT ON TABLE sys_role IS '后台角色和数据权限范围';
COMMENT ON TABLE sys_resources IS '后台菜单、按钮和接口权限资源';
COMMENT ON TABLE rel_user_role IS '后台用户与角色的授权关系';
COMMENT ON TABLE rel_role_resources IS '角色与资源的授权关系';
COMMENT ON TABLE rel_role_orgs IS '角色获授权访问的组织';
COMMENT ON TABLE sys_config IS '运行时系统配置项及其分类';
COMMENT ON TABLE sys_dict IS '业务字典项目及展示顺序';
COMMENT ON TABLE sys_notice IS '后台公告及发布状态';
COMMENT ON TABLE sys_file IS '后台文件对象、存储位置和元数据';
COMMENT ON TABLE biz_file IS '门户文件对象、存储位置和元数据';
COMMENT ON TABLE sys_file_upload IS '后台文件分片上传会话';
COMMENT ON TABLE biz_file_upload IS '门户文件分片上传会话';
COMMENT ON TABLE sys_user_shortcut IS '后台用户自定义快捷入口';
COMMENT ON TABLE biz_user IS '门户账号、认证凭据和生命周期状态';
COMMENT ON TABLE biz_password_history IS '门户账号历史密码摘要';
COMMENT ON TABLE sys_password_history IS '后台账号历史密码摘要';
COMMENT ON TABLE sys_login_log IS '账号登录审计记录';
COMMENT ON TABLE sys_audit_outbox IS '可靠写入审计日志的待处理事件';
COMMENT ON TABLE sys_oper_log IS '后台操作审计记录';
COMMENT ON TABLE oj_problem IS '题库题目、运行限制和提交统计';
COMMENT ON TABLE oj_category IS '题库分类和展示顺序';
COMMENT ON TABLE oj_problem_sample IS '题目公开输入输出样例';
COMMENT ON TABLE oj_problem_testcase IS '题目正式测例及其存储元数据';
COMMENT ON TABLE oj_tag IS '题目标签字典';
COMMENT ON TABLE oj_rel_problem_tag IS '题目和标签的关联关系';
COMMENT ON TABLE oj_import_job IS '题目导入任务、进度及错误信息';
COMMENT ON TABLE oj_submission IS '判题提交、请求幂等键、执行租约以及沙箱投递和回放状态';
COMMENT ON TABLE oj_contest IS '竞赛时间、可见性及报名规则';
COMMENT ON TABLE oj_contest_problem IS '竞赛组题、分值和展示顺序';
COMMENT ON TABLE oj_contest_registration IS '用户竞赛报名与邀请记录';
COMMENT ON TABLE oj_submission_case IS '判题提交的逐测例结果';
COMMENT ON TABLE oj_judge_task IS '历史判题任务记录';
COMMENT ON TABLE oj_contest_announcement IS '竞赛公告和发布状态';
COMMENT ON TABLE oj_contest_question IS '参赛者提问及管理员答复';
COMMENT ON TABLE oj_contest_similarity_batch IS '竞赛查重请求及子任务汇总状态';
COMMENT ON TABLE oj_contest_similarity_run IS '竞赛查重子任务、Outbox 投递状态和结果位置';
`
