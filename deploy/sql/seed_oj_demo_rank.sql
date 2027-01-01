DO $seed$
DECLARE
    v_acm_start timestamptz;
    v_c_acm bigint;
    v_c_ioi bigint;
    v_c_oi bigint;
    v_cp_a bigint;
    v_cp_b bigint;
    v_cp_c bigint;
    v_cp_d bigint;
    v_cp_e bigint;
    v_ioi_a bigint;
    v_ioi_b bigint;
    v_ioi_c bigint;
    v_ioi_d bigint;
    v_ioi_start timestamptz;
    v_oi_a bigint;
    v_oi_b bigint;
    v_oi_c bigint;
    v_oi_d bigint;
    v_oi_start timestamptz;
    v_p1 bigint;
    v_p2 bigint;
    v_p3 bigint;
    v_p5 bigint;
    v_p6 bigint;
    v_pwd text;
    v_src_a1 text;
    v_src_a2 text;
    v_src_a3 text;
    v_src_b1 text;
    v_src_b2 text;
    v_src_generic text;
    v_u01 bigint;
    v_u02 bigint;
    v_u03 bigint;
    v_u04 bigint;
    v_u05 bigint;
    v_u06 bigint;
    v_u07 bigint;
    v_u08 bigint;
    v_u09 bigint;
    v_u10 bigint;
    v_u11 bigint;
    v_u12 bigint;
    v_u13 bigint;
    v_u14 bigint;
    v_u15 bigint;
    v_u16 bigint;
    v_u17 bigint;
    v_u18 bigint;
    v_u19 bigint;
    v_u20 bigint;
BEGIN
-- OJ 榜单 / 滚榜 / 查重演示数据（可重复执行：按标题 [Demo]%榜单% 幂等清理后重建）
-- docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U acoj -d acoj < this.sql
--
-- 设计要点：
--   ACM：已结束 + 封榜 100min，封榜后大量 AC 导致名次大幅跳动，可测滚榜；
--        同题多组近重复源码，便于相似检测出成片可疑对。
--   OI/IOI：进行中，20 人部分分阶梯，便于看榜。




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
v_p1 := (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1001' LIMIT 1);
v_p2 := (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1002' LIMIT 1);
v_p3 := (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1003' LIMIT 1);
v_p5 := (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1005' LIMIT 1);
v_p6 := (SELECT id FROM oj_problem WHERE status = 1 AND problem_key = 'P1006' LIMIT 1);

v_p1 := COALESCE(v_p1, (SELECT id FROM oj_problem WHERE status = 1 ORDER BY id LIMIT 1));
v_p2 := COALESCE(v_p2, v_p1);
v_p3 := COALESCE(v_p3, v_p1);
v_p5 := COALESCE(v_p5, v_p1);
v_p6 := COALESCE(v_p6, v_p1);

v_pwd := (SELECT password_hash FROM biz_user ORDER BY id LIMIT 1);
v_pwd := COALESCE(v_pwd, '$2a$10$XpEpT1QcbEqgJqr19LYJsOXqeHVE/A9QvlaD8DZwzK8aBIPweojcu');

-- 查重用近重复源码簇（题 A / 题 B）
v_src_a1 := E'/* cluster-A1 */\n#include <bits/stdc++.h>\nusing namespace std;\nint main(){\n  ios::sync_with_stdio(false);\n  cin.tie(nullptr);\n  long long x,y;\n  if(!(cin>>x>>y)) return 0;\n  cout<<(x+y)<<\"\\n\";\n  return 0;\n}\n';
v_src_a2 := E'/* cluster-A2 */\n#include <bits/stdc++.h>\nusing namespace std;\nint main(){\n  ios::sync_with_stdio(false);\n  cin.tie(0);\n  long long a,b;\n  cin>>a>>b;\n  cout<<a+b<<endl;\n  return 0;\n}\n';
v_src_a3 := E'/* cluster-A3 */\n#include <iostream>\nusing namespace std;\nint main(){\n  long long p,q;\n  if(cin>>p>>q){\n    cout<<p+q<<\"\\n\";\n  }\n  return 0;\n}\n';
v_src_b1 := E'/* cluster-B1 */\n#include <bits/stdc++.h>\nusing namespace std;\nint main(){\n  ios::sync_with_stdio(false);\n  cin.tie(nullptr);\n  int n; cin>>n;\n  vector<int> a(n);\n  for(int i=0;i<n;i++) cin>>a[i];\n  sort(a.begin(),a.end());\n  for(int i=0;i<n;i++){\n    if(i) cout<<\" \";\n    cout<<a[i];\n  }\n  cout<<\"\\n\";\n  return 0;\n}\n';
v_src_b2 := E'/* cluster-B2 */\n#include <bits/stdc++.h>\nusing namespace std;\nint main(){\n  ios::sync_with_stdio(false);\n  cin.tie(0);\n  int n; cin>>n;\n  vector<int> v(n);\n  for(auto &x:v) cin>>x;\n  sort(v.begin(),v.end());\n  for(size_t i=0;i<v.size();++i){\n    if(i) cout<<\" \";\n    cout<<v[i];\n  }\n  cout<<\"\\n\";\n}\n';
v_src_generic := E'// generic demo ac\n#include <bits/stdc++.h>\nusing namespace std;\nint main(){ios::sync_with_stdio(false);cin.tie(nullptr);long long a,b;cin>>a>>b;cout<<a+b<<\"\\n\";}\n';

-- 3. 20 名演示选手
INSERT INTO biz_user (username, password_hash, nickname, status) VALUES
('demo_rank_01', v_pwd, 'Alice', 1),
('demo_rank_02', v_pwd, 'Bob', 1),
('demo_rank_03', v_pwd, 'Carol', 1),
('demo_rank_04', v_pwd, 'Dave', 1),
('demo_rank_05', v_pwd, 'Eve', 1),
('demo_rank_06', v_pwd, 'Frank', 1),
('demo_rank_07', v_pwd, 'Grace', 1),
('demo_rank_08', v_pwd, 'Hank', 1),
('demo_rank_09', v_pwd, 'Ivy', 1),
('demo_rank_10', v_pwd, 'Jack', 1),
('demo_rank_11', v_pwd, 'Kate', 1),
('demo_rank_12', v_pwd, 'Leo', 1),
('demo_rank_13', v_pwd, 'Mia', 1),
('demo_rank_14', v_pwd, 'Nina', 1),
('demo_rank_15', v_pwd, 'Owen', 1),
('demo_rank_16', v_pwd, 'Paul', 1),
('demo_rank_17', v_pwd, 'Quinn', 1),
('demo_rank_18', v_pwd, 'Rita', 1),
('demo_rank_19', v_pwd, 'Sam', 1),
('demo_rank_20', v_pwd, 'Tess', 1);

v_u01 := (SELECT id FROM biz_user WHERE username = 'demo_rank_01');
v_u02 := (SELECT id FROM biz_user WHERE username = 'demo_rank_02');
v_u03 := (SELECT id FROM biz_user WHERE username = 'demo_rank_03');
v_u04 := (SELECT id FROM biz_user WHERE username = 'demo_rank_04');
v_u05 := (SELECT id FROM biz_user WHERE username = 'demo_rank_05');
v_u06 := (SELECT id FROM biz_user WHERE username = 'demo_rank_06');
v_u07 := (SELECT id FROM biz_user WHERE username = 'demo_rank_07');
v_u08 := (SELECT id FROM biz_user WHERE username = 'demo_rank_08');
v_u09 := (SELECT id FROM biz_user WHERE username = 'demo_rank_09');
v_u10 := (SELECT id FROM biz_user WHERE username = 'demo_rank_10');
v_u11 := (SELECT id FROM biz_user WHERE username = 'demo_rank_11');
v_u12 := (SELECT id FROM biz_user WHERE username = 'demo_rank_12');
v_u13 := (SELECT id FROM biz_user WHERE username = 'demo_rank_13');
v_u14 := (SELECT id FROM biz_user WHERE username = 'demo_rank_14');
v_u15 := (SELECT id FROM biz_user WHERE username = 'demo_rank_15');
v_u16 := (SELECT id FROM biz_user WHERE username = 'demo_rank_16');
v_u17 := (SELECT id FROM biz_user WHERE username = 'demo_rank_17');
v_u18 := (SELECT id FROM biz_user WHERE username = 'demo_rank_18');
v_u19 := (SELECT id FROM biz_user WHERE username = 'demo_rank_19');
v_u20 := (SELECT id FROM biz_user WHERE username = 'demo_rank_20');

-- 4. ACM：已结束（可滚榜）；开赛 5h 前，结束 10min 前，封榜 100min → 封榜窗口约 100min
--    封榜前中游领先，封榜后大量 D/E 揭晓导致名次大幅跳变
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, visibility,
  freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] ACM 榜单演示', 'acm',
  '大规模 ACM 演示：20 人 5 题；已结束可滚榜。封榜后大量 AC 造成名次大幅跳动；题 A/B 含近重复源码簇便于相似检测。',
  (NOW() - INTERVAL '5 HOUR'), (NOW() - INTERVAL '10 MINUTE'),
  0, '', 0, 100, 20, 'last', 2
);
v_c_acm := lastval();
v_acm_start := (NOW() - INTERVAL '5 HOUR');

INSERT INTO oj_contest_problem (contest_id, problem_id, label, score, sort) VALUES
(v_c_acm, v_p1, 'A', 100, 0),
(v_c_acm, v_p2, 'B', 100, 1),
(v_c_acm, v_p3, 'C', 100, 2),
(v_c_acm, v_p5, 'D', 100, 3),
(v_c_acm, v_p6, 'E', 100, 4);

v_cp_a := (SELECT id FROM oj_contest_problem WHERE contest_id = v_c_acm AND label = 'A');
v_cp_b := (SELECT id FROM oj_contest_problem WHERE contest_id = v_c_acm AND label = 'B');
v_cp_c := (SELECT id FROM oj_contest_problem WHERE contest_id = v_c_acm AND label = 'C');
v_cp_d := (SELECT id FROM oj_contest_problem WHERE contest_id = v_c_acm AND label = 'D');
v_cp_e := (SELECT id FROM oj_contest_problem WHERE contest_id = v_c_acm AND label = 'E');

INSERT INTO oj_contest_registration (contest_id, user_id) VALUES
(v_c_acm, v_u01), (v_c_acm, v_u02), (v_c_acm, v_u03), (v_c_acm, v_u04), (v_c_acm, v_u05),
(v_c_acm, v_u06), (v_c_acm, v_u07), (v_c_acm, v_u08), (v_c_acm, v_u09), (v_c_acm, v_u10),
(v_c_acm, v_u11), (v_c_acm, v_u12), (v_c_acm, v_u13), (v_c_acm, v_u14), (v_c_acm, v_u15),
(v_c_acm, v_u16), (v_c_acm, v_u17), (v_c_acm, v_u18), (v_c_acm, v_u19), (v_c_acm, v_u20);

-- 相对开赛分钟偏移：封榜点 = 结束前 100min = 开赛后 190min（5h-10m-100m）
-- ---------- 封榜前：建立「中游领先」格局 ----------
INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
-- Alice：A/B/C 早 AC（封榜前三强之一）
(v_u01, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a1, 2, 'AC', 12, 1024, 1, 1, (v_acm_start + INTERVAL '8 MINUTE')),
(v_u01, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b1, 2, 'WA', 8, 900, 0, 1, (v_acm_start + INTERVAL '25 MINUTE')),
(v_u01, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b1, 2, 'AC', 15, 1100, 1, 1, (v_acm_start + INTERVAL '40 MINUTE')),
(v_u01, v_p3, v_c_acm, v_cp_c, 'cpp', 0, v_src_generic, 2, 'AC', 20, 1200, 1, 1, (v_acm_start + INTERVAL '70 MINUTE')),
-- Bob：A/B/C/D 四题，封榜前第一
(v_u02, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a1, 2, 'AC', 10, 1000, 1, 1, (v_acm_start + INTERVAL '12 MINUTE')),
(v_u02, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b1, 2, 'AC', 18, 1050, 1, 1, (v_acm_start + INTERVAL '35 MINUTE')),
(v_u02, v_p3, v_c_acm, v_cp_c, 'cpp', 0, v_src_generic, 2, 'AC', 22, 1100, 1, 1, (v_acm_start + INTERVAL '55 MINUTE')),
(v_u02, v_p5, v_c_acm, v_cp_d, 'cpp', 0, v_src_generic, 2, 'AC', 30, 1300, 1, 1, (v_acm_start + INTERVAL '95 MINUTE')),
-- Carol：A/B 多罚
(v_u03, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a1, 2, 'WA', 5, 800, 0, 1, (v_acm_start + INTERVAL '5 MINUTE')),
(v_u03, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a1, 2, 'TLE', 1000, 800, 0, 1, (v_acm_start + INTERVAL '15 MINUTE')),
(v_u03, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a1, 2, 'AC', 11, 900, 1, 1, (v_acm_start + INTERVAL '50 MINUTE')),
(v_u03, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b1, 2, 'WA', 7, 850, 0, 1, (v_acm_start + INTERVAL '60 MINUTE')),
(v_u03, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b1, 2, 'RE', 3, 850, 0, 1, (v_acm_start + INTERVAL '75 MINUTE')),
(v_u03, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b1, 2, 'AC', 16, 950, 1, 1, (v_acm_start + INTERVAL '110 MINUTE')),
-- Dave / Eve / Frank：中下游
(v_u04, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a2, 2, 'AC', 14, 1000, 1, 1, (v_acm_start + INTERVAL '90 MINUTE')),
(v_u05, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a2, 2, 'WA', 6, 800, 0, 1, (v_acm_start + INTERVAL '20 MINUTE')),
(v_u05, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b2, 2, 'TLE', 1000, 800, 0, 1, (v_acm_start + INTERVAL '45 MINUTE')),
(v_u06, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a2, 2, 'AC', 13, 1000, 1, 1, (v_acm_start + INTERVAL '30 MINUTE')),
(v_u06, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b2, 2, 'AC', 17, 1050, 1, 1, (v_acm_start + INTERVAL '80 MINUTE')),
(v_u06, v_p3, v_c_acm, v_cp_c, 'cpp', 0, v_src_generic, 2, 'AC', 25, 1200, 1, 1, (v_acm_start + INTERVAL '130 MINUTE')),
-- Grace：仅 A
(v_u07, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a3, 2, 'AC', 9, 980, 1, 1, (v_acm_start + INTERVAL '18 MINUTE')),
-- Hank：CE 再 AC A
(v_u08, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a3, 2, 'CE', 0, 0, 0, 0, (v_acm_start + INTERVAL '6 MINUTE')),
(v_u08, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a3, 2, 'AC', 11, 1000, 1, 1, (v_acm_start + INTERVAL '22 MINUTE')),
(v_u08, v_p6, v_c_acm, v_cp_e, 'cpp', 0, v_src_generic, 2, 'WA', 8, 900, 0, 1, (v_acm_start + INTERVAL '100 MINUTE')),
-- Ivy~Paul：封榜前仅 A 或 A+B，为滚榜「黑马」埋伏笔
(v_u09, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a1, 2, 'AC', 10, 1000, 1, 1, (v_acm_start + INTERVAL '28 MINUTE')),
(v_u10, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a1, 2, 'AC', 11, 1000, 1, 1, (v_acm_start + INTERVAL '33 MINUTE')),
(v_u11, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a2, 2, 'AC', 12, 1000, 1, 1, (v_acm_start + INTERVAL '42 MINUTE')),
(v_u11, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b2, 2, 'AC', 19, 1050, 1, 1, (v_acm_start + INTERVAL '88 MINUTE')),
(v_u12, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a2, 2, 'AC', 13, 1000, 1, 1, (v_acm_start + INTERVAL '48 MINUTE')),
(v_u13, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a3, 2, 'AC', 14, 1000, 1, 1, (v_acm_start + INTERVAL '58 MINUTE')),
(v_u14, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a3, 2, 'AC', 15, 1000, 1, 1, (v_acm_start + INTERVAL '66 MINUTE')),
(v_u14, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b1, 2, 'WA', 9, 900, 0, 1, (v_acm_start + INTERVAL '120 MINUTE')),
(v_u15, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a1, 2, 'AC', 16, 1000, 1, 1, (v_acm_start + INTERVAL '72 MINUTE')),
(v_u16, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a2, 2, 'AC', 17, 1000, 1, 1, (v_acm_start + INTERVAL '85 MINUTE')),
-- Quinn/Rita/Sam/Tess：封榜前几乎空白或仅 WA
(v_u17, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a3, 2, 'WA', 7, 800, 0, 1, (v_acm_start + INTERVAL '40 MINUTE')),
(v_u18, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b2, 2, 'WA', 8, 800, 0, 1, (v_acm_start + INTERVAL '55 MINUTE')),
(v_u19, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a1, 2, 'AC', 18, 1000, 1, 1, (v_acm_start + INTERVAL '150 MINUTE')),
(v_u20, v_p3, v_c_acm, v_cp_c, 'cpp', 0, v_src_generic, 2, 'WA', 20, 900, 0, 1, (v_acm_start + INTERVAL '160 MINUTE'));

-- ---------- 封榜后揭晓：黑马连 AC D/E/C，名次大幅跳动 ----------
INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
-- Ivy：封榜后连拿 B/C/D/E → 从 1 题冲到 5 题（终榜黑马）
(v_u09, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b1, 2, 'AC', 18, 1050, 1, 1, (v_acm_start + INTERVAL '195 MINUTE')),
(v_u09, v_p3, v_c_acm, v_cp_c, 'cpp', 0, v_src_generic, 2, 'AC', 22, 1100, 1, 1, (v_acm_start + INTERVAL '210 MINUTE')),
(v_u09, v_p5, v_c_acm, v_cp_d, 'cpp', 0, v_src_generic, 2, 'AC', 28, 1200, 1, 1, (v_acm_start + INTERVAL '230 MINUTE')),
(v_u09, v_p6, v_c_acm, v_cp_e, 'cpp', 0, v_src_generic, 2, 'AC', 35, 1300, 1, 1, (v_acm_start + INTERVAL '250 MINUTE')),
-- Jack：C/D/E
(v_u10, v_p3, v_c_acm, v_cp_c, 'cpp', 0, v_src_generic, 2, 'AC', 21, 1100, 1, 1, (v_acm_start + INTERVAL '198 MINUTE')),
(v_u10, v_p5, v_c_acm, v_cp_d, 'cpp', 0, v_src_generic, 2, 'AC', 29, 1200, 1, 1, (v_acm_start + INTERVAL '220 MINUTE')),
(v_u10, v_p6, v_c_acm, v_cp_e, 'cpp', 0, v_src_generic, 2, 'AC', 36, 1300, 1, 1, (v_acm_start + INTERVAL '255 MINUTE')),
-- Kate：已有 A/B，封榜后 C/D/E → 追上 Bob
(v_u11, v_p3, v_c_acm, v_cp_c, 'cpp', 0, v_src_generic, 2, 'AC', 23, 1100, 1, 1, (v_acm_start + INTERVAL '200 MINUTE')),
(v_u11, v_p5, v_c_acm, v_cp_d, 'cpp', 0, v_src_generic, 2, 'AC', 31, 1200, 1, 1, (v_acm_start + INTERVAL '235 MINUTE')),
(v_u11, v_p6, v_c_acm, v_cp_e, 'cpp', 0, v_src_generic, 2, 'AC', 40, 1400, 1, 1, (v_acm_start + INTERVAL '270 MINUTE')),
-- Leo/Mia/Nina/Owen：封榜后补题造成中游剧烈洗牌
(v_u12, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b2, 2, 'AC', 17, 1050, 1, 1, (v_acm_start + INTERVAL '205 MINUTE')),
(v_u12, v_p5, v_c_acm, v_cp_d, 'cpp', 0, v_src_generic, 2, 'AC', 32, 1200, 1, 1, (v_acm_start + INTERVAL '245 MINUTE')),
(v_u13, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b1, 2, 'AC', 18, 1050, 1, 1, (v_acm_start + INTERVAL '208 MINUTE')),
(v_u13, v_p3, v_c_acm, v_cp_c, 'cpp', 0, v_src_generic, 2, 'AC', 24, 1100, 1, 1, (v_acm_start + INTERVAL '240 MINUTE')),
(v_u13, v_p5, v_c_acm, v_cp_d, 'cpp', 0, v_src_generic, 2, 'AC', 33, 1200, 1, 1, (v_acm_start + INTERVAL '265 MINUTE')),
(v_u14, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b1, 2, 'AC', 19, 1050, 1, 1, (v_acm_start + INTERVAL '212 MINUTE')),
(v_u14, v_p6, v_c_acm, v_cp_e, 'cpp', 0, v_src_generic, 2, 'AC', 38, 1300, 1, 1, (v_acm_start + INTERVAL '260 MINUTE')),
(v_u15, v_p5, v_c_acm, v_cp_d, 'cpp', 0, v_src_generic, 2, 'AC', 34, 1200, 1, 1, (v_acm_start + INTERVAL '218 MINUTE')),
(v_u15, v_p6, v_c_acm, v_cp_e, 'cpp', 0, v_src_generic, 2, 'AC', 39, 1300, 1, 1, (v_acm_start + INTERVAL '275 MINUTE')),
(v_u16, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b2, 2, 'AC', 20, 1050, 1, 1, (v_acm_start + INTERVAL '222 MINUTE')),
(v_u16, v_p3, v_c_acm, v_cp_c, 'cpp', 0, v_src_generic, 2, 'AC', 26, 1100, 1, 1, (v_acm_start + INTERVAL '248 MINUTE')),
-- Quinn/Rita：从零起飞
(v_u17, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a3, 2, 'AC', 12, 1000, 1, 1, (v_acm_start + INTERVAL '192 MINUTE')),
(v_u17, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b2, 2, 'AC', 18, 1050, 1, 1, (v_acm_start + INTERVAL '215 MINUTE')),
(v_u17, v_p5, v_c_acm, v_cp_d, 'cpp', 0, v_src_generic, 2, 'AC', 30, 1200, 1, 1, (v_acm_start + INTERVAL '268 MINUTE')),
(v_u18, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a2, 2, 'AC', 13, 1000, 1, 1, (v_acm_start + INTERVAL '194 MINUTE')),
(v_u18, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b2, 2, 'AC', 19, 1050, 1, 1, (v_acm_start + INTERVAL '225 MINUTE')),
(v_u18, v_p3, v_c_acm, v_cp_c, 'cpp', 0, v_src_generic, 2, 'AC', 25, 1100, 1, 1, (v_acm_start + INTERVAL '252 MINUTE')),
(v_u18, v_p6, v_c_acm, v_cp_e, 'cpp', 0, v_src_generic, 2, 'AC', 41, 1400, 1, 1, (v_acm_start + INTERVAL '280 MINUTE')),
-- Sam/Tess/Grace/Hank/Eve：继续补题
(v_u19, v_p2, v_c_acm, v_cp_b, 'cpp', 0, v_src_b1, 2, 'AC', 21, 1050, 1, 1, (v_acm_start + INTERVAL '228 MINUTE')),
(v_u19, v_p5, v_c_acm, v_cp_d, 'cpp', 0, v_src_generic, 2, 'AC', 35, 1200, 1, 1, (v_acm_start + INTERVAL '272 MINUTE')),
(v_u20, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a3, 2, 'AC', 14, 1000, 1, 1, (v_acm_start + INTERVAL '196 MINUTE')),
(v_u20, v_p3, v_c_acm, v_cp_c, 'cpp', 0, v_src_generic, 2, 'AC', 27, 1100, 1, 1, (v_acm_start + INTERVAL '232 MINUTE')),
(v_u20, v_p5, v_c_acm, v_cp_d, 'cpp', 0, v_src_generic, 2, 'AC', 36, 1200, 1, 1, (v_acm_start + INTERVAL '278 MINUTE')),
(v_u07, v_p5, v_c_acm, v_cp_d, 'cpp', 0, v_src_generic, 2, 'AC', 37, 1200, 1, 1, (v_acm_start + INTERVAL '242 MINUTE')),
(v_u07, v_p6, v_c_acm, v_cp_e, 'cpp', 0, v_src_generic, 2, 'AC', 42, 1400, 1, 1, (v_acm_start + INTERVAL '285 MINUTE')),
(v_u08, v_p6, v_c_acm, v_cp_e, 'cpp', 0, v_src_generic, 2, 'AC', 43, 1400, 1, 1, (v_acm_start + INTERVAL '258 MINUTE')),
(v_u05, v_p1, v_c_acm, v_cp_a, 'cpp', 0, v_src_a2, 2, 'AC', 15, 1000, 1, 1, (v_acm_start + INTERVAL '203 MINUTE')),
(v_u05, v_p5, v_c_acm, v_cp_d, 'cpp', 0, v_src_generic, 2, 'AC', 38, 1200, 1, 1, (v_acm_start + INTERVAL '262 MINUTE')),
-- Alice/Frank 封榜后也补 E，终榜与封榜快照反差更大
(v_u01, v_p6, v_c_acm, v_cp_e, 'cpp', 0, v_src_generic, 2, 'AC', 44, 1400, 1, 1, (v_acm_start + INTERVAL '288 MINUTE')),
(v_u06, v_p5, v_c_acm, v_cp_d, 'cpp', 0, v_src_generic, 2, 'AC', 39, 1200, 1, 1, (v_acm_start + INTERVAL '238 MINUTE')),
(v_u06, v_p6, v_c_acm, v_cp_e, 'cpp', 0, v_src_generic, 2, 'AC', 45, 1400, 1, 1, (v_acm_start + INTERVAL '282 MINUTE'));

-- 5. OI 榜单赛：进行中，20 人部分分阶梯
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, visibility,
  freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] OI 榜单演示', 'oi',
  '大规模 OI 演示：20 人部分分阶梯与 last 计分。管理端竞赛详情 → 榜单。',
  (NOW() - INTERVAL '2 HOUR'), (NOW() + INTERVAL '6 HOUR'),
  0, '', 0, 0, 20, 'last', 1
);
v_c_oi := lastval();
v_oi_start := (NOW() - INTERVAL '2 HOUR');

INSERT INTO oj_contest_problem (contest_id, problem_id, label, score, sort) VALUES
(v_c_oi, v_p1, 'A', 100, 0),
(v_c_oi, v_p2, 'B', 100, 1),
(v_c_oi, v_p3, 'C', 100, 2),
(v_c_oi, v_p5, 'D', 100, 3);

v_oi_a := (SELECT id FROM oj_contest_problem WHERE contest_id = v_c_oi AND label = 'A');
v_oi_b := (SELECT id FROM oj_contest_problem WHERE contest_id = v_c_oi AND label = 'B');
v_oi_c := (SELECT id FROM oj_contest_problem WHERE contest_id = v_c_oi AND label = 'C');
v_oi_d := (SELECT id FROM oj_contest_problem WHERE contest_id = v_c_oi AND label = 'D');

INSERT INTO oj_contest_registration (contest_id, user_id) VALUES
(v_c_oi, v_u01), (v_c_oi, v_u02), (v_c_oi, v_u03), (v_c_oi, v_u04), (v_c_oi, v_u05),
(v_c_oi, v_u06), (v_c_oi, v_u07), (v_c_oi, v_u08), (v_c_oi, v_u09), (v_c_oi, v_u10),
(v_c_oi, v_u11), (v_c_oi, v_u12), (v_c_oi, v_u13), (v_c_oi, v_u14), (v_c_oi, v_u15),
(v_c_oi, v_u16), (v_c_oi, v_u17), (v_c_oi, v_u18), (v_c_oi, v_u19), (v_c_oi, v_u20);

INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
(v_u01, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a1, 2, 'AC', 10, 1000, 10, 10, (v_oi_start + INTERVAL '15 MINUTE')),
(v_u01, v_p2, v_c_oi, v_oi_b, 'cpp', 0, v_src_b1, 2, 'WA', 20, 1100, 6, 10, (v_oi_start + INTERVAL '40 MINUTE')),
(v_u01, v_p3, v_c_oi, v_oi_c, 'cpp', 0, v_src_generic, 2, 'WA', 25, 1200, 4, 10, (v_oi_start + INTERVAL '70 MINUTE')),
(v_u02, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a1, 2, 'AC', 12, 1000, 10, 10, (v_oi_start + INTERVAL '10 MINUTE')),
(v_u02, v_p2, v_c_oi, v_oi_b, 'cpp', 0, v_src_b1, 2, 'AC', 18, 1050, 10, 10, (v_oi_start + INTERVAL '35 MINUTE')),
(v_u02, v_p3, v_c_oi, v_oi_c, 'cpp', 0, v_src_generic, 2, 'WA', 22, 1100, 8, 10, (v_oi_start + INTERVAL '55 MINUTE')),
(v_u02, v_p5, v_c_oi, v_oi_d, 'cpp', 0, v_src_generic, 2, 'WA', 30, 1300, 5, 10, (v_oi_start + INTERVAL '90 MINUTE')),
(v_u03, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a1, 2, 'AC', 11, 1000, 10, 10, (v_oi_start + INTERVAL '20 MINUTE')),
(v_u03, v_p2, v_c_oi, v_oi_b, 'cpp', 0, v_src_b1, 2, 'WA', 16, 1000, 8, 10, (v_oi_start + INTERVAL '45 MINUTE')),
(v_u03, v_p2, v_c_oi, v_oi_b, 'cpp', 0, v_src_b1, 2, 'WA', 19, 1000, 3, 10, (v_oi_start + INTERVAL '85 MINUTE')),
(v_u04, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a2, 2, 'WA', 9, 900, 7, 10, (v_oi_start + INTERVAL '50 MINUTE')),
(v_u05, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a2, 2, 'WA', 5, 800, 0, 10, (v_oi_start + INTERVAL '25 MINUTE')),
(v_u06, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a2, 2, 'AC', 10, 1000, 10, 10, (v_oi_start + INTERVAL '18 MINUTE')),
(v_u06, v_p2, v_c_oi, v_oi_b, 'cpp', 0, v_src_b2, 2, 'WA', 18, 1050, 7, 10, (v_oi_start + INTERVAL '48 MINUTE')),
(v_u06, v_p3, v_c_oi, v_oi_c, 'cpp', 0, v_src_generic, 2, 'WA', 22, 1100, 5, 10, (v_oi_start + INTERVAL '75 MINUTE')),
(v_u07, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a3, 2, 'AC', 11, 1000, 10, 10, (v_oi_start + INTERVAL '22 MINUTE')),
(v_u07, v_p5, v_c_oi, v_oi_d, 'cpp', 0, v_src_generic, 2, 'WA', 28, 1200, 4, 10, (v_oi_start + INTERVAL '80 MINUTE')),
(v_u08, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a3, 2, 'WA', 8, 900, 6, 10, (v_oi_start + INTERVAL '30 MINUTE')),
(v_u08, v_p2, v_c_oi, v_oi_b, 'cpp', 0, v_src_b2, 2, 'WA', 15, 1000, 5, 10, (v_oi_start + INTERVAL '60 MINUTE')),
(v_u09, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a1, 2, 'AC', 10, 1000, 10, 10, (v_oi_start + INTERVAL '12 MINUTE')),
(v_u09, v_p2, v_c_oi, v_oi_b, 'cpp', 0, v_src_b1, 2, 'AC', 17, 1050, 10, 10, (v_oi_start + INTERVAL '38 MINUTE')),
(v_u09, v_p3, v_c_oi, v_oi_c, 'cpp', 0, v_src_generic, 2, 'WA', 21, 1100, 9, 10, (v_oi_start + INTERVAL '65 MINUTE')),
(v_u09, v_p5, v_c_oi, v_oi_d, 'cpp', 0, v_src_generic, 2, 'WA', 29, 1200, 6, 10, (v_oi_start + INTERVAL '95 MINUTE')),
(v_u10, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a1, 2, 'AC', 11, 1000, 10, 10, (v_oi_start + INTERVAL '16 MINUTE')),
(v_u10, v_p2, v_c_oi, v_oi_b, 'cpp', 0, v_src_b1, 2, 'WA', 19, 1050, 8, 10, (v_oi_start + INTERVAL '52 MINUTE')),
(v_u11, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a2, 2, 'WA', 9, 900, 8, 10, (v_oi_start + INTERVAL '28 MINUTE')),
(v_u11, v_p3, v_c_oi, v_oi_c, 'cpp', 0, v_src_generic, 2, 'WA', 24, 1100, 6, 10, (v_oi_start + INTERVAL '72 MINUTE')),
(v_u12, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a2, 2, 'AC', 12, 1000, 10, 10, (v_oi_start + INTERVAL '24 MINUTE')),
(v_u12, v_p2, v_c_oi, v_oi_b, 'cpp', 0, v_src_b2, 2, 'WA', 18, 1050, 4, 10, (v_oi_start + INTERVAL '58 MINUTE')),
(v_u13, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a3, 2, 'WA', 10, 900, 9, 10, (v_oi_start + INTERVAL '32 MINUTE')),
(v_u13, v_p5, v_c_oi, v_oi_d, 'cpp', 0, v_src_generic, 2, 'WA', 27, 1200, 3, 10, (v_oi_start + INTERVAL '88 MINUTE')),
(v_u14, v_p2, v_c_oi, v_oi_b, 'cpp', 0, v_src_b1, 2, 'WA', 16, 1000, 7, 10, (v_oi_start + INTERVAL '42 MINUTE')),
(v_u14, v_p3, v_c_oi, v_oi_c, 'cpp', 0, v_src_generic, 2, 'WA', 23, 1100, 5, 10, (v_oi_start + INTERVAL '78 MINUTE')),
(v_u15, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a1, 2, 'AC', 10, 1000, 10, 10, (v_oi_start + INTERVAL '14 MINUTE')),
(v_u15, v_p2, v_c_oi, v_oi_b, 'cpp', 0, v_src_b1, 2, 'WA', 17, 1050, 9, 10, (v_oi_start + INTERVAL '46 MINUTE')),
(v_u15, v_p3, v_c_oi, v_oi_c, 'cpp', 0, v_src_generic, 2, 'WA', 22, 1100, 7, 10, (v_oi_start + INTERVAL '68 MINUTE')),
(v_u16, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a2, 2, 'WA', 8, 900, 5, 10, (v_oi_start + INTERVAL '36 MINUTE')),
(v_u17, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a3, 2, 'WA', 7, 800, 2, 10, (v_oi_start + INTERVAL '44 MINUTE')),
(v_u18, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a2, 2, 'AC', 11, 1000, 10, 10, (v_oi_start + INTERVAL '26 MINUTE')),
(v_u18, v_p5, v_c_oi, v_oi_d, 'cpp', 0, v_src_generic, 2, 'WA', 31, 1200, 8, 10, (v_oi_start + INTERVAL '82 MINUTE')),
(v_u19, v_p2, v_c_oi, v_oi_b, 'cpp', 0, v_src_b2, 2, 'WA', 14, 1000, 6, 10, (v_oi_start + INTERVAL '54 MINUTE')),
(v_u19, v_p3, v_c_oi, v_oi_c, 'cpp', 0, v_src_generic, 2, 'WA', 20, 1100, 4, 10, (v_oi_start + INTERVAL '86 MINUTE')),
(v_u20, v_p1, v_c_oi, v_oi_a, 'cpp', 0, v_src_a3, 2, 'WA', 9, 900, 1, 10, (v_oi_start + INTERVAL '62 MINUTE'));

-- 6. IOI 榜单赛：进行中，best 计分对照
INSERT INTO oj_contest (
  title, mode, description, start_at, end_at,
  register_type, register_password, visibility,
  freeze_minutes, penalty_minutes, oi_score_policy, status
) VALUES (
  '[Demo] IOI 榜单演示', 'ioi',
  '大规模 IOI 演示：20 人按题取最高分。Carol B 先 80 后 30 → IOI 记 80。',
  (NOW() - INTERVAL '90 MINUTE'), (NOW() + INTERVAL '5 HOUR'),
  0, '', 0, 0, 20, 'best', 1
);
v_c_ioi := lastval();
v_ioi_start := (NOW() - INTERVAL '90 MINUTE');

INSERT INTO oj_contest_problem (contest_id, problem_id, label, score, sort) VALUES
(v_c_ioi, v_p1, 'A', 100, 0),
(v_c_ioi, v_p2, 'B', 100, 1),
(v_c_ioi, v_p3, 'C', 100, 2),
(v_c_ioi, v_p5, 'D', 100, 3);

v_ioi_a := (SELECT id FROM oj_contest_problem WHERE contest_id = v_c_ioi AND label = 'A');
v_ioi_b := (SELECT id FROM oj_contest_problem WHERE contest_id = v_c_ioi AND label = 'B');
v_ioi_c := (SELECT id FROM oj_contest_problem WHERE contest_id = v_c_ioi AND label = 'C');
v_ioi_d := (SELECT id FROM oj_contest_problem WHERE contest_id = v_c_ioi AND label = 'D');

INSERT INTO oj_contest_registration (contest_id, user_id) VALUES
(v_c_ioi, v_u01), (v_c_ioi, v_u02), (v_c_ioi, v_u03), (v_c_ioi, v_u04), (v_c_ioi, v_u05),
(v_c_ioi, v_u06), (v_c_ioi, v_u07), (v_c_ioi, v_u08), (v_c_ioi, v_u09), (v_c_ioi, v_u10),
(v_c_ioi, v_u11), (v_c_ioi, v_u12), (v_c_ioi, v_u13), (v_c_ioi, v_u14), (v_c_ioi, v_u15),
(v_c_ioi, v_u16), (v_c_ioi, v_u17), (v_c_ioi, v_u18), (v_c_ioi, v_u19), (v_c_ioi, v_u20);

INSERT INTO oj_submission (
  user_id, problem_id, contest_id, contest_problem_id, language, submit_kind,
  source_code, status, verdict, time_ms, memory_kb, pass_count, total_count, created_at
) VALUES
(v_u01, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a1, 2, 'AC', 10, 1000, 10, 10, (v_ioi_start + INTERVAL '15 MINUTE')),
(v_u01, v_p2, v_c_ioi, v_ioi_b, 'cpp', 0, v_src_b1, 2, 'WA', 20, 1100, 6, 10, (v_ioi_start + INTERVAL '40 MINUTE')),
(v_u01, v_p3, v_c_ioi, v_ioi_c, 'cpp', 0, v_src_generic, 2, 'WA', 25, 1200, 4, 10, (v_ioi_start + INTERVAL '70 MINUTE')),
(v_u02, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a1, 2, 'AC', 12, 1000, 10, 10, (v_ioi_start + INTERVAL '10 MINUTE')),
(v_u02, v_p2, v_c_ioi, v_ioi_b, 'cpp', 0, v_src_b1, 2, 'AC', 18, 1050, 10, 10, (v_ioi_start + INTERVAL '35 MINUTE')),
(v_u02, v_p3, v_c_ioi, v_ioi_c, 'cpp', 0, v_src_generic, 2, 'WA', 22, 1100, 8, 10, (v_ioi_start + INTERVAL '55 MINUTE')),
(v_u02, v_p5, v_c_ioi, v_ioi_d, 'cpp', 0, v_src_generic, 2, 'WA', 30, 1300, 5, 10, (v_ioi_start + INTERVAL '80 MINUTE')),
(v_u03, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a1, 2, 'AC', 11, 1000, 10, 10, (v_ioi_start + INTERVAL '20 MINUTE')),
(v_u03, v_p2, v_c_ioi, v_ioi_b, 'cpp', 0, v_src_b1, 2, 'WA', 16, 1000, 8, 10, (v_ioi_start + INTERVAL '45 MINUTE')),
(v_u03, v_p2, v_c_ioi, v_ioi_b, 'cpp', 0, v_src_b1, 2, 'WA', 19, 1000, 3, 10, (v_ioi_start + INTERVAL '75 MINUTE')),
(v_u04, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a2, 2, 'WA', 9, 900, 7, 10, (v_ioi_start + INTERVAL '50 MINUTE')),
(v_u05, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a2, 2, 'WA', 5, 800, 0, 10, (v_ioi_start + INTERVAL '25 MINUTE')),
(v_u06, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a2, 2, 'AC', 10, 1000, 10, 10, (v_ioi_start + INTERVAL '18 MINUTE')),
(v_u06, v_p2, v_c_ioi, v_ioi_b, 'cpp', 0, v_src_b2, 2, 'WA', 18, 1050, 7, 10, (v_ioi_start + INTERVAL '48 MINUTE')),
(v_u07, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a3, 2, 'AC', 11, 1000, 10, 10, (v_ioi_start + INTERVAL '22 MINUTE')),
(v_u08, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a3, 2, 'WA', 8, 900, 6, 10, (v_ioi_start + INTERVAL '30 MINUTE')),
(v_u09, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a1, 2, 'AC', 10, 1000, 10, 10, (v_ioi_start + INTERVAL '12 MINUTE')),
(v_u09, v_p2, v_c_ioi, v_ioi_b, 'cpp', 0, v_src_b1, 2, 'AC', 17, 1050, 10, 10, (v_ioi_start + INTERVAL '38 MINUTE')),
(v_u09, v_p3, v_c_ioi, v_ioi_c, 'cpp', 0, v_src_generic, 2, 'WA', 21, 1100, 9, 10, (v_ioi_start + INTERVAL '65 MINUTE')),
(v_u10, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a1, 2, 'AC', 11, 1000, 10, 10, (v_ioi_start + INTERVAL '16 MINUTE')),
(v_u10, v_p2, v_c_ioi, v_ioi_b, 'cpp', 0, v_src_b1, 2, 'WA', 19, 1050, 8, 10, (v_ioi_start + INTERVAL '52 MINUTE')),
(v_u11, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a2, 2, 'WA', 9, 900, 8, 10, (v_ioi_start + INTERVAL '28 MINUTE')),
(v_u12, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a2, 2, 'AC', 12, 1000, 10, 10, (v_ioi_start + INTERVAL '24 MINUTE')),
(v_u12, v_p2, v_c_ioi, v_ioi_b, 'cpp', 0, v_src_b2, 2, 'WA', 18, 1050, 4, 10, (v_ioi_start + INTERVAL '58 MINUTE')),
(v_u13, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a3, 2, 'WA', 10, 900, 9, 10, (v_ioi_start + INTERVAL '32 MINUTE')),
(v_u14, v_p2, v_c_ioi, v_ioi_b, 'cpp', 0, v_src_b1, 2, 'WA', 16, 1000, 7, 10, (v_ioi_start + INTERVAL '42 MINUTE')),
(v_u15, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a1, 2, 'AC', 10, 1000, 10, 10, (v_ioi_start + INTERVAL '14 MINUTE')),
(v_u15, v_p2, v_c_ioi, v_ioi_b, 'cpp', 0, v_src_b1, 2, 'WA', 17, 1050, 9, 10, (v_ioi_start + INTERVAL '46 MINUTE')),
(v_u16, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a2, 2, 'WA', 8, 900, 5, 10, (v_ioi_start + INTERVAL '36 MINUTE')),
(v_u17, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a3, 2, 'WA', 7, 800, 2, 10, (v_ioi_start + INTERVAL '44 MINUTE')),
(v_u18, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a2, 2, 'AC', 11, 1000, 10, 10, (v_ioi_start + INTERVAL '26 MINUTE')),
(v_u18, v_p5, v_c_ioi, v_ioi_d, 'cpp', 0, v_src_generic, 2, 'WA', 31, 1200, 8, 10, (v_ioi_start + INTERVAL '72 MINUTE')),
(v_u19, v_p2, v_c_ioi, v_ioi_b, 'cpp', 0, v_src_b2, 2, 'WA', 14, 1000, 6, 10, (v_ioi_start + INTERVAL '54 MINUTE')),
(v_u20, v_p1, v_c_ioi, v_ioi_a, 'cpp', 0, v_src_a3, 2, 'WA', 9, 900, 1, 10, (v_ioi_start + INTERVAL '62 MINUTE'));



END $seed$;
