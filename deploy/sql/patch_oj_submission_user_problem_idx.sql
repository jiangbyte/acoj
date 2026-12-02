-- 工作台「本题提交历史」：WHERE user_id=? AND problem_id=? ORDER BY id DESC
-- 原 idx_oj_sub_user (user_id, created_at) / idx_oj_sub_problem (problem_id, created_at) 无法最优覆盖该组合条件。
ALTER TABLE oj_submission
  ADD INDEX idx_oj_sub_user_problem (user_id, problem_id, id);
