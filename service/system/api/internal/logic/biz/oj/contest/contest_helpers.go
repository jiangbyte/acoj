package contest

import (
	"strconv"
	"strings"
	"time"

	"github.com/jiangbyte/acoj/common/convert"
	"github.com/jiangbyte/acoj/common/idconvert"
	ojmodel "github.com/jiangbyte/acoj/common/oj"
	"github.com/jiangbyte/acoj/service/system/api/internal/types"
)

func parseContestTime(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, strconv.ErrSyntax
	}
	if t, err := convert.ParseLocalDateTime(raw); err == nil {
		return t, nil
	}
	return time.ParseInLocation(time.RFC3339, raw, time.Local)
}

func normalizeContestMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case ojmodel.ContestModeOI:
		return ojmodel.ContestModeOI
	case ojmodel.ContestModeIOI:
		return ojmodel.ContestModeIOI
	case ojmodel.ContestModeHomework:
		return ojmodel.ContestModeHomework
	default:
		return ojmodel.ContestModeACM
	}
}

func normalizeOiPolicy(raw string) string {
	if strings.ToLower(strings.TrimSpace(raw)) == ojmodel.OIScoreBest {
		return ojmodel.OIScoreBest
	}
	return ojmodel.OIScoreLast
}

func toContestInfo(c *ojmodel.Contest, problemCount, registerCount int64, problems []types.ContestProblemItem) types.ContestInfo {
	info := types.ContestInfo{
		Id:               idconvert.FormatID(c.Id),
		Title:            c.Title,
		Mode:             c.Mode,
		Description:      c.Description,
		StartAt:          convert.TimeToString(c.StartAt),
		EndAt:            convert.TimeToString(c.EndAt),
		RegisterType:     strconv.FormatInt(c.RegisterType, 10),
		RegisterPassword: c.RegisterPassword,
		Visibility:       strconv.FormatInt(c.Visibility, 10),
		FreezeMinutes:    strconv.FormatInt(c.FreezeMinutes, 10),
		PenaltyMinutes:   strconv.FormatInt(c.PenaltyMinutes, 10),
		OiScorePolicy:    c.OiScorePolicy,
		Status:           strconv.FormatInt(c.Status, 10),
		Phase:            ojmodel.ContestPhase(c, time.Now()),
		ProblemCount:     strconv.FormatInt(problemCount, 10),
		RegisterCount:    strconv.FormatInt(registerCount, 10),
		Problems:         problems,
		CreatedAt:        convert.TimeToString(c.CreatedAt),
		UpdatedAt:        convert.TimeToString(c.UpdatedAt),
	}
	if info.Problems == nil {
		info.Problems = []types.ContestProblemItem{}
	}
	return info
}
