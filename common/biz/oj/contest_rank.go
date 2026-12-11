package oj

import (
	"sort"
	"time"
)

// RankCell 单题格子。
type RankCell struct {
	Label      string
	Score      int64
	Attempts   int64
	Penalty    int64
	AcceptedAt time.Time
	Verdict    string
	FirstBlood bool
}

// RankRow 榜单行。
type RankRow struct {
	UserId  uint64
	Solved  int64
	Penalty int64
	Score   int64
	Cells   []RankCell
}

// RankOptions 计分选项。
type RankOptions struct {
	Mode           string
	PenaltyMinutes int64
	OiScorePolicy  string
	Problems       []OjContestProblem
	StartAt        time.Time
	FreezeAt       time.Time
	// ViewerUserId>0 且封榜时：该用户可见自己最新结果，他人冻结到 FreezeAt
	ViewerUserId uint64
	Now          time.Time
}

// effectiveScorePolicy 按赛制锁定计分策略：OI=last、IOI=best、作业沿用配置。
func effectiveScorePolicy(mode, policy string) string {
	switch mode {
	case ContestModeIOI:
		return OIScoreBest
	case ContestModeOI:
		return OIScoreLast
	case ContestModeHomework:
		if policy == OIScoreBest {
			return OIScoreBest
		}
		return OIScoreLast
	default:
		return OIScoreLast
	}
}

// BuildContestRank 内存计分：一次提交列表 + 题目绑定，禁止 N+1。
func BuildContestRank(subs []OjSubmission, opts RankOptions) []RankRow {
	if len(opts.Problems) == 0 {
		return nil
	}
	problemOrder := make([]uint64, 0, len(opts.Problems))
	labelByPid := make(map[uint64]string, len(opts.Problems))
	scoreByPid := make(map[uint64]int64, len(opts.Problems))
	for _, p := range opts.Problems {
		problemOrder = append(problemOrder, p.ProblemId)
		labelByPid[p.ProblemId] = p.Label
		scoreByPid[p.ProblemId] = p.Score
	}

	type perProblem struct {
		attempts   int64
		failBefore int64
		accepted   bool
		acceptedAt time.Time
		score      int64
		verdict    string
		lastScore  int64
		bestScore  int64
		hasSubmit  bool
	}
	type userBag struct {
		byProblem map[uint64]*perProblem
	}
	users := map[uint64]*userBag{}

	// 封榜：到达封榜点后对非本人隐藏之后提交；结束后由调用方清 FreezeAt 解封
	frozen := !opts.FreezeAt.IsZero() && !opts.Now.Before(opts.FreezeAt)
	scorePolicy := effectiveScorePolicy(opts.Mode, opts.OiScorePolicy)

	for _, s := range subs {
		if s.Status != SubmissionDone {
			continue
		}
		visible := s
		if frozen && opts.ViewerUserId != s.UserId && s.CreatedAt.After(opts.FreezeAt) {
			continue
		}
		u := users[visible.UserId]
		if u == nil {
			u = &userBag{byProblem: map[uint64]*perProblem{}}
			users[visible.UserId] = u
		}
		pp := u.byProblem[visible.ProblemId]
		if pp == nil {
			pp = &perProblem{}
			u.byProblem[visible.ProblemId] = pp
		}
		pp.hasSubmit = true
		switch opts.Mode {
		case ContestModeACM:
			// 1. 已 AC 后忽略后续；CE 不计尝试与罚时
			if pp.accepted {
				continue
			}
			if visible.Verdict == VerdictCE {
				pp.verdict = VerdictCE
				continue
			}
			pp.attempts++
			if visible.Verdict == VerdictAC {
				pp.accepted = true
				pp.acceptedAt = visible.CreatedAt
				pp.verdict = VerdictAC
				pp.failBefore = pp.attempts - 1
			} else {
				pp.verdict = visible.Verdict
			}
		default: // OI / IOI / homework：测点折分
			score := oiSubmissionScore(visible, scoreByPid[visible.ProblemId])
			pp.attempts++
			pp.lastScore = score
			if score > pp.bestScore {
				pp.bestScore = score
			}
			if scorePolicy == OIScoreBest {
				pp.score = pp.bestScore
			} else {
				pp.score = pp.lastScore
			}
			pp.verdict = visible.Verdict
			if visible.Verdict == VerdictAC {
				pp.accepted = true
				if pp.acceptedAt.IsZero() {
					pp.acceptedAt = visible.CreatedAt
				}
			}
		}
	}

	rows := make([]RankRow, 0, len(users))
	for uid, u := range users {
		row := RankRow{UserId: uid, Cells: make([]RankCell, 0, len(problemOrder))}
		for _, pid := range problemOrder {
			cell := RankCell{Label: labelByPid[pid]}
			pp := u.byProblem[pid]
			if pp != nil {
				cell.Attempts = pp.attempts
				cell.Verdict = pp.verdict
				cell.AcceptedAt = pp.acceptedAt
				if opts.Mode == ContestModeACM {
					if pp.accepted {
						mins := int64(pp.acceptedAt.Sub(opts.StartAt).Minutes())
						if mins < 0 {
							mins = 0
						}
						pen := mins + opts.PenaltyMinutes*pp.failBefore
						cell.Penalty = pen
						cell.Score = 1
						row.Solved++
						row.Penalty += pen
					}
				} else {
					cell.Score = pp.score
					row.Score += pp.score
					if pp.accepted {
						row.Solved++
					}
					if !pp.acceptedAt.IsZero() {
						mins := int64(pp.acceptedAt.Sub(opts.StartAt).Minutes())
						if mins < 0 {
							mins = 0
						}
						row.Penalty += mins
					}
				}
			}
			row.Cells = append(row.Cells, cell)
		}
		rows = append(rows, row)
	}

	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if opts.Mode == ContestModeACM {
			if a.Solved != b.Solved {
				return a.Solved > b.Solved
			}
			if a.Penalty != b.Penalty {
				return a.Penalty < b.Penalty
			}
			return a.UserId < b.UserId
		}
		// 分制：总分优先，用时（Penalty 存首 AC 分钟和）作并列
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		if a.Penalty != b.Penalty {
			return a.Penalty < b.Penalty
		}
		return a.UserId < b.UserId
	})
	markFirstBlood(rows)
	return rows
}

// markFirstBlood 按题标记最早 AC（AcceptedAt）；并列取 UserId 更小。
func markFirstBlood(rows []RankRow) {
	type hit struct {
		ri, ci int
		at     time.Time
		uid    uint64
	}
	best := map[string]hit{}
	for ri := range rows {
		for ci := range rows[ri].Cells {
			c := rows[ri].Cells[ci]
			if c.AcceptedAt.IsZero() {
				continue
			}
			prev, ok := best[c.Label]
			if !ok || c.AcceptedAt.Before(prev.at) || (c.AcceptedAt.Equal(prev.at) && rows[ri].UserId < prev.uid) {
				best[c.Label] = hit{ri: ri, ci: ci, at: c.AcceptedAt, uid: rows[ri].UserId}
			}
		}
	}
	for _, h := range best {
		rows[h.ri].Cells[h.ci].FirstBlood = true
	}
}

// oiSubmissionScore 按通过测点比例折算题目分值。
func oiSubmissionScore(s OjSubmission, problemScore int64) int64 {
	if problemScore <= 0 {
		problemScore = 100
	}
	if s.Verdict == VerdictAC {
		return problemScore
	}
	if s.TotalCount <= 0 {
		return 0
	}
	return problemScore * s.PassCount / s.TotalCount
}
