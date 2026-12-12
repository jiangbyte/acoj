package perm

import "regexp"

// 权限码三段式：{模块}:{资源}:{动作}，段内多单词用 _
const Pattern = `^[a-z]+(_[a-z]+)*:[a-z]+(_[a-z]+)*:[a-z]+(_[a-z]+)*$`

var codeRegexp = regexp.MustCompile(Pattern)

const (
	SystemOrgCreate = "system:org:create"
	SystemOrgUpdate = "system:org:update"
	SystemOrgDelete = "system:org:delete"
	SystemOrgDetail = "system:org:detail"
	SystemOrgPage   = "system:org:page"
	SystemOrgTree   = "system:org:tree"

	SystemUserCreate      = "system:user:create"
	SystemUserUpdate      = "system:user:update"
	SystemUserDelete      = "system:user:delete"
	SystemUserDetail      = "system:user:detail"
	SystemUserPage        = "system:user:page"
	SystemUserBindRoles   = "system:user:bind_roles"
	SystemUserUnbindRoles = "system:user:unbind_roles"
	SystemUserResources   = "system:user:resources"

	SystemRoleCreate          = "system:role:create"
	SystemRoleUpdate          = "system:role:update"
	SystemRoleDelete          = "system:role:delete"
	SystemRoleDetail          = "system:role:detail"
	SystemRolePage            = "system:role:page"
	SystemRoleBindResources   = "system:role:bind_resources"
	SystemRoleUnbindResources = "system:role:unbind_resources"

	SystemResourceCreate = "system:resource:create"
	SystemResourceUpdate = "system:resource:update"
	SystemResourceDelete = "system:resource:delete"
	SystemResourceDetail = "system:resource:detail"
	SystemResourcePage   = "system:resource:page"
	SystemResourceList   = "system:resource:list"
	SystemResourceTree   = "system:resource:tree"

	SystemAuditLoginPage   = "system:audit:login_page"
	SystemAuditOperPage    = "system:audit:oper_page"
	SystemAuditLoginExport = "system:audit:login_export"
	SystemAuditOperExport  = "system:audit:oper_export"
	SystemAuditIntegrity   = "system:audit:integrity"

	SystemUserUnlock = "system:user:unlock"

	SystemConfigPage   = "system:config:page"
	SystemConfigDetail = "system:config:detail"
	SystemConfigUpdate = "system:config:update"

	SystemSecurityConfigPage   = "system:security_config:page"
	SystemSecurityConfigUpdate = "system:security_config:update"

	SystemDictCreate = "system:dict:create"
	SystemDictUpdate = "system:dict:update"
	SystemDictDelete = "system:dict:delete"
	SystemDictDetail = "system:dict:detail"
	SystemDictPage   = "system:dict:page"

	SystemNoticeCreate = "system:notice:create"
	SystemNoticeUpdate = "system:notice:update"
	SystemNoticeDelete = "system:notice:delete"
	SystemNoticeDetail = "system:notice:detail"
	SystemNoticePage   = "system:notice:page"

	SystemFileUpload      = "system:file:upload"
	SystemFilePage        = "system:file:page"
	SystemFileDetail      = "system:file:detail"
	SystemFileDelete      = "system:file:delete"
	SystemFileDownloadURL = "system:file:download_url"

	BizUserCreate = "biz:user:create"
	BizUserUpdate = "biz:user:update"
	BizUserDelete = "biz:user:delete"
	BizUserDetail = "biz:user:detail"
	BizUserPage   = "biz:user:page"

	OjProblemCreate     = "oj:problem:create"
	OjProblemUpdate     = "oj:problem:update"
	OjProblemDelete     = "oj:problem:delete"
	OjProblemDetail     = "oj:problem:detail"
	OjProblemPage       = "oj:problem:page"
	OjProblemImport     = "oj:problem:import"
	OjTestcasePage      = "oj:testcase:page"
	OjTestcaseUpload    = "oj:testcase:upload"
	OjTestcaseDelete    = "oj:testcase:delete"
	OjTestcaseSync      = "oj:testcase:sync"
	OjSubmissionPage    = "oj:submission:page"
	OjSubmissionDetail  = "oj:submission:detail"
	OjSubmissionRejudge = "oj:submission:rejudge"
	OjCategoryCreate    = "oj:category:create"
	OjCategoryUpdate    = "oj:category:update"
	OjCategoryDelete    = "oj:category:delete"
	OjCategoryPage      = "oj:category:page"
	OjTagCreate         = "oj:tag:create"
	OjTagUpdate         = "oj:tag:update"
	OjTagDelete         = "oj:tag:delete"
	OjTagPage           = "oj:tag:page"

	OjContestPage         = "oj:contest:page"
	OjContestDetail       = "oj:contest:detail"
	OjContestCreate       = "oj:contest:create"
	OjContestUpdate       = "oj:contest:update"
	OjContestDelete       = "oj:contest:delete"
	OjContestPublish      = "oj:contest:publish"
	OjContestProblemBind  = "oj:contest:problem-bind"
	OjContestRegistration = "oj:contest:registration"
	OjContestRank         = "oj:contest:rank"
	OjContestEnd          = "oj:contest:end"

	SystemSessionPage   = "system:session:page"
	SystemSessionStats  = "system:session:stats"
	SystemSessionTokens = "system:session:tokens"
	SystemSessionKick   = "system:session:kick"

	// 运营面板权限码。
	OpsSandboxNodes     = "ops:sandbox:nodes"
	OpsSandboxQueue     = "ops:sandbox:queue"
	OpsSandboxOverview  = "ops:sandbox:overview"
	OpsSimilarityNodes  = "ops:similarity:nodes"
	OpsSimilarityQueue  = "ops:similarity:queue"
	OpsSimilarityMetric = "ops:similarity:metric"
	OpsSystemOverview   = "ops:system:overview"
	OpsSystemAlertPage  = "ops:system:alert_page"
	OpsSystemAlertAck   = "ops:system:alert_ack"
)

// Valid 校验权限码格式。
func Valid(code string) bool {
	return codeRegexp.MatchString(code)
}
