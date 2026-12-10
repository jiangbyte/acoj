<div align="center">

# ACOJ

**轻量在线评测（Online Judge）**

题库管理 · 在线提交 · 沙箱判题 · 竞赛赛制 · 公告答疑 · 评测复盘。  
管理端运营题目、测例与竞赛；门户端面向选手刷题与参赛。

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![go-zero](https://img.shields.io/badge/go--zero-1.9.2-blue)](https://go-zero.dev/)
[![GORM](https://img.shields.io/badge/GORM-MySQL-red)](https://gorm.io/)
[![Redis](https://img.shields.io/badge/Redis-Session-DC382D?logo=redis&logoColor=white)](https://redis.io/)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](./LICENSE)

</div>

---

## 界面预览

<p align="center">
  <img src="docs/screenshots/portal-home-hero.png" alt="ACOJ 门户首页" />
</p>

### 门户端

| 题库 | 竞赛 |
|:---:|:---:|
| ![题库](docs/screenshots/portal-problems.png) | ![竞赛](docs/screenshots/portal-contests.png) |

| 评测记录 | 提交详情 |
|:---:|:---:|
| ![评测记录](docs/screenshots/portal-status.png) | ![提交详情](docs/screenshots/portal-submission-detail.png) |

### 评测闭环

| 题目管理 | 提交记录 |
|:---:|:---:|
| ![题目管理](docs/screenshots/admin-problems.png) | ![提交记录](docs/screenshots/admin-submissions.png) |

| 提交详情 | 测点摘要与源码复盘 |
|:---:|:---:|
| ![提交详情](docs/screenshots/admin-submission-detail.png) | 支持查看评测结果、耗时、内存、源码与分点状态，并可直接重测 |

### 竞赛运营

| 竞赛管理 | 竞赛配置 |
|:---:|:---:|
| ![竞赛管理](docs/screenshots/admin-contests.png) | ![竞赛配置](docs/screenshots/admin-contest-edit.png) |

| ACM 榜单 | 竞赛查重 |
|:---:|:---:|
| ![ACM 榜单](docs/screenshots/admin-contest-rank.png) | ![竞赛查重](docs/screenshots/admin-contest-similarity.png) |

管理端覆盖题目、测例、提交、竞赛组题、报名、公告答疑、榜单、滚榜与相似代码检测；门户端提供题库、竞赛、评测记录和提交详情。

## 能力概览

- **题库**：分类 / 标签 / 难度筛选；Markdown / HTML 题面；样例与测例管理；支持 FPS / Hydro 等导入
- **提交与评测**：多语言提交（C / C++ / Go）；多测点计时计内存；Pending → AC / WA / TLE / MLE / RE / CE / SE
- **评测状态**：按题目、语言、结果筛选；查看源码与测点摘要；管理端可重测
- **竞赛**：ACM / OI / IOI / 作业多赛制；公开或私有可见；公开报名 / 密码报名 / 邀请；组题、封榜、ACM 罚时
- **榜单**：常规赛制榜（ACM `+/用时` 与首杀底色；OI/IOI/作业分值格）；赛后 ACM **滚榜**（封榜快照 → 按 AC 时间线揭晓）
- **竞赛沟通**：管理员发布竞赛公告（Markdown）；已报名选手提问，管理端回复，可勾选公开答疑
- **沙箱**：对接 light-sandbox，测例落盘 `TestCaseRoot`，输出共享 `OutputRoot`
- **账号**：门户 `biz_user` 自助注册；管理端 RBAC、组织、会话与审计
- **运维**：字典 / 动态配置 / 通知公告；登录与操作日志；公开接口限流
- 账号与登录：账密/邮箱验证码、忘记密码、验证码、失败锁定、密码策略、空闲超时、并发会话上限、会话踢出；传输国密密文，存储 bcrypt；Redis 不透明 Token
- 组织与权限：资源树（目录 / 菜单 / 按钮）、RBAC、数据范围
- 系统管理：组织、用户、角色、资源、字典、动态配置、通知公告
- 门户端：公开站点 + 自助注册 + 个人中心；独立 `biz_user` 体系
- 通知公告：管理端 CRUD；登录用户可读已发布列表与详情
- 审计：登录日志、操作日志、中文摘要、敏感字段脱敏、CSV 导出
- 运行时防护：公开接口限流（含门户注册）；请求体积 / 超时 / 熔断 / 卸载；批量上限
- 管理端：登录、工作台、个人中心；侧边 / 顶部布局；菜单与按钮权限跟资源树走
- 扩展：`system` 管理底座 + `portal` 用户门户；公共能力在 `common/`；前端工具在各 app 的 `src/lib`

## 安全与等保（应用侧 · 三级基线）

**测评边界**：`system`（管理端）+ `portal`（门户）。

- 身份鉴别：账密或邮箱验证码一步登录；图形验证码；密码策略/历史/过期/弱口令拒绝；失败锁定（锁定即吊销会话）；忘记密码邮箱找回；个人中心绑定邮箱
- 会话控制：绝对有效期 + 空闲超时 + 并发上限；可配 IP/UA 绑定；敏感操作需密码二次确认（`X-Reauth-Ticket`）
- 访问控制：RBAC、数据范围；三员角色种子（`sys_admin` / `sec_admin` / `audit_admin`）；用户解锁
- 安全审计：登录/操作日志、敏感字段脱敏、CSV 导出、SM3 哈希链与完整性巡检；应用**不提供**审计删改接口
- 通信保密：敏感字段国密（SM2）密文传输；TLS 由前置网关终止（`TrustProxy` 按部署开启）
- 入侵防范：公开鉴权/发码/找回限流、请求体积/超时/熔断/卸载、批量上限

部署侧：数据库统一由 `deploy/sql/acoj_init_auto_increment.sql` 初始化和重置；备份、审计归档及等保脚本见 `scripts/`。商用密码产品证书、国密 TLS、主机加固、集中告警等由环境另行满足。

初始化脚本会删除并重建业务表，包含最终表结构、索引、三员角色、菜单权限和配置种子，仅用于新环境或明确重置环境。本地对象存储使用版本目录布局；生产文件存储优先使用 S3。

文件分片上传强制校验 SHA-256；S3 完成上传时会以服务端 `ListParts` 结果交叉验证客户端分片大小、ETag 和摘要。`TrustProxy` 仅在来源命中 `TrustedProxyCIDRs` 时解析转发头。

应用侧基线，不构成测评结论。

## 技术选型

- 后端：Go 1.27 · [go-zero](https://github.com/zeromicro/go-zero) · GORM / MySQL · Redis · BIGINT 自增主键
- 前端：Vue 3 · TypeScript · Vite · Pinia · [antdv-next](https://antdv-next.com/)（管理端 + 门户端，pnpm workspace）
- 约定：`.api` → goctl → logic（参考 [ai-context](https://github.com/zeromicro/ai-context)）

```text
.
├── common/              跨服务公共能力（含 oj / sandbox / 竞赛计分）
├── deploy/sql/          acoj_gozero 唯一初始化库表与种子数据
├── web/
│   ├── admin/           管理端（题目 / 测例 / 竞赛 / 提交 / 系统管理）
│   ├── portal/          门户端（题库 / 竞赛 / 评测 / 个人中心）
└── service/
    ├── system/          运营侧（账号权限、题库测例、竞赛管理）
    └── portal/          用户侧（注册登录、题库、竞赛、提交、内置判题 worker）
```

## 本地体验

本机需要 Go、MySQL、Redis，以及 Node（pnpm）。演示库名 `acoj_gozero`。

```bash
git clone git@github.com:jiangbyte/acoj.git
cd acoj
git submodule update --init --recursive

# 运营管理端
make init-sql          # 导入库表与种子数据（默认 docker 容器名 mysql）
make run-system        # system :8888
make web-dev           # 管理端 :8081

# 用户业务侧（portal 内含 OJ 判题 worker）
make run-portal        # portal :8890
make portal-web-dev    # 门户 :8082

# 判题沙箱
make sandbox-image
make run-sandbox       # :18888，挂载 ./data/acoj/cases|outputs
```

- 管理端 http://127.0.0.1:8081 ，演示账号 `superadmin` / `Admin@123456`  
  菜单「OJ」→ 题目管理 / 竞赛管理 / 提交记录
- 门户端 http://127.0.0.1:8082  
  题库 `/problems`、竞赛 `/contests`、评测 `/status`；游客可读公开内容，提交与提问需登录 / 报名

若库已存在，竞赛相关表可单独补丁：

```bash
# 示例（密码以本机为准）
docker exec -i mysql mysql -uroot -p'infra123!' --default-character-set=utf8mb4 acoj_gozero \
  < deploy/sql/patch_oj_contest_announce_qa.sql
```

### 测例与沙箱约定

- 对象存储源：`oj/testdata/{problem_id}/{case_key}.in|.out`
- 运行副本：`TestCaseRoot/p/{problem_id}/`（`*.in` + `info.json`；`*.out` 供 portal 比对，沙箱忽略）
- 判题请求传 `test_case_dir: "p/{id}"`；多测结果读共享 `OutputRoot/{output_dir}/cases.jsonl` + `*.stdout`
- 单机默认共享 `./data/acoj/cases` 与 `./data/acoj/outputs`（system/portal yaml 与 `make run-sandbox` 一致）

仓库内密钥仅供本地演示。更多命令见 `make help`。

CI：推送 / PR 自动扫描与测试，见 [`.github/workflows/ci.yml`](.github/workflows/ci.yml)。

新增接口：改 `.api` → goctl 生成 → 在 logic 写业务。约定见 [`.cursorrules`](.cursorrules/)。主配置：[`service/system/api/etc/system.yaml`](service/system/api/etc/system.yaml)。

## 由来

作为公司开发组的一员，我日常需要独立承担面向项目的开发工作，很多时候是从零开始把一个项目往前推。基于开源项目做二次开发，虽然能复用成熟能力、缩短起步周期，但也常遇到不少不可定制的问题：开源项目自身的架构约束较强，扩展点未必覆盖业务需求，代码组织方式与团队约定不一定一致，后续升级和维护也容易产生额外成本。与此同时，我对系统入口有明确要求：admin 与 portal 必须分离，禁止由单体应用承担全部入口，因此我设计并实现了本框架，把后台管理与前台门户的职责拆开，避免入口混杂带来的耦合和维护困难。在开发方式上，AI 工具确实能提升效率，尤其在模板生成、重复代码和基础排查上很有帮助，但我仍坚持 **AI + 人工** 的结合方式，不依赖 AI 完全替代人工判断，关键设计和最终质量仍由人来把关。

light-gozero 是 light 系列的一部分。light 系列积累了不少基础模板项目，主要是因为我比较懒，想把常用的项目骨架和基础能力沉淀下来，方便自己后续复用，减少重复搭建。light 取“明亮”之意，寓意前程似锦、前途光明。问题肯定有（笑，一天天在写 bug），但整体方向是希望这套模板能让自己做项目时更轻快一些。

框架选型上，我对比了 gin、kratos 等方案，最终选择 go-zero。gin 在大项目中代码组织比较麻烦，缺乏比较统一的组织方式，项目一大就容易显得混乱，维护成本也会上升；kratos 整体复杂度偏高，不符合我对轻量与可维护性的要求；go-zero 则更符合我对项目组织与可维护性的要求，在工程结构、基础能力和日常开发效率之间比较平衡。需要说明的是，我并不是某个技术栈的狂热拥趸，只是认为 go-zero 在当前场景下更合适。我之前是一名 Java 开发者，后来工作中 Java、Go、Python、C# 都用过，选型更多基于实际项目需求，而非个人偏好。

后续计划加入信创支持，我业余做小外包时常遇到这类需求（笑），但这目前不是主线，会先把当前框架的基础能力和模板打磨好，再逐步推进。

如果觉得这个项目还不错，欢迎 Star；有问题也欢迎 Fork 后提交 PR，一起完善项目。

## License

[Apache License 2.0](LICENSE) · 版权声明见 [NOTICE](NOTICE)

基于 [go-zero](https://github.com/zeromicro/go-zero) · 工程约定参考 [ai-context](https://github.com/zeromicro/ai-context)
