package similarity

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jiangbyte/acoj/common/biz/similarity/pb"
	"github.com/jiangbyte/acoj/common/registry"
	"github.com/nats-io/nats.go"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/protobuf/proto"
)

// Config light-similarity 客户端配置（NATS 执行 + etcd 发现）。
type Config struct {
	NatsUrl         string
	SubmitSubject   string
	ResultSubject   string
	Username        string
	Password        string
	CredentialsFile string

	EtcdEndpoints []string
	EtcdPrefix    string
	EtcdUsername  string
	EtcdPassword  string

	Timeout time.Duration
}

// JobSubmitResp 提交响应（Id 为任务号，用于后续 WaitJob）。
type JobSubmitResp struct {
	Id     string
	Status string
}

// Client light-similarity 客户端：NATS 发布 TaskSubmit、订阅 TaskResult，按 task_id 关联。
type Client struct {
	cfg Config
	nc  *nats.Conn
	js  nats.JetStreamContext

	mu      sync.Mutex
	pending map[string]chan *pb.TaskResult
	closed  bool
}

// NewClient 连接 NATS 并订阅结果 subject（先订阅后发布）。
func NewClient(cfg Config) (*Client, error) {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 60 * time.Second
	}
	if cfg.SubmitSubject == "" {
		cfg.SubmitSubject = "similarity.tasks.submit"
	}
	if cfg.ResultSubject == "" {
		cfg.ResultSubject = "similarity.tasks.result"
	}
	if cfg.EtcdPrefix == "" {
		cfg.EtcdPrefix = "/light-similarity/nodes"
	}

	// 1. 连接 NATS（用户名密码 / creds 二选一，均空则无鉴权）
	var opts []nats.Option
	if cfg.CredentialsFile != "" {
		opts = append(opts, nats.UserCredentials(cfg.CredentialsFile))
	} else if cfg.Username != "" {
		opts = append(opts, nats.UserInfo(cfg.Username, cfg.Password))
	}
	nc, err := nats.Connect(cfg.NatsUrl, opts...)
	if err != nil {
		return nil, err
	}
	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return nil, err
	}

	c := &Client{cfg: cfg, nc: nc, js: js, pending: make(map[string]chan *pb.TaskResult)}

	// 2. 先订阅结果 subject，再由分发 goroutine 按 task_id 路由
	if _, err := nc.Subscribe(cfg.ResultSubject, c.dispatch); err != nil {
		nc.Close()
		return nil, err
	}
	return c, nil
}

// SubmitJob 提交比对任务：etcd 门控 → 发布 → 返回任务号。
func (c *Client) SubmitJob(ctx context.Context, req *pb.CompareRequest) (*JobSubmitResp, error) {
	// 1. 生成唯一任务号
	taskID := newTaskID()

	// 2. etcd 门控：健康节点 + 引擎语言能力检查
	if err := c.gate(ctx, req.GetLanguage()); err != nil {
		return nil, err
	}

	// 3. 注册 pending 并发布
	ch := make(chan *pb.TaskResult, 1)
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil, errors.New("查重客户端已关闭")
	}
	c.pending[taskID] = ch
	c.mu.Unlock()

	submit := &pb.TaskSubmit{TaskId: taskID, Request: req}
	data, err := proto.Marshal(submit)
	if err != nil {
		c.removePending(taskID)
		return nil, err
	}
	if _, err := c.js.Publish(c.cfg.SubmitSubject, data, nats.MsgId(taskID)); err != nil {
		c.removePending(taskID)
		return nil, err
	}
	return &JobSubmitResp{Id: taskID, Status: "pending"}, nil
}

// WaitJob 阻塞等待任务结果。
func (c *Client) WaitJob(ctx context.Context, jobID string, timeout time.Duration) (*pb.CompareResult, error) {
	c.mu.Lock()
	ch := c.pending[jobID]
	c.mu.Unlock()
	if ch == nil {
		return nil, fmt.Errorf("查重任务 %s 未在途", jobID)
	}
	defer c.removePending(jobID)

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		return nil, fmt.Errorf("查重任务超时")
	case res := <-ch:
		if res.State == "failed" {
			return nil, fmt.Errorf("查重失败: %s", res.Error)
		}
		if res.Result == nil {
			return nil, errors.New("查重结果为空")
		}
		return res.Result, nil
	}
}

// Close 关闭 NATS 连接。
func (c *Client) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	c.mu.Unlock()
	if c.nc != nil {
		_ = c.nc.Drain()
	}
}

// gate etcd 发现：要求有健康节点；语言非空时再做能力检查。
func (c *Client) gate(ctx context.Context, language string) error {
	nodes, err := registry.Discover(ctx, c.cfg.EtcdEndpoints, c.cfg.EtcdPrefix, c.cfg.EtcdUsername, c.cfg.EtcdPassword)
	if err != nil {
		return fmt.Errorf("相似节点发现失败: %w", err)
	}
	if !registry.HasHealthy(nodes) {
		return errors.New("相似检测无可用节点")
	}
	if language != "" && !registry.Supports(nodes, language) {
		return fmt.Errorf("无相似节点支持语言 %s", language)
	}
	return nil
}

func (c *Client) removePending(taskID string) {
	c.mu.Lock()
	delete(c.pending, taskID)
	c.mu.Unlock()
}

// dispatch 解码 TaskResult 并路由到对应 pending 通道。
func (c *Client) dispatch(msg *nats.Msg) {
	var res pb.TaskResult
	if err := proto.Unmarshal(msg.Data, &res); err != nil {
		logx.Errorf("相似结果解码失败: %v", err)
		return
	}
	c.mu.Lock()
	ch := c.pending[res.TaskId]
	c.mu.Unlock()
	if ch != nil {
		select {
		case ch <- &res:
		default:
			// 重复投递且通道已满，忽略
		}
	}
}

func newTaskID() string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
