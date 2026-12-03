-- OJ 演示竞赛（可重复执行：按标题 [Demo] 前缀幂等清理后重建）
-- docker exec -i mysql mysql -uroot -p... --default-character-set=utf8mb4 acoj_gozero < this.sql
USE acoj_gozero;
SET NAMES utf8mb4;
-- 与应用 DSN loc=Local（CST）对齐，避免容器 UTC 导致赛程阶段错乱
SET time_zone = '+08:00';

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
SET @p1 = (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1001' LIMIT 1);
SET @p2 = (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1002' LIMIT 1);
SET @p3 = (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1003' LIMIT 1);
SET @p4 = (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1004' LIMIT 1);
SET @p5 = (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1005' LIMIT 1);

SET @p1 = IFNULL(@p1, (SELECT id FROM oj_problem WHERE status = 1 ORDER BY id LIMIT 1));
SET @p2 = IFNULL(@p2, @p1);
SET @p3 = IFNULL(@p3, @p1);
SET @p4 = IFNULL(@p4, @p1);
SET @p5 = IFNULL(@p5, @p1);

SET @biz_user = (SELECT id FROM biz_user ORDER BY id LIMIT 1);

-- 3. 草稿 ACM（仅管理端可见）
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] 草稿练习赛', 'acm',
  '演示用草稿竞赛，门户不可见。可用于试配置组题与发布流程。',
  DATE_ADD(NOW(), INTERVAL 3 DAY), DATE_ADD(NOW(), INTERVAL 3 DAY) + INTERVAL 5 HOUR,
  0, '', 60, 20, 'last', 0
);
SET @c_draft = LAST_INSERT_ID();

INSERT INTO oj_contest_problem (contest_id, problem_id, label, score, sort) VALUES
(@c_draft, @p1, 'A', 100, 0),
(@c_draft, @p2, 'B', 100, 1);

-- 4. 未开始 ACM（已发布）
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] 周末热身 ACM', 'acm',
  '演示未开始竞赛：可报名；开赛后可做题与看榜。封榜结束前 60 分钟。',
  DATE_ADD(NOW(), INTERVAL 2 DAY), DATE_ADD(NOW(), INTERVAL 2 DAY) + INTERVAL 3 HOUR,
  0, '', 60, 20, 'last', 1
);
SET @c_upcoming = LAST_INSERT_ID();

INSERT INTO oj_contest_problem (contest_id, problem_id, label, score, sort) VALUES
(@c_upcoming, @p1, 'A', 100, 0),
(@c_upcoming, @p2, 'B', 100, 1),
(@c_upcoming, @p3, 'C', 100, 2);

-- 5. 进行中 OI
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] 进行中 OI 练习', 'oi',
  '演示进行中 OI：按最后一次得分计分。已报名用户可进题作答。',
  DATE_SUB(NOW(), INTERVAL 1 HOUR), DATE_ADD(NOW(), INTERVAL 1 DAY),
  0, '', 0, 20, 'last', 1
);
SET @c_running = LAST_INSERT_ID();

INSERT INTO oj_contest_problem (contest_id, problem_id, label, score, sort) VALUES
(@c_running, @p1, 'A', 100, 0),
(@c_running, @p3, 'B', 100, 1),
(@c_running, @p4, 'C', 100, 2),
(@c_running, @p5, 'D', 100, 3);

-- 6. 密码报名 + 已结束作业
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] 已结束作业周测', 'homework',
  '演示已结束作业赛。报名密码：demo123。',
  DATE_SUB(NOW(), INTERVAL 10 DAY), DATE_SUB(NOW(), INTERVAL 3 DAY),
  1, 'demo123', 0, 20, 'best', 2
);
SET @c_ended = LAST_INSERT_ID();

INSERT INTO oj_contest_problem (contest_id, problem_id, label, score, sort) VALUES
(@c_ended, @p2, 'A', 100, 0),
(@c_ended, @p4, 'B', 100, 1);

-- 7. 门户用户报名进行中赛 / 未开始赛（有门户用户时）
INSERT INTO oj_contest_registration (contest_id, user_id)
SELECT @c_running, @biz_user FROM DUAL WHERE @biz_user IS NOT NULL
ON DUPLICATE KEY UPDATE contest_id = VALUES(contest_id);

INSERT INTO oj_contest_registration (contest_id, user_id)
SELECT @c_upcoming, @biz_user FROM DUAL WHERE @biz_user IS NOT NULL
ON DUPLICATE KEY UPDATE contest_id = VALUES(contest_id);
