-- OJ 榜单 / 滚榜 / 查重演示数据（可重复执行：按标题 [Demo]%榜单% 幂等清理后重建）
-- docker exec -i mysql mysql -uroot -p... --default-character-set=utf8mb4 acoj_gozero < this.sql
--
-- 设计要点：
--   ACM：已结束 + 封榜 100min，封榜后大量 AC 导致名次大幅跳动，可测滚榜；
--        同题多组近重复源码，便于相似检测出成片可疑对。
--   OI/IOI：进行中，20 人部分分阶梯，便于看榜。
USE acoj_gozero;
SET NAMES utf8mb4;
SET time_zone = '+08:00';

-- 1. 清理旧榜单 demo（含查重批次）
DELETE FROM oj_contest_similarity_run
WHERE contest_id IN (SELECT id FROM oj_contest WHERE title LIKE '[Demo]%榜单%');
DELETE FROM oj_contest_similarity_batch
WHERE contest_id IN (SELECT id FROM oj_contest WHERE title LIKE '[Demo]%榜单%');

DELETE FROM oj_submission
WHERE contest_id IN (SELECT id FROM oj_contest WHERE title LIKE '[Demo]%榜单%');

DELETE FROM oj_contest_registration
WHERE contest_id IN (SELECT id FROM oj_contest WHERE title LIKE '[Demo]%榜单%');

DELETE FROM oj_contest_problem
WHERE contest_id IN (SELECT id FROM oj_contest WHERE title LIKE '[Demo]%榜单%');

DELETE FROM oj_contest WHERE title LIKE '[Demo]%榜单%';

DELETE FROM biz_user WHERE username LIKE 'demo_rank_%';

-- 2. 题目与密码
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

-- 查重用近重复源码簇（题 A / 题 B）
SET @src_a1 = '/* cluster-A1 */\n#include <bits/stdc++.h>\nusing namespace std;\nint main(){\n  ios::sync_with_stdio(false);\n  cin.tie(nullptr);\n  long long x,y;\n  if(!(cin>>x>>y)) return 0;\n  cout<<(x+y)<<\"\\n\";\n  return 0;\n}\n';
SET @src_a2 = '/* cluster-A2 */\n#include <bits/stdc++.h>\nusing namespace std;\nint main(){\n  ios::sync_with_stdio(false);\n  cin.tie(0);\n  long long a,b;\n  cin>>a>>b;\n  cout<<a+b<<endl;\n  return 0;\n}\n';
SET @src_a3 = '/* cluster-A3 */\n#include <iostream>\nusing namespace std;\nint main(){\n  long long p,q;\n  if(cin>>p>>q){\n    cout<<p+q<<\"\\n\";\n  }\n  return 0;\n}\n';
SET @src_b1 = '/* cluster-B1 */\n#include <bits/stdc++.h>\nusing namespace std;\nint main(){\n  ios::sync_with_stdio(false);\n  cin.tie(nullptr);\n  int n; cin>>n;\n  vector<int> a(n);\n  for(int i=0;i<n;i++) cin>>a[i];\n  sort(a.begin(),a.end());\n  for(int i=0;i<n;i++){\n    if(i) cout<<\" \";\n    cout<<a[i];\n  }\n  cout<<\"\\n\";\n  return 0;\n}\n';
SET @src_b2 = '/* cluster-B2 */\n#include <bits/stdc++.h>\nusing namespace std;\nint main(){\n  ios::sync_with_stdio(false);\n  cin.tie(0);\n  int n; cin>>n;\n  vector<int> v(n);\n  for(auto &x:v) cin>>x;\n  sort(v.begin(),v.end());\n  for(size_t i=0;i<v.size();++i){\n    if(i) cout<<\" \";\n    cout<<v[i];\n  }\n  cout<<\"\\n\";\n}\n';
SET @src_generic = '// generic demo ac\n#include <bits/stdc++.h>\nusing namespace std;\nint main(){ios::sync_with_stdio(false);cin.tie(nullptr);long long a,b;cin>>a>>b;cout<<a+b<<\"\\n\";}\n';

-- 3. 20 名演示选手
INSERT INTO biz_user (username, password_hash, nickname, status) VALUES
('demo_rank_01', @pwd, 'Alice', 1),
('demo_rank_02', @pwd, 'Bob', 1),
('demo_rank_03', @pwd, 'Carol', 1),
('demo_rank_04', @pwd, 'Dave', 1),
('demo_rank_05', @pwd, 'Eve', 1),
('demo_rank_06', @pwd, 'Frank', 1),
('demo_rank_07', @pwd, 'Grace', 1),
('demo_rank_08', @pwd, 'Hank', 1),
('demo_rank_09', @pwd, 'Ivy', 1),
('demo_rank_10', @pwd, 'Jack', 1),
('demo_rank_11', @pwd, 'Kate', 1),
('demo_rank_12', @pwd, 'Leo', 1),
('demo_rank_13', @pwd, 'Mia', 1),
('demo_rank_14', @pwd, 'Nina', 1),
('demo_rank_15', @pwd, 'Owen', 1),
('demo_rank_16', @pwd, 'Paul', 1),
('demo_rank_17', @pwd, 'Quinn', 1),
('demo_rank_18', @pwd, 'Rita', 1),
('demo_rank_19', @pwd, 'Sam', 1),
('demo_rank_20', @pwd, 'Tess', 1);

SET @u01 = (SELECT id FROM biz_user WHERE username = 'demo_rank_01');
SET @u02 = (SELECT id FROM biz_user WHERE username = 'demo_rank_02');
SET @u03 = (SELECT id FROM biz_user WHERE username = 'demo_rank_03');
SET @u04 = (SELECT id FROM biz_user WHERE username = 'demo_rank_04');
SET @u05 = (SELECT id FROM biz_user WHERE username = 'demo_rank_05');
SET @u06 = (SELECT id FROM biz_user WHERE username = 'demo_rank_06');
SET @u07 = (SELECT id FROM biz_user WHERE username = 'demo_rank_07');
SET @u08 = (SELECT id FROM biz_user WHERE username = 'demo_rank_08');
SET @u09 = (SELECT id FROM biz_user WHERE username = 'demo_rank_09');
SET @u10 = (SELECT id FROM biz_user WHERE username = 'demo_rank_10');
SET @u11 = (SELECT id FROM biz_user WHERE username = 'demo_rank_11');
SET @u12 = (SELECT id FROM biz_user WHERE username = 'demo_rank_12');
SET @u13 = (SELECT id FROM biz_user WHERE username = 'demo_rank_13');
SET @u14 = (SELECT id FROM biz_user WHERE username = 'demo_rank_14');
SET @u15 = (SELECT id FROM biz_user WHERE username = 'demo_rank_15');
SET @u16 = (SELECT id FROM biz_user WHERE username = 'demo_rank_16');
SET @u17 = (SELECT id FROM biz_user WHERE username = 'demo_rank_17');
SET @u18 = (SELECT id FROM biz_user WHERE username = 'demo_rank_18');
SET @u19 = (SELECT id FROM biz_user WHERE username = 'demo_rank_19');
SET @u20 = (SELECT id FROM biz_user WHERE username = 'demo_rank_20');

-- 4. ACM：已结束（可滚榜）；开赛 5h 前，结束 10min 前，封榜 100min → 封榜窗口约 100min
--    封榜前中游领先，封榜后大量 D/E 揭晓导致名次大幅跳变
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, visibility,
  freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] ACM 榜单演示', 'acm',
  '大规模 ACM 演示：20 人 5 题；已结束可滚榜。封榜后大量 AC 造成名次大幅跳动；题 A/B 含近重复源码簇便于相似检测。',
  DATE_SUB(NOW(), INTERVAL 5 HOUR), DATE_SUB(NOW(), INTERVAL 10 MINUTE),
  0, '', 0, 100, 20, 'last', 2
);
SET @c_acm = LAST_INSERT_ID();
SET @acm_start = DATE_SUB(NOW(), INTERVAL 5 HOUR);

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
(@c_acm, @u01), (@c_acm, @u02), (@c_acm, @u03), (@c_acm, @u04), (@c_acm, @u05),
(@c_acm, @u06), (@c_acm, @u07), (@c_acm, @u08), (@c_acm, @u09), (@c_acm, @u10),
(@c_acm, @u11), (@c_acm, @u12), (@c_acm, @u13), (@c_acm, @u14), (@c_acm, @u15),
(@c_acm, @u16), (@c_acm, @u17), (@c_acm, @u18), (@c_acm, @u19), (@c_acm, @u20);

-- 相对开赛分钟偏移：封榜点 = 结束前 100min = 开赛后 190min（5h-10m-100m）
-- ---------- 封榜前：建立「中游领先」格局 ----------
INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
-- Alice：A/B/C 早 AC（封榜前三强之一）
(@u01, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a1, 2, 'AC', 12, 1024, 1, 1, DATE_ADD(@acm_start, INTERVAL 8 MINUTE)),
(@u01, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b1, 2, 'WA', 8, 900, 0, 1, DATE_ADD(@acm_start, INTERVAL 25 MINUTE)),
(@u01, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b1, 2, 'AC', 15, 1100, 1, 1, DATE_ADD(@acm_start, INTERVAL 40 MINUTE)),
(@u01, @p3, @c_acm, @cp_c, 'cpp', 0, @src_generic, 2, 'AC', 20, 1200, 1, 1, DATE_ADD(@acm_start, INTERVAL 70 MINUTE)),
-- Bob：A/B/C/D 四题，封榜前第一
(@u02, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a1, 2, 'AC', 10, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 12 MINUTE)),
(@u02, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b1, 2, 'AC', 18, 1050, 1, 1, DATE_ADD(@acm_start, INTERVAL 35 MINUTE)),
(@u02, @p3, @c_acm, @cp_c, 'cpp', 0, @src_generic, 2, 'AC', 22, 1100, 1, 1, DATE_ADD(@acm_start, INTERVAL 55 MINUTE)),
(@u02, @p5, @c_acm, @cp_d, 'cpp', 0, @src_generic, 2, 'AC', 30, 1300, 1, 1, DATE_ADD(@acm_start, INTERVAL 95 MINUTE)),
-- Carol：A/B 多罚
(@u03, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a1, 2, 'WA', 5, 800, 0, 1, DATE_ADD(@acm_start, INTERVAL 5 MINUTE)),
(@u03, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a1, 2, 'TLE', 1000, 800, 0, 1, DATE_ADD(@acm_start, INTERVAL 15 MINUTE)),
(@u03, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a1, 2, 'AC', 11, 900, 1, 1, DATE_ADD(@acm_start, INTERVAL 50 MINUTE)),
(@u03, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b1, 2, 'WA', 7, 850, 0, 1, DATE_ADD(@acm_start, INTERVAL 60 MINUTE)),
(@u03, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b1, 2, 'RE', 3, 850, 0, 1, DATE_ADD(@acm_start, INTERVAL 75 MINUTE)),
(@u03, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b1, 2, 'AC', 16, 950, 1, 1, DATE_ADD(@acm_start, INTERVAL 110 MINUTE)),
-- Dave / Eve / Frank：中下游
(@u04, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a2, 2, 'AC', 14, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 90 MINUTE)),
(@u05, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a2, 2, 'WA', 6, 800, 0, 1, DATE_ADD(@acm_start, INTERVAL 20 MINUTE)),
(@u05, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b2, 2, 'TLE', 1000, 800, 0, 1, DATE_ADD(@acm_start, INTERVAL 45 MINUTE)),
(@u06, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a2, 2, 'AC', 13, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 30 MINUTE)),
(@u06, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b2, 2, 'AC', 17, 1050, 1, 1, DATE_ADD(@acm_start, INTERVAL 80 MINUTE)),
(@u06, @p3, @c_acm, @cp_c, 'cpp', 0, @src_generic, 2, 'AC', 25, 1200, 1, 1, DATE_ADD(@acm_start, INTERVAL 130 MINUTE)),
-- Grace：仅 A
(@u07, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a3, 2, 'AC', 9, 980, 1, 1, DATE_ADD(@acm_start, INTERVAL 18 MINUTE)),
-- Hank：CE 再 AC A
(@u08, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a3, 2, 'CE', 0, 0, 0, 0, DATE_ADD(@acm_start, INTERVAL 6 MINUTE)),
(@u08, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a3, 2, 'AC', 11, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 22 MINUTE)),
(@u08, @p6, @c_acm, @cp_e, 'cpp', 0, @src_generic, 2, 'WA', 8, 900, 0, 1, DATE_ADD(@acm_start, INTERVAL 100 MINUTE)),
-- Ivy~Paul：封榜前仅 A 或 A+B，为滚榜「黑马」埋伏笔
(@u09, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a1, 2, 'AC', 10, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 28 MINUTE)),
(@u10, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a1, 2, 'AC', 11, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 33 MINUTE)),
(@u11, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a2, 2, 'AC', 12, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 42 MINUTE)),
(@u11, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b2, 2, 'AC', 19, 1050, 1, 1, DATE_ADD(@acm_start, INTERVAL 88 MINUTE)),
(@u12, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a2, 2, 'AC', 13, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 48 MINUTE)),
(@u13, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a3, 2, 'AC', 14, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 58 MINUTE)),
(@u14, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a3, 2, 'AC', 15, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 66 MINUTE)),
(@u14, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b1, 2, 'WA', 9, 900, 0, 1, DATE_ADD(@acm_start, INTERVAL 120 MINUTE)),
(@u15, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a1, 2, 'AC', 16, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 72 MINUTE)),
(@u16, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a2, 2, 'AC', 17, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 85 MINUTE)),
-- Quinn/Rita/Sam/Tess：封榜前几乎空白或仅 WA
(@u17, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a3, 2, 'WA', 7, 800, 0, 1, DATE_ADD(@acm_start, INTERVAL 40 MINUTE)),
(@u18, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b2, 2, 'WA', 8, 800, 0, 1, DATE_ADD(@acm_start, INTERVAL 55 MINUTE)),
(@u19, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a1, 2, 'AC', 18, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 150 MINUTE)),
(@u20, @p3, @c_acm, @cp_c, 'cpp', 0, @src_generic, 2, 'WA', 20, 900, 0, 1, DATE_ADD(@acm_start, INTERVAL 160 MINUTE));

-- ---------- 封榜后揭晓：黑马连 AC D/E/C，名次大幅跳动 ----------
INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
-- Ivy：封榜后连拿 B/C/D/E → 从 1 题冲到 5 题（终榜黑马）
(@u09, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b1, 2, 'AC', 18, 1050, 1, 1, DATE_ADD(@acm_start, INTERVAL 195 MINUTE)),
(@u09, @p3, @c_acm, @cp_c, 'cpp', 0, @src_generic, 2, 'AC', 22, 1100, 1, 1, DATE_ADD(@acm_start, INTERVAL 210 MINUTE)),
(@u09, @p5, @c_acm, @cp_d, 'cpp', 0, @src_generic, 2, 'AC', 28, 1200, 1, 1, DATE_ADD(@acm_start, INTERVAL 230 MINUTE)),
(@u09, @p6, @c_acm, @cp_e, 'cpp', 0, @src_generic, 2, 'AC', 35, 1300, 1, 1, DATE_ADD(@acm_start, INTERVAL 250 MINUTE)),
-- Jack：C/D/E
(@u10, @p3, @c_acm, @cp_c, 'cpp', 0, @src_generic, 2, 'AC', 21, 1100, 1, 1, DATE_ADD(@acm_start, INTERVAL 198 MINUTE)),
(@u10, @p5, @c_acm, @cp_d, 'cpp', 0, @src_generic, 2, 'AC', 29, 1200, 1, 1, DATE_ADD(@acm_start, INTERVAL 220 MINUTE)),
(@u10, @p6, @c_acm, @cp_e, 'cpp', 0, @src_generic, 2, 'AC', 36, 1300, 1, 1, DATE_ADD(@acm_start, INTERVAL 255 MINUTE)),
-- Kate：已有 A/B，封榜后 C/D/E → 追上 Bob
(@u11, @p3, @c_acm, @cp_c, 'cpp', 0, @src_generic, 2, 'AC', 23, 1100, 1, 1, DATE_ADD(@acm_start, INTERVAL 200 MINUTE)),
(@u11, @p5, @c_acm, @cp_d, 'cpp', 0, @src_generic, 2, 'AC', 31, 1200, 1, 1, DATE_ADD(@acm_start, INTERVAL 235 MINUTE)),
(@u11, @p6, @c_acm, @cp_e, 'cpp', 0, @src_generic, 2, 'AC', 40, 1400, 1, 1, DATE_ADD(@acm_start, INTERVAL 270 MINUTE)),
-- Leo/Mia/Nina/Owen：封榜后补题造成中游剧烈洗牌
(@u12, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b2, 2, 'AC', 17, 1050, 1, 1, DATE_ADD(@acm_start, INTERVAL 205 MINUTE)),
(@u12, @p5, @c_acm, @cp_d, 'cpp', 0, @src_generic, 2, 'AC', 32, 1200, 1, 1, DATE_ADD(@acm_start, INTERVAL 245 MINUTE)),
(@u13, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b1, 2, 'AC', 18, 1050, 1, 1, DATE_ADD(@acm_start, INTERVAL 208 MINUTE)),
(@u13, @p3, @c_acm, @cp_c, 'cpp', 0, @src_generic, 2, 'AC', 24, 1100, 1, 1, DATE_ADD(@acm_start, INTERVAL 240 MINUTE)),
(@u13, @p5, @c_acm, @cp_d, 'cpp', 0, @src_generic, 2, 'AC', 33, 1200, 1, 1, DATE_ADD(@acm_start, INTERVAL 265 MINUTE)),
(@u14, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b1, 2, 'AC', 19, 1050, 1, 1, DATE_ADD(@acm_start, INTERVAL 212 MINUTE)),
(@u14, @p6, @c_acm, @cp_e, 'cpp', 0, @src_generic, 2, 'AC', 38, 1300, 1, 1, DATE_ADD(@acm_start, INTERVAL 260 MINUTE)),
(@u15, @p5, @c_acm, @cp_d, 'cpp', 0, @src_generic, 2, 'AC', 34, 1200, 1, 1, DATE_ADD(@acm_start, INTERVAL 218 MINUTE)),
(@u15, @p6, @c_acm, @cp_e, 'cpp', 0, @src_generic, 2, 'AC', 39, 1300, 1, 1, DATE_ADD(@acm_start, INTERVAL 275 MINUTE)),
(@u16, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b2, 2, 'AC', 20, 1050, 1, 1, DATE_ADD(@acm_start, INTERVAL 222 MINUTE)),
(@u16, @p3, @c_acm, @cp_c, 'cpp', 0, @src_generic, 2, 'AC', 26, 1100, 1, 1, DATE_ADD(@acm_start, INTERVAL 248 MINUTE)),
-- Quinn/Rita：从零起飞
(@u17, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a3, 2, 'AC', 12, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 192 MINUTE)),
(@u17, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b2, 2, 'AC', 18, 1050, 1, 1, DATE_ADD(@acm_start, INTERVAL 215 MINUTE)),
(@u17, @p5, @c_acm, @cp_d, 'cpp', 0, @src_generic, 2, 'AC', 30, 1200, 1, 1, DATE_ADD(@acm_start, INTERVAL 268 MINUTE)),
(@u18, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a2, 2, 'AC', 13, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 194 MINUTE)),
(@u18, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b2, 2, 'AC', 19, 1050, 1, 1, DATE_ADD(@acm_start, INTERVAL 225 MINUTE)),
(@u18, @p3, @c_acm, @cp_c, 'cpp', 0, @src_generic, 2, 'AC', 25, 1100, 1, 1, DATE_ADD(@acm_start, INTERVAL 252 MINUTE)),
(@u18, @p6, @c_acm, @cp_e, 'cpp', 0, @src_generic, 2, 'AC', 41, 1400, 1, 1, DATE_ADD(@acm_start, INTERVAL 280 MINUTE)),
-- Sam/Tess/Grace/Hank/Eve：继续补题
(@u19, @p2, @c_acm, @cp_b, 'cpp', 0, @src_b1, 2, 'AC', 21, 1050, 1, 1, DATE_ADD(@acm_start, INTERVAL 228 MINUTE)),
(@u19, @p5, @c_acm, @cp_d, 'cpp', 0, @src_generic, 2, 'AC', 35, 1200, 1, 1, DATE_ADD(@acm_start, INTERVAL 272 MINUTE)),
(@u20, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a3, 2, 'AC', 14, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 196 MINUTE)),
(@u20, @p3, @c_acm, @cp_c, 'cpp', 0, @src_generic, 2, 'AC', 27, 1100, 1, 1, DATE_ADD(@acm_start, INTERVAL 232 MINUTE)),
(@u20, @p5, @c_acm, @cp_d, 'cpp', 0, @src_generic, 2, 'AC', 36, 1200, 1, 1, DATE_ADD(@acm_start, INTERVAL 278 MINUTE)),
(@u07, @p5, @c_acm, @cp_d, 'cpp', 0, @src_generic, 2, 'AC', 37, 1200, 1, 1, DATE_ADD(@acm_start, INTERVAL 242 MINUTE)),
(@u07, @p6, @c_acm, @cp_e, 'cpp', 0, @src_generic, 2, 'AC', 42, 1400, 1, 1, DATE_ADD(@acm_start, INTERVAL 285 MINUTE)),
(@u08, @p6, @c_acm, @cp_e, 'cpp', 0, @src_generic, 2, 'AC', 43, 1400, 1, 1, DATE_ADD(@acm_start, INTERVAL 258 MINUTE)),
(@u05, @p1, @c_acm, @cp_a, 'cpp', 0, @src_a2, 2, 'AC', 15, 1000, 1, 1, DATE_ADD(@acm_start, INTERVAL 203 MINUTE)),
(@u05, @p5, @c_acm, @cp_d, 'cpp', 0, @src_generic, 2, 'AC', 38, 1200, 1, 1, DATE_ADD(@acm_start, INTERVAL 262 MINUTE)),
-- Alice/Frank 封榜后也补 E，终榜与封榜快照反差更大
(@u01, @p6, @c_acm, @cp_e, 'cpp', 0, @src_generic, 2, 'AC', 44, 1400, 1, 1, DATE_ADD(@acm_start, INTERVAL 288 MINUTE)),
(@u06, @p5, @c_acm, @cp_d, 'cpp', 0, @src_generic, 2, 'AC', 39, 1200, 1, 1, DATE_ADD(@acm_start, INTERVAL 238 MINUTE)),
(@u06, @p6, @c_acm, @cp_e, 'cpp', 0, @src_generic, 2, 'AC', 45, 1400, 1, 1, DATE_ADD(@acm_start, INTERVAL 282 MINUTE));

-- 5. OI 榜单赛：进行中，20 人部分分阶梯
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, visibility,
  freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] OI 榜单演示', 'oi',
  '大规模 OI 演示：20 人部分分阶梯与 last 计分。管理端竞赛详情 → 榜单。',
  DATE_SUB(NOW(), INTERVAL 2 HOUR), DATE_ADD(NOW(), INTERVAL 6 HOUR),
  0, '', 0, 0, 20, 'last', 1
);
SET @c_oi = LAST_INSERT_ID();
SET @oi_start = DATE_SUB(NOW(), INTERVAL 2 HOUR);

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
(@c_oi, @u01), (@c_oi, @u02), (@c_oi, @u03), (@c_oi, @u04), (@c_oi, @u05),
(@c_oi, @u06), (@c_oi, @u07), (@c_oi, @u08), (@c_oi, @u09), (@c_oi, @u10),
(@c_oi, @u11), (@c_oi, @u12), (@c_oi, @u13), (@c_oi, @u14), (@c_oi, @u15),
(@c_oi, @u16), (@c_oi, @u17), (@c_oi, @u18), (@c_oi, @u19), (@c_oi, @u20);

INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
(@u01, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a1, 2, 'AC', 10, 1000, 10, 10, DATE_ADD(@oi_start, INTERVAL 15 MINUTE)),
(@u01, @p2, @c_oi, @oi_b, 'cpp', 0, @src_b1, 2, 'WA', 20, 1100, 6, 10, DATE_ADD(@oi_start, INTERVAL 40 MINUTE)),
(@u01, @p3, @c_oi, @oi_c, 'cpp', 0, @src_generic, 2, 'WA', 25, 1200, 4, 10, DATE_ADD(@oi_start, INTERVAL 70 MINUTE)),
(@u02, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a1, 2, 'AC', 12, 1000, 10, 10, DATE_ADD(@oi_start, INTERVAL 10 MINUTE)),
(@u02, @p2, @c_oi, @oi_b, 'cpp', 0, @src_b1, 2, 'AC', 18, 1050, 10, 10, DATE_ADD(@oi_start, INTERVAL 35 MINUTE)),
(@u02, @p3, @c_oi, @oi_c, 'cpp', 0, @src_generic, 2, 'WA', 22, 1100, 8, 10, DATE_ADD(@oi_start, INTERVAL 55 MINUTE)),
(@u02, @p5, @c_oi, @oi_d, 'cpp', 0, @src_generic, 2, 'WA', 30, 1300, 5, 10, DATE_ADD(@oi_start, INTERVAL 90 MINUTE)),
(@u03, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a1, 2, 'AC', 11, 1000, 10, 10, DATE_ADD(@oi_start, INTERVAL 20 MINUTE)),
(@u03, @p2, @c_oi, @oi_b, 'cpp', 0, @src_b1, 2, 'WA', 16, 1000, 8, 10, DATE_ADD(@oi_start, INTERVAL 45 MINUTE)),
(@u03, @p2, @c_oi, @oi_b, 'cpp', 0, @src_b1, 2, 'WA', 19, 1000, 3, 10, DATE_ADD(@oi_start, INTERVAL 85 MINUTE)),
(@u04, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a2, 2, 'WA', 9, 900, 7, 10, DATE_ADD(@oi_start, INTERVAL 50 MINUTE)),
(@u05, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a2, 2, 'WA', 5, 800, 0, 10, DATE_ADD(@oi_start, INTERVAL 25 MINUTE)),
(@u06, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a2, 2, 'AC', 10, 1000, 10, 10, DATE_ADD(@oi_start, INTERVAL 18 MINUTE)),
(@u06, @p2, @c_oi, @oi_b, 'cpp', 0, @src_b2, 2, 'WA', 18, 1050, 7, 10, DATE_ADD(@oi_start, INTERVAL 48 MINUTE)),
(@u06, @p3, @c_oi, @oi_c, 'cpp', 0, @src_generic, 2, 'WA', 22, 1100, 5, 10, DATE_ADD(@oi_start, INTERVAL 75 MINUTE)),
(@u07, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a3, 2, 'AC', 11, 1000, 10, 10, DATE_ADD(@oi_start, INTERVAL 22 MINUTE)),
(@u07, @p5, @c_oi, @oi_d, 'cpp', 0, @src_generic, 2, 'WA', 28, 1200, 4, 10, DATE_ADD(@oi_start, INTERVAL 80 MINUTE)),
(@u08, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a3, 2, 'WA', 8, 900, 6, 10, DATE_ADD(@oi_start, INTERVAL 30 MINUTE)),
(@u08, @p2, @c_oi, @oi_b, 'cpp', 0, @src_b2, 2, 'WA', 15, 1000, 5, 10, DATE_ADD(@oi_start, INTERVAL 60 MINUTE)),
(@u09, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a1, 2, 'AC', 10, 1000, 10, 10, DATE_ADD(@oi_start, INTERVAL 12 MINUTE)),
(@u09, @p2, @c_oi, @oi_b, 'cpp', 0, @src_b1, 2, 'AC', 17, 1050, 10, 10, DATE_ADD(@oi_start, INTERVAL 38 MINUTE)),
(@u09, @p3, @c_oi, @oi_c, 'cpp', 0, @src_generic, 2, 'WA', 21, 1100, 9, 10, DATE_ADD(@oi_start, INTERVAL 65 MINUTE)),
(@u09, @p5, @c_oi, @oi_d, 'cpp', 0, @src_generic, 2, 'WA', 29, 1200, 6, 10, DATE_ADD(@oi_start, INTERVAL 95 MINUTE)),
(@u10, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a1, 2, 'AC', 11, 1000, 10, 10, DATE_ADD(@oi_start, INTERVAL 16 MINUTE)),
(@u10, @p2, @c_oi, @oi_b, 'cpp', 0, @src_b1, 2, 'WA', 19, 1050, 8, 10, DATE_ADD(@oi_start, INTERVAL 52 MINUTE)),
(@u11, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a2, 2, 'WA', 9, 900, 8, 10, DATE_ADD(@oi_start, INTERVAL 28 MINUTE)),
(@u11, @p3, @c_oi, @oi_c, 'cpp', 0, @src_generic, 2, 'WA', 24, 1100, 6, 10, DATE_ADD(@oi_start, INTERVAL 72 MINUTE)),
(@u12, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a2, 2, 'AC', 12, 1000, 10, 10, DATE_ADD(@oi_start, INTERVAL 24 MINUTE)),
(@u12, @p2, @c_oi, @oi_b, 'cpp', 0, @src_b2, 2, 'WA', 18, 1050, 4, 10, DATE_ADD(@oi_start, INTERVAL 58 MINUTE)),
(@u13, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a3, 2, 'WA', 10, 900, 9, 10, DATE_ADD(@oi_start, INTERVAL 32 MINUTE)),
(@u13, @p5, @c_oi, @oi_d, 'cpp', 0, @src_generic, 2, 'WA', 27, 1200, 3, 10, DATE_ADD(@oi_start, INTERVAL 88 MINUTE)),
(@u14, @p2, @c_oi, @oi_b, 'cpp', 0, @src_b1, 2, 'WA', 16, 1000, 7, 10, DATE_ADD(@oi_start, INTERVAL 42 MINUTE)),
(@u14, @p3, @c_oi, @oi_c, 'cpp', 0, @src_generic, 2, 'WA', 23, 1100, 5, 10, DATE_ADD(@oi_start, INTERVAL 78 MINUTE)),
(@u15, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a1, 2, 'AC', 10, 1000, 10, 10, DATE_ADD(@oi_start, INTERVAL 14 MINUTE)),
(@u15, @p2, @c_oi, @oi_b, 'cpp', 0, @src_b1, 2, 'WA', 17, 1050, 9, 10, DATE_ADD(@oi_start, INTERVAL 46 MINUTE)),
(@u15, @p3, @c_oi, @oi_c, 'cpp', 0, @src_generic, 2, 'WA', 22, 1100, 7, 10, DATE_ADD(@oi_start, INTERVAL 68 MINUTE)),
(@u16, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a2, 2, 'WA', 8, 900, 5, 10, DATE_ADD(@oi_start, INTERVAL 36 MINUTE)),
(@u17, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a3, 2, 'WA', 7, 800, 2, 10, DATE_ADD(@oi_start, INTERVAL 44 MINUTE)),
(@u18, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a2, 2, 'AC', 11, 1000, 10, 10, DATE_ADD(@oi_start, INTERVAL 26 MINUTE)),
(@u18, @p5, @c_oi, @oi_d, 'cpp', 0, @src_generic, 2, 'WA', 31, 1200, 8, 10, DATE_ADD(@oi_start, INTERVAL 82 MINUTE)),
(@u19, @p2, @c_oi, @oi_b, 'cpp', 0, @src_b2, 2, 'WA', 14, 1000, 6, 10, DATE_ADD(@oi_start, INTERVAL 54 MINUTE)),
(@u19, @p3, @c_oi, @oi_c, 'cpp', 0, @src_generic, 2, 'WA', 20, 1100, 4, 10, DATE_ADD(@oi_start, INTERVAL 86 MINUTE)),
(@u20, @p1, @c_oi, @oi_a, 'cpp', 0, @src_a3, 2, 'WA', 9, 900, 1, 10, DATE_ADD(@oi_start, INTERVAL 62 MINUTE));

-- 6. IOI 榜单赛：进行中，best 计分对照
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, visibility,
  freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] IOI 榜单演示', 'ioi',
  '大规模 IOI 演示：20 人按题取最高分。Carol B 先 80 后 30 → IOI 记 80。',
  DATE_SUB(NOW(), INTERVAL 90 MINUTE), DATE_ADD(NOW(), INTERVAL 5 HOUR),
  0, '', 0, 0, 20, 'best', 1
);
SET @c_ioi = LAST_INSERT_ID();
SET @ioi_start = DATE_SUB(NOW(), INTERVAL 90 MINUTE);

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
(@c_ioi, @u01), (@c_ioi, @u02), (@c_ioi, @u03), (@c_ioi, @u04), (@c_ioi, @u05),
(@c_ioi, @u06), (@c_ioi, @u07), (@c_ioi, @u08), (@c_ioi, @u09), (@c_ioi, @u10),
(@c_ioi, @u11), (@c_ioi, @u12), (@c_ioi, @u13), (@c_ioi, @u14), (@c_ioi, @u15),
(@c_ioi, @u16), (@c_ioi, @u17), (@c_ioi, @u18), (@c_ioi, @u19), (@c_ioi, @u20);

INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
(@u01, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a1, 2, 'AC', 10, 1000, 10, 10, DATE_ADD(@ioi_start, INTERVAL 15 MINUTE)),
(@u01, @p2, @c_ioi, @ioi_b, 'cpp', 0, @src_b1, 2, 'WA', 20, 1100, 6, 10, DATE_ADD(@ioi_start, INTERVAL 40 MINUTE)),
(@u01, @p3, @c_ioi, @ioi_c, 'cpp', 0, @src_generic, 2, 'WA', 25, 1200, 4, 10, DATE_ADD(@ioi_start, INTERVAL 70 MINUTE)),
(@u02, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a1, 2, 'AC', 12, 1000, 10, 10, DATE_ADD(@ioi_start, INTERVAL 10 MINUTE)),
(@u02, @p2, @c_ioi, @ioi_b, 'cpp', 0, @src_b1, 2, 'AC', 18, 1050, 10, 10, DATE_ADD(@ioi_start, INTERVAL 35 MINUTE)),
(@u02, @p3, @c_ioi, @ioi_c, 'cpp', 0, @src_generic, 2, 'WA', 22, 1100, 8, 10, DATE_ADD(@ioi_start, INTERVAL 55 MINUTE)),
(@u02, @p5, @c_ioi, @ioi_d, 'cpp', 0, @src_generic, 2, 'WA', 30, 1300, 5, 10, DATE_ADD(@ioi_start, INTERVAL 80 MINUTE)),
(@u03, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a1, 2, 'AC', 11, 1000, 10, 10, DATE_ADD(@ioi_start, INTERVAL 20 MINUTE)),
(@u03, @p2, @c_ioi, @ioi_b, 'cpp', 0, @src_b1, 2, 'WA', 16, 1000, 8, 10, DATE_ADD(@ioi_start, INTERVAL 45 MINUTE)),
(@u03, @p2, @c_ioi, @ioi_b, 'cpp', 0, @src_b1, 2, 'WA', 19, 1000, 3, 10, DATE_ADD(@ioi_start, INTERVAL 75 MINUTE)),
(@u04, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a2, 2, 'WA', 9, 900, 7, 10, DATE_ADD(@ioi_start, INTERVAL 50 MINUTE)),
(@u05, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a2, 2, 'WA', 5, 800, 0, 10, DATE_ADD(@ioi_start, INTERVAL 25 MINUTE)),
(@u06, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a2, 2, 'AC', 10, 1000, 10, 10, DATE_ADD(@ioi_start, INTERVAL 18 MINUTE)),
(@u06, @p2, @c_ioi, @ioi_b, 'cpp', 0, @src_b2, 2, 'WA', 18, 1050, 7, 10, DATE_ADD(@ioi_start, INTERVAL 48 MINUTE)),
(@u07, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a3, 2, 'AC', 11, 1000, 10, 10, DATE_ADD(@ioi_start, INTERVAL 22 MINUTE)),
(@u08, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a3, 2, 'WA', 8, 900, 6, 10, DATE_ADD(@ioi_start, INTERVAL 30 MINUTE)),
(@u09, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a1, 2, 'AC', 10, 1000, 10, 10, DATE_ADD(@ioi_start, INTERVAL 12 MINUTE)),
(@u09, @p2, @c_ioi, @ioi_b, 'cpp', 0, @src_b1, 2, 'AC', 17, 1050, 10, 10, DATE_ADD(@ioi_start, INTERVAL 38 MINUTE)),
(@u09, @p3, @c_ioi, @ioi_c, 'cpp', 0, @src_generic, 2, 'WA', 21, 1100, 9, 10, DATE_ADD(@ioi_start, INTERVAL 65 MINUTE)),
(@u10, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a1, 2, 'AC', 11, 1000, 10, 10, DATE_ADD(@ioi_start, INTERVAL 16 MINUTE)),
(@u10, @p2, @c_ioi, @ioi_b, 'cpp', 0, @src_b1, 2, 'WA', 19, 1050, 8, 10, DATE_ADD(@ioi_start, INTERVAL 52 MINUTE)),
(@u11, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a2, 2, 'WA', 9, 900, 8, 10, DATE_ADD(@ioi_start, INTERVAL 28 MINUTE)),
(@u12, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a2, 2, 'AC', 12, 1000, 10, 10, DATE_ADD(@ioi_start, INTERVAL 24 MINUTE)),
(@u12, @p2, @c_ioi, @ioi_b, 'cpp', 0, @src_b2, 2, 'WA', 18, 1050, 4, 10, DATE_ADD(@ioi_start, INTERVAL 58 MINUTE)),
(@u13, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a3, 2, 'WA', 10, 900, 9, 10, DATE_ADD(@ioi_start, INTERVAL 32 MINUTE)),
(@u14, @p2, @c_ioi, @ioi_b, 'cpp', 0, @src_b1, 2, 'WA', 16, 1000, 7, 10, DATE_ADD(@ioi_start, INTERVAL 42 MINUTE)),
(@u15, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a1, 2, 'AC', 10, 1000, 10, 10, DATE_ADD(@ioi_start, INTERVAL 14 MINUTE)),
(@u15, @p2, @c_ioi, @ioi_b, 'cpp', 0, @src_b1, 2, 'WA', 17, 1050, 9, 10, DATE_ADD(@ioi_start, INTERVAL 46 MINUTE)),
(@u16, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a2, 2, 'WA', 8, 900, 5, 10, DATE_ADD(@ioi_start, INTERVAL 36 MINUTE)),
(@u17, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a3, 2, 'WA', 7, 800, 2, 10, DATE_ADD(@ioi_start, INTERVAL 44 MINUTE)),
(@u18, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a2, 2, 'AC', 11, 1000, 10, 10, DATE_ADD(@ioi_start, INTERVAL 26 MINUTE)),
(@u18, @p5, @c_ioi, @ioi_d, 'cpp', 0, @src_generic, 2, 'WA', 31, 1200, 8, 10, DATE_ADD(@ioi_start, INTERVAL 72 MINUTE)),
(@u19, @p2, @c_ioi, @ioi_b, 'cpp', 0, @src_b2, 2, 'WA', 14, 1000, 6, 10, DATE_ADD(@ioi_start, INTERVAL 54 MINUTE)),
(@u20, @p1, @c_ioi, @ioi_a, 'cpp', 0, @src_a3, 2, 'WA', 9, 900, 1, 10, DATE_ADD(@ioi_start, INTERVAL 62 MINUTE));

SELECT @c_acm AS acm_contest_id, @c_oi AS oi_contest_id, @c_ioi AS ioi_contest_id,
       (SELECT COUNT(*) FROM oj_contest_registration WHERE contest_id = @c_acm) AS acm_regs,
       (SELECT COUNT(*) FROM oj_submission WHERE contest_id = @c_acm) AS acm_subs,
       (SELECT COUNT(*) FROM oj_submission WHERE contest_id = @c_acm AND verdict = 'AC'
          AND created_at > DATE_SUB((SELECT end_at FROM oj_contest WHERE id = @c_acm), INTERVAL 100 MINUTE)
       ) AS acm_post_freeze_ac,
       (SELECT COUNT(*) FROM oj_submission WHERE contest_id = @c_oi) AS oi_subs,
       (SELECT COUNT(*) FROM oj_submission WHERE contest_id = @c_ioi) AS ioi_subs;
