package rank

import (
	"testing"
	"time"

	"github.com/jiangbyte/acoj/common/biz/oj/model"
)

func TestBuildContestRankACM(t *testing.T) {
	start := time.Date(2026, 3, 1, 10, 0, 0, 0, time.Local)
	probs := []model.OjContestProblem{
		{ProblemId: 1, Label: "A", Score: 100, Sort: 0},
		{ProblemId: 2, Label: "B", Score: 100, Sort: 1},
	}
	subs := []model.OjSubmission{
		{UserId: 1, ProblemId: 1, SubmitKind: model.SubmitKindFormal, Status: model.SubmissionDone, Verdict: model.VerdictWA, CreatedAt: start.Add(5 * time.Minute)},
		{UserId: 1, ProblemId: 1, SubmitKind: model.SubmitKindFormal, Status: model.SubmissionDone, Verdict: model.VerdictAC, CreatedAt: start.Add(15 * time.Minute)},
		{UserId: 2, ProblemId: 1, SubmitKind: model.SubmitKindFormal, Status: model.SubmissionDone, Verdict: model.VerdictAC, CreatedAt: start.Add(10 * time.Minute)},
		{UserId: 2, ProblemId: 2, SubmitKind: model.SubmitKindFormal, Status: model.SubmissionDone, Verdict: model.VerdictCE, CreatedAt: start.Add(12 * time.Minute)},
	}
	rows := BuildContestRank(subs, RankOptions{
		Mode:           model.ContestModeACM,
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
	// A 题首杀：user2 @10min 早于 user1 @15min
	fb2, fb1 := false, false
	for _, c := range rows[0].Cells {
		if c.Label == "A" {
			fb2 = c.FirstBlood
		}
	}
	for _, c := range rows[1].Cells {
		if c.Label == "A" {
			fb1 = c.FirstBlood
		}
	}
	if !fb2 || fb1 {
		t.Fatalf("want user2 first blood on A, got user2=%v user1=%v", fb2, fb1)
	}
}

func TestBuildContestRankFirstBloodTieUserId(t *testing.T) {
	start := time.Date(2026, 3, 1, 10, 0, 0, 0, time.Local)
	probs := []model.OjContestProblem{{ProblemId: 1, Label: "A", Score: 100, Sort: 0}}
	at := start.Add(10 * time.Minute)
	subs := []model.OjSubmission{
		{UserId: 3, ProblemId: 1, Status: model.SubmissionDone, Verdict: model.VerdictAC, CreatedAt: at},
		{UserId: 1, ProblemId: 1, Status: model.SubmissionDone, Verdict: model.VerdictAC, CreatedAt: at},
	}
	rows := BuildContestRank(subs, RankOptions{
		Mode:           model.ContestModeACM,
		PenaltyMinutes: 20,
		Problems:       probs,
		StartAt:        start,
		Now:            start.Add(time.Hour),
	})
	var fbUid uint64
	for _, r := range rows {
		for _, c := range r.Cells {
			if c.Label == "A" && c.FirstBlood {
				fbUid = r.UserId
			}
		}
	}
	if fbUid != 1 {
		t.Fatalf("tie AcceptedAt want smaller UserId=1 first blood, got %d", fbUid)
	}
}

func TestBuildContestRankOIAlwaysLast(t *testing.T) {
	start := time.Date(2026, 3, 1, 10, 0, 0, 0, time.Local)
	probs := []model.OjContestProblem{{ProblemId: 1, Label: "A", Score: 100, Sort: 0}}
	subs := []model.OjSubmission{
		{UserId: 1, ProblemId: 1, Status: model.SubmissionDone, Verdict: model.VerdictWA, PassCount: 5, TotalCount: 10, CreatedAt: start.Add(time.Minute)},
		{UserId: 1, ProblemId: 1, Status: model.SubmissionDone, Verdict: model.VerdictWA, PassCount: 2, TotalCount: 10, CreatedAt: start.Add(2 * time.Minute)},
	}
	// OI 固定 last，即使传入 best 也按末次 20 分
	for _, policy := range []string{model.OIScoreLast, model.OIScoreBest} {
		rows := BuildContestRank(subs, RankOptions{
			Mode:          model.ContestModeOI,
			OiScorePolicy: policy,
			Problems:      probs,
			StartAt:       start,
			Now:           start.Add(time.Hour),
		})
		if len(rows) != 1 || rows[0].Score != 20 {
			t.Fatalf("OI policy=%s want last 20 got %+v", policy, rows)
		}
	}
}

func TestBuildContestRankIOIAlwaysBest(t *testing.T) {
	start := time.Date(2026, 3, 1, 10, 0, 0, 0, time.Local)
	probs := []model.OjContestProblem{{ProblemId: 1, Label: "A", Score: 100, Sort: 0}}
	subs := []model.OjSubmission{
		{UserId: 1, ProblemId: 1, Status: model.SubmissionDone, Verdict: model.VerdictWA, PassCount: 5, TotalCount: 10, CreatedAt: start.Add(time.Minute)},
		{UserId: 1, ProblemId: 1, Status: model.SubmissionDone, Verdict: model.VerdictWA, PassCount: 2, TotalCount: 10, CreatedAt: start.Add(2 * time.Minute)},
	}
	// IOI 固定 best，即使传入 last 也按最高 50 分
	for _, policy := range []string{model.OIScoreLast, model.OIScoreBest} {
		rows := BuildContestRank(subs, RankOptions{
			Mode:          model.ContestModeIOI,
			OiScorePolicy: policy,
			Problems:      probs,
			StartAt:       start,
			Now:           start.Add(time.Hour),
		})
		if len(rows) != 1 || rows[0].Score != 50 {
			t.Fatalf("IOI policy=%s want best 50 got %+v", policy, rows)
		}
	}
}

func TestBuildContestRankHomeworkPolicy(t *testing.T) {
	start := time.Date(2026, 3, 1, 10, 0, 0, 0, time.Local)
	probs := []model.OjContestProblem{{ProblemId: 1, Label: "A", Score: 100, Sort: 0}}
	subs := []model.OjSubmission{
		{UserId: 1, ProblemId: 1, Status: model.SubmissionDone, Verdict: model.VerdictWA, PassCount: 5, TotalCount: 10, CreatedAt: start.Add(time.Minute)},
		{UserId: 1, ProblemId: 1, Status: model.SubmissionDone, Verdict: model.VerdictWA, PassCount: 2, TotalCount: 10, CreatedAt: start.Add(2 * time.Minute)},
	}
	lastRows := BuildContestRank(subs, RankOptions{
		Mode:          model.ContestModeHomework,
		OiScorePolicy: model.OIScoreLast,
		Problems:      probs,
		StartAt:       start,
		Now:           start.Add(time.Hour),
	})
	if len(lastRows) != 1 || lastRows[0].Score != 20 {
		t.Fatalf("homework last want 20 got %+v", lastRows)
	}
	bestRows := BuildContestRank(subs, RankOptions{
		Mode:          model.ContestModeHomework,
		OiScorePolicy: model.OIScoreBest,
		Problems:      probs,
		StartAt:       start,
		Now:           start.Add(time.Hour),
	})
	if len(bestRows) != 1 || bestRows[0].Score != 50 {
		t.Fatalf("homework best want 50 got %+v", bestRows)
	}
}

func TestCollectScrollRevealEvents(t *testing.T) {
	start := time.Date(2026, 3, 1, 10, 0, 0, 0, time.Local)
	end := start.Add(3 * time.Hour)
	freeze := start.Add(2 * time.Hour)
	probs := []model.OjContestProblem{{ProblemId: 1, Label: "A"}, {ProblemId: 2, Label: "B"}}
	subs := []model.OjSubmission{
		{UserId: 1, ProblemId: 1, Status: model.SubmissionDone, Verdict: model.VerdictAC, CreatedAt: start.Add(30 * time.Minute)},
		{UserId: 1, ProblemId: 2, Status: model.SubmissionDone, Verdict: model.VerdictWA, CreatedAt: freeze.Add(5 * time.Minute)},
		{UserId: 1, ProblemId: 2, Status: model.SubmissionDone, Verdict: model.VerdictAC, CreatedAt: freeze.Add(10 * time.Minute)},
		{UserId: 2, ProblemId: 1, Status: model.SubmissionDone, Verdict: model.VerdictAC, CreatedAt: freeze.Add(1 * time.Minute)},
		{UserId: 2, ProblemId: 1, Status: model.SubmissionDone, Verdict: model.VerdictCE, CreatedAt: freeze.Add(2 * time.Minute)},
	}
	ev := CollectScrollRevealEvents(subs, probs, freeze, end)
	if len(ev) != 2 {
		t.Fatalf("want 2 events got %d %+v", len(ev), ev)
	}
	if ev[0].UserId != 2 || ev[0].Label != "A" {
		t.Fatalf("first event %+v", ev[0])
	}
	if ev[1].UserId != 1 || ev[1].Label != "B" {
		t.Fatalf("second event %+v", ev[1])
	}
	if CollectScrollRevealEvents(subs, probs, time.Time{}, end) != nil {
		t.Fatal("no freeze should yield nil events")
	}
}

func TestContestRankExcludesSystemErrors(t *testing.T) {
	start := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	options := RankOptions{
		Mode: model.ContestModeACM, StartAt: start, Now: start.Add(time.Hour), PenaltyMinutes: 20,
		Problems: []model.OjContestProblem{{ProblemId: 1, Label: "A", Score: 100}},
	}
	submissions := []model.OjSubmission{
		{UserId: 1, ProblemId: 1, Status: model.SubmissionDone, Verdict: model.VerdictSE, CreatedAt: start.Add(5 * time.Minute)},
		{UserId: 1, ProblemId: 1, Status: model.SubmissionDone, Verdict: model.VerdictAC, CreatedAt: start.Add(10 * time.Minute)},
	}
	rows := BuildContestRank(submissions, options)
	if len(rows) != 1 || rows[0].Solved != 1 || rows[0].Penalty != 10 {
		t.Fatalf("system error affected ranking: %+v", rows)
	}
	submissions[0].Verdict = model.VerdictAC
	rows = BuildContestRank(submissions, options)
	if len(rows) != 1 || rows[0].Solved != 1 || rows[0].Penalty != 5 {
		t.Fatalf("recovered submission did not retain its original time: %+v", rows)
	}
}
