package similarity

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jiangbyte/acoj/common/biz/similarity/pb"
)

// 对接本地 acoj-similarity（NATS + etcd）；未启动则跳过。
func TestClientSubmitAndWait(t *testing.T) {
	subRoot := os.Getenv("SIMILARITY_SUBMISSION_ROOT")
	if subRoot == "" {
		t.Skip("set SIMILARITY_SUBMISSION_ROOT to the mount shared with the integration worker")
	}
	natsURL := os.Getenv("SIMILARITY_NATS_URL")
	if natsURL == "" {
		natsURL = "nats://127.0.0.1:14222"
	}
	etcdEp := os.Getenv("SIMILARITY_ETCD_ENDPOINTS")
	if etcdEp == "" {
		etcdEp = "127.0.0.1:12379"
	}
	natsUser := os.Getenv("SIMILARITY_NATS_USERNAME")
	if natsUser == "" {
		natsUser = "admin"
	}
	natsPass := os.Getenv("SIMILARITY_NATS_PASSWORD")
	if natsPass == "" {
		natsPass = "infra123!"
	}
	etcdUser := os.Getenv("SIMILARITY_ETCD_USERNAME")
	if etcdUser == "" {
		etcdUser = "root"
	}
	etcdPass := os.Getenv("SIMILARITY_ETCD_PASSWORD")
	if etcdPass == "" {
		etcdPass = "infra123!"
	}
	c, err := NewClient(Config{
		NatsUrl:       natsURL,
		EtcdEndpoints: []string{etcdEp},
		EtcdPrefix:    "/acoj-similarity/nodes",
		Username:      natsUser,
		Password:      natsPass,
		EtcdUsername:  etcdUser,
		EtcdPassword:  etcdPass,
		Timeout:       30 * time.Second,
	})
	if err != nil {
		t.Fatalf("acoj-similarity 不可用: %v", err)
	}
	defer c.Close()

	ctx := context.Background()
	omit := false
	src := `package main
func main() { x := 1; y := 2; z := x + y; println(z) }
`
	clone := `package main
func main() { a := 1; b := 2; c := a + b; println(c) }
`
	// The integration worker must see the same submission directory.
	if err := os.MkdirAll(subRoot, 0o755); err != nil {
		t.Fatalf("准备 SubmissionRoot: %v", err)
	}
	srcAbs, err := os.MkdirTemp(subRoot, "test-")
	if err != nil {
		t.Fatalf("创建临时 source_dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(srcAbs) }()
	for id, code := range map[string]string{"1": src, "2": clone} {
		dir := filepath.Join(srcAbs, id)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("创建提交目录: %v", err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(code), 0o644); err != nil {
			t.Fatalf("写源码: %v", err)
		}
	}
	rel, err := filepath.Rel(subRoot, srcAbs)
	if err != nil {
		t.Fatalf("计算 source_dir: %v", err)
	}
	job, err := c.SubmitJob(ctx, &pb.CompareRequest{
		Language:    "go",
		Threshold:   0.3,
		OmitMatches: &omit,
		SourceDir:   filepath.ToSlash(rel),
	})
	if err != nil {
		t.Fatalf("SubmitJob: %v", err)
	}
	res, err := c.WaitJob(ctx, job.Id, 60*time.Second)
	if err != nil {
		t.Fatalf("WaitJob: %v", err)
	}
	if res.PairCount < 1 {
		t.Fatalf("预期至少 1 个相似对，得到 %d", res.PairCount)
	}
	t.Logf("pairs=%d max=%.4f", res.PairCount, res.MaxSimilarity)
}
