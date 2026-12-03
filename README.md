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

<div align="center">

**登录页**

![登录页](docs/screenshots/login.png)

</div>

| 首页 | 用户管理 |
|:---:|:---:|
| ![首页](docs/screenshots/home.png) | ![用户管理](docs/screenshots/user.png) |

| 角色管理 | 操作日志 |
|:---:|:---:|
| ![角色管理](docs/screenshots/role.png) | ![操作日志](docs/screenshots/oper-log.png) |

**门户端**

| 门户首页 | 个人中心 |
|:---:|:---:|
| ![门户首页](docs/screenshots/portal-home.png) | ![个人中心](docs/screenshots/portal-profile.png) |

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

## 技术选型

- 后端：Go 1.27 · [go-zero](https://github.com/zeromicro/go-zero) · GORM / MySQL · Redis · BIGINT 自增主键
- 前端：Vue 3 · TypeScript · Vite · Pinia · [antdv-next](https://antdv-next.com/)（管理端 + 门户端，pnpm workspace）
- 约定：`.api` → goctl → logic（参考 [ai-context](https://github.com/zeromicro/ai-context)）

```text
.
├── common/              跨服务公共能力（含 oj / sandbox / 竞赛计分）
├── deploy/sql/          初始化库表、OJ/竞赛补丁、演示数据
├── web/
│   ├── admin/           管理端（题目 / 测例 / 竞赛 / 提交 / 系统管理）
│   ├── portal/          门户端（题库 / 竞赛 / 评测 / 个人中心）
│   └── shared/          共享组件（CodeEditor、Markdown、语言选项等）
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

## License

[Apache License 2.0](LICENSE) · 版权声明见 [NOTICE](NOTICE)

基于 [go-zero](https://github.com/zeromicro/go-zero) · 工程约定参考 [ai-context](https://github.com/zeromicro/ai-context)
