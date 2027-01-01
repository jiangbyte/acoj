-- OJ 演示题目（至少 10 道，已发布；可重复执行：按 problem_key 幂等）
-- 题面含 C / C++ / Go 参考代码，便于直接复制提交联调


INSERT INTO oj_tag (name) VALUES
('入门'),('模拟'),('数学'),('字符串'),('贪心'),('排序'),('二分'),('动态规划'),('图论'),('搜索')
ON CONFLICT (name) DO NOTHING;

INSERT INTO oj_problem (
  problem_key, title, statement_format, description, input_desc, output_desc, hint,
  time_limit_ms, memory_limit_mb, output_limit_kb, difficulty, source, status, spj_mode
) VALUES
('P1001', 'A+B Problem', 'markdown',
 E'给定两个整数 $A$ 和 $B$，计算 $A+B$。\n\n## 参考代码（可直接复制提交）\n\n### C\n\n```c\n#include <stdio.h>\nint main(void) {\n  long long a, b;\n  scanf(\"%lld%lld\", &a, &b);\n  printf(\"%lld\\n\", a + b);\n  return 0;\n}\n```\n\n### C++\n\n```cpp\n#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n  long long a, b;\n  cin >> a >> b;\n  cout << a + b << \"\\n\";\n  return 0;\n}\n```\n\n### Go\n\n```go\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n\tvar a, b int64\n\tfmt.Scan(&a, &b)\n\tfmt.Println(a + b)\n}\n```',
 '一行两个整数 $A,B$（$-10^9 \\le A,B \\le 10^9$）。',
 '输出一个整数，表示 $A+B$。',
 '注意整数范围。',
 1000, 256, 64, 1, 'Demo', 1, 'none'),
('P1002', '最大值', 'markdown',
 E'给定 $n$ 个整数，求其中的最大值。\n\n## 参考代码（可直接复制提交）\n\n### C\n\n```c\n#include <stdio.h>\nint main(void) {\n  int n;\n  long long x, ans;\n  scanf(\"%d\", &n);\n  scanf(\"%lld\", &ans);\n  for (int i = 1; i < n; ++i) {\n    scanf(\"%lld\", &x);\n    if (x > ans) ans = x;\n  }\n  printf(\"%lld\\n\", ans);\n  return 0;\n}\n```\n\n### C++\n\n```cpp\n#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n  int n;\n  cin >> n;\n  long long x, ans;\n  cin >> ans;\n  for (int i = 1; i < n; ++i) {\n    cin >> x;\n    ans = max(ans, x);\n  }\n  cout << ans << \"\\n\";\n  return 0;\n}\n```\n\n### Go\n\n```go\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n\tvar n int\n\tfmt.Scan(&n)\n\tvar ans, x int64\n\tfmt.Scan(&ans)\n\tfor i := 1; i < n; i++ {\n\t\tfmt.Scan(&x)\n\t\tif x > ans {\n\t\t\tans = x\n\t\t}\n\t}\n\tfmt.Println(ans)\n}\n```',
 E'第一行一个整数 $n$（$1 \\le n \\le 10^5$）。\n第二行 $n$ 个整数，绝对值不超过 $10^9$。',
 '输出一个整数，表示最大值。',
 '',
 1000, 256, 64, 1, 'Demo', 1, 'none'),
('P1003', '奇偶判断', 'markdown',
 E'给定一个整数，判断它是奇数还是偶数。\n\n## 参考代码（可直接复制提交）\n\n### C\n\n```c\n#include <stdio.h>\nint main(void) {\n  long long x;\n  scanf(\"%lld\", &x);\n  if (x % 2 == 0) puts(\"even\");\n  else puts(\"odd\");\n  return 0;\n}\n```\n\n### C++\n\n```cpp\n#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n  long long x;\n  cin >> x;\n  cout << (x % 2 == 0 ? \"even\" : \"odd\") << \"\\n\";\n  return 0;\n}\n```\n\n### Go\n\n```go\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n\tvar x int64\n\tfmt.Scan(&x)\n\tif x%2 == 0 {\n\t\tfmt.Println(\"even\")\n\t} else {\n\t\tfmt.Println(\"odd\")\n\t}\n}\n```',
 '一行一个整数 $x$（$-10^9 \\le x \\le 10^9$）。',
 '若 $x$ 为偶数输出 `even`，否则输出 `odd`。',
 '',
 1000, 256, 64, 1, 'Demo', 1, 'none'),
('P1004', '字符串反转', 'markdown',
 E'给定一个字符串，输出它的反转。\n\n## 参考代码（可直接复制提交）\n\n### C\n\n```c\n#include <stdio.h>\n#include <string.h>\nint main(void) {\n  char s[100005];\n  scanf(\"%s\", s);\n  int n = (int)strlen(s);\n  for (int i = n - 1; i >= 0; --i) putchar(s[i]);\n  putchar(''\\n'');\n  return 0;\n}\n```\n\n### C++\n\n```cpp\n#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n  string s;\n  cin >> s;\n  reverse(s.begin(), s.end());\n  cout << s << \"\\n\";\n  return 0;\n}\n```\n\n### Go\n\n```go\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n\tvar s string\n\tfmt.Scan(&s)\n\tb := []byte(s)\n\tfor i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {\n\t\tb[i], b[j] = b[j], b[i]\n\t}\n\tfmt.Println(string(b))\n}\n```',
 '一行一个仅含小写字母的字符串 $s$（$1 \\le |s| \\le 10^5$）。',
 '输出反转后的字符串。',
 '',
 1000, 256, 64, 1, 'Demo', 1, 'none'),
('P1005', '阶乘', 'markdown',
 E'计算 $n!$（$n$ 较小）。\n\n## 参考代码（可直接复制提交）\n\n### C\n\n```c\n#include <stdio.h>\nint main(void) {\n  int n;\n  long long ans = 1;\n  scanf(\"%d\", &n);\n  for (int i = 2; i <= n; ++i) ans *= i;\n  printf(\"%lld\\n\", ans);\n  return 0;\n}\n```\n\n### C++\n\n```cpp\n#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n  int n;\n  cin >> n;\n  long long ans = 1;\n  for (int i = 2; i <= n; ++i) ans *= i;\n  cout << ans << \"\\n\";\n  return 0;\n}\n```\n\n### Go\n\n```go\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n\tvar n int\n\tfmt.Scan(&n)\n\tans := int64(1)\n\tfor i := 2; i <= n; i++ {\n\t\tans *= int64(i)\n\t}\n\tfmt.Println(ans)\n}\n```',
 '一行一个整数 $n$（$0 \\le n \\le 12$）。',
 '输出 $n!$。',
 '注意 $0!=1$。',
 1000, 256, 64, 2, 'Demo', 1, 'none'),
('P1006', '两数之差', 'markdown',
 E'给定两个整数 $A,B$，输出 $A-B$。\n\n## 参考代码（可直接复制提交）\n\n### C\n\n```c\n#include <stdio.h>\nint main(void) {\n  long long a, b;\n  scanf(\"%lld%lld\", &a, &b);\n  printf(\"%lld\\n\", a - b);\n  return 0;\n}\n```\n\n### C++\n\n```cpp\n#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n  long long a, b;\n  cin >> a >> b;\n  cout << a - b << \"\\n\";\n  return 0;\n}\n```\n\n### Go\n\n```go\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n\tvar a, b int64\n\tfmt.Scan(&a, &b)\n\tfmt.Println(a - b)\n}\n```',
 '一行两个整数 $A,B$（$-10^9 \\le A,B \\le 10^9$）。',
 '输出一个整数 $A-B$。',
 '',
 1000, 256, 64, 1, 'Demo', 1, 'none'),
('P1007', '数组求和', 'markdown',
 E'给定 $n$ 个整数，求它们的和。\n\n## 参考代码（可直接复制提交）\n\n### C\n\n```c\n#include <stdio.h>\nint main(void) {\n  int n;\n  long long sum = 0, x;\n  scanf(\"%d\", &n);\n  for (int i = 0; i < n; ++i) {\n    scanf(\"%lld\", &x);\n    sum += x;\n  }\n  printf(\"%lld\\n\", sum);\n  return 0;\n}\n```\n\n### C++\n\n```cpp\n#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n  int n;\n  cin >> n;\n  long long sum = 0, x;\n  for (int i = 0; i < n; ++i) {\n    cin >> x;\n    sum += x;\n  }\n  cout << sum << \"\\n\";\n  return 0;\n}\n```\n\n### Go\n\n```go\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n\tvar n int\n\tfmt.Scan(&n)\n\tvar sum, x int64\n\tfor i := 0; i < n; i++ {\n\t\tfmt.Scan(&x)\n\t\tsum += x\n\t}\n\tfmt.Println(sum)\n}\n```',
 E'第一行 $n$（$1 \\le n \\le 10^5$）。\n第二行 $n$ 个整数，绝对值 $\\le 10^9$。',
 '输出它们的和。注意用 64 位整数。',
 '',
 1000, 256, 64, 2, 'Demo', 1, 'none'),
('P1008', '冒泡排序输出', 'markdown',
 E'给定 $n$ 个整数，按升序输出。\n\n## 参考代码（可直接复制提交）\n\n### C\n\n```c\n#include <stdio.h>\n#include <stdlib.h>\nint cmp(const void *a, const void *b) {\n  int x = *(const int *)a, y = *(const int *)b;\n  return (x > y) - (x < y);\n}\nint main(void) {\n  int n;\n  scanf(\"%d\", &n);\n  int *a = (int *)malloc(sizeof(int) * n);\n  for (int i = 0; i < n; ++i) scanf(\"%d\", &a[i]);\n  qsort(a, n, sizeof(int), cmp);\n  for (int i = 0; i < n; ++i) {\n    if (i) putchar('' '');\n    printf(\"%d\", a[i]);\n  }\n  putchar(''\\n'');\n  free(a);\n  return 0;\n}\n```\n\n### C++\n\n```cpp\n#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n  int n;\n  cin >> n;\n  vector<int> a(n);\n  for (int i = 0; i < n; ++i) cin >> a[i];\n  sort(a.begin(), a.end());\n  for (int i = 0; i < n; ++i) {\n    if (i) cout << '' '';\n    cout << a[i];\n  }\n  cout << \"\\n\";\n  return 0;\n}\n```\n\n### Go\n\n```go\npackage main\n\nimport (\n\t\"fmt\"\n\t\"sort\"\n)\n\nfunc main() {\n\tvar n int\n\tfmt.Scan(&n)\n\ta := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tfmt.Scan(&a[i])\n\t}\n\tsort.Ints(a)\n\tfor i, v := range a {\n\t\tif i > 0 {\n\t\t\tfmt.Print(\" \")\n\t\t}\n\t\tfmt.Print(v)\n\t}\n\tfmt.Println()\n}\n```',
 E'第一行 $n$（$1 \\le n \\le 10^3$）。\n第二行 $n$ 个整数。',
 '一行输出排序后的 $n$ 个数，空格分隔。',
 '',
 1000, 256, 64, 2, 'Demo', 1, 'none'),
('P1009', '二分查找存在性', 'markdown',
 E'给定升序数组与询问值 $x$，判断 $x$ 是否在数组中。\n\n## 参考代码（可直接复制提交）\n\n### C\n\n```c\n#include <stdio.h>\nint main(void) {\n  int n;\n  long long x, y;\n  int ok = 0;\n  scanf(\"%d%lld\", &n, &x);\n  for (int i = 0; i < n; ++i) {\n    scanf(\"%lld\", &y);\n    if (y == x) ok = 1;\n  }\n  puts(ok ? \"Yes\" : \"No\");\n  return 0;\n}\n```\n\n### C++\n\n```cpp\n#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n  int n;\n  long long x;\n  cin >> n >> x;\n  vector<long long> a(n);\n  for (int i = 0; i < n; ++i) cin >> a[i];\n  cout << (binary_search(a.begin(), a.end(), x) ? \"Yes\" : \"No\") << \"\\n\";\n  return 0;\n}\n```\n\n### Go\n\n```go\npackage main\n\nimport (\n\t\"fmt\"\n\t\"sort\"\n)\n\nfunc main() {\n\tvar n int\n\tvar x int64\n\tfmt.Scan(&n, &x)\n\ta := make([]int64, n)\n\tfor i := 0; i < n; i++ {\n\t\tfmt.Scan(&a[i])\n\t}\n\ti := sort.Search(n, func(i int) bool { return a[i] >= x })\n\tif i < n && a[i] == x {\n\t\tfmt.Println(\"Yes\")\n\t} else {\n\t\tfmt.Println(\"No\")\n\t}\n}\n```',
 E'第一行 $n,x$（$1 \\le n \\le 10^5$）。\n第二行 $n$ 个升序整数。',
 '若存在输出 `Yes`，否则 `No`。',
 '',
 1000, 256, 64, 2, 'Demo', 1, 'none'),
('P1010', '斐波那契第 n 项', 'markdown',
 E'求斐波那契数列第 $n$ 项（$F_1=1,F_2=1,F_n=F_{n-1}+F_{n-2}$）。\n\n## 参考代码（可直接复制提交）\n\n### C\n\n```c\n#include <stdio.h>\nint main(void) {\n  int n;\n  scanf(\"%d\", &n);\n  long long a = 1, b = 1;\n  for (int i = 3; i <= n; ++i) {\n    long long c = a + b;\n    a = b;\n    b = c;\n  }\n  printf(\"%lld\\n\", n <= 2 ? 1LL : b);\n  return 0;\n}\n```\n\n### C++\n\n```cpp\n#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n  int n;\n  cin >> n;\n  long long a = 1, b = 1;\n  for (int i = 3; i <= n; ++i) {\n    long long c = a + b;\n    a = b;\n    b = c;\n  }\n  cout << (n <= 2 ? 1 : b) << \"\\n\";\n  return 0;\n}\n```\n\n### Go\n\n```go\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n\tvar n int\n\tfmt.Scan(&n)\n\ta, b := int64(1), int64(1)\n\tfor i := 3; i <= n; i++ {\n\t\ta, b = b, a+b\n\t}\n\tif n <= 2 {\n\t\tfmt.Println(1)\n\t} else {\n\t\tfmt.Println(b)\n\t}\n}\n```',
 '一行一个整数 $n$（$1 \\le n \\le 40$）。',
 '输出 $F_n$。',
 '',
 1000, 256, 64, 2, 'Demo', 1, 'none'),
('P1011', '最长上升子序列长度', 'markdown',
 E'给定长度为 $n$ 的整数序列，求最长严格上升子序列长度。\n\n## 参考代码（可直接复制提交）\n\n### C\n\n```c\n#include <stdio.h>\nint main(void) {\n  int n;\n  scanf(\"%d\", &n);\n  int a[1005], dp[1005];\n  for (int i = 0; i < n; ++i) {\n    scanf(\"%d\", &a[i]);\n    dp[i] = 1;\n  }\n  int ans = 1;\n  for (int i = 0; i < n; ++i) {\n    for (int j = 0; j < i; ++j)\n      if (a[j] < a[i] && dp[j] + 1 > dp[i]) dp[i] = dp[j] + 1;\n    if (dp[i] > ans) ans = dp[i];\n  }\n  printf(\"%d\\n\", ans);\n  return 0;\n}\n```\n\n### C++\n\n```cpp\n#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n  int n;\n  cin >> n;\n  vector<int> a(n), dp(n, 1);\n  for (int i = 0; i < n; ++i) cin >> a[i];\n  int ans = 1;\n  for (int i = 0; i < n; ++i) {\n    for (int j = 0; j < i; ++j)\n      if (a[j] < a[i]) dp[i] = max(dp[i], dp[j] + 1);\n    ans = max(ans, dp[i]);\n  }\n  cout << ans << \"\\n\";\n  return 0;\n}\n```\n\n### Go\n\n```go\npackage main\n\nimport \"fmt\"\n\nfunc main() {\n\tvar n int\n\tfmt.Scan(&n)\n\ta := make([]int, n)\n\tdp := make([]int, n)\n\tfor i := 0; i < n; i++ {\n\t\tfmt.Scan(&a[i])\n\t\tdp[i] = 1\n\t}\n\tans := 1\n\tfor i := 0; i < n; i++ {\n\t\tfor j := 0; j < i; j++ {\n\t\t\tif a[j] < a[i] && dp[j]+1 > dp[i] {\n\t\t\t\tdp[i] = dp[j] + 1\n\t\t\t}\n\t\t}\n\t\tif dp[i] > ans {\n\t\t\tans = dp[i]\n\t\t}\n\t}\n\tfmt.Println(ans)\n}\n```',
 E'第一行 $n$（$1 \\le n \\le 10^3$）。\n第二行 $n$ 个整数。',
 '输出一个整数表示 LIS 长度。',
 '可用 $O(n^2)$ DP。',
 1000, 256, 64, 3, 'Demo', 1, 'none'),
('P1012', '最短路入门', 'markdown',
 E'给定 $n$ 个点 $m$ 条边的无向带权图（权值为正），求 $1$ 到 $n$ 的最短路。若不连通输出 `-1`。\n\n## 参考代码（可直接复制提交）\n\n### C\n\n```c\n#include <stdio.h>\n#define N 105\n#define INF 1000000000000000000LL\nlong long g[N][N];\nint main(void) {\n  int n, m;\n  scanf(\"%d%d\", &n, &m);\n  for (int i = 1; i <= n; ++i)\n    for (int j = 1; j <= n; ++j) g[i][j] = (i == j ? 0 : INF);\n  for (int i = 0; i < m; ++i) {\n    int u, v;\n    long long w;\n    scanf(\"%d%d%lld\", &u, &v, &w);\n    if (w < g[u][v]) { g[u][v] = w; g[v][u] = w; }\n  }\n  for (int k = 1; k <= n; ++k)\n    for (int i = 1; i <= n; ++i)\n      for (int j = 1; j <= n; ++j)\n        if (g[i][k] < INF && g[k][j] < INF && g[i][k] + g[k][j] < g[i][j])\n          g[i][j] = g[i][k] + g[k][j];\n  if (g[1][n] >= INF / 2) puts(\"-1\");\n  else printf(\"%lld\\n\", g[1][n]);\n  return 0;\n}\n```\n\n### C++\n\n```cpp\n#include <bits/stdc++.h>\nusing namespace std;\nusing ll = long long;\nint main() {\n  int n, m;\n  cin >> n >> m;\n  const ll INF = (1LL << 60);\n  vector<vector<pair<int, ll>>> g(n + 1);\n  for (int i = 0; i < m; ++i) {\n    int u, v;\n    ll w;\n    cin >> u >> v >> w;\n    g[u].push_back({v, w});\n    g[v].push_back({u, w});\n  }\n  vector<ll> dist(n + 1, INF);\n  priority_queue<pair<ll, int>, vector<pair<ll, int>>, greater<pair<ll, int>>> pq;\n  dist[1] = 0;\n  pq.push({0, 1});\n  while (!pq.empty()) {\n    auto [d, u] = pq.top();\n    pq.pop();\n    if (d != dist[u]) continue;\n    for (auto [v, w] : g[u]) {\n      if (dist[v] > d + w) {\n        dist[v] = d + w;\n        pq.push({dist[v], v});\n      }\n    }\n  }\n  cout << (dist[n] >= INF / 2 ? -1 : dist[n]) << \"\\n\";\n  return 0;\n}\n```\n\n### Go\n\n```go\npackage main\n\nimport (\n\t\"container/heap\"\n\t\"fmt\"\n)\n\ntype item struct {\n\td int64\n\tu int\n}\ntype pq []item\n\nfunc (h pq) Len() int            { return len(h) }\nfunc (h pq) Less(i, j int) bool  { return h[i].d < h[j].d }\nfunc (h pq) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }\nfunc (h *pq) Push(x interface{}) { *h = append(*h, x.(item)) }\nfunc (h *pq) Pop() interface{} {\n\told := *h\n\tn := len(old)\n\tx := old[n-1]\n\t*h = old[:n-1]\n\treturn x\n}\n\nfunc main() {\n\tvar n, m int\n\tfmt.Scan(&n, &m)\n\tconst INF int64 = 1 << 60\n\tg := make([][]struct {\n\t\tv int\n\t\tw int64\n\t}, n+1)\n\tfor i := 0; i < m; i++ {\n\t\tvar u, v int\n\t\tvar w int64\n\t\tfmt.Scan(&u, &v, &w)\n\t\tg[u] = append(g[u], struct {\n\t\t\tv int\n\t\t\tw int64\n\t\t}{v, w})\n\t\tg[v] = append(g[v], struct {\n\t\t\tv int\n\t\t\tw int64\n\t\t}{u, w})\n\t}\n\tdist := make([]int64, n+1)\n\tfor i := range dist {\n\t\tdist[i] = INF\n\t}\n\tdist[1] = 0\n\th := &pq{{0, 1}}\n\theap.Init(h)\n\tfor h.Len() > 0 {\n\t\tcur := heap.Pop(h).(item)\n\t\tif cur.d != dist[cur.u] {\n\t\t\tcontinue\n\t\t}\n\t\tfor _, e := range g[cur.u] {\n\t\t\tif nd := cur.d + e.w; nd < dist[e.v] {\n\t\t\t\tdist[e.v] = nd\n\t\t\t\theap.Push(h, item{nd, e.v})\n\t\t\t}\n\t\t}\n\t}\n\tif dist[n] >= INF/2 {\n\t\tfmt.Println(-1)\n\t} else {\n\t\tfmt.Println(dist[n])\n\t}\n}\n```',
 E'第一行 $n,m$（$2 \\le n \\le 100$，$1 \\le m \\le n(n-1)/2$）。\n接下来 $m$ 行每行 $u,v,w$。',
 '输出最短路长度或 `-1`。',
 '可用 Dijkstra / Floyd。',
 1000, 256, 64, 3, 'Demo', 1, 'none')
ON CONFLICT (problem_key) DO UPDATE SET
  title=excluded.title,
  description=excluded.description,
  input_desc=excluded.input_desc,
  output_desc=excluded.output_desc,
  hint=excluded.hint,
  difficulty=excluded.difficulty,
  source=excluded.source,
  status=excluded.status,
  updated_at=CURRENT_TIMESTAMP(3);

-- 样例：先清后插，保证可重复
DELETE FROM oj_problem_sample s USING oj_problem p WHERE p.id = s.problem_id AND p.problem_key IN (
  'P1001','P1002','P1003','P1004','P1005','P1006',
  'P1007','P1008','P1009','P1010','P1011','P1012'
);

INSERT INTO oj_problem_sample (problem_id, input_text, output_text, sort)
SELECT id, E'1 2\n', E'3\n', 1 FROM oj_problem WHERE problem_key='P1001'
UNION ALL SELECT id, E'4\n-1 0 9 2\n', E'9\n', 1 FROM oj_problem WHERE problem_key='P1002'
UNION ALL SELECT id, E'3\n1 3 2\n', E'3\n', 2 FROM oj_problem WHERE problem_key='P1002'
UNION ALL SELECT id, E'4\n', E'even\n', 1 FROM oj_problem WHERE problem_key='P1003'
UNION ALL SELECT id, E'7\n', E'odd\n', 2 FROM oj_problem WHERE problem_key='P1003'
UNION ALL SELECT id, E'abc\n', E'cba\n', 1 FROM oj_problem WHERE problem_key='P1004'
UNION ALL SELECT id, E'5\n', E'120\n', 1 FROM oj_problem WHERE problem_key='P1005'
UNION ALL SELECT id, E'0\n', E'1\n', 2 FROM oj_problem WHERE problem_key='P1005'
UNION ALL SELECT id, E'5 3\n', E'2\n', 1 FROM oj_problem WHERE problem_key='P1006'
UNION ALL SELECT id, E'3\n1 2 3\n', E'6\n', 1 FROM oj_problem WHERE problem_key='P1007'
UNION ALL SELECT id, E'4\n4 1 3 2\n', E'1 2 3 4\n', 1 FROM oj_problem WHERE problem_key='P1008'
UNION ALL SELECT id, E'5 3\n1 2 3 4 5\n', E'Yes\n', 1 FROM oj_problem WHERE problem_key='P1009'
UNION ALL SELECT id, E'5 6\n1 2 3 4 5\n', E'No\n', 2 FROM oj_problem WHERE problem_key='P1009'
UNION ALL SELECT id, E'5\n', E'5\n', 1 FROM oj_problem WHERE problem_key='P1010'
UNION ALL SELECT id, E'6\n1 4 2 3 5 0\n', E'4\n', 1 FROM oj_problem WHERE problem_key='P1011'
UNION ALL SELECT id, E'3 3\n1 2 1\n2 3 2\n1 3 5\n', E'3\n', 1 FROM oj_problem WHERE problem_key='P1012';

-- 标签关联
DELETE FROM oj_rel_problem_tag r USING oj_problem p WHERE p.id = r.problem_id AND p.problem_key LIKE 'P10%';

INSERT INTO oj_rel_problem_tag (problem_id, tag_id)
SELECT p.id, t.id FROM oj_problem p JOIN oj_tag t ON t.name='入门' WHERE p.problem_key IN ('P1001','P1002','P1003','P1004','P1006')
UNION ALL SELECT p.id, t.id FROM oj_problem p JOIN oj_tag t ON t.name='模拟' WHERE p.problem_key IN ('P1001','P1002','P1003','P1006','P1007')
UNION ALL SELECT p.id, t.id FROM oj_problem p JOIN oj_tag t ON t.name='数学' WHERE p.problem_key IN ('P1005','P1010')
UNION ALL SELECT p.id, t.id FROM oj_problem p JOIN oj_tag t ON t.name='字符串' WHERE p.problem_key='P1004'
UNION ALL SELECT p.id, t.id FROM oj_problem p JOIN oj_tag t ON t.name='排序' WHERE p.problem_key='P1008'
UNION ALL SELECT p.id, t.id FROM oj_problem p JOIN oj_tag t ON t.name='二分' WHERE p.problem_key='P1009'
UNION ALL SELECT p.id, t.id FROM oj_problem p JOIN oj_tag t ON t.name='动态规划' WHERE p.problem_key IN ('P1010','P1011')
UNION ALL SELECT p.id, t.id FROM oj_problem p JOIN oj_tag t ON t.name='图论' WHERE p.problem_key='P1012';
