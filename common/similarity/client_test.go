package similarity

import (
	"context"
	"os"
	"testing"
	"time"
)

// 对接本地 light-similarity（默认 :8892）；未启动则跳过。
func TestClientSubmitAndFetchPairs(t *testing.T) {
	base := os.Getenv("SIMILARITY_BASE_URL")
	if base == "" {
		base = "http://127.0.0.1:8892"
	}
	c := NewClient(Config{BaseURL: base, Timeout: 30 * time.Second})
	ctx := context.Background()
	omit := false
	src := `package main
func main() {
  x := 1
  y := 2
  z := x + y
  println(z)
}
`
	clone := `package main
func main() {
  a := 1
  b := 2
  c := a + b
  println(c)
}
`
	job, err := c.SubmitJob(ctx, &JobSubmitReq{
		Language:    "go",
		Threshold:   0.3,
		OmitMatches: &omit,
		Submissions: []Submission{
			{Id: "1", Files: []FileContent{{Path: "main.go", Content: src}}},
			{Id: "2", Files: []FileContent{{Path: "main.go", Content: clone}}},
		},
	})
	if err != nil {
		t.Skipf("light-similarity 不可用: %v", err)
	}
	deadline := time.Now().Add(60 * time.Second)
	var st *JobStatus
	for time.Now().Before(deadline) {
		st, err = c.GetJob(ctx, job.Id)
		if err != nil {
			t.Fatalf("GetJob: %v", err)
		}
		if st.Status == "done" || st.Status == "failed" {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if st == nil || st.Status != "done" {
		t.Fatalf("job not done: %+v", st)
	}
	raw, err := c.GetResultFile(ctx, job.Id, "pairs")
	if err != nil {
		t.Fatalf("pairs: %v", err)
	}
	if len(raw) == 0 {
		t.Fatal("empty pairs")
	}
	t.Logf("pairs bytes=%d max=%.4f", len(raw), st.MaxSimilarity)
}
