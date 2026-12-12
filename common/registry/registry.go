// Package registry 提供基于 etcd 的服务发现与节点自注册，
// 与 light-sandbox / light-similarity 的节点 value schema 对齐。
package registry

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	clientv3 "go.etcd.io/etcd/client/v3"
)

// AdvertiseHTTP 计算注册时的对外 HTTP 地址：显式 advertise 优先，通配地址回退 127.0.0.1。
func AdvertiseHTTP(host string, port int, advertise string) string {
	if advertise != "" {
		return advertise
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		return fmt.Sprintf("127.0.0.1:%d", port)
	}
	return fmt.Sprintf("%s:%d", host, port)
}

// NodeInfo 注册到 etcd 的节点信息，与 light 服务 schema 对齐。
type NodeInfo struct {
	SchemaVersion int      `json:"schema_version"`
	NodeID        string   `json:"node_id"`
	Kernel        string   `json:"kernel"`
	HTTPAddr      string   `json:"http_addr,omitempty"`
	GRPCAddr      string   `json:"grpc_addr,omitempty"`
	Capabilities  []string `json:"capabilities,omitempty"`
	InFlight      int64    `json:"in_flight"`
	MaxConcurrent int      `json:"max_concurrent"`
	Healthy       bool     `json:"healthy"`
	StartedAt     string   `json:"started_at"`
}

// Discover 列出 etcd 前缀下的所有节点。
func Discover(ctx context.Context, endpoints []string, prefix, username, password string) ([]NodeInfo, error) {
	// 1. 建立客户端（Username 非空时带鉴权）
	cfg := clientv3.Config{Endpoints: endpoints, DialTimeout: 3 * time.Second}
	if username != "" {
		cfg.Username = username
		cfg.Password = password
	}
	cli, err := clientv3.New(cfg)
	if err != nil {
		return nil, err
	}
	defer func() { _ = cli.Close() }()

	// 2. 前缀查询并逐个解析，跳过无法解析的 value
	resp, err := cli.Get(ctx, strings.TrimRight(prefix, "/")+"/", clientv3.WithPrefix())
	if err != nil {
		return nil, err
	}
	nodes := make([]NodeInfo, 0, len(resp.Kvs))
	for _, kv := range resp.Kvs {
		var n NodeInfo
		if err := json.Unmarshal(kv.Value, &n); err != nil {
			continue
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

// HasHealthy 是否存在健康节点。
func HasHealthy(nodes []NodeInfo) bool {
	for _, n := range nodes {
		if n.Healthy {
			return true
		}
	}
	return false
}

// Supports 健康节点是否支持指定能力（大小写不敏感）。
// 所有健康节点 capabilities 均为空视为未知，返回 true 跳过能力校验。
func Supports(nodes []NodeInfo, capability string) bool {
	target := strings.ToLower(strings.TrimSpace(capability))
	declared := false
	for _, n := range nodes {
		if !n.Healthy {
			continue
		}
		if len(n.Capabilities) == 0 {
			continue
		}
		declared = true
		for _, c := range n.Capabilities {
			if strings.ToLower(strings.TrimSpace(c)) == target {
				return true
			}
		}
	}
	return !declared
}

// Snapshot 返回节点动态负载与健康状态。
type Snapshot func() (inFlight int64, maxConcurrent int, healthy bool)

// RegisterOptions 自注册参数。
type RegisterOptions struct {
	Endpoints       []string
	Prefix          string
	NodeID          string
	HTTPAddr        string
	GRPCAddr        string
	Capabilities    []string
	Username        string
	Password        string
	LeaseTTLSeconds int64
	Snapshot        Snapshot
}

// Registrar 通过 etcd lease 注册节点，供对端发现；ctx 取消时 revoke 并退出。
type Registrar struct {
	opts    RegisterOptions
	static  NodeInfo
	client  *clientv3.Client
	leaseID clientv3.LeaseID
}

// NewRegistrar 构造注册器并填充静态字段。
func NewRegistrar(opts RegisterOptions) *Registrar {
	static := NodeInfo{
		SchemaVersion: 1,
		NodeID:        opts.NodeID,
		Kernel:        "linux",
		HTTPAddr:      opts.HTTPAddr,
		GRPCAddr:      opts.GRPCAddr,
		Capabilities:  opts.Capabilities,
		StartedAt:     time.Now().UTC().Format(time.RFC3339),
	}
	if static.NodeID == "" {
		static.NodeID = newNodeID()
	}
	return &Registrar{opts: opts, static: static}
}

// Run 阻塞执行注册，直到 ctx 取消。
func (r *Registrar) Run(ctx context.Context) {
	// 1. 建立客户端（Username 非空时带鉴权）
	cfg := clientv3.Config{Endpoints: r.opts.Endpoints, DialTimeout: 3 * time.Second}
	if r.opts.Username != "" {
		cfg.Username = r.opts.Username
		cfg.Password = r.opts.Password
	}
	cli, err := clientv3.New(cfg)
	if err != nil {
		logx.Errorf("etcd connect: %v", err)
		return
	}
	r.client = cli
	defer func() { _ = cli.Close() }()

	// 2. 租约 + keepalive
	ttl := r.opts.LeaseTTLSeconds
	if ttl <= 0 {
		ttl = 15
	}
	lease, err := cli.Grant(ctx, ttl)
	if err != nil {
		logx.Errorf("etcd grant lease: %v", err)
		return
	}
	r.leaseID = lease.ID
	ka, err := cli.KeepAlive(ctx, lease.ID)
	if err != nil {
		logx.Errorf("etcd keepalive: %v", err)
		_, _ = cli.Revoke(ctx, lease.ID)
		return
	}

	r.put(ctx)

	// 3. 每 TTL/3 刷新快照；ctx 取消或 keepalive 中断时 revoke
	refresh := time.Duration(ttl) * time.Second / 3
	if refresh < time.Second {
		refresh = time.Second
	}
	ticker := time.NewTicker(refresh)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			r.revoke()
			return
		case resp, ok := <-ka:
			// KeepAlive 的正常响应会周期性进入该通道；只有通道关闭或响应报错才算中断。
			if !ok || resp == nil {
				r.revoke()
				return
			}
		case <-ticker.C:
			r.put(ctx)
		}
	}
}

func (r *Registrar) key() string {
	return strings.TrimRight(r.opts.Prefix, "/") + "/" + r.static.NodeID
}

func (r *Registrar) put(ctx context.Context) {
	info := r.static
	if r.opts.Snapshot != nil {
		info.InFlight, info.MaxConcurrent, info.Healthy = r.opts.Snapshot()
	} else {
		info.Healthy = true
	}
	raw, err := json.Marshal(info)
	if err != nil {
		logx.Errorf("etcd marshal node info: %v", err)
		return
	}
	putCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if _, err := r.client.Put(putCtx, r.key(), string(raw), clientv3.WithLease(r.leaseID)); err != nil {
		logx.Errorf("etcd put %s: %v", r.key(), err)
	}
}

func (r *Registrar) revoke() {
	if r.client == nil || r.leaseID == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, _ = r.client.Revoke(ctx, r.leaseID)
}

func newNodeID() string {
	host, _ := os.Hostname()
	buf := make([]byte, 4)
	_, _ = rand.Read(buf)
	return strings.TrimSpace(host) + "-" + hex.EncodeToString(buf)
}
