# 跨主机与高可用部署

## 工作进程跨主机

在各 Worker 主机上使用 `make ha-workers-up`。从 `compose/acoj-sandbox.yaml` 和 `compose/acoj-similarity.yaml` 复制配置到 `ACOJ_CONFIG_DIR`，设置相同的 NATS subject、durable 名称及 etcd 前缀。为每个节点配置唯一的注册 ID。NATS URL 和 etcd endpoints 填写多节点地址。完整 HA 模式下两个 Worker 的 `Nats.StreamReplicas` 都设置为 3，现有流需要事先扩为三副本。

Sandbox 的源码、正式及样例测例、逐测例输出和 Similarity 的源码、报告文件都经 `ACOJ_WORK_S3_ENDPOINT` 对应的对象存储传输。Worker 本地目录用于临时展开文件。System 与 Portal 的业务文件存储也应通过应用配置指向可跨主机访问的 S3。多个 System 实例可从对象存储恢复查重报告，无需共享本地缓存。已有的本地报告仍依赖原结果目录。

升级已有的 push Worker 时，先停止同一队列的旧 Worker。新版拉取消费者的名字为配置项 `Nats.Durable` 加 `-pull`。第一次创建时以旧消费者的确认位置为起点，保留可能尚未完成的任务。已有拉取消费者时保留其游标。

## PostgreSQL 自动切换

在三台独立主机运行 `make ha-postgres-up`。提前在指定部署节点运行 `make ha-postgres-build`，将同一个 `ACOJ_PATRONI_IMAGE` 分发到各主机。设置每台主机独有的 `ACOJ_NODE_NAME`、可互通的私网 `ACOJ_NODE_ADDRESS`、持久卷 `ACOJ_PG_VOLUME`，以及所有节点共用的 etcd 端点、复制密码和管理密码。数据目录应由容器 postgres 用户写入。使用新卷初始化集群。现有单机库需要另行备份并恢复到新集群。

应用使用包含三台 PostgreSQL 地址且带 `target_session_attrs=read-write` 的 DSN，或使用通过 Patroni `/primary` 路由的高可用数据库代理。配置启用了严格同步复制和 `remote_apply`。上线前检查 Patroni 候选副本已进入 `/sync`，并核对 PostgreSQL 的实际同步状态。若失去同步副本，写入会等待，不应强制把异步副本升主作为正常恢复流程。

## 基础设施与应用

- 自建模式在每个故障域运行 `make ha-infra-up`。etcd 三成员使用一致的初始成员清单。NATS 使用 `nats.conf.example` 的三节点配置，各节点带私网地址和证书。为 Silo 在三台主机上各分配两个独立数据卷，所有实例使用同一份六端点清单。
- 外部模式可提供已有的等价 etcd、三副本 JetStream 和高可用 S3。应用和 Worker 使用独立的受限凭据。
- `make ha-apps-up` 启动 System 和 Portal。使用多实例入口负载均衡和高可用 Redis 端点。Compose 示例不负责 Redis、应用入口负载均衡和共享报告目录的故障转移。
- `ACOJ_CLIENT_TLS_DIR` 提供 etcd 客户端证书及密钥、CA 和 `ca-bundle.crt`。节点及服务器证书需包含相应端点的 SAN。证书和密码通过部署环境提供。

## Makefile 验证

`make test-all` 运行本机业务、存储、迁移和队列测试。`make test-business-takeover` 从门户提交，暂停持有任务的 Sandbox 容器，测量另一实例接到相同任务的时间，并等待真实 AC。

`make test-patroni` 在隔离的本机 Compose 项目中终止主库容器，验证 Patroni 自动升主、新同步写入与 32 条已确认查重任务的可见性。

`make test-host-failover` 需要隔离的跨主机环境及预置竞赛、可判题目。设置 `ACOJ_HA_PORTAL_URL`、`ACOJ_HA_SYSTEM_URL`（含 API 前缀）、对应的 `ACOJ_HA_PORTAL_TOKEN` 和 `ACOJ_HA_SYSTEM_TOKEN`、`ACOJ_HA_CONTEST_ID`、提交 JSON `ACOJ_HA_SANDBOX_FIXTURE`，以及用于隔离单台测试主机的可执行程序 `ACOJ_HA_FENCE_PROGRAM`。程序启动时计时，默认在 60 秒内验证两种业务重新受理，并核对切换前已确认的请求 ID。该测试不替代独立验证存储、负载均衡和 Redis 的故障域。
