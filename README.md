<div align="center">

# ACOJ

**轻量在线评测（Online Judge）**

题库管理 · 在线提交 · 沙箱判题 · 竞赛赛制 · 源码公开 · 公告答疑 · 运营监控。<br />
管理端运营题目、测例与竞赛并监控判题/查重节点；门户端面向选手刷题与参赛。

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![go-zero](https://img.shields.io/badge/go--zero-1.9.2-blue)](https://go-zero.dev/)
[![GORM](https://img.shields.io/badge/GORM-MySQL-red)](https://gorm.io/)
[![Redis](https://img.shields.io/badge/Redis-Session-DC382D?logo=redis&logoColor=white)](https://redis.io/)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](./LICENSE)

</div>

---

## 界面预览

### 门户端

| 门户首页 | 题库 |
|:---:|:---:|
| ![ACOJ 门户首页](docs/screenshots/portal-home-hero.png) | ![题库](docs/screenshots/portal-problems.png) |

| 竞赛 | 题目工作台 |
|:---:|:---:|
| ![竞赛](docs/screenshots/portal-contests.png) | ![题目工作台](docs/screenshots/portal-problem-workspace.png) |

| 样例自测 | 题目提交历史 |
|:---:|:---:|
| ![样例自测](docs/screenshots/portal-sample-testing.png) | ![题目提交历史](docs/screenshots/portal-submission-history.png) |

| 评测记录 | 提交详情 |
|:---:|:---:|
| ![评测记录](docs/screenshots/portal-status.png) | ![提交详情](docs/screenshots/portal-submission-detail.png) |

### 管理端

| 题目管理 | 题目编辑 |
|:---:|:---:|
| ![题目管理](docs/screenshots/admin-problems.png) | ![题目编辑](docs/screenshots/admin-problem-edit.png) |

| 提交记录 | 提交详情与源码复盘 |
|:---:|:---:|
| ![提交记录](docs/screenshots/admin-submissions.png) | ![管理端提交详情、测点摘要与源码复盘](docs/screenshots/admin-submission-detail.png) |

| 竞赛管理 | 竞赛配置 |
|:---:|:---:|
| ![竞赛管理](docs/screenshots/admin-contests.png) | ![竞赛配置](docs/screenshots/admin-contest-edit.png) |

| ACM 榜单 | 竞赛查重 |
|:---:|:---:|
| ![ACM 榜单](docs/screenshots/admin-contest-rank.png) | ![竞赛查重](docs/screenshots/admin-contest-similarity.png) |

| 调试自测 | 调试结果 |
|:---:|:---:|
| ![调试自测](docs/screenshots/admin-problem-debug.png) | ![调试结果](docs/screenshots/admin-problem-debug-result.png) |

管理端覆盖题目导入与编辑、调试自测、测例、提交、竞赛组题、报名、公告答疑、榜单、滚榜、相似代码检测及沙箱/查重/系统运营监控；门户端提供题库解题状态、竞赛、在线编辑、样例自测、源码公开、评测记录和提交历史。

## 能力概览

> `[x]` 表示能力已经具备，`[ ]` 表示尚未完全接通。

| 能力域 | 状态 | 概要 |
|:---|:---:|:---|
| 平台基础 | 已实现 | 管理端与门户独立运行，统一鉴权、响应和日志 |
| 账号与安全 | 已实现 | 登录、会话、密码策略和敏感操作二次认证 |
| 权限与运营 | 已实现 | 组织、用户、角色、资源、数据范围和系统配置 |
| 题库与测例 | 已实现 | 题库、测例、FPS / Hydro 导入和 ZIP 批量测例 |
| 提交与评测 | 已实现 | 多语言提交、多测点判题、源码公开、调试和提交复盘 |
| 竞赛 | 已实现 | 多赛制、报名与退赛、榜单滚榜、查重和答疑 |
| 门户体验 | 已实现 | 题库解题状态、工作台、评测、个人空间和公开主页 |
| 运营监控 | 已实现 | 沙箱/相似节点、队列、容量、应用健康、告警和图表 |
| 基础设施 | 依赖外部服务 | 文件存储、审计防护及外部判题和查重服务 |

### 能力清单

- **平台基础**
  - [x] 管理端与门户独立服务和前端
  - [x] 统一响应格式、鉴权和操作日志
  - [x] OJ 公共能力与基础数据模型
  - [x] 管理端工作台、个人中心和布局切换

- **账号与安全**
  - [x] 账号密码、邮箱验证码、图形验证码和自助注册
  - [x] 忘记密码、修改密码、绑定邮箱、昵称和头像
  - [x] 会话列表、在线统计、并发上限和强制踢出
  - [x] 密码复杂度、有效期、历史密码和失败锁定
  - [x] 敏感操作密码二次认证

- **权限与运营**
  - [x] 组织树、系统用户、角色和资源管理
  - [x] 目录、菜单、按钮资源和 RBAC 数据范围
  - [x] 字典、动态配置、安全配置、存储配置和公告
  - [x] 快捷入口、文件管理和系统工作台
  - [x] 沙箱节点、相似节点和系统运营监控

- **题库与测例**
  - [x] 题目增删改查、分类、标签、难度和可见性
  - [x] Markdown / HTML 题面、样例、限制和语言选择
  - [x] 单条测例管理及同步到沙箱
  - [x] FPS / Hydro 格式解析和管理端导入入口
  - [x] FPS / Hydro 题目导入与 ZIP 批量测例导入

- **提交与评测**
  - [x] 正式提交、样例自测和管理端调试
  - [x] C / C++ / Go、多测点计时与计内存
  - [x] 门户评测列表、提交详情和工作台历史
  - [x] 管理端筛选、源码查看、测点摘要和批量重测
  - [x] 管理端调试自测与结果查看
  - [x] 提交级源码公开/私密选择，其他登录用户按权限查看
  - [x] 只读代码编辑器、定高内部滚动和工作台历史源码复盘

- **竞赛**
  - [x] ACM、OI、IOI 和作业模式
  - [x] 组题、发布、结束、自助报名、邀请和开赛前退赛
  - [x] ACM 罚时、首杀、封榜和赛后滚榜
  - [x] 竞赛查重、源码对比和相似度图表
  - [x] 竞赛公告、公开答疑和管理端回复

- **门户体验**
  - [x] 首页、题库、竞赛和评测状态
  - [x] 在线编辑、语言模板、样例自测和提交历史
  - [x] 题库正式 AC 解题状态和源码公开标识
  - [x] 用户公开主页、个人空间、热力图和刷题日历
  - [x] 账号设置与个人资料维护

- **运营监控**
  - [x] etcd 自动发现 system、portal、sandbox 和 similarity 应用节点
  - [x] 沙箱/查重节点状态、在途任务、容量和队列积压
  - [x] 应用健康、任务失败率、告警确认和延迟统计
  - [x] 节点健康、容量、任务结果和服务延迟图表

- **基础设施**
  - [x] 本地与 S3 对象存储
  - [x] 分片上传、断点查询和 SHA-256 校验
  - [x] 登录与操作审计、CSV 导出和完整性巡检
  - [x] 入口限流、请求体限制、超时、熔断和负载卸载
  - [x] `light-sandbox`、`light-similarity`、MySQL 和 Redis

## TODO / 路线图

> 以下为规划项，不代表当前版本已经实现。具体版本和上线时间将在需求、数据模型和接口设计确认后另行安排。

| 方向 | 规划项 |
|:---|:---|
| 教学与学习 | 课堂、课程、小组、题目题单 |
| 智能能力 | AI Agent、RAG 知识库 |
| 竞赛内容 | 竞赛奖状 |

### 规划清单

- [ ] **课堂**：班级、学生角色、课堂作业、题目发布和学习统计
- [ ] **课程**：课程章节、学习资料、题目关联、学习进度和完成条件
- [ ] **小组**：成员角色、小组作业、共享题单、小组竞赛和组内排行
- [ ] **AI Agent**：题目检索、题意解释、代码诊断、分层提示和知识点推荐
- [ ] **RAG 知识库**：文档上传、切分、向量化、增量更新和来源引用
- [ ] **竞赛奖状**：模板配置、获奖名单、批量签发、校验和文件导出
- [ ] **题目题单**：个人与公开题单、排序、分享、收藏和完成进度

## 安全情况

**测评边界**：`system`（管理端）+ `portal`（门户）。

- 身份认证：账密或邮箱验证码一步登录；图形验证码；密码策略/历史/过期/弱口令拒绝；失败锁定（锁定即吊销会话）；忘记密码邮箱找回；个人中心绑定邮箱
- 会话控制：绝对有效期 + 空闲超时 + 并发上限；可配 IP/UA 绑定；敏感操作需密码二次确认（`X-Reauth-Ticket`）
- 权限控制：RBAC、数据范围；三员角色种子（`sys_admin` / `sec_admin` / `audit_admin`）；用户解锁
- 审计追踪：登录/操作日志、敏感字段脱敏、CSV 导出、SM3 哈希链与完整性巡检；应用**不提供**审计删改接口
- 数据传输：敏感字段国密（SM2）密文传输；TLS 由前置网关终止（`TrustProxy` 按部署开启）
- 访问防护：公开鉴权/发码/找回限流、请求体积/超时/熔断/卸载、批量上限

部署侧：数据库统一由 `deploy/sql/acoj_init_auto_increment.sql` 初始化和重置；已有数据库升级提交源码公开能力时执行 `deploy/sql/migrate_oj_submission_source_public.sql`。备份、审计归档及等保脚本见 `scripts/`。商用密码产品证书、国密 TLS、主机加固、集中告警等由环境另行满足。

初始化脚本会删除并重建业务表，包含最终表结构、索引、三员角色、菜单权限和配置种子，仅用于新环境或明确重置环境。本地对象存储使用版本目录布局；生产文件存储优先使用 S3。

文件分片上传强制校验 SHA-256；S3 完成上传时会以服务端 `ListParts` 结果交叉验证客户端分片大小、ETag 和摘要。`TrustProxy` 仅在来源命中 `TrustedProxyCIDRs` 时解析转发头。

## 技术选型

- 后端：Go 1.27 · [go-zero](https://github.com/zeromicro/go-zero) · GORM / MySQL · Redis · BIGINT 自增主键
- 前端：Vue 3 · TypeScript · Vite · Pinia · [antdv-next](https://antdv-next.com/)（管理端 + 门户端，pnpm workspace）
- 约定：`.api` → goctl → logic（参考 [ai-context](https://github.com/zeromicro/ai-context)）

```text
.
├── common/              跨服务公共能力（含 oj / sandbox / 竞赛计分）
├── deploy/sql/          acoj_gozero 唯一初始化库表与种子数据
├── web/
│   ├── admin/           管理端（题目 / 测例 / 竞赛 / 提交 / 运营监控 / 系统管理）
│   ├── portal/          门户端（题库 / 竞赛 / 评测 / 个人中心）
└── service/
    ├── system/          运营侧（账号权限、题库测例、竞赛管理、运营监控）
    └── portal/          用户侧（注册登录、题库、竞赛、提交、内置判题 worker）
```

## 本地体验

本机需要 Go、Docker Compose 和 Node（pnpm）。开发基础设施全部由本项目的 `acoj-*` 容器提供，不复用宿主机已有容器。

```bash
git clone git@github.com:jiangbyte/acoj.git
cd acoj
git submodule update --init --recursive

# 独立基础设施：MySQL :13306、Redis :16379、NATS :14222、etcd :12379
# data/acoj/mysql 为空时首次启动会自动执行初始化 SQL
make compose-up

# 运营管理端
make init-sql          # 可选：重置本项目 acoj-mysql 并重新导入初始化数据
make run-system        # system :8888
make web-dev           # 管理端 :8081

# 用户业务侧（portal 内含 OJ 判题 worker）
make run-portal        # portal :8890
make portal-web-dev    # 门户 :8082

# 判题与查重服务已包含在 compose 中
# light-sandbox :18888，light-similarity :18892

# 可选：追加第二个 sandbox/similarity worker 验证多 worker 消费
make compose-workers-up

# 并发协议探针（NATS JetStream + etcd）
go run ./scripts/protocol_probe -kind both -tasks 12
```

- 管理端 http://127.0.0.1:8081 ，演示账号 `superadmin` / `Admin@123456`  
  菜单「OJ」→ 题目管理 / 竞赛管理 / 提交记录；「运营」→ 沙箱节点 / 相似节点 / 系统运营
- 门户端 http://127.0.0.1:8082  
  题库 `/problems`、竞赛 `/contests`、评测 `/status`；游客可读公开内容，提交与提问需登录 / 报名

### 测例与沙箱约定

- 对象存储源：`oj/testdata/{problem_id}/{case_key}.in|.out`
- 运行副本：`TestCaseRoot/p/{problem_id}/`（`*.in` + `info.json`；`*.out` 供 portal 比对，沙箱忽略）
- 判题请求传 `test_case_dir: "p/{id}"`；多测结果读共享 `OutputRoot/{output_dir}/cases.jsonl` + `*.stdout`
- 运行配置统一放在 `./compose/`，持久化数据统一放在 `./data/acoj/{mysql,redis,nats,etcd,files,cases,outputs,similarity-submissions,similarity-outputs}`
- 单机默认共享 `./data/acoj/{files,cases,outputs}`（system/portal yaml 与沙箱容器一致）；查重源码走 `./data/acoj/similarity-submissions`
- compose 基础设施均开启鉴权：MySQL root 密码、Redis 密码、NATS 用户密码、etcd root 用户；etcd 首次启动会自动完成鉴权初始化
- `make compose-down` 只停止 `acoj-*` 容器并保留 `data/acoj`；下次 `make compose-up` 可继续使用

仓库内密钥仅供本地演示。更多命令见 `make help`。

CI：推送 / PR 自动扫描与测试，见 [`.github/workflows/ci.yml`](.github/workflows/ci.yml)。

新增接口：改 `.api` → goctl 生成 → 在 logic 写业务。约定见 [`.cursorrules`](.cursorrules/)。主配置：[`service/system/api/etc/system.yaml`](service/system/api/etc/system.yaml)。

## License

[Apache License 2.0](LICENSE) · 版权声明见 [NOTICE](NOTICE)

基于 [go-zero](https://github.com/zeromicro/go-zero) · 工程约定参考 [ai-context](https://github.com/zeromicro/ai-context)
