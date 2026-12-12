package svc

import (
	"encoding/json"
	"strconv"

	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

// Nodes 读取某类节点的最近快照；无数据返回空列表。
func (m *opsMonitor) Nodes(cluster string) ([]types.OpsNode, error) {
	raw, err := m.rdb.Get(opsNodesKeyPrefix + cluster)
	if err != nil || raw == "" {
		return []types.OpsNode{}, nil
	}
	var nodes []types.OpsNode
	if err := json.Unmarshal([]byte(raw), &nodes); err != nil {
		return []types.OpsNode{}, nil
	}
	return nodes, nil
}

// Overview 读取某类节点的概览（在线数/总数/总在途/总并发）。
func (m *opsMonitor) Overview(cluster string) (online, total, inFlight, maxConc string) {
	kv, _ := m.rdb.Hgetall(opsOverviewKeyPrefix + cluster)
	return orZero(kv["online"]), orZero(kv["total"]), orZero(kv["in_flight"]), orZero(kv["max_concurrent"])
}

// QueueSnapshot 读取两个提交流的队列积压快照。
func (m *opsMonitor) QueueSnapshot() (sandboxPending, similarityPending, sampledAt string) {
	kv, _ := m.rdb.Hgetall(opsQueueKey)
	return orZero(kv["sandbox_pending"]), orZero(kv["similarity_pending"]), kv["sampled_at_ms"]
}

// Metric 读取某类节点的 done/failed 与失败率。
func (m *opsMonitor) Metric(cluster string) (done, failed, rate, windowStart string) {
	kv, _ := m.rdb.Hgetall(opsMetricKeyPrefix + cluster)
	d, _ := strconv.ParseInt(kv["done"], 10, 64)
	f, _ := strconv.ParseInt(kv["failed"], 10, 64)
	total := d + f
	r := "0"
	if total > 0 {
		r = strconv.FormatFloat(float64(f)/float64(total), 'f', 4, 64)
	}
	return orZero(kv["done"]), orZero(kv["failed"]), r, kv["window_start_ms"]
}

// Health 读取跨服务健康快照，按固定顺序返回。
func (m *opsMonitor) Health() []types.OpsHealthItem {
	kv, _ := m.rdb.Hgetall(opsHealthKey)
	order := []string{"system", "portal", "sandbox", "similarity"}
	out := make([]types.OpsHealthItem, 0, len(order))
	for _, name := range order {
		raw, ok := kv[name]
		if !ok {
			continue
		}
		var it types.OpsHealthItem
		if json.Unmarshal([]byte(raw), &it) != nil {
			continue
		}
		out = append(out, it)
	}
	return out
}

// AlertPage 读取告警事件分页（按时间倒序）。
func (m *opsMonitor) AlertPage(page, pageSize int) ([]types.OpsAlertItem, int, error) {
	total, err := m.rdb.Zcard(opsAlertZSetKey)
	if err != nil || total <= 0 {
		return []types.OpsAlertItem{}, 0, nil
	}
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	start := int64((page - 1) * pageSize)
	if start >= int64(total) {
		return []types.OpsAlertItem{}, total, nil
	}
	stop := int64(page*pageSize - 1)
	ids, err := m.rdb.Zrevrange(opsAlertZSetKey, start, stop)
	if err != nil {
		return nil, 0, nil
	}
	items := make([]types.OpsAlertItem, 0, len(ids))
	for _, id := range ids {
		kv, _ := m.rdb.Hgetall(opsAlertHashPrefix + id)
		if len(kv) == 0 {
			continue
		}
		items = append(items, types.OpsAlertItem{
			Id:      kv["id"],
			Time:    kv["time"],
			Level:   kv["level"],
			Service: kv["service"],
			Rule:    kv["rule"],
			Message: kv["message"],
			Acked:   orZero(kv["acked"]),
		})
	}
	return items, total, nil
}

// AckAlert 标记告警事件已确认。
func (m *opsMonitor) AckAlert(id string) error {
	return m.rdb.Hset(opsAlertHashPrefix+id, "acked", "1")
}

func orZero(v string) string {
	if v == "" {
		return "0"
	}
	return v
}
