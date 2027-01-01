package similarity

import (
	"os"
	"path/filepath"
	"testing"

	oj "github.com/jiangbyte/acoj/common/biz/oj"
	"github.com/jiangbyte/acoj/common/biz/similarity/pb"
)

func TestStageResult(t *testing.T) {
	root, base := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "job"), 0755); err != nil {
		t.Fatal(err)
	}
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, "job", name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("pairs.jsonl", `{"a":"1","b":"2","similarity":0.8}`)
	write("manifest.json", `{"run_id":"job","submissions":[{"id":"1","files":[{"content":"one"}]},{"id":"2"},{"id":"3"}]}`)
	run := &oj.OjContestSimilarityRun{JobId: "job"}
	res := &pb.CompareResult{RunId: "job", ManifestFile: "job/manifest.json", PairsFile: "job/pairs.jsonl", PairCount: 1}
	if err := stageResult(t.Context(), root, base, run, res); err != nil {
		t.Fatal(err)
	}
	m, err := oj.ReadSimilarityManifest(run.ResultDir, "1")
	if err != nil || len(m.Submissions) != 1 || oj.ManifestSource(m, "1") != "one" {
		t.Fatal("manifest selection", err)
	}
	hit, err := oj.FindSimilarityPair(run.ResultDir, "2", "1")
	if err != nil || hit == nil || hit.Similarity != 0.8 {
		t.Fatal("pair lookup", err)
	}
	res.PairCount = 2
	if err := stageResult(t.Context(), root, base, run, res); err == nil {
		t.Fatal("accepted short pairs")
	}
	res.PairCount = 1
	res.ManifestFile = "../manifest.json"
	if err := stageResult(t.Context(), root, base, run, res); err == nil {
		t.Fatal("accepted invalid path")
	}
	res.ManifestFile = "job/manifest.json"
	write("manifest.json", `{"run_id":"other"}`)
	if err := stageResult(t.Context(), root, base, run, res); err == nil {
		t.Fatal("accepted stale result")
	}
	entries, err := os.ReadDir(base)
	if err != nil || len(entries) != 1 {
		t.Fatal("staging cleanup", err)
	}
}
