// Protocol probe exercises the NATS JetStream + etcd execution path with
// concurrent sandbox and similarity jobs. It is intended for compose-level
// resilience tests, not production traffic.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	sandboxbiz "github.com/jiangbyte/acoj/common/biz/sandbox"
	sandboxpb "github.com/jiangbyte/acoj/common/biz/sandbox/pb"
	similaritybiz "github.com/jiangbyte/acoj/common/biz/similarity"
	similaritypb "github.com/jiangbyte/acoj/common/biz/similarity/pb"
	"github.com/nats-io/nats.go"
)

type probeConfig struct {
	kind            string
	tasks           int
	similarityFiles int
	similarityLines int
	sandboxSleep    time.Duration
	timeout         time.Duration
	natsURL         string
	etcdEndpoint    string
	natsUser        string
	natsPass        string
	etcdUser        string
	etcdPass        string
	filesRoot       string
	submissionRoot  string
	purge           bool
	purgeOnly       bool
}

type probeResult struct {
	kind     string
	id       string
	duration time.Duration
	err      error
}

func main() {
	var cfg probeConfig
	flag.StringVar(&cfg.kind, "kind", "both", "sandbox, similarity, or both")
	flag.IntVar(&cfg.tasks, "tasks", 12, "number of tasks per selected kind")
	flag.IntVar(&cfg.similarityFiles, "similarity-submissions", 2, "submissions per similarity task")
	flag.IntVar(&cfg.similarityLines, "similarity-lines", 15000, "generated lines per similarity submission")
	flag.DurationVar(&cfg.sandboxSleep, "sandbox-sleep", 6*time.Second, "sleep duration in each sandbox program")
	flag.DurationVar(&cfg.timeout, "timeout", 120*time.Second, "per-task timeout")
	flag.StringVar(&cfg.natsURL, "nats", "nats://127.0.0.1:14222", "NATS URL")
	flag.StringVar(&cfg.etcdEndpoint, "etcd", "127.0.0.1:12379", "etcd endpoint")
	flag.StringVar(&cfg.natsUser, "nats-user", "admin", "NATS user")
	flag.StringVar(&cfg.natsPass, "nats-pass", "infra123!", "NATS password")
	flag.StringVar(&cfg.etcdUser, "etcd-user", "root", "etcd user")
	flag.StringVar(&cfg.etcdPass, "etcd-pass", "infra123!", "etcd password")
	flag.StringVar(&cfg.filesRoot, "files-root", "./data/acoj/files", "sandbox FilesRoot（宿主机路径，与 light-sandbox 挂载一致）")
	flag.StringVar(&cfg.submissionRoot, "submission-root", "./data/acoj/similarity-submissions", "similarity SubmissionRoot（宿主机路径，与 light-similarity 挂载一致）")
	flag.BoolVar(&cfg.purge, "purge", false, "purge sandbox/similarity task and result streams before running")
	flag.BoolVar(&cfg.purgeOnly, "purge-only", false, "purge streams and durable consumers, then exit")
	flag.Parse()

	if cfg.purge || cfg.purgeOnly {
		if err := purgeStreams(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "purge streams: %v\n", err)
			os.Exit(1)
		}
		if cfg.purgeOnly {
			return
		}
	}
	if cfg.tasks <= 0 || cfg.similarityFiles < 2 || cfg.similarityLines < 1 {
		fmt.Fprintln(os.Stderr, "tasks must be > 0, similarity-submissions >= 2, and similarity-lines >= 1")
		os.Exit(2)
	}

	runSandbox := cfg.kind == "both" || cfg.kind == "sandbox"
	runSimilarity := cfg.kind == "both" || cfg.kind == "similarity"
	if !runSandbox && !runSimilarity {
		fmt.Fprintln(os.Stderr, "kind must be sandbox, similarity, or both")
		os.Exit(2)
	}
	var sandboxClient *sandboxbiz.Client
	var similarityClient *similaritybiz.Client
	var err error
	if runSandbox {
		sandboxClient, err = sandboxbiz.NewClient(sandboxbiz.Config{
			NatsUrl:       cfg.natsURL,
			Username:      cfg.natsUser,
			Password:      cfg.natsPass,
			EtcdEndpoints: []string{cfg.etcdEndpoint},
			EtcdUsername:  cfg.etcdUser,
			EtcdPassword:  cfg.etcdPass,
			EtcdPrefix:    "/light-sandbox/nodes",
			Timeout:       cfg.timeout,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "sandbox client: %v\n", err)
			os.Exit(1)
		}
		defer sandboxClient.Close()
	}
	if runSimilarity {
		similarityClient, err = similaritybiz.NewClient(similaritybiz.Config{
			NatsUrl:       cfg.natsURL,
			Username:      cfg.natsUser,
			Password:      cfg.natsPass,
			EtcdEndpoints: []string{cfg.etcdEndpoint},
			EtcdUsername:  cfg.etcdUser,
			EtcdPassword:  cfg.etcdPass,
			EtcdPrefix:    "/light-similarity/nodes",
			Timeout:       cfg.timeout,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "similarity client: %v\n", err)
			os.Exit(1)
		}
		defer similarityClient.Close()
	}

	start := time.Now()
	runTag := fmt.Sprintf("probe-%d", start.UnixNano())
	var launched atomic.Int64
	results := make(chan probeResult, cfg.tasks*2)
	var wg sync.WaitGroup

	if runSandbox {
		for i := 0; i < cfg.tasks; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				itemStart := time.Now()
				// 源码预写到 FilesRoot/<files_dir>，消息只传相对目录
				filesDir := fmt.Sprintf("%s/sandbox-%02d", runTag, id)
				if err := writeProbeFile(cfg.filesRoot, filesDir, "main.cpp", sandboxSource(cfg.sandboxSleep)); err != nil {
					results <- probeResult{kind: "sandbox", id: fmt.Sprintf("%02d", id), duration: time.Since(itemStart), err: err}
					return
				}
				fmt.Printf("SUBMIT sandbox %02d\n", id)
				launched.Add(1)
				ctx, cancel := context.WithTimeout(context.Background(), cfg.timeout)
				defer cancel()
				_, runErr := sandboxClient.Run(ctx, sandboxRequest(filesDir, cfg.sandboxSleep))
				results <- probeResult{kind: "sandbox", id: fmt.Sprintf("%02d", id), duration: time.Since(itemStart), err: runErr}
			}(i)
		}
	}

	if runSimilarity {
		for i := 0; i < cfg.tasks; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				itemStart := time.Now()
				// 源码预写到 SubmissionRoot/<source_dir>，消息只传相对目录
				sourceDir := fmt.Sprintf("%s/similarity-%02d", runTag, id)
				if err := writeSimilaritySources(cfg.submissionRoot, sourceDir, cfg.similarityFiles, cfg.similarityLines); err != nil {
					results <- probeResult{kind: "similarity", id: fmt.Sprintf("%02d", id), duration: time.Since(itemStart), err: err}
					return
				}
				ctx, cancel := context.WithTimeout(context.Background(), cfg.timeout)
				defer cancel()
				job, submitErr := similarityClient.SubmitJob(ctx, similarityRequest(sourceDir))
				if submitErr != nil {
					results <- probeResult{kind: "similarity", id: fmt.Sprintf("%02d", id), duration: time.Since(itemStart), err: submitErr}
					return
				}
				fmt.Printf("SUBMIT similarity %02d %s\n", id, job.Id)
				launched.Add(1)
				_, waitErr := similarityClient.WaitJob(ctx, job.Id, cfg.timeout)
				results <- probeResult{kind: "similarity", id: fmt.Sprintf("%02d", id), duration: time.Since(itemStart), err: waitErr}
			}(i)
		}
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	total := cfg.tasks
	if runSandbox && runSimilarity {
		total *= 2
	}
	okCount, failCount := 0, 0
	for result := range results {
		if result.err != nil {
			failCount++
			fmt.Printf("RESULT %s %s ok=false duration=%s error=%q\n", result.kind, result.id, result.duration.Round(time.Millisecond), result.err)
		} else {
			okCount++
			fmt.Printf("RESULT %s %s ok=true duration=%s\n", result.kind, result.id, result.duration.Round(time.Millisecond))
		}
	}
	fmt.Printf("SUMMARY total=%d ok=%d fail=%d launched=%d elapsed=%s\n",
		total, okCount, failCount, launched.Load(), time.Since(start).Round(time.Millisecond))
	if failCount != 0 {
		os.Exit(1)
	}
}

func purgeStreams(cfg probeConfig) error {
	nc, err := nats.Connect(cfg.natsURL, nats.UserInfo(cfg.natsUser, cfg.natsPass))
	if err != nil {
		return err
	}
	defer nc.Close()
	js, err := nc.JetStream()
	if err != nil {
		return err
	}
	for stream, consumer := range map[string]string{
		"SANDBOX_TASKS_SUBMIT":    "light-sandbox-workers",
		"SIMILARITY_TASKS_SUBMIT": "light-similarity-workers",
	} {
		if err := js.DeleteConsumer(stream, consumer); err != nil {
			fmt.Printf("DELETE consumer %s/%s skipped: %v\n", stream, consumer, err)
		} else {
			fmt.Printf("DELETE consumer %s/%s ok\n", stream, consumer)
		}
	}
	for _, name := range []string{
		"SANDBOX_TASKS_SUBMIT",
		"SANDBOX_TASKS_RESULT",
		"SIMILARITY_TASKS_SUBMIT",
		"SIMILARITY_TASKS_RESULT",
	} {
		if err := js.PurgeStream(name); err != nil {
			fmt.Printf("PURGE %s skipped: %v\n", name, err)
			continue
		}
		fmt.Printf("PURGE %s ok\n", name)
	}
	return nil
}

// writeProbeFile 在 <root>/<dir>/<name> 写入探针工作区文件（NFS 输入）。
func writeProbeFile(root, dir, name, content string) error {
	abs := filepath.Join(root, filepath.FromSlash(dir))
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(abs, name), []byte(content), 0o644)
}

// writeSimilaritySources 在 SubmissionRoot/<dir>/<提交ID>/main.go 生成相似源码。
func writeSimilaritySources(root, dir string, count, lines int) error {
	for i := 0; i < count; i++ {
		var source strings.Builder
		fmt.Fprintf(&source, "package main\n\nfunc main() {\n\tprintln(%d)\n}\n", i)
		for n := 0; n < lines; n++ {
			fmt.Fprintf(&source, "\nvar v%d_%d = %d", i, n, i+n)
		}
		subDir := filepath.Join(root, filepath.FromSlash(dir), fmt.Sprintf("probe-%d", i))
		if err := os.MkdirAll(subDir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(subDir, "main.go"), []byte(source.String()), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// sandboxSource 生成 sleep 探针源码。
func sandboxSource(sleep time.Duration) string {
	return fmt.Sprintf(`#include <unistd.h>
int main() {
    usleep(%d);
    return 0;
}
`, sleep.Microseconds())
}

func sandboxRequest(filesDir string, sleep time.Duration) *sandboxpb.RunRequest {
	return &sandboxpb.RunRequest{
		Language: "cpp",
		FilesDir: filesDir,
		Steps: []*sandboxpb.Step{
			{Name: "compile", Command: []string{"g++", "-O2", "main.cpp", "-o", "main"}},
			{Name: "run", Command: []string{"./main"}},
		},
		Artifacts: []string{"main"},
		Limits: &sandboxpb.Limits{
			CpuMs:      5000,
			ClockMs:    sleep.Milliseconds() + 5000,
			MemoryKb:   262144,
			StackKb:    65536,
			OutputKb:   16384,
			Proc:       64,
			FileSizeKb: 49152,
		},
	}
}

func similarityRequest(sourceDir string) *similaritypb.CompareRequest {
	omit := true
	return &similaritypb.CompareRequest{
		Language:          "go",
		SourceDir:         sourceDir,
		Threshold:         0.8,
		TopK:              20,
		Workers:           4,
		TokenizeWorkers:   4,
		NgramSize:         20,
		MaxCandidatePairs: 100000,
		MaxMatches:        100,
		OmitMatches:       &omit,
	}
}
