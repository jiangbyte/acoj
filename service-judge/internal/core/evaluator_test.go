package core

import (
	"errors"
	"testing"

	"service-judge/internal/database/model"
	"service-judge/internal/mq"
)

func TestEvaluateNormalizesBeforeSyncPersist(t *testing.T) {
	var stored []*model.DataJudgeCase
	evaluator := &DefaultEvaluator{
		persist: func(cases []*model.DataJudgeCase) error {
			stored = cases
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

	if stored == nil {
		t.Fatal("expected synchronous persistence before Evaluate returned")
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

	results[0].Status = "MUTATED"
	if stored[0].Status != "ACCEPTED" {
		t.Fatalf("deep copy was mutated through input slice: %q", stored[0].Status)
	}
}

func TestEvaluatePersistFailureReturnsSystemError(t *testing.T) {
	evaluator := &DefaultEvaluator{
		persist: func(cases []*model.DataJudgeCase) error {
			return errors.New("db down")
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
		},
	}

	response := evaluator.Evaluate(workspace, results)
	if response.Status != "SYSTEM_ERROR" {
		t.Fatalf("response.Status = %q, want SYSTEM_ERROR", response.Status)
	}
}

func TestEvaluateMixedOutputLimitExceeded(t *testing.T) {
	evaluator := &DefaultEvaluator{
		persist: func(cases []*model.DataJudgeCase) error {
			return nil
		},
	}
	workspace := &Workspace{
		judgeRequest: mq.JudgeRequest{ID: "submit-ole"},
	}
	results := []*model.DataJudgeCase{
		{
			ID:             "case-1",
			SubmitID:       "submit-ole",
			Status:         "RUN_SUCCESS",
			ExpectedOutput: "3\n",
			OutputData:     "3\n",
			Score:          20,
		},
		{
			ID:       "case-2",
			SubmitID: "submit-ole",
			Status:   "OUTPUT_LIMIT_EXCEEDED",
			Score:    0,
		},
	}

	response := evaluator.Evaluate(workspace, results)
	if response.Status != "OUTPUT_LIMIT_EXCEEDED" {
		t.Fatalf("response.Status = %q, want OUTPUT_LIMIT_EXCEEDED", response.Status)
	}
}
