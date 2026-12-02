<div align="center">

# ACOJ

**基于 [light-gozero](https://github.com/jiangbyte/light-gozero) 的 go-zero 框架基线**

当前仓库 `main` 先落地认证、RBAC、配置、文件与管理端/门户端能力；OJ 业务后续再扩展。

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

## 开箱能力

- 账号与登录：账密/邮箱验证码、忘记密码、验证码、失败锁定、密码策略、空闲超时、并发会话上限、会话踢出；传输国密密文，存储 bcrypt；Redis 不透明 Token
- 组织与权限：资源树（目录 / 菜单 / 按钮）、RBAC、数据范围
- 系统管理：组织、用户、角色、资源、字典、动态配置、通知公告
- 门户端：公开站点 + 自助注册 + 个人中心；独立 `biz_user` 体系
- 通知公告：管理端 CRUD；登录用户可读已发布列表与详情
- 审计：登录日志、操作日志、中文摘要、敏感字段脱敏、CSV 导出
- 运行时防护：公开接口限流（含门户注册）；请求体积 / 超时 / 熔断 / 卸载；批量上限
- 管理端：登录、工作台、个人中心；侧边 / 顶部布局；菜单与按钮权限跟资源树走
- 扩展：`system` 底座 + `portal` 门户 + `demoservice` 示例；公共能力在 `common/`；前端共享工具在 `web/shared`

## 技术选型

- 后端：Go 1.27 · [go-zero](https://github.com/zeromicro/go-zero) · GORM / MySQL · Redis · BIGINT 自增主键
- 前端：Vue 3 · TypeScript · Vite · Pinia · [antdv-next](https://antdv-next.com/)（管理端 + 门户端，pnpm workspace）
- 约定：[zeromicro/ai-context](https://github.com/zeromicro/ai-context)（`.api` → goctl → logic）

```text
.
├── common/              跨服务公共能力
├── deploy/sql/          初始化库表（含种子账号）
├── web/
│   ├── admin/           管理端
│   ├── portal/          门户端（公开站点 + 个人中心）
│   └── shared/          前端共享工具（http、auth-token、sm2 等）
└── service/
    ├── system/          账号、权限、字典、配置、审计
    ├── portal/          门户后端（注册、登录、资料、改密）
    └── demoservice/     扩服务时的最小样例
```

上游框架同步：`git fetch upstream && git merge upstream/main`（remote `upstream` → light-gozero）。

## 本地体验

本机需要 Go、MySQL、Redis，以及 Node（pnpm）。演示库名 `acoj`。

```bash
git clone git@github.com:jiangbyte/acoj.git
cd acoj
git submodule update --init --recursive

# 管理端
make init-sql          # 导入库表与种子数据（默认 docker 容器名 mysql）
make run-system        # 后端  :8888
make web-dev           # 管理端 :8081

# 门户端（另开终端）
make run-portal        # 门户后端 :8890
make portal-web-dev    # 门户前端 :8082
```

- 管理端 http://127.0.0.1:8081 ，演示账号 `superadmin` / `Admin@123456`
- 门户端 http://127.0.0.1:8082 ，游客可访问公开页，注册后进入个人中心

仓库内密钥仅供本地演示。更多命令见 `make help`。

CI：推送 / PR 自动扫描与测试，见 [`.github/workflows/ci.yml`](.github/workflows/ci.yml)。

新增接口：改 `.api` → goctl 生成 → 在 logic 写业务。约定见 [`.cursorrules`](.cursorrules/)。主配置：[`service/system/api/etc/system.yaml`](service/system/api/etc/system.yaml)。

## License

[Apache License 2.0](LICENSE) · 版权声明见 [NOTICE](NOTICE)

基于 [go-zero](https://github.com/zeromicro/go-zero) · 工程约定参考 [ai-context](https://github.com/zeromicro/ai-context) · 脚手架上游 [light-gozero](https://github.com/jiangbyte/light-gozero)
