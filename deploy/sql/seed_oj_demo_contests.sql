DO $seed$
DECLARE
    v_biz_user bigint;
    v_c_draft bigint;
    v_c_ended bigint;
    v_c_running bigint;
    v_c_upcoming bigint;
    v_p1 bigint;
    v_p2 bigint;
    v_p3 bigint;
    v_p4 bigint;
    v_p5 bigint;
BEGIN
-- OJ 演示竞赛（可重复执行：按标题 [Demo] 前缀幂等清理后重建）
-- docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U acoj -d acoj < this.sql


-- 按 PostgreSQL 会话时区计算赛程


-- 1. 清理旧 demo 竞赛挂载（提交仅解关联，不删提交）
UPDATE oj_submission
SET contest_id = 0, contest_problem_id = 0
WHERE contest_id IN (SELECT id FROM oj_contest WHERE title LIKE '[Demo]%');

DELETE FROM oj_contest_registration
WHERE contest_id IN (SELECT id FROM oj_contest WHERE title LIKE '[Demo]%');

DELETE FROM oj_contest_problem
WHERE contest_id IN (SELECT id FROM oj_contest WHERE title LIKE '[Demo]%');

DELETE FROM oj_contest WHERE title LIKE '[Demo]%';

-- 2. 取已发布 demo 题（不足时回退任意已发布题）
v_p1 := (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1001' LIMIT 1);
v_p2 := (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1002' LIMIT 1);
v_p3 := (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1003' LIMIT 1);
v_p4 := (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1004' LIMIT 1);
v_p5 := (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1005' LIMIT 1);

v_p1 := COALESCE(v_p1, (SELECT id FROM oj_problem WHERE status = 1 ORDER BY id LIMIT 1));
v_p2 := COALESCE(v_p2, v_p1);
v_p3 := COALESCE(v_p3, v_p1);
v_p4 := COALESCE(v_p4, v_p1);
v_p5 := COALESCE(v_p5, v_p1);

v_biz_user := (SELECT id FROM biz_user ORDER BY id LIMIT 1);

-- 3. 草稿 ACM（仅管理端可见）
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] 草稿练习赛', 'acm',
  '演示用草稿竞赛，门户不可见。可用于试配置组题与发布流程。',
  (NOW() + INTERVAL '3 DAY'), (NOW() + INTERVAL '3 DAY') + INTERVAL '5 HOUR',
  0, '', 60, 20, 'last', 0
);
v_c_draft := lastval();

INSERT INTO oj_contest_problem (contest_id, problem_id, label, score, sort) VALUES
(v_c_draft, v_p1, 'A', 100, 0),
(v_c_draft, v_p2, 'B', 100, 1);

-- 4. 未开始 ACM（已发布）
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] 周末热身 ACM', 'acm',
  '演示未开始竞赛：可报名；开赛后可做题与看榜。封榜结束前 60 分钟。',
  (NOW() + INTERVAL '2 DAY'), (NOW() + INTERVAL '2 DAY') + INTERVAL '3 HOUR',
  0, '', 60, 20, 'last', 1
);
v_c_upcoming := lastval();

INSERT INTO oj_contest_problem (contest_id, problem_id, label, score, sort) VALUES
(v_c_upcoming, v_p1, 'A', 100, 0),
(v_c_upcoming, v_p2, 'B', 100, 1),
(v_c_upcoming, v_p3, 'C', 100, 2);

-- 5. 进行中 OI
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] 进行中 OI 练习', 'oi',
  '演示进行中 OI：按最后一次得分计分。已报名用户可进题作答。',
  (NOW() - INTERVAL '1 HOUR'), (NOW() + INTERVAL '1 DAY'),
  0, '', 0, 20, 'last', 1
);
v_c_running := lastval();

INSERT INTO oj_contest_problem (contest_id, problem_id, label, score, sort) VALUES
(v_c_running, v_p1, 'A', 100, 0),
(v_c_running, v_p3, 'B', 100, 1),
(v_c_running, v_p4, 'C', 100, 2),
(v_c_running, v_p5, 'D', 100, 3);

-- 6. 密码报名 + 已结束作业
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] 已结束作业周测', 'homework',
  '演示已结束作业赛。报名密码：demo123。',
  (NOW() - INTERVAL '10 DAY'), (NOW() - INTERVAL '3 DAY'),
  1, 'demo123', 0, 20, 'best', 2
);
v_c_ended := lastval();

INSERT INTO oj_contest_problem (contest_id, problem_id, label, score, sort) VALUES
(v_c_ended, v_p2, 'A', 100, 0),
(v_c_ended, v_p4, 'B', 100, 1);

-- 7. 门户用户报名进行中赛 / 未开始赛（有门户用户时）
INSERT INTO oj_contest_registration (contest_id, user_id)
SELECT v_c_running, v_biz_user  WHERE v_biz_user IS NOT NULL
ON CONFLICT DO NOTHING;

INSERT INTO oj_contest_registration (contest_id, user_id)
SELECT v_c_upcoming, v_biz_user  WHERE v_biz_user IS NOT NULL
ON CONFLICT DO NOTHING;

END $seed$;
