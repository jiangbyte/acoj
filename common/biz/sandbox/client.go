package sandbox

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jiangbyte/acoj/common/biz/sandbox/pb"
	"github.com/jiangbyte/acoj/common/registry"
	"github.com/nats-io/nats.go"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/protobuf/proto"
)

// Config 沙箱客户端配置（NATS 执行 + etcd 发现）。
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

// Client light-sandbox 客户端：NATS 发布 TaskSubmit、订阅 TaskResult，按 task_id 关联。
type Client struct {
	cfg Config
	nc  *nats.Conn
	js  nats.JetStreamContext

	mu      sync.Mutex
	pending map[string]chan *pb.TaskResult
	closed  bool
}

// NewClient 连接 NATS 并订阅结果 subject（先订阅后发布，避免丢结果）。
func NewClient(cfg Config) (*Client, error) {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 60 * time.Second
	}
	if cfg.SubmitSubject == "" {
		cfg.SubmitSubject = "sandbox.tasks.submit"
	}
	if cfg.ResultSubject == "" {
		cfg.ResultSubject = "sandbox.tasks.result"
	}
	if cfg.EtcdPrefix == "" {
		cfg.EtcdPrefix = "/light-sandbox/nodes"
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

// Run 同步执行一次判题：etcd 门控 → 发布 → 等结果。
func (c *Client) Run(ctx context.Context, req *pb.RunRequest) (*pb.RunResponse, error) {
	// 1. 生成唯一任务号
	taskID := newTaskID()

	// 2. etcd 门控：健康节点 + 能力检查
	if err := c.gate(ctx, req.GetLanguage()); err != nil {
		return nil, err
	}

	// 3. 注册 pending 并发布
	ch := make(chan *pb.TaskResult, 1)
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil, errors.New("沙箱客户端已关闭")
	}
	c.pending[taskID] = ch
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.pending, taskID)
		c.mu.Unlock()
	}()

	submit := &pb.TaskSubmit{TaskId: taskID, Request: req}
	data, err := proto.Marshal(submit)
	if err != nil {
		return nil, err
	}
	if _, err := c.js.Publish(c.cfg.SubmitSubject, data, nats.MsgId(taskID)); err != nil {
		return nil, err
	}

	// 4. 等待结果 / ctx 取消 / 超时
	timer := time.NewTimer(c.cfg.Timeout)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		return nil, fmt.Errorf("沙箱任务超时")
	case res := <-ch:
		if res.State == "failed" {
			return nil, fmt.Errorf("沙箱执行失败: %s", res.Error)
		}
		if res.Result == nil {
			return nil, errors.New("沙箱结果为空")
		}
		return res.Result, nil
	}
}

// gate etcd 发现：要求有健康节点；语言有对应工具链时再做能力检查。
func (c *Client) gate(ctx context.Context, language string) error {
	nodes, err := registry.Discover(ctx, c.cfg.EtcdEndpoints, c.cfg.EtcdPrefix, c.cfg.EtcdUsername, c.cfg.EtcdPassword)
	if err != nil {
		return fmt.Errorf("沙箱节点发现失败: %w", err)
	}
	if !registry.HasHealthy(nodes) {
		return errors.New("沙箱无可用节点")
	}
	if tool, ok := Toolchain(language); ok && !registry.Supports(nodes, tool) {
		return fmt.Errorf("无沙箱节点支持语言 %s", language)
	}
	return nil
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

// dispatch 解码 TaskResult 并路由到对应 pending 通道。
func (c *Client) dispatch(msg *nats.Msg) {
	var res pb.TaskResult
	if err := proto.Unmarshal(msg.Data, &res); err != nil {
		logx.Errorf("沙箱结果解码失败: %v", err)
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

// Toolchain 返回语言对应沙箱工具链（能力检查用）。
func Toolchain(lang string) (string, bool) {
	switch lang {
	case "c":
		return "gcc", true
	case "cpp", "c++":
		return "g++", true
	case "go":
		return "go", true
	default:
		return "", false
	}
}

// LangSteps 返回语言编译运行模板；源码由调用方按 sourcePath 写入 FilesRoot。
func LangSteps(lang string) (steps []*pb.Step, artifacts []string, sourcePath string, ok bool) {
	switch lang {
	case "c":
		return []*pb.Step{
			{Name: "compile", Command: []string{"gcc", "-O2", "main.c", "-o", "main"}},
			{Name: "run", Command: []string{"./main"}},
		}, []string{"main"}, "main.c", true
	case "cpp", "c++":
		return []*pb.Step{
			{Name: "compile", Command: []string{"g++", "-O2", "-std=c++17", "main.cpp", "-o", "main"}},
			{Name: "run", Command: []string{"./main"}},
		}, []string{"main"}, "main.cpp", true
	case "go":
		return []*pb.Step{
			{Name: "compile", Command: []string{"go", "build", "-o", "main", "main.go"}},
			{Name: "run", Command: []string{"./main"}},
		}, []string{"main"}, "main.go", true
	default:
		return nil, nil, "", false
	}
}
