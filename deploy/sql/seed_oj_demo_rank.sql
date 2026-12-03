-- OJ 榜单演示数据（可重复执行：按标题 [Demo]*榜单* 幂等清理后重建）
-- docker exec -i mysql mysql -uroot -p... --default-character-set=utf8mb4 acoj_gozero < this.sql
USE acoj_gozero;
SET NAMES utf8mb4;
-- 与应用 DSN loc=Local（CST）对齐，避免容器 UTC 导致赛程被判已结束
SET time_zone = '+08:00';

-- 1. 清理旧榜单 demo：提交 → 报名 → 组题 → 竞赛；演示账号按用户名清理
DELETE FROM oj_submission
WHERE contest_id IN (SELECT id FROM oj_contest WHERE title LIKE '[Demo]%榜单%');

DELETE FROM oj_contest_registration
WHERE contest_id IN (SELECT id FROM oj_contest WHERE title LIKE '[Demo]%榜单%');

DELETE FROM oj_contest_problem
WHERE contest_id IN (SELECT id FROM oj_contest WHERE title LIKE '[Demo]%榜单%');

DELETE FROM oj_contest WHERE title LIKE '[Demo]%榜单%';

DELETE FROM biz_user WHERE username LIKE 'demo_rank_%';

-- 2. 题目与密码（复用已有 demo 账号哈希）
SET @p1 = (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1001' LIMIT 1);
SET @p2 = (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1002' LIMIT 1);
SET @p3 = (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1003' LIMIT 1);
SET @p5 = (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1005' LIMIT 1);
SET @p6 = (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1006' LIMIT 1);

SET @p1 = IFNULL(@p1, (SELECT id FROM oj_problem WHERE status = 1 ORDER BY id LIMIT 1));
SET @p2 = IFNULL(@p2, @p1);
SET @p3 = IFNULL(@p3, @p1);
SET @p5 = IFNULL(@p5, @p1);
SET @p6 = IFNULL(@p6, @p1);

SET @pwd = (SELECT password_hash FROM biz_user ORDER BY id LIMIT 1);
SET @pwd = IFNULL(@pwd, '$2a$10$XpEpT1QcbEqgJqr19LYJsOXqeHVE/A9QvlaD8DZwzK8aBIPweojcu');

-- 3. 演示选手（8 人，密码与门户首个账号相同）
INSERT INTO biz_user (username, password_hash, nickname, status) VALUES
('demo_rank_01', @pwd, 'Alice', 1),
('demo_rank_02', @pwd, 'Bob', 1),
('demo_rank_03', @pwd, 'Carol', 1),
('demo_rank_04', @pwd, 'Dave', 1),
('demo_rank_05', @pwd, 'Eve', 1),
('demo_rank_06', @pwd, 'Frank', 1),
('demo_rank_07', @pwd, 'Grace', 1),
('demo_rank_08', @pwd, 'Hank', 1);

SET @u1 = (SELECT id FROM biz_user WHERE username = 'demo_rank_01');
SET @u2 = (SELECT id FROM biz_user WHERE username = 'demo_rank_02');
SET @u3 = (SELECT id FROM biz_user WHERE username = 'demo_rank_03');
SET @u4 = (SELECT id FROM biz_user WHERE username = 'demo_rank_04');
SET @u5 = (SELECT id FROM biz_user WHERE username = 'demo_rank_05');
SET @u6 = (SELECT id FROM biz_user WHERE username = 'demo_rank_06');
SET @u7 = (SELECT id FROM biz_user WHERE username = 'demo_rank_07');
SET @u8 = (SELECT id FROM biz_user WHERE username = 'demo_rank_08');

-- 4. ACM 榜单赛：已开赛约 3h，还剩 40min，封榜 60min → 当前封榜中
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, visibility,
  freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] ACM 榜单演示', 'acm',
  '演示 ACM 榜单：多选手多题、罚时差、封榜中。管理端竞赛详情 → 榜单 可查看。',
  DATE_SUB(NOW(), INTERVAL 3 HOUR), DATE_ADD(NOW(), INTERVAL 40 MINUTE),
  0, '', 0, 60, 20, 'last', 1
);
SET @c_acm = LAST_INSERT_ID();

INSERT INTO oj_contest_problem (contest_id, problem_id, label, score, sort) VALUES
(@c_acm, @p1, 'A', 100, 0),
(@c_acm, @p2, 'B', 100, 1),
(@c_acm, @p3, 'C', 100, 2),
(@c_acm, @p5, 'D', 100, 3),
(@c_acm, @p6, 'E', 100, 4);

SET @cp_a = (SELECT id FROM oj_contest_problem WHERE contest_id = @c_acm AND label = 'A');
SET @cp_b = (SELECT id FROM oj_contest_problem WHERE contest_id = @c_acm AND label = 'B');
SET @cp_c = (SELECT id FROM oj_contest_problem WHERE contest_id = @c_acm AND label = 'C');
SET @cp_d = (SELECT id FROM oj_contest_problem WHERE contest_id = @c_acm AND label = 'D');
SET @cp_e = (SELECT id FROM oj_contest_problem WHERE contest_id = @c_acm AND label = 'E');

INSERT INTO oj_contest_registration (contest_id, user_id) VALUES
(@c_acm, @u1), (@c_acm, @u2), (@c_acm, @u3), (@c_acm, @u4),
(@c_acm, @u5), (@c_acm, @u6), (@c_acm, @u7), (@c_acm, @u8);

-- 相对开赛时间的提交（status=2 done）；封榜点约在开赛后 2h40m
-- Alice：A 快 AC；B 一罚再 AC；C 净 AC → 3 题低罚时
INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
(@u1, @p1, @c_acm, @cp_a, 'cpp', 0, '// demo', 2, 'AC', 12, 1024, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 8 MINUTE)),
(@u1, @p2, @c_acm, @cp_b, 'cpp', 0, '// demo', 2, 'WA', 8, 900, 0, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 25 MINUTE)),
(@u1, @p2, @c_acm, @cp_b, 'cpp', 0, '// demo', 2, 'AC', 15, 1100, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 40 MINUTE)),
(@u1, @p3, @c_acm, @cp_c, 'cpp', 0, '// demo', 2, 'AC', 20, 1200, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 70 MINUTE));

-- Bob：A/B/C/D 全 AC，题数最多
INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
(@u2, @p1, @c_acm, @cp_a, 'cpp', 0, '// demo', 2, 'AC', 10, 1000, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 12 MINUTE)),
(@u2, @p2, @c_acm, @cp_b, 'cpp', 0, '// demo', 2, 'AC', 18, 1050, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 35 MINUTE)),
(@u2, @p3, @c_acm, @cp_c, 'cpp', 0, '// demo', 2, 'AC', 22, 1100, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 55 MINUTE)),
(@u2, @p5, @c_acm, @cp_d, 'cpp', 0, '// demo', 2, 'AC', 30, 1300, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 95 MINUTE));

-- Carol：A/B 多罚时
INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
(@u3, @p1, @c_acm, @cp_a, 'cpp', 0, '// demo', 2, 'WA', 5, 800, 0, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 5 MINUTE)),
(@u3, @p1, @c_acm, @cp_a, 'cpp', 0, '// demo', 2, 'TLE', 1000, 800, 0, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 15 MINUTE)),
(@u3, @p1, @c_acm, @cp_a, 'cpp', 0, '// demo', 2, 'AC', 11, 900, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 50 MINUTE)),
(@u3, @p2, @c_acm, @cp_b, 'cpp', 0, '// demo', 2, 'WA', 7, 850, 0, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 60 MINUTE)),
(@u3, @p2, @c_acm, @cp_b, 'cpp', 0, '// demo', 2, 'RE', 3, 850, 0, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 75 MINUTE)),
(@u3, @p2, @c_acm, @cp_b, 'cpp', 0, '// demo', 2, 'AC', 16, 950, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 110 MINUTE));

-- Dave：仅 A
INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
(@u4, @p1, @c_acm, @cp_a, 'cpp', 0, '// demo', 2, 'AC', 14, 1000, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 90 MINUTE));

-- Eve：全错未 AC
INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
(@u5, @p1, @c_acm, @cp_a, 'cpp', 0, '// demo', 2, 'WA', 6, 800, 0, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 20 MINUTE)),
(@u5, @p2, @c_acm, @cp_b, 'cpp', 0, '// demo', 2, 'TLE', 1000, 800, 0, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 45 MINUTE));

-- Frank：与 Alice 同 3 题，更晚 → 罚时更高
INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
(@u6, @p1, @c_acm, @cp_a, 'cpp', 0, '// demo', 2, 'AC', 13, 1000, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 30 MINUTE)),
(@u6, @p2, @c_acm, @cp_b, 'cpp', 0, '// demo', 2, 'AC', 17, 1050, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 80 MINUTE)),
(@u6, @p3, @c_acm, @cp_c, 'cpp', 0, '// demo', 2, 'AC', 25, 1200, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 130 MINUTE));

-- Grace：封榜后 AC E（管理端封榜视图应隐藏该提交）
INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
(@u7, @p1, @c_acm, @cp_a, 'cpp', 0, '// demo', 2, 'AC', 9, 980, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 18 MINUTE)),
(@u7, @p6, @c_acm, @cp_e, 'cpp', 0, '// demo', 2, 'AC', 40, 1400, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 175 MINUTE));

-- Hank：CE 不计罚，再 AC A；尝试 E 未过
INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
(@u8, @p1, @c_acm, @cp_a, 'cpp', 0, '// demo', 2, 'CE', 0, 0, 0, 0, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 6 MINUTE)),
(@u8, @p1, @c_acm, @cp_a, 'cpp', 0, '// demo', 2, 'AC', 11, 1000, 1, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 22 MINUTE)),
(@u8, @p6, @c_acm, @cp_e, 'cpp', 0, '// demo', 2, 'WA', 8, 900, 0, 1, DATE_ADD(DATE_SUB(NOW(), INTERVAL 3 HOUR), INTERVAL 100 MINUTE));

-- 5. OI 榜单赛：进行中，last 计分 + 部分分
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, visibility,
  freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] OI 榜单演示', 'oi',
  '演示 OI 榜单：部分分与总分排序。管理端竞赛详情 → 榜单 可查看。',
  DATE_SUB(NOW(), INTERVAL 2 HOUR), DATE_ADD(NOW(), INTERVAL 6 HOUR),
  0, '', 0, 0, 20, 'last', 1
);
SET @c_oi = LAST_INSERT_ID();

INSERT INTO oj_contest_problem (contest_id, problem_id, label, score, sort) VALUES
(@c_oi, @p1, 'A', 100, 0),
(@c_oi, @p2, 'B', 100, 1),
(@c_oi, @p3, 'C', 100, 2),
(@c_oi, @p5, 'D', 100, 3);

SET @oi_a = (SELECT id FROM oj_contest_problem WHERE contest_id = @c_oi AND label = 'A');
SET @oi_b = (SELECT id FROM oj_contest_problem WHERE contest_id = @c_oi AND label = 'B');
SET @oi_c = (SELECT id FROM oj_contest_problem WHERE contest_id = @c_oi AND label = 'C');
SET @oi_d = (SELECT id FROM oj_contest_problem WHERE contest_id = @c_oi AND label = 'D');

INSERT INTO oj_contest_registration (contest_id, user_id) VALUES
(@c_oi, @u1), (@c_oi, @u2), (@c_oi, @u3), (@c_oi, @u4), (@c_oi, @u5);

INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
-- Alice: A100 + B60 + C40 = 200
(@u1, @p1, @c_oi, @oi_a, 'cpp', 0, '// demo', 2, 'AC', 10, 1000, 10, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 2 HOUR), INTERVAL 15 MINUTE)),
(@u1, @p2, @c_oi, @oi_b, 'cpp', 0, '// demo', 2, 'WA', 20, 1100, 6, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 2 HOUR), INTERVAL 40 MINUTE)),
(@u1, @p3, @c_oi, @oi_c, 'cpp', 0, '// demo', 2, 'WA', 25, 1200, 4, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 2 HOUR), INTERVAL 70 MINUTE)),
-- Bob: A100 + B100 + C80 + D50 = 330
(@u2, @p1, @c_oi, @oi_a, 'cpp', 0, '// demo', 2, 'AC', 12, 1000, 10, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 2 HOUR), INTERVAL 10 MINUTE)),
(@u2, @p2, @c_oi, @oi_b, 'cpp', 0, '// demo', 2, 'AC', 18, 1050, 10, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 2 HOUR), INTERVAL 35 MINUTE)),
(@u2, @p3, @c_oi, @oi_c, 'cpp', 0, '// demo', 2, 'WA', 22, 1100, 8, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 2 HOUR), INTERVAL 55 MINUTE)),
(@u2, @p5, @c_oi, @oi_d, 'cpp', 0, '// demo', 2, 'WA', 30, 1300, 5, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 2 HOUR), INTERVAL 90 MINUTE)),
-- Carol: last 提交拉低 B 分（先 80 后 30）→ last=30
(@u3, @p1, @c_oi, @oi_a, 'cpp', 0, '// demo', 2, 'AC', 11, 1000, 10, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 2 HOUR), INTERVAL 20 MINUTE)),
(@u3, @p2, @c_oi, @oi_b, 'cpp', 0, '// demo', 2, 'WA', 16, 1000, 8, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 2 HOUR), INTERVAL 45 MINUTE)),
(@u3, @p2, @c_oi, @oi_b, 'cpp', 0, '// demo', 2, 'WA', 19, 1000, 3, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 2 HOUR), INTERVAL 85 MINUTE)),
-- Dave: 仅 A 部分分
(@u4, @p1, @c_oi, @oi_a, 'cpp', 0, '// demo', 2, 'WA', 9, 900, 7, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 2 HOUR), INTERVAL 50 MINUTE)),
-- Eve: 全 0
(@u5, @p1, @c_oi, @oi_a, 'cpp', 0, '// demo', 2, 'WA', 5, 800, 0, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 2 HOUR), INTERVAL 25 MINUTE));

-- 6. IOI 榜单赛：进行中，固定取最高分（与 OI last 对照：Carol B 先 80 后 30 → IOI 记 80）
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, visibility,
  freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] IOI 榜单演示', 'ioi',
  '演示 IOI 榜单：按题取最高分。管理端竞赛详情 → 榜单 可查看。',
  DATE_SUB(NOW(), INTERVAL 90 MINUTE), DATE_ADD(NOW(), INTERVAL 5 HOUR),
  0, '', 0, 0, 20, 'best', 1
);
SET @c_ioi = LAST_INSERT_ID();

INSERT INTO oj_contest_problem (contest_id, problem_id, label, score, sort) VALUES
(@c_ioi, @p1, 'A', 100, 0),
(@c_ioi, @p2, 'B', 100, 1),
(@c_ioi, @p3, 'C', 100, 2),
(@c_ioi, @p5, 'D', 100, 3);

SET @ioi_a = (SELECT id FROM oj_contest_problem WHERE contest_id = @c_ioi AND label = 'A');
SET @ioi_b = (SELECT id FROM oj_contest_problem WHERE contest_id = @c_ioi AND label = 'B');
SET @ioi_c = (SELECT id FROM oj_contest_problem WHERE contest_id = @c_ioi AND label = 'C');
SET @ioi_d = (SELECT id FROM oj_contest_problem WHERE contest_id = @c_ioi AND label = 'D');

INSERT INTO oj_contest_registration (contest_id, user_id) VALUES
(@c_ioi, @u1), (@c_ioi, @u2), (@c_ioi, @u3), (@c_ioi, @u4), (@c_ioi, @u5);

INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
-- Alice: A100 + B60 + C40 = 200
(@u1, @p1, @c_ioi, @ioi_a, 'cpp', 0, '// demo', 2, 'AC', 10, 1000, 10, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 90 MINUTE), INTERVAL 15 MINUTE)),
(@u1, @p2, @c_ioi, @ioi_b, 'cpp', 0, '// demo', 2, 'WA', 20, 1100, 6, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 90 MINUTE), INTERVAL 40 MINUTE)),
(@u1, @p3, @c_ioi, @ioi_c, 'cpp', 0, '// demo', 2, 'WA', 25, 1200, 4, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 90 MINUTE), INTERVAL 70 MINUTE)),
-- Bob: A100 + B100 + C80 + D50 = 330
(@u2, @p1, @c_ioi, @ioi_a, 'cpp', 0, '// demo', 2, 'AC', 12, 1000, 10, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 90 MINUTE), INTERVAL 10 MINUTE)),
(@u2, @p2, @c_ioi, @ioi_b, 'cpp', 0, '// demo', 2, 'AC', 18, 1050, 10, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 90 MINUTE), INTERVAL 35 MINUTE)),
(@u2, @p3, @c_ioi, @ioi_c, 'cpp', 0, '// demo', 2, 'WA', 22, 1100, 8, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 90 MINUTE), INTERVAL 55 MINUTE)),
(@u2, @p5, @c_ioi, @ioi_d, 'cpp', 0, '// demo', 2, 'WA', 30, 1300, 5, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 90 MINUTE), INTERVAL 80 MINUTE)),
-- Carol: B 先 80 后 30 → IOI 取 best=80，总分 180（OI last 则为 130）
(@u3, @p1, @c_ioi, @ioi_a, 'cpp', 0, '// demo', 2, 'AC', 11, 1000, 10, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 90 MINUTE), INTERVAL 20 MINUTE)),
(@u3, @p2, @c_ioi, @ioi_b, 'cpp', 0, '// demo', 2, 'WA', 16, 1000, 8, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 90 MINUTE), INTERVAL 45 MINUTE)),
(@u3, @p2, @c_ioi, @ioi_b, 'cpp', 0, '// demo', 2, 'WA', 19, 1000, 3, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 90 MINUTE), INTERVAL 75 MINUTE)),
-- Dave: 仅 A 部分分
(@u4, @p1, @c_ioi, @ioi_a, 'cpp', 0, '// demo', 2, 'WA', 9, 900, 7, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 90 MINUTE), INTERVAL 50 MINUTE)),
-- Eve: 全 0
(@u5, @p1, @c_ioi, @ioi_a, 'cpp', 0, '// demo', 2, 'WA', 5, 800, 0, 10, DATE_ADD(DATE_SUB(NOW(), INTERVAL 90 MINUTE), INTERVAL 25 MINUTE));

SELECT @c_acm AS acm_contest_id, @c_oi AS oi_contest_id, @c_ioi AS ioi_contest_id,
       (SELECT COUNT(*) FROM oj_submission WHERE contest_id = @c_acm) AS acm_subs,
       (SELECT COUNT(*) FROM oj_submission WHERE contest_id = @c_oi) AS oi_subs,
       (SELECT COUNT(*) FROM oj_submission WHERE contest_id = @c_ioi) AS ioi_subs;
