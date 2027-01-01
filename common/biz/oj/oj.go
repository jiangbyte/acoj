// Package oj 对外保持原导入路径；实现按 model / repo / rank / simresult 分包。
package oj

import (
	"time"

	"github.com/jiangbyte/acoj/common/biz/oj/model"
	"github.com/jiangbyte/acoj/common/biz/oj/rank"
	"github.com/jiangbyte/acoj/common/biz/oj/repo"
	"github.com/jiangbyte/acoj/common/biz/oj/simresult"
	"gorm.io/gorm"
)

type (
	OjProblem                = model.OjProblem
	OjSample                 = model.OjSample
	OjTestcase               = model.OjTestcase
	OjCategory               = model.OjCategory
	OjTag                    = model.OjTag
	OjProblemTag             = model.OjProblemTag
	OjImportJob              = model.OjImportJob
	OjContest                = model.OjContest
	OjContestProblem         = model.OjContestProblem
	OjContestRegistration    = model.OjContestRegistration
	OjContestAnnouncement    = model.OjContestAnnouncement
	OjContestQuestion        = model.OjContestQuestion
	OjSubmission             = model.OjSubmission
	OjSubmissionCase         = model.OjSubmissionCase
	OjJudgeTask              = model.OjJudgeTask
	OjContestSimilarityBatch = model.OjContestSimilarityBatch
	OjContestSimilarityRun   = model.OjContestSimilarityRun
	Repo                     = repo.Repo
	ProblemPageFilter        = repo.ProblemPageFilter
	UserAttemptedProblem     = repo.UserAttemptedProblem
	UserAcceptedProblem      = repo.UserAcceptedProblem
	SubmissionDayCount       = repo.SubmissionDayCount
	SubmissionPageFilter     = repo.SubmissionPageFilter
	FormalACSubmission       = repo.FormalACSubmission
	RankCell                 = rank.RankCell
	RankRow                  = rank.RankRow
	RankOptions              = rank.RankOptions
	ScrollRevealEvent        = rank.ScrollRevealEvent
	SimilarityPair           = simresult.SimilarityPair
	SimilarityMatch          = simresult.SimilarityMatch
	SimilarityManifest       = simresult.SimilarityManifest
	SimilarityManifestSubmit = simresult.SimilarityManifestSubmit
	SimilarityManifestFile   = simresult.SimilarityManifestFile
	SimilarityPairBrief      = simresult.SimilarityPairBrief
)

const (
	ProblemStatusDraft     = model.ProblemStatusDraft
	ProblemStatusPublished = model.ProblemStatusPublished
	ProblemStatusOffline   = model.ProblemStatusOffline

	ProblemVisibilityPublic  = model.ProblemVisibilityPublic
	ProblemVisibilityPrivate = model.ProblemVisibilityPrivate

	SubmissionPending = model.SubmissionPending
	SubmissionJudging = model.SubmissionJudging
	SubmissionDone    = model.SubmissionDone

	SubmitKindFormal = model.SubmitKindFormal
	SubmitKindSample = model.SubmitKindSample
	SubmitKindDebug  = model.SubmitKindDebug

	VerdictPending = model.VerdictPending
	VerdictAC      = model.VerdictAC
	VerdictWA      = model.VerdictWA
	VerdictTLE     = model.VerdictTLE
	VerdictMLE     = model.VerdictMLE
	VerdictOLE     = model.VerdictOLE
	VerdictRE      = model.VerdictRE
	VerdictCE      = model.VerdictCE
	VerdictSE      = model.VerdictSE

	ContestStatusDraft     = model.ContestStatusDraft
	ContestStatusPublished = model.ContestStatusPublished
	ContestStatusEnded     = model.ContestStatusEnded

	ContestModeACM      = model.ContestModeACM
	ContestModeOI       = model.ContestModeOI
	ContestModeIOI      = model.ContestModeIOI
	ContestModeHomework = model.ContestModeHomework
	OIScoreLast         = model.OIScoreLast
	OIScoreBest         = model.OIScoreBest

	ContestRegisterPublic   = model.ContestRegisterPublic
	ContestRegisterPassword = model.ContestRegisterPassword

	ContestVisibilityPublic  = model.ContestVisibilityPublic
	ContestVisibilityPrivate = model.ContestVisibilityPrivate

	AnnouncementStatusDraft     = model.AnnouncementStatusDraft
	AnnouncementStatusPublished = model.AnnouncementStatusPublished

	QuestionStatusPending = model.QuestionStatusPending
	QuestionStatusReplied = model.QuestionStatusReplied

	SimilarityStatusPending = model.SimilarityStatusPending
	SimilarityStatusRunning = model.SimilarityStatusRunning
	SimilarityStatusDone    = model.SimilarityStatusDone
	SimilarityStatusFailed  = model.SimilarityStatusFailed

	SubmitSourceProblem = model.SubmitSourceProblem
	SubmitSourceContest = model.SubmitSourceContest
)

var SupportedLanguages = model.SupportedLanguages

func NewRepo(db *gorm.DB) *Repo { return repo.NewRepo(db) }

func ErrNotFound(msg string) error { return repo.ErrNotFound(msg) }

func CaseDirRel(problemId uint64) string { return model.CaseDirRel(problemId) }

func SampleCaseDirRel(submissionId uint64) string { return model.SampleCaseDirRel(submissionId) }

func SourceDirRel(submissionId uint64) string { return model.SourceDirRel(submissionId) }

func NormalizeLanguages(raw []string) []string { return model.NormalizeLanguages(raw) }

func ParseLanguages(csv string) []string { return model.ParseLanguages(csv) }

func JoinLanguages(langs []string) string { return model.JoinLanguages(langs) }

func LanguageAllowed(allowedCSV, lang string) bool { return model.LanguageAllowed(allowedCSV, lang) }

func EffectiveLanguages(allowedCSV string) []string { return model.EffectiveLanguages(allowedCSV) }

func FormatSubmitKind(kind int64) string { return model.FormatSubmitKind(kind) }

func ParseSubmitKind(raw string) int64 { return model.ParseSubmitKind(raw) }

func ParseSubmitKindFilter(raw string) *int64 { return model.ParseSubmitKindFilter(raw) }

func FormatSubmitSource(contestId uint64) string { return model.FormatSubmitSource(contestId) }

func ParseSubmitSourceFilter(raw string) string { return model.ParseSubmitSourceFilter(raw) }

func FormatSubmissionStatus(status int64) string { return model.FormatSubmissionStatus(status) }

func ContestPhase(c *OjContest, now time.Time) string { return model.ContestPhase(c, now) }

func ContestFreezeAt(c *OjContest) time.Time { return model.ContestFreezeAt(c) }

func BuildContestRank(subs []OjSubmission, opts RankOptions) []RankRow {
	return rank.BuildContestRank(subs, opts)
}

func CollectScrollRevealEvents(subs []OjSubmission, problems []OjContestProblem, freezeAt, endAt time.Time) []ScrollRevealEvent {
	return rank.CollectScrollRevealEvents(subs, problems, freezeAt, endAt)
}

func SimilarityResultDir(resultRoot string, contestId, batchId, problemId uint64, language string) string {
	return simresult.SimilarityResultDir(resultRoot, contestId, batchId, problemId, language)
}

func ScanSimilarityPairBriefs(dir string, fn func(SimilarityPairBrief) error) error {
	return simresult.ScanSimilarityPairBriefs(dir, fn)
}

func FindSimilarityPair(dir, a, b string) (*SimilarityPair, error) {
	return simresult.FindSimilarityPair(dir, a, b)
}

func ReadSimilarityManifest(dir string, ids ...string) (*SimilarityManifest, error) {
	return simresult.ReadSimilarityManifest(dir, ids...)
}

func ManifestSource(m *SimilarityManifest, submissionID string) string {
	return simresult.ManifestSource(m, submissionID)
}

func MapSimilarityEngineLanguage(lang string) string {
	return simresult.MapSimilarityEngineLanguage(lang)
}

func SimilaritySourceFilename(engineLang string) string {
	return simresult.SimilaritySourceFilename(engineLang)
}
