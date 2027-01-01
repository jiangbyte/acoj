// Package model 定义 OJ 领域模型、状态常量与路径约定。
package model

import "time"

// 题目状态。
const (
	ProblemStatusDraft     int64 = 0
	ProblemStatusPublished int64 = 1
	ProblemStatusOffline   int64 = 2
)

// 题目可见性：公开进门户题库；私有仅竞赛等业务。
const (
	ProblemVisibilityPublic  int64 = 0
	ProblemVisibilityPrivate int64 = 1
)

// 提交状态。
const (
	SubmissionPending int64 = 0
	SubmissionJudging int64 = 1
	SubmissionDone    int64 = 2
)

// 提交类型：正式测例 / 仅样例测试 / 管理端调试（正式测例但不计公开统计）。
const (
	SubmitKindFormal int64 = 0
	SubmitKindSample int64 = 1
	SubmitKindDebug  int64 = 2
)

// 沙箱支持的语言集合。
var SupportedLanguages = []string{"c", "cpp", "go"}

// Verdict 字符串（前后端统一）。
const (
	VerdictPending = "Pending"
	VerdictAC      = "AC"
	VerdictWA      = "WA"
	VerdictTLE     = "TLE"
	VerdictMLE     = "MLE"
	VerdictOLE     = "OLE"
	VerdictRE      = "RE"
	VerdictCE      = "CE"
	VerdictSE      = "SE"
)

// OjProblem 题目主表。
type OjProblem struct {
	Id               uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	ProblemKey       string     `gorm:"column:problem_key;size:64;not null;default:''"`
	Title            string     `gorm:"column:title;size:200;not null;default:''"`
	StatementFormat  string     `gorm:"column:statement_format;size:16;not null;default:markdown"`
	Description      string     `gorm:"column:description;type:text;not null"`
	InputDesc        string     `gorm:"column:input_desc;type:text;not null"`
	OutputDesc       string     `gorm:"column:output_desc;type:text;not null"`
	Hint             string     `gorm:"column:hint;type:text;not null"`
	TimeLimitMs      int64      `gorm:"column:time_limit_ms;not null;default:1000"`
	MemoryLimitMb    int64      `gorm:"column:memory_limit_mb;not null;default:256"`
	OutputLimitKb    int64      `gorm:"column:output_limit_kb;not null;default:16384"`
	Difficulty       int64      `gorm:"column:difficulty;not null;default:1"`
	Source           string     `gorm:"column:source;size:255;not null;default:''"`
	CategoryId       uint64     `gorm:"column:category_id;not null;default:0"`
	AllowedLanguages string     `gorm:"column:allowed_languages;size:64;not null;default:''"` // 空=全部；如 c,cpp,go
	Status           int64      `gorm:"column:status;not null;default:0"`                     // 0草稿 1已发布 2下线
	Visibility       int64      `gorm:"column:visibility;not null;default:0"`                 // 0公开 1私有
	SpjMode          string     `gorm:"column:spj_mode;size:16;not null;default:none"`
	CheckerObjectKey string     `gorm:"column:checker_object_key;size:512;not null;default:''"`
	SyncVersion      uint64     `gorm:"column:sync_version;not null;default:0"`
	SyncedAt         *time.Time `gorm:"column:synced_at"`
	SubmitCount      int64      `gorm:"column:submit_count;not null;default:0"`
	AcceptCount      int64      `gorm:"column:accept_count;not null;default:0"`
	CreatedBy        uint64     `gorm:"column:created_by;not null;default:0"`
	UpdatedBy        uint64     `gorm:"column:updated_by;not null;default:0"`
	CreatedAt        time.Time  `gorm:"column:created_at"`
	UpdatedAt        time.Time  `gorm:"column:updated_at"`
}

func (OjProblem) TableName() string { return "oj_problem" }

// OjSample 样例。
type OjSample struct {
	Id         uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	ProblemId  uint64    `gorm:"column:problem_id;not null;default:0"`
	InputText  string    `gorm:"column:input_text;type:text;not null"`
	OutputText string    `gorm:"column:output_text;type:text;not null"`
	Sort       int64     `gorm:"column:sort;not null;default:0"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
}

func (OjSample) TableName() string { return "oj_problem_sample" }

// OjTestcase 正式测例元数据。
type OjTestcase struct {
	Id              uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	ProblemId       uint64    `gorm:"column:problem_id;not null;default:0"`
	CaseKey         string    `gorm:"column:case_key;size:64;not null;default:''"`
	Sort            int64     `gorm:"column:sort;not null;default:0"`
	Score           int64     `gorm:"column:score;not null;default:0"`
	Enabled         int64     `gorm:"column:enabled;not null;default:1"`
	InputObjectKey  string    `gorm:"column:input_object_key;size:512;not null;default:''"`
	OutputObjectKey string    `gorm:"column:output_object_key;size:512;not null;default:''"`
	InputSize       uint64    `gorm:"column:input_size;not null;default:0"`
	OutputSize      uint64    `gorm:"column:output_size;not null;default:0"`
	InputSha256     string    `gorm:"column:input_sha256;size:64;not null;default:''"`
	OutputSha256    string    `gorm:"column:output_sha256;size:64;not null;default:''"`
	CreatedAt       time.Time `gorm:"column:created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at"`
}

func (OjTestcase) TableName() string { return "oj_problem_testcase" }

// OjCategory 题目分类。
type OjCategory struct {
	Id        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	Name      string    `gorm:"column:name;size:64;not null;default:''"`
	Sort      int64     `gorm:"column:sort;not null;default:0"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (OjCategory) TableName() string { return "oj_category" }

// OjTag 标签。
type OjTag struct {
	Id        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	Name      string    `gorm:"column:name;size:64;not null;default:''"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (OjTag) TableName() string { return "oj_tag" }

// OjProblemTag 关联。
type OjProblemTag struct {
	Id        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	ProblemId uint64    `gorm:"column:problem_id;not null;default:0"`
	TagId     uint64    `gorm:"column:tag_id;not null;default:0"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (OjProblemTag) TableName() string { return "oj_rel_problem_tag" }

// OjImportJob 导入任务。
type OjImportJob struct {
	Id           uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	Format       string    `gorm:"column:format;size:16;not null;default:''"`
	Status       int64     `gorm:"column:status;not null;default:0"`
	SuccessCount int64     `gorm:"column:success_count;not null;default:0"`
	FailCount    int64     `gorm:"column:fail_count;not null;default:0"`
	Message      string    `gorm:"column:message;size:1000;not null;default:''"`
	DetailJSON   string    `gorm:"column:detail_json;type:text;not null"`
	CreatedBy    uint64    `gorm:"column:created_by;not null;default:0"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (OjImportJob) TableName() string { return "oj_import_job" }

// 竞赛状态。
const (
	ContestStatusDraft     int64 = 0
	ContestStatusPublished int64 = 1
	ContestStatusEnded     int64 = 2
)

// 竞赛模式 / OI 计分。
const (
	ContestModeACM      = "acm"
	ContestModeOI       = "oi"
	ContestModeIOI      = "ioi"
	ContestModeHomework = "homework"
	OIScoreLast         = "last"
	OIScoreBest         = "best"
)

// 竞赛报名方式：0 公开报名；1 密码报名（仅挡报名，不挡可见性）。
const (
	ContestRegisterPublic   int64 = 0
	ContestRegisterPassword int64 = 1
)

// 竞赛可见性：0 公开；1 私有（仅已报名/被邀请可见）。
const (
	ContestVisibilityPublic  int64 = 0
	ContestVisibilityPrivate int64 = 1
)

// OjContest 竞赛。
type OjContest struct {
	Id                   uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	Title                string    `gorm:"column:title;size:200;not null;default:''"`
	Mode                 string    `gorm:"column:mode;size:16;not null;default:acm"`
	Description          string    `gorm:"column:description;type:text;not null"`
	StartAt              time.Time `gorm:"column:start_at"`
	EndAt                time.Time `gorm:"column:end_at"`
	RegisterType         int64     `gorm:"column:register_type;not null;default:0"`
	RegisterPassword     string    `gorm:"column:register_password;size:64;not null;default:''"`
	Visibility           int64     `gorm:"column:visibility;not null;default:0"` // 0公开 1私有
	FreezeMinutes        int64     `gorm:"column:freeze_minutes;not null;default:0"`
	PenaltyMinutes       int64     `gorm:"column:penalty_minutes;not null;default:20"`
	OiScorePolicy        string    `gorm:"column:oi_score_policy;size:16;not null;default:last"`
	PortalShowRank       int64     `gorm:"column:portal_show_rank;not null;default:1"`       // 门户可看榜单 0否 1是
	PortalShowSubmission int64     `gorm:"column:portal_show_submission;not null;default:1"` // 门户可看他人提交 0否 1是
	Status               int64     `gorm:"column:status;not null;default:0"`
	CreatedBy            uint64    `gorm:"column:created_by;not null;default:0"`
	UpdatedBy            uint64    `gorm:"column:updated_by;not null;default:0"`
	CreatedAt            time.Time `gorm:"column:created_at"`
	UpdatedAt            time.Time `gorm:"column:updated_at"`
}

func (OjContest) TableName() string { return "oj_contest" }

// OjContestProblem 竞赛内题目。
type OjContestProblem struct {
	Id        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	ContestId uint64    `gorm:"column:contest_id;not null;default:0"`
	ProblemId uint64    `gorm:"column:problem_id;not null;default:0"`
	Label     string    `gorm:"column:label;size:8;not null;default:''"`
	Score     int64     `gorm:"column:score;not null;default:100"`
	Sort      int64     `gorm:"column:sort;not null;default:0"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (OjContestProblem) TableName() string { return "oj_contest_problem" }

// OjContestRegistration 竞赛报名。
type OjContestRegistration struct {
	Id        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	ContestId uint64    `gorm:"column:contest_id;not null;default:0"`
	UserId    uint64    `gorm:"column:user_id;not null;default:0"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (OjContestRegistration) TableName() string { return "oj_contest_registration" }

// 竞赛公告状态。
const (
	AnnouncementStatusDraft     int64 = 0
	AnnouncementStatusPublished int64 = 1
)

// OjContestAnnouncement 竞赛公告。
type OjContestAnnouncement struct {
	Id        uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	ContestId uint64     `gorm:"column:contest_id;not null;default:0"`
	Title     string     `gorm:"column:title;size:200;not null;default:''"`
	Content   string     `gorm:"column:content;type:text;not null"`
	Status    int64      `gorm:"column:status;not null;default:0"` // 0草稿 1已发布
	PublishAt *time.Time `gorm:"column:publish_at"`
	CreatedBy uint64     `gorm:"column:created_by;not null;default:0"`
	UpdatedBy uint64     `gorm:"column:updated_by;not null;default:0"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
}

func (OjContestAnnouncement) TableName() string { return "oj_contest_announcement" }

// 竞赛提问状态。
const (
	QuestionStatusPending int64 = 0
	QuestionStatusReplied int64 = 1
)

// OjContestQuestion 竞赛提问与答疑。
type OjContestQuestion struct {
	Id           uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	ContestId    uint64     `gorm:"column:contest_id;not null;default:0"`
	UserId       uint64     `gorm:"column:user_id;not null;default:0"`
	Title        string     `gorm:"column:title;size:200;not null;default:''"`
	Content      string     `gorm:"column:content;type:text;not null"`
	ReplyContent string     `gorm:"column:reply_content;type:text;not null"`
	RepliedBy    uint64     `gorm:"column:replied_by;not null;default:0"`
	RepliedAt    *time.Time `gorm:"column:replied_at"`
	Status       int64      `gorm:"column:status;not null;default:0"` // 0待回复 1已回复
	IsPublic     int64      `gorm:"column:is_public;not null;default:0"`
	CreatedAt    time.Time  `gorm:"column:created_at"`
	UpdatedAt    time.Time  `gorm:"column:updated_at"`
}

func (OjContestQuestion) TableName() string { return "oj_contest_question" }

// OjSubmission 提交。
type OjSubmission struct {
	Id                   uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	UserId               uint64     `gorm:"column:user_id;not null;default:0"`
	ProblemId            uint64     `gorm:"column:problem_id;not null;default:0"`
	ContestId            uint64     `gorm:"column:contest_id;not null;default:0"`
	ContestProblemId     uint64     `gorm:"column:contest_problem_id;not null;default:0"`
	Language             string     `gorm:"column:language;size:16;not null;default:''"`
	SubmitKind           int64      `gorm:"column:submit_kind;not null;default:0"` // 0正式 1样例测试
	SourceCode           string     `gorm:"column:source_code;type:text;not null"`
	SourcePublic         int64      `gorm:"column:source_public;not null;default:0"` // 0私密 1公开
	Status               int64      `gorm:"column:status;not null;default:0"`
	Verdict              string     `gorm:"column:verdict;size:32;not null;default:Pending"`
	TimeMs               int64      `gorm:"column:time_ms;not null;default:0"`
	MemoryKb             int64      `gorm:"column:memory_kb;not null;default:0"`
	PassCount            int64      `gorm:"column:pass_count;not null;default:0"`
	TotalCount           int64      `gorm:"column:total_count;not null;default:0"`
	JudgeMessage         string     `gorm:"column:judge_message;size:1000;not null;default:''"`
	RequestId            *string    `gorm:"column:request_id;size:64"`
	RequestDigest        string     `gorm:"column:request_digest;size:64;not null;default:''"`
	SandboxJobId         *string    `gorm:"column:sandbox_job_id;size:64"`
	SandboxRequest       []byte     `gorm:"column:sandbox_request;type:bytea"`
	SandboxResult        []byte     `gorm:"column:sandbox_result;type:bytea"`
	SandboxFailures      int        `gorm:"column:sandbox_failures;not null;default:0"`
	SandboxRetryAt       *time.Time `gorm:"column:sandbox_retry_at"`
	SandboxDeadLetter    bool       `gorm:"column:sandbox_dead_letter;not null;default:false"`
	JudgeLeaseGeneration int64      `gorm:"column:judge_lease_generation;not null;default:0"`
	JudgeAttempt         int64      `gorm:"column:judge_attempt;not null;default:0"`
	JudgeLeaseUntil      *time.Time `gorm:"column:judge_lease_until"`
	CreatedAt            time.Time  `gorm:"column:created_at"`
	UpdatedAt            time.Time  `gorm:"column:updated_at"`
}

func (OjSubmission) TableName() string { return "oj_submission" }

// OjSubmissionCase 分点结果。
type OjSubmissionCase struct {
	Id           uint64 `gorm:"column:id;primaryKey;autoIncrement"`
	SubmissionId uint64 `gorm:"column:submission_id;not null;default:0"`
	CaseKey      string `gorm:"column:case_key;size:64;not null;default:''"`
	Verdict      string `gorm:"column:verdict;size:32;not null;default:''"`
	TimeMs       int64  `gorm:"column:time_ms;not null;default:0"`
	MemoryKb     int64  `gorm:"column:memory_kb;not null;default:0"`
	Message      string `gorm:"column:message;size:500;not null;default:''"`
}

func (OjSubmissionCase) TableName() string { return "oj_submission_case" }

// OjJudgeTask 沙箱任务映射。
type OjJudgeTask struct {
	Id            uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	SubmissionId  uint64    `gorm:"column:submission_id;not null;default:0"`
	SandboxTaskId string    `gorm:"column:sandbox_task_id;size:64;not null;default:''"`
	State         string    `gorm:"column:state;size:16;not null;default:pending"`
	OutputDir     string    `gorm:"column:output_dir;size:255;not null;default:''"`
	CasesFile     string    `gorm:"column:cases_file;size:255;not null;default:''"`
	Message       string    `gorm:"column:message;size:1000;not null;default:''"`
	CreatedAt     time.Time `gorm:"column:created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
}

func (OjJudgeTask) TableName() string { return "oj_judge_task" }

// 竞赛相似检测批次/子任务状态。
const (
	SimilarityStatusPending = "pending"
	SimilarityStatusRunning = "running"
	SimilarityStatusDone    = "done"
	SimilarityStatusFailed  = "failed"
)

// OjContestSimilarityBatch 一次「开始查重」。
type OjContestSimilarityBatch struct {
	RequestId     *string   `gorm:"column:request_id;size:64"`
	RequestDigest string    `gorm:"column:request_digest;size:64;not null;default:''"`
	Id            uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	ContestId     uint64    `gorm:"column:contest_id;not null;default:0"`
	ProblemId     uint64    `gorm:"column:problem_id;not null;default:0"` // 0=全赛
	Status        string    `gorm:"column:status;size:16;not null;default:pending"`
	Threshold     float64   `gorm:"column:threshold;not null;default:0.3"`
	RunTotal      int64     `gorm:"column:run_total;not null;default:0"`
	RunDone       int64     `gorm:"column:run_done;not null;default:0"`
	RunFailed     int64     `gorm:"column:run_failed;not null;default:0"`
	PairCount     int64     `gorm:"column:pair_count;not null;default:0"`
	MaxSimilarity float64   `gorm:"column:max_similarity;not null;default:0"`
	Message       string    `gorm:"column:message;size:1000;not null;default:''"`
	CreatedBy     uint64    `gorm:"column:created_by;not null;default:0"`
	CreatedAt     time.Time `gorm:"column:created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
}

func (OjContestSimilarityBatch) TableName() string { return "oj_contest_similarity_batch" }

// OjContestSimilarityRun 内部 (problem_id, language) 子任务。
type OjContestSimilarityRun struct {
	SourceDir     string     `gorm:"column:source_dir;size:128;not null;default:''"`
	Attempts      int        `gorm:"column:attempts;not null;default:0"`
	DueAt         *time.Time `gorm:"column:due_at"`
	Id            uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	BatchId       uint64     `gorm:"column:batch_id;not null;default:0"`
	ContestId     uint64     `gorm:"column:contest_id;not null;default:0"`
	ProblemId     uint64     `gorm:"column:problem_id;not null;default:0"`
	Language      string     `gorm:"column:language;size:16;not null;default:''"`
	Status        string     `gorm:"column:status;size:16;not null;default:pending"`
	JobId         string     `gorm:"column:job_id;size:64;not null;default:''"`
	ResultDir     string     `gorm:"column:result_dir;size:512;not null;default:''"`
	PairCount     int64      `gorm:"column:pair_count;not null;default:0"`
	MaxSimilarity float64    `gorm:"column:max_similarity;not null;default:0"`
	SummaryJSON   string     `gorm:"column:summary_json;type:text;not null"`
	ErrorMessage  string     `gorm:"column:error_message;size:1000;not null;default:''"`
	CreatedAt     time.Time  `gorm:"column:created_at"`
	UpdatedAt     time.Time  `gorm:"column:updated_at"`
}

func (OjContestSimilarityRun) TableName() string { return "oj_contest_similarity_run" }

// CaseDirRel 沙箱 test_case_dir 相对路径（正式测例）。
func CaseDirRel(problemId uint64) string {
	return "p/" + formatUint(problemId)
}

// SampleCaseDirRel 样例测试临时测例目录（按提交隔离）。
func SampleCaseDirRel(submissionId uint64) string {
	return "sample/" + formatUint(submissionId)
}

// SourceDirRel 沙箱 files_dir 相对路径（按提交隔离，源码写入 FilesRoot）。
func SourceDirRel(submissionId uint64) string {
	return "s/" + formatUint(submissionId)
}

func formatUint(v uint64) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}
