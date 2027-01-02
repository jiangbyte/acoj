package core

import (
	"context"
	"runtime"
	"service-similarity/internal/database/model"
	"service-similarity/internal/mq"
	"testing"
)

func TestSortSamplesByID(t *testing.T) {
	samples := []model.DataLibrary{{ID: "lib-3"}, {ID: "lib-1"}, {ID: "lib-2"}}
	sortSamplesByID(samples)
	if samples[0].ID != "lib-1" || samples[1].ID != "lib-2" || samples[2].ID != "lib-3" {
		t.Fatalf("unexpected order: %#v", samples)
	}
}

func TestComputeSimilaritiesUsesDeterministicPairOrientation(t *testing.T) {
	samples := []model.DataLibrary{
		{ID: "lib-3", UserID: "lib-3", SubmitID: "lib-3"},
		{ID: "lib-1", UserID: "lib-1", SubmitID: "lib-1"},
		{ID: "lib-2", UserID: "lib-2", SubmitID: "lib-2"},
	}
	sortSamplesByID(samples)

	tokens := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	tokenCache := map[string][]int{
		"lib-1": tokens,
		"lib-2": tokens,
		"lib-3": tokens,
	}
	workspace := &Workspace{
		ctx: context.Background(),
		similarityMessage: mq.SimilarityMessage{
			TaskID:         "task-1",
			MinMatchLength: 8,
		},
	}

	results, err := workspace.computeSimilarities(samples, tokenCache)
	if err != nil {
		t.Fatalf("computeSimilarities() error = %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("len(results) = %d, want 3", len(results))
	}
	for _, pair := range results {
		if pair.SubmitLibraryID >= pair.OriginLibraryID {
			t.Fatalf("non-canonical library pair orientation: %s -> %s",
				pair.SubmitLibraryID, pair.OriginLibraryID)
		}
		if pair.SubmitUser >= pair.OriginUser {
			t.Fatalf("non-canonical pair orientation: %s -> %s", pair.SubmitUser, pair.OriginUser)
		}
		if pair.SubmitCode != "" || pair.OriginCode != "" || pair.SubmitCodeToken != "" || pair.OriginCodeToken != "" {
			t.Fatalf("compute should keep pair rows slim, got submitCode=%q originCode=%q", pair.SubmitCode, pair.OriginCode)
		}
	}
}

func TestHydrateTaskSimilarityFillsSourceFromLibraries(t *testing.T) {
	row := &model.TaskSimilarity{
		SubmitLibraryID: "lib-1",
		OriginLibraryID: "lib-2",
	}
	hydrateTaskSimilarity(row, map[string]model.DataLibrary{
		"lib-1": {ID: "lib-1", Code: "int a;", CodeLength: 6, CodeToken: "[1]", CodeTokenName: "[\"int\"]", CodeTokenTexts: "[\"int\"]"},
		"lib-2": {ID: "lib-2", Code: "int b;", CodeLength: 6, CodeToken: "[2]", CodeTokenName: "[\"int\"]", CodeTokenTexts: "[\"int\"]"},
	})
	if row.SubmitCode != "int a;" || row.OriginCode != "int b;" {
		t.Fatalf("hydrate missed source: submit=%q origin=%q", row.SubmitCode, row.OriginCode)
	}
	if row.SubmitCodeToken != "[1]" || row.OriginTokenTexts != "[\"int\"]" {
		t.Fatalf("hydrate missed tokens: %#v", row)
	}
}

func TestGetOptimalConcurrencyCapsAtGOMAXPROCS(t *testing.T) {
	workspace := &Workspace{}
	got := workspace.getOptimalConcurrency(200)
	procs := runtime.GOMAXPROCS(0)
	if procs < 1 {
		procs = 1
	}
	if got > procs {
		t.Fatalf("concurrency %d exceeds GOMAXPROCS %d", got, procs)
	}
	if got < 1 {
		t.Fatalf("concurrency %d, want at least 1", got)
	}
}

func TestPrecomputeTokensSkipsEmptySequences(t *testing.T) {
	workspace := &Workspace{}
	samples := []model.DataLibrary{
		{ID: "lib-1", CodeToken: "[1,2,3,4,5,6,7,8]"},
		{ID: "lib-empty", CodeToken: "[]"},
		{ID: "lib-2", CodeToken: "[1,2,3,4,5,6,7,8]"},
	}
	cache, valid := workspace.precomputeTokens(samples)
	if len(valid) != 2 {
		t.Fatalf("valid=%d want 2", len(valid))
	}
	if _, ok := cache["lib-empty"]; ok {
		t.Fatal("empty token sample should be skipped")
	}
	if valid[0].ID != "lib-1" || valid[1].ID != "lib-2" {
		t.Fatalf("unexpected valid samples: %#v", valid)
	}
}

func TestComputeSimilaritiesHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	workspace := &Workspace{
		ctx: ctx,
		similarityMessage: mq.SimilarityMessage{
			TaskID:         "task-canceled",
			MinMatchLength: 8,
		},
	}
	samples := []model.DataLibrary{{ID: "lib-1"}, {ID: "lib-2"}}
	tokenCache := map[string][]int{
		"lib-1": {1, 2, 3, 4, 5, 6, 7, 8},
		"lib-2": {1, 2, 3, 4, 5, 6, 7, 8},
	}

	results, err := workspace.computeSimilarities(samples, tokenCache)
	if err == nil {
		t.Fatal("expected canceled context error")
	}
	if results != nil {
		t.Fatalf("results = %v, want nil", results)
	}
}
