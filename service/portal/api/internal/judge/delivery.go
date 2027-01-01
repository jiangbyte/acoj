package judge

import (
	"context"
	"fmt"
	"time"

	oj "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/biz/sandbox/pb"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/protobuf/proto"
)

func (w *Worker) replayResults(ctx context.Context) {
	for ctx.Err() == nil {
		err := w.svc.Sandbox.ReplayResults(ctx, "acoj_portal_sandbox_v1", func(ctx context.Context, res *pb.TaskResult) error {
			data, err := proto.Marshal(res)
			if err != nil {
				return err
			}
			return w.svc.OjRepo.SaveSandboxResult(ctx, res.TaskId, data)
		})
		if ctx.Err() != nil {
			return
		}
		logx.Errorf("sandbox result consumer: %v", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

func (w *Worker) waitPersisted(ctx context.Context, sub *oj.OjSubmission, req *pb.RunRequest) (*pb.RunResponse, error) {
	timeout := time.Duration(w.svc.Config.Sandbox.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	wait, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	poll := time.NewTicker(250 * time.Millisecond)
	defer poll.Stop()
	publish := time.NewTicker(4 * time.Second)
	defer publish.Stop()
	published := false
	for {
		data, err := w.svc.OjRepo.ReadSandboxResult(wait, sub)
		if err != nil {
			return nil, err
		}
		if len(data) > 0 {
			var result pb.TaskResult
			if err := proto.Unmarshal(data, &result); err != nil {
				return nil, err
			}
			if result.State != "done" || result.Result == nil {
				return nil, fmt.Errorf("沙箱执行失败: %s", result.Error)
			}
			return result.Result, nil
		}
		if !published {
			pub, stop := context.WithTimeout(wait, 2*time.Second)
			err = w.svc.Sandbox.PublishJob(pub, *sub.SandboxJobId, req)
			stop()
			published = err == nil
		}
		select {
		case <-wait.Done():
			return nil, fmt.Errorf("等待沙箱结果超时: %w", wait.Err())
		case <-publish.C:
		case <-poll.C:
			if !published {
				select {
				case <-wait.Done():
					return nil, wait.Err()
				case <-publish.C:
				}
			}
		}
	}
}
