package core

import (
	"testing"
	"time"

	"service-judge/internal/database/model"
	"service-judge/internal/mq"
)

func TestEvaluateNormalizesBeforeAsyncPersist(t *testing.T) {
	persisted := make(chan []*model.DataJudgeCase, 1)
	evaluator := &DefaultEvaluator{
		persist: func(cases []*model.DataJudgeCase) error {
			persisted <- cases
			return nil
		},
	}
	workspace := &Workspace{
		judgeRequest: mq.JudgeRequest{ID: "submit-1"},
	}

	results := []*model.DataJudgeCase{
		{
			ID:             "case-1",
			SubmitID:       "submit-1",
			Status:         "RUN_SUCCESS",
			ExpectedOutput: "3\n",
			OutputData:     "3\n",
			Score:          20,
			MaxTime:        10,
			MaxMemory:      1024,
		},
		{
			ID:             "case-2",
			SubmitID:       "submit-1",
			Status:         "RUN_SUCCESS",
			ExpectedOutput: "4\n",
			OutputData:     "5\n",
			Score:          20,
			MaxTime:        20,
			MaxMemory:      2048,
		},
	}

	response := evaluator.Evaluate(workspace, results)
	if response.Status != "PARTIAL_ACCEPTED" {
		t.Fatalf("response.Status = %q, want PARTIAL_ACCEPTED", response.Status)
	}
	if response.MaxTime != 20 || response.MaxMemory != 2048 {
		t.Fatalf("response metrics = time %v memory %v, want 20 and 2048", response.MaxTime, response.MaxMemory)
	}

	var stored []*model.DataJudgeCase
	select {
	case stored = <-persisted:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for asynchronous persistence")
	}

	if len(stored) != 2 {
		t.Fatalf("persisted len = %d, want 2", len(stored))
	}
	if stored[0].Status != "ACCEPTED" {
		t.Fatalf("stored[0].Status = %q, want ACCEPTED", stored[0].Status)
	}
	if stored[1].Status != "WRONG_ANSWER" {
		t.Fatalf("stored[1].Status = %q, want WRONG_ANSWER", stored[1].Status)
	}
	for i, c := range stored {
		if c.Status == "RUN_SUCCESS" {
			t.Fatalf("stored[%d] persisted intermediate RUN_SUCCESS", i)
		}
	}

	// 落库对象必须是独立深拷贝，后续修改评估结果不能反向污染它。
	results[0].Status = "MUTATED"
	if stored[0].Status != "ACCEPTED" {
		t.Fatalf("deep copy was mutated through input slice: %q", stored[0].Status)
	}
}
