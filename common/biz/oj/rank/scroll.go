package rank

import (
	"sort"
	"time"

	"github.com/jiangbyte/acoj/common/biz/oj/model"
)

// ScrollRevealEvent 封榜后揭晓的正式 AC（按时间正序）。
type ScrollRevealEvent struct {
	UserId     uint64
	ProblemId  uint64
	Label      string
	AcceptedAt time.Time
}

// CollectScrollRevealEvents 从正式提交列表提取滚榜揭晓事件：仅封榜后、终赛前的首次 AC；CE 不计。
func CollectScrollRevealEvents(subs []model.OjSubmission, problems []model.OjContestProblem, freezeAt, endAt time.Time) []ScrollRevealEvent {
	// 1. 无封榜则无需揭晓
	if freezeAt.IsZero() || len(problems) == 0 {
		return nil
	}
	labelByPid := make(map[uint64]string, len(problems))
	for _, p := range problems {
		labelByPid[p.ProblemId] = p.Label
	}

	type key struct{ uid, pid uint64 }
	seenAC := make(map[key]struct{})
	events := make([]ScrollRevealEvent, 0)

	// 2. 扫首次 AC；封榜前已 AC 的题不进 events
	for _, s := range subs {
		if s.Status != model.SubmissionDone || s.Verdict != model.VerdictAC {
			continue
		}
		if _, ok := labelByPid[s.ProblemId]; !ok {
			continue
		}
		k := key{uid: s.UserId, pid: s.ProblemId}
		if _, ok := seenAC[k]; ok {
			continue
		}
		seenAC[k] = struct{}{}
		if !s.CreatedAt.After(freezeAt) {
			continue
		}
		if s.CreatedAt.After(endAt) {
			continue
		}
		events = append(events, ScrollRevealEvent{
			UserId:     s.UserId,
			ProblemId:  s.ProblemId,
			Label:      labelByPid[s.ProblemId],
			AcceptedAt: s.CreatedAt,
		})
	}

	// 3. 按 AC 时间正序揭晓（与提交列表物理顺序解耦）
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].AcceptedAt.Equal(events[j].AcceptedAt) {
			if events[i].UserId == events[j].UserId {
				return events[i].ProblemId < events[j].ProblemId
			}
			return events[i].UserId < events[j].UserId
		}
		return events[i].AcceptedAt.Before(events[j].AcceptedAt)
	})
	return events
}
