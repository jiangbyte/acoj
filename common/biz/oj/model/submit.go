package model

import "strings"

const (
	// SubmitSourceProblem 练习/题库提交（contest_id=0）。
	SubmitSourceProblem = "problem"
	// SubmitSourceContest 竞赛提交（contest_id>0）。
	SubmitSourceContest = "contest"
)

/** FormatSubmitKind 提交类型对外字符串：formal / sample / debug。 */
func FormatSubmitKind(kind int64) string {
	switch kind {
	case SubmitKindSample:
		return "sample"
	case SubmitKindDebug:
		return "debug"
	default:
		return "formal"
	}
}

/** ParseSubmitKind 解析创建提交类型；非法或空回落 formal。 */
func ParseSubmitKind(raw string) int64 {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "sample", "test":
		return SubmitKindSample
	case "debug":
		return SubmitKindDebug
	default:
		return SubmitKindFormal
	}
}

/** ParseSubmitKindFilter 解析列表筛选；空/非法返回 nil（不限）。 */
func ParseSubmitKindFilter(raw string) *int64 {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "sample", "test":
		v := SubmitKindSample
		return &v
	case "formal":
		v := SubmitKindFormal
		return &v
	case "debug":
		v := SubmitKindDebug
		return &v
	default:
		return nil
	}
}

/** FormatSubmitSource 按竞赛挂载区分练习/竞赛提交。 */
func FormatSubmitSource(contestId uint64) string {
	if contestId > 0 {
		return SubmitSourceContest
	}
	return SubmitSourceProblem
}

/** ParseSubmitSourceFilter 解析来源筛选：problem|contest；空/非法返回空串（不限）。 */
func ParseSubmitSourceFilter(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case SubmitSourceProblem, "practice", "oj":
		return SubmitSourceProblem
	case SubmitSourceContest:
		return SubmitSourceContest
	default:
		return ""
	}
}

/** FormatSubmissionStatus 提交状态对外字符串。 */
func FormatSubmissionStatus(status int64) string {
	switch status {
	case SubmissionPending:
		return "pending"
	case SubmissionJudging:
		return "judging"
	case SubmissionDone:
		return "done"
	default:
		return "pending"
	}
}
