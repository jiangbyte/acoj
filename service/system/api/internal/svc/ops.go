package svc

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	sandboxpb "github.com/jiangbyte/acoj/common/biz/sandbox/pb"
	similaritypb "github.com/jiangbyte/acoj/common/biz/similarity/pb"
	"github.com/jiangbyte/acoj/common/registry"
	"github.com/jiangbyte/acoj/service/system/api/internal/config"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
	"github.com/nats-io/nats.go"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"google.golang.org/protobuf/proto"
)

// Redis 键约定（读取侧见 ops_store.go，两侧保持一致）。
const (
	opsNodesKeyPrefix    = "ops:nodes:"       // + cluster -> JSON 数组（[]types.OpsNode）
	opsOverviewKeyPrefix = "ops:overview:"    // + cluster -> hash{online,total,in_flight,max_concurrent}
	opsQueueKey          = "ops:queue"        // hash{sandbox_pending,similarity_pending,sampled_at_ms}
	opsHealthKey         = "ops:health"       // hash{service -> JSON types.OpsHealthItem}
	opsMetricKeyPrefix   = "ops:metric:"      // + cluster -> hash{done,failed,window_start_ms}
	opsAlertZSetKey      = "ops:alert"        // zset{member=id score=unixms}
	opsAlertHashPrefix   = "ops:alert:"       // + id -> hash
	opsAlertStatePrefix  = "ops:alert:state:" // + rule -> "1"
)

const (
	opsTTLSeconds     = 30
	opsMetricWindowMs = 5 * 60 * 1000
	opsAlertMax       = 100
	opsAlertStateTTL  = 3600
	opsAlertHashTTL   = 24 * 3600
)

// 应用节点固定 etcd 前缀（与部署编排一致）。
const (
	systemNodesPrefix = "/acoj/system/nodes"
	portalNodesPrefix = "/acoj/portal/nodes"
)

// opsCluster 一类需要采样的应用节点。
type opsCluster struct {
	name         string
	etcdPrefix   string
	submitStream string // 为空则不采样 NATS 队列
	durable      string
}

// opsMonitor 运营监控采集器：周期采样应用节点 / NATS 队列 / 应用健康并写入 Redis（不落 PostgreSQL）。
type opsMonitor struct {
	cfg config.Config
	rdb *redis.Redis
	nc  *nats.Conn
	js  nats.JetStreamContext

	clusters []opsCluster
	cancel   context.CancelFunc
}

// newOpsMonitor 构造采集器；NATS 未配置时 nc 为空，队列/失败率相关能力自动跳过。
func newOpsMonitor(c config.Config, rdb *redis.Redis) *opsMonitor {
	m := &opsMonitor{
		cfg: c,
		rdb: rdb,
		clusters: []opsCluster{
			{name: "sandbox", etcdPrefix: firstNonEmpty(c.Ops.SandboxNodesPrefix, "/acoj-sandbox/nodes"),
				submitStream: firstNonEmpty(c.Ops.SandboxSubmitStream, "SANDBOX_TASKS_SUBMIT"),
				durable:      firstNonEmpty(c.Ops.SandboxDurable, "acoj-sandbox-workers-pull")},
			{name: "similarity", etcdPrefix: firstNonEmpty(c.Ops.SimilarityNodesPrefix, "/acoj-similarity/nodes"),
				submitStream: firstNonEmpty(c.Ops.SimilaritySubmitStream, "SIMILARITY_TASKS_SUBMIT"),
				durable:      firstNonEmpty(c.Ops.SimilarityDurable, "acoj-similarity-workers-pull")},
			{name: "system", etcdPrefix: systemNodesPrefix},
			{name: "portal", etcdPrefix: portalNodesPrefix},
		},
	}
	if strings.TrimSpace(c.Oj.Similarity.NatsUrl) != "" {
		nc, err := connectOpsNats(c)
		if err != nil {
			logx.Errorf("ops monitor NATS 连接失败: %v", err)
		} else {
			m.nc = nc
			m.js, _ = nc.JetStream()
		}
	}
	return m
}

// Run 启动后台采样循环（etcd 未配置则直接返回，不启动）。
func (m *opsMonitor) Run() {
	if m == nil || len(m.cfg.Etcd.Endpoints) == 0 {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel

	interval := time.Duration(m.cfg.Ops.IntervalMs) * time.Millisecond
	if interval <= 0 {
		interval = 5 * time.Second
	}

	// 1. 订阅结果 subject 滚动统计失败率
	m.subscribeResults()

	// 2. 周期采样
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		m.tick(ctx)
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				m.tick(ctx)
			}
		}
	}()
}

// close 停止采集并释放 NATS 连接。
func (m *opsMonitor) close() {
	if m == nil {
		return
	}
	if m.cancel != nil {
		m.cancel()
	}
	if m.nc != nil {
		_ = m.nc.Drain()
	}
}

// subscribeResults core NATS 订阅两个结果 subject，按 state 计 done/failed。
func (m *opsMonitor) subscribeResults() {
	if m.nc == nil {
		return
	}
	sandboxSubj := firstNonEmpty(m.cfg.Ops.SandboxResultSubject, "sandbox.tasks.result")
	simSubj := firstNonEmpty(m.cfg.Ops.SimilarityResultSubject, "similarity.tasks.result")
	if sandboxSubj != "" {
		if _, err := m.nc.Subscribe(sandboxSubj, m.onSandboxResult); err != nil {
			logx.Errorf("ops 订阅沙箱结果失败: %v", err)
		}
	}
	if simSubj != "" {
		if _, err := m.nc.Subscribe(simSubj, m.onSimilarityResult); err != nil {
			logx.Errorf("ops 订阅相似结果失败: %v", err)
		}
	}
}

func (m *opsMonitor) onSandboxResult(msg *nats.Msg) {
	var r sandboxpb.TaskResult
	if proto.Unmarshal(msg.Data, &r) != nil {
		return
	}
	m.recordResult("sandbox", r.GetState())
}

func (m *opsMonitor) onSimilarityResult(msg *nats.Msg) {
	var r similaritypb.TaskResult
	if proto.Unmarshal(msg.Data, &r) != nil {
		return
	}
	m.recordResult("similarity", r.GetState())
}

// recordResult 滚动累计一次 done/failed。
func (m *opsMonitor) recordResult(cluster, state string) {
	key := opsMetricKeyPrefix + cluster
	_, _ = m.rdb.Hsetnx(key, "window_start_ms", strconv.FormatInt(time.Now().UnixMilli(), 10))
	field := "done"
	if state == "failed" {
		field = "failed"
	}
	_, _ = m.rdb.Hincrby(key, field, 1)
}

// tick 一次采样：应用节点 + 应用健康 + 队列 + 告警。
func (m *opsMonitor) tick(ctx context.Context) {
	now := time.Now()

	// 1. 采样四类应用节点，写节点快照与概览
	health := make(map[string]types.OpsHealthItem, 8)
	for _, cl := range m.clusters {
		nodes, lat, err := m.discover(ctx, cl.etcdPrefix)
		online, total, inFlight, maxConc := summarizeNodes(nodes)
		_ = m.writeJSON(opsNodesKeyPrefix+cl.name, nodes, opsTTLSeconds)
		_ = m.writeHash(opsOverviewKeyPrefix+cl.name, map[string]string{
			"online":         strconv.Itoa(online),
			"total":          strconv.Itoa(total),
			"in_flight":      strconv.FormatInt(inFlight, 10),
			"max_concurrent": strconv.Itoa(maxConc),
		}, opsTTLSeconds)

		status := "ok"
		if err != nil || online == 0 {
			status = "down"
		}
		errRate := "0"
		if status == "down" {
			errRate = "1"
		}
		capacity := "-"
		if maxConc > 0 {
			capacity = strconv.Itoa(maxConc)
		}
		health[cl.name] = types.OpsHealthItem{
			Name: cl.name, Kind: "app", Status: status,
			LatencyMs: strconv.FormatInt(lat, 10), ErrorRate: errRate, Capacity: capacity,
		}
	}

	// 2. 用 NATS 结果计数覆盖 sandbox/similarity 的错误率
	for _, cl := range []string{"sandbox", "similarity"} {
		m.resetMetricWindowIfNeeded(cl, now)
		if md := m.readMetric(cl); md != nil {
			h := health[cl]
			h.ErrorRate = md.rate
			health[cl] = h
		}
	}

	// 3. 采样 NATS 队列深度
	queue := map[string]string{}
	for _, cl := range m.clusters {
		if cl.submitStream == "" {
			continue
		}
		p, err := m.sampleQueue(cl.submitStream, cl.durable)
		if err != nil {
			p = 0
		}
		queue[cl.name+"_pending"] = strconv.Itoa(p)
	}
	queue["sampled_at_ms"] = strconv.FormatInt(now.UnixMilli(), 10)
	_ = m.writeHash(opsQueueKey, queue, opsTTLSeconds)

	// 4. 写应用健康快照并评估告警
	_ = m.writeHealth(health)
	m.evaluateAlerts(now, health, queue)
}

// discover 采样一个 etcd 前缀的节点并转为 API 结构；返回节点列表与 etcd 往返延迟。
func (m *opsMonitor) discover(ctx context.Context, prefix string) ([]types.OpsNode, int64, error) {
	start := time.Now()
	nodes, err := registry.Discover(ctx, m.cfg.Etcd.Endpoints, prefix, m.cfg.Etcd.Username, m.cfg.Etcd.Password)
	lat := time.Since(start).Milliseconds()
	if err != nil {
		return nil, lat, err
	}
	out := make([]types.OpsNode, 0, len(nodes))
	nowStr := time.Now().UTC().Format(time.RFC3339)
	for _, n := range nodes {
		caps := n.Capabilities
		if caps == nil {
			caps = []string{}
		}
		out = append(out, types.OpsNode{
			NodeId:        n.NodeID,
			HttpAddr:      n.HTTPAddr,
			GrpcAddr:      n.GRPCAddr,
			Capabilities:  caps,
			InFlight:      strconv.FormatInt(n.InFlight, 10),
			MaxConcurrent: strconv.Itoa(n.MaxConcurrent),
			Healthy:       boolToStr(n.Healthy),
			StartedAt:     n.StartedAt,
			LastSeenAt:    nowStr,
		})
	}
	return out, lat, nil
}

// sampleQueue 读 JetStream durable 消费者的 pending 数作为队列深度。
func (m *opsMonitor) sampleQueue(stream, durable string) (int, error) {
	if m.js == nil || stream == "" || durable == "" {
		return 0, nil
	}
	info, err := m.js.ConsumerInfo(stream, durable)
	if err != nil {
		return 0, err
	}
	return int(info.NumPending), nil
}

// evaluateAlerts 按规则评估并边沿触发告警事件（仅 Redis 落库展示）。
func (m *opsMonitor) evaluateAlerts(now time.Time, health map[string]types.OpsHealthItem, queue map[string]string) {
	// 1. 应用节点离线
	for _, cl := range m.clusters {
		rule := "node_offline:" + cl.name
		if health[cl.name].Status == "down" {
			m.fireAlert(now, "critical", cl.name, rule, cl.name+" 无健康节点")
		} else {
			m.clearAlert(rule)
		}
	}

	// 2. 队列积压
	th := m.cfg.Ops.AlertQueueThreshold
	if th <= 0 {
		th = 100
	}
	for _, cl := range []string{"sandbox", "similarity"} {
		p, _ := strconv.Atoi(queue[cl+"_pending"])
		rule := "queue_backlog:" + cl
		if p > th {
			m.fireAlert(now, "warn", cl, rule, fmt.Sprintf("%s 队列积压 %d", cl, p))
		} else {
			m.clearAlert(rule)
		}
	}

	// 3. 失败率超限
	thr, _ := strconv.ParseFloat(m.cfg.Ops.AlertErrorRateThreshold, 64)
	if thr <= 0 {
		thr = 0.5
	}
	for _, cl := range []string{"sandbox", "similarity"} {
		rate, _ := strconv.ParseFloat(health[cl].ErrorRate, 64)
		rule := "error_rate:" + cl
		if rate >= thr {
			m.fireAlert(now, "warn", cl, rule, fmt.Sprintf("%s 失败率 %.2f 超阈值", cl, rate))
		} else {
			m.clearAlert(rule)
		}
	}
}

// fireAlert 边沿触发一次告警：同规则告警中不重复，条件解除后再次触发。
func (m *opsMonitor) fireAlert(now time.Time, level, service, rule, message string) {
	stateKey := opsAlertStatePrefix + rule
	ok, err := m.rdb.SetnxEx(stateKey, "1", opsAlertStateTTL)
	if err != nil || !ok {
		return
	}
	id := rule + "_" + strconv.FormatInt(now.UnixMilli(), 10)
	_, _ = m.rdb.Zadd(opsAlertZSetKey, now.UnixMilli(), id)
	_ = m.rdb.Hmset(opsAlertHashPrefix+id, map[string]string{
		"id": id, "time": now.UTC().Format(time.RFC3339),
		"level": level, "service": service, "rule": rule, "message": message, "acked": "0",
	})
	_ = m.rdb.Expire(opsAlertHashPrefix+id, opsAlertHashTTL)
	// 截断至最近 opsAlertMax 条，避免 ZSET 无界增长
	_, _ = m.rdb.Zremrangebyrank(opsAlertZSetKey, 0, -(opsAlertMax + 1))
}

func (m *opsMonitor) clearAlert(rule string) {
	_, _ = m.rdb.Del(opsAlertStatePrefix + rule)
}

// resetMetricWindowIfNeeded 滚动失败率窗口，超窗清零。
func (m *opsMonitor) resetMetricWindowIfNeeded(cluster string, now time.Time) {
	key := opsMetricKeyPrefix + cluster
	kv, _ := m.rdb.Hgetall(key)
	ws, _ := strconv.ParseInt(kv["window_start_ms"], 10, 64)
	if ws == 0 || now.UnixMilli()-ws > opsMetricWindowMs {
		_ = m.rdb.Hmset(key, map[string]string{
			"done": "0", "failed": "0", "window_start_ms": strconv.FormatInt(now.UnixMilli(), 10),
		})
	}
}

// readMetric 读取某类节点的 done/failed 与失败率。
func (m *opsMonitor) readMetric(cluster string) *opsMetric {
	kv, _ := m.rdb.Hgetall(opsMetricKeyPrefix + cluster)
	done, _ := strconv.ParseInt(kv["done"], 10, 64)
	failed, _ := strconv.ParseInt(kv["failed"], 10, 64)
	total := done + failed
	rate := "0"
	if total > 0 {
		rate = strconv.FormatFloat(float64(failed)/float64(total), 'f', 4, 64)
	}
	return &opsMetric{done: done, failed: failed, rate: rate}
}

// writeJSON 写一个带 TTL 的 JSON 值。
func (m *opsMonitor) writeJSON(key string, v any, ttl int) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return m.rdb.Setex(key, string(raw), ttl)
}

// writeHash 写一个带 TTL 的 hash。
func (m *opsMonitor) writeHash(key string, kv map[string]string, ttl int) error {
	if err := m.rdb.Hmset(key, kv); err != nil {
		return err
	}
	return m.rdb.Expire(key, ttl)
}

// writeHealth 把服务健康快照写入 Redis。
func (m *opsMonitor) writeHealth(health map[string]types.OpsHealthItem) error {
	// 清理旧版本遗留的依赖健康字段，快照只保留应用服务。
	_, _ = m.rdb.Hdel(opsHealthKey, "postgres", "redis", "etcd", "nats")
	kv := make(map[string]string, len(health))
	for k, v := range health {
		raw, _ := json.Marshal(v)
		kv[k] = string(raw)
	}
	return m.writeHash(opsHealthKey, kv, opsTTLSeconds)
}

type opsMetric struct {
	done   int64
	failed int64
	rate   string
}

func connectOpsNats(c config.Config) (*nats.Conn, error) {
	var opts []nats.Option
	if strings.TrimSpace(c.Oj.Similarity.CredentialsFile) != "" {
		opts = append(opts, nats.UserCredentials(c.Oj.Similarity.CredentialsFile))
	} else if strings.TrimSpace(c.Oj.Similarity.Username) != "" {
		opts = append(opts, nats.UserInfo(c.Oj.Similarity.Username, c.Oj.Similarity.Password))
	}
	return nats.Connect(c.Oj.Similarity.NatsUrl, opts...)
}

func summarizeNodes(nodes []types.OpsNode) (online, total int, inFlight int64, maxConc int) {
	total = len(nodes)
	for _, n := range nodes {
		if n.Healthy == "1" {
			online++
		}
		if v, err := strconv.ParseInt(n.InFlight, 10, 64); err == nil {
			inFlight += v
		}
		if v, err := strconv.Atoi(n.MaxConcurrent); err == nil {
			maxConc += v
		}
	}
	return
}

func boolToStr(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}
