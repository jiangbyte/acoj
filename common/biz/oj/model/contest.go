package model

import "time"

// ContestPhase 根据状态与时间窗计算阶段。
func ContestPhase(c *OjContest, now time.Time) string {
	if c == nil {
		return "draft"
	}
	if c.Status == ContestStatusDraft {
		return "draft"
	}
	if c.Status == ContestStatusEnded || now.After(c.EndAt) {
		return "ended"
	}
	if now.Before(c.StartAt) {
		return "upcoming"
	}
	return "running"
}

// ContestFreezeAt 封榜时刻；不封榜返回零值。
func ContestFreezeAt(c *OjContest) time.Time {
	if c == nil || c.FreezeMinutes <= 0 {
		return time.Time{}
	}
	return c.EndAt.Add(-time.Duration(c.FreezeMinutes) * time.Minute)
}
