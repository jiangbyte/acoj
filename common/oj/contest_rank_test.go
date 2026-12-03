package oj

import (
	"testing"
	"time"
)

func TestBuildContestRankACM(t *testing.T) {
	start := time.Date(2026, 3, 1, 10, 0, 0, 0, time.Local)
	probs := []ContestProblem{
		{ProblemId: 1, Label: "A", Score: 100, Sort: 0},
		{ProblemId: 2, Label: "B", Score: 100, Sort: 1},
	}
	subs := []Submission{
		{UserId: 1, ProblemId: 1, SubmitKind: SubmitKindFormal, Status: SubmissionDone, Verdict: VerdictWA, CreatedAt: start.Add(5 * time.Minute)},
		{UserId: 1, ProblemId: 1, SubmitKind: SubmitKindFormal, Status: SubmissionDone, Verdict: VerdictAC, CreatedAt: start.Add(15 * time.Minute)},
		{UserId: 2, ProblemId: 1, SubmitKind: SubmitKindFormal, Status: SubmissionDone, Verdict: VerdictAC, CreatedAt: start.Add(10 * time.Minute)},
		{UserId: 2, ProblemId: 2, SubmitKind: SubmitKindFormal, Status: SubmissionDone, Verdict: VerdictCE, CreatedAt: start.Add(12 * time.Minute)},
	}
	rows := BuildContestRank(subs, RankOptions{
		Mode:           ContestModeACM,
		PenaltyMinutes: 20,
		Problems:       probs,
		StartAt:        start,
		Now:            start.Add(time.Hour),
	})
	if len(rows) != 2 {
		t.Fatalf("rows=%d", len(rows))
	}
	// user2: 1 AC @10 no penalty fails; user1: 1 AC @15 + 20 fail
	if rows[0].UserId != 2 || rows[0].Solved != 1 || rows[0].Penalty != 10 {
		t.Fatalf("want user2 first penalty 10, got %+v", rows[0])
	}
	if rows[1].UserId != 1 || rows[1].Penalty != 35 {
		t.Fatalf("want user1 penalty 35, got %+v", rows[1])
	}
}

func TestBuildContestRankOILast(t *testing.T) {
	start := time.Date(2026, 3, 1, 10, 0, 0, 0, time.Local)
	probs := []ContestProblem{{ProblemId: 1, Label: "A", Score: 100, Sort: 0}}
	subs := []Submission{
		{UserId: 1, ProblemId: 1, Status: SubmissionDone, Verdict: VerdictWA, PassCount: 5, TotalCount: 10, CreatedAt: start.Add(time.Minute)},
		{UserId: 1, ProblemId: 1, Status: SubmissionDone, Verdict: VerdictWA, PassCount: 2, TotalCount: 10, CreatedAt: start.Add(2 * time.Minute)},
	}
	rows := BuildContestRank(subs, RankOptions{
		Mode:          ContestModeOI,
		OiScorePolicy: OIScoreLast,
		Problems:      probs,
		StartAt:       start,
		Now:           start.Add(time.Hour),
	})
	if len(rows) != 1 || rows[0].Score != 20 {
		t.Fatalf("last score want 20 got %+v", rows)
	}
	rowsBest := BuildContestRank(subs, RankOptions{
		Mode:          ContestModeOI,
		OiScorePolicy: OIScoreBest,
		Problems:      probs,
		StartAt:       start,
		Now:           start.Add(time.Hour),
	})
	if len(rowsBest) != 1 || rowsBest[0].Score != 50 {
		t.Fatalf("best score want 50 got %+v", rowsBest)
	}
}
