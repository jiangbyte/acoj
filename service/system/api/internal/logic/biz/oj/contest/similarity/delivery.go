package similarity

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	oj "github.com/jiangbyte/acoj/common/biz/oj"
	client "github.com/jiangbyte/acoj/common/biz/similarity"
	"github.com/jiangbyte/acoj/common/biz/similarity/pb"
	"github.com/jiangbyte/acoj/service/system/api/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
)

type delivery struct {
	repo                   *oj.Repo
	client                 *client.Client
	outputRoot, resultRoot string
}

func Start(ctx context.Context, sc *svc.ServiceContext) {
	s := &delivery{repo: sc.OjRepo, client: sc.SimilarityClient, outputRoot: sc.SimilarityOutputRoot, resultRoot: sc.SimilarityResultRoot}
	if s.client == nil {
		return
	}
	go func() {
		for ctx.Err() == nil {
			err := s.client.ReplayResults(ctx, "acoj_system_similarity_v1", func(ctx context.Context, res *pb.TaskResult) error { return applyResult(ctx, s, res) })
			if ctx.Err() == nil {
				logx.Errorf("similarity consumer: %v", err)
				time.Sleep(time.Second)
			}
		}
	}()
	go func() {
		ticker := time.NewTicker(250 * time.Millisecond)
		defer ticker.Stop()
		for ctx.Err() == nil {
			run, err := s.repo.ClaimSimilarity(ctx)
			if err == nil && run != nil {
				err = dispatch(ctx, s, *run)
			}
			if err != nil {
				logx.Errorf("similarity dispatch: %v", err)
			}
			if run == nil || err != nil {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
				}
			}
		}
	}()
}

func dispatch(ctx context.Context, s *delivery, run oj.OjContestSimilarityRun) error {
	b, err := s.repo.FindSimilarityBatchById(ctx, run.BatchId)
	if err != nil {
		return err
	}
	if b == nil {
		return fmt.Errorf("unknown batch %d", run.BatchId)
	}
	pub, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	req := &pb.CompareRequest{Language: run.Language, SourceDir: run.SourceDir, Threshold: b.Threshold, OmitMatches: new(bool)}
	if err := s.client.PublishJob(pub, run.JobId, req); err != nil {
		// Preserve the id on an ambiguous publish. The claim lease drives retry.
		return err
	}
	return s.repo.SimilarityPublished(ctx, run)
}

func applyResult(ctx context.Context, s *delivery, res *pb.TaskResult) error {
	run, err := s.repo.SimilarityJob(ctx, res.TaskId)
	if err != nil || run == nil {
		return err
	}
	if res.State != "done" || res.Result == nil {
		return s.repo.FailSimilarity(ctx, *run, "worker: "+res.Error)
	}
	base := oj.SimilarityResultDir(s.resultRoot, run.ContestId, run.BatchId, run.ProblemId, run.Language)
	if err := stageResult(ctx, s.outputRoot, base, run, res.Result); err != nil {
		return s.repo.FailSimilarity(ctx, *run, err.Error())
	}
	return s.repo.FinishSimilarity(ctx, *run)
}

// Only a committed ResultDir becomes visible. Concurrent replays never
// write into the same directory, even if the previous ACK timed out.
func stageResult(ctx context.Context, root, base string, run *oj.OjContestSimilarityRun, res *pb.CompareResult) error {
	if err := os.MkdirAll(base, 0755); err != nil {
		return err
	}
	dir, err := os.MkdirTemp(base, "result-")
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(dir)
		}
	}()
	for name, rel := range map[string]string{"pairs.jsonl": res.PairsFile, "manifest.json": res.ManifestFile, "parse_errors.jsonl": res.ParseErrorsFile} {
		if rel == "" && name == "parse_errors.jsonl" {
			continue
		}
		object := strings.HasPrefix(run.SourceDir, "s3/")
		if object {
			prefix := "s3/output/" + run.JobId + "/"
			parts := strings.Split(strings.TrimPrefix(rel, prefix), "/")
			if !strings.HasPrefix(rel, prefix) || len(parts) != 2 || !strings.HasPrefix(parts[0], "result-") || parts[1] != name {
				return fmt.Errorf("invalid result object %s", rel)
			}
		} else if rel != run.JobId+"/"+name {
			return fmt.Errorf("invalid output file for job %s: %s", run.JobId, rel)
		}
		if err := copyOutput(ctx, root, rel, filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	manifest, err := oj.ReadSimilarityManifest(dir)
	if err != nil {
		return err
	}
	if manifest.RunId != run.JobId || res.RunId != run.JobId {
		return fmt.Errorf("manifest does not match job %s", run.JobId)
	}
	var count int64
	if err := oj.ScanSimilarityPairBriefs(dir, func(oj.SimilarityPairBrief) error { count++; return nil }); err != nil {
		return err
	}
	if count != int64(res.PairCount) {
		return fmt.Errorf("pair count mismatch %d/%d", count, res.PairCount)
	}
	summary, err := json.Marshal(res)
	if err != nil {
		return err
	}
	run.ResultDir, run.PairCount, run.MaxSimilarity, run.SummaryJSON = dir, count, res.MaxSimilarity, string(summary)
	ok = true
	return nil
}

func copyOutput(ctx context.Context, root, rel, target string) error {
	var in io.ReadCloser
	var err error
	if strings.HasPrefix(rel, "s3/output/") {
		client, bucket := objectClient()
		if client == nil {
			return fmt.Errorf("result object storage unavailable")
		}
		response, e := client.GetObject(ctx, &s3.GetObjectInput{Bucket: bucket, Key: &rel})
		if e != nil {
			return e
		}
		in = response.Body
	} else {
		in, err = os.OpenInRoot(root, rel)
	}
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if err == nil {
		err = out.Sync()
	}
	closeErr := out.Close()
	if err != nil {
		return err
	}
	return closeErr
}
