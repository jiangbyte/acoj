# 队列验证

在 acoj-main 运行 `make test-all`。已有库在 System 或 Portal 启动时通过 GORM AutoMigrate 补齐缺失列和索引。升级前先让旧版 System 处理完在途查重批次，并停止旧版 Portal 领取任务。旧版查重批次缺少新版调度器重投所需的快照。

| 验证项 | 本机结果 |
| --- | --- |
| 单实例 Compose | 6/6 任务通过 |
| 同机多 Worker Compose | 6/6 任务通过 |
| Worker 断连后开始重试 | Sandbox 7.990 秒，Similarity 7.991 秒 |
| PostgreSQL 同步副本与三副本 JetStream 切换 | 测试显式提升副本，两轮分别用 5.223 秒和 3.628 秒恢复发布、入库和领取，查重与 Sandbox 各 32/32 条已确认记录恢复 |
| Silo | 75,497,481 字节分片上传及下载通过 SHA-256 校验，截断上传后无遗留分片 |
| 跨主机和完整高可用 | 尚缺独立故障域，整机自动接管与端到端 RPO 待验证 |

Compose 开发栈使用 `make compose-dev-deploy` 和 `make compose-dev-web` 更新本地代码。查重源码快照与结果经本机 Silo 传输，`make test-business` 从门户提交与管理端查重 API 验证。跨主机部署时，所有实例需要访问相同对象存储。Sandbox 测例与输出也由同一 Silo 传输。

`make test-business` 通过 8081 和 8082 的 Compose 网关运行。门户测试要求真实判题得到 AC，并验证重复请求返回原提交。管理端查重测试为比赛准备两条 AC 样本，经 HTTP 受理，验证相同请求 ID、批次完成和 Silo 结果对象。Sandbox 死信保留原提交时间和 SE 判定，管理员可在现有重判入口重新排队。

开发栈通过 `ACOJ_WORK_S3_SECRET` 设置 Silo 密码。默认值仅用于本机开发。Silo 工作对象会保留在 Compose 数据卷供回放使用，当前没有自动回收策略。

## 启动迁移和自动接管

System 和 Portal 在监听 HTTP 前通过 GORM AutoMigrate 创建或补齐库表。PostgreSQL 事务级 advisory lock 串行化多实例启动。`make test-migrate` 覆盖空库、缺列旧表、并发启动、重复迁移和表注释。

`make test-business-takeover` 实际暂停处理门户提交的 Sandbox Worker，观察同一任务号在存活 Worker 开始执行。通过 Silo 获取输入和输出后，最终业务结果为 AC。切换后的查重报告也通过了无本地缓存时从 Silo 恢复的 HTTP 用例。

`make test-patroni` 在本机三 PostgreSQL 实例和一个隔离 etcd 上执行自动切换。两轮分别用 23.691 秒和 22.948 秒恢复同步写入，切换前确认的 32 条查重请求全部可读。跨主机配置和整机故障入口见 `deploy/ha/README.md`。整机演练暂缓。
