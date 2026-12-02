package privceil

import (
	"testing"

	"github.com/jiangbyte/light-gozero/common/rbac"
	rolemodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/role"
)

func TestAssertCanGrantDataScope(t *testing.T) {
	if err := AssertCanGrantDataScope(&rbac.DataScopeResult{All: true}, rolemodel.DataScopeAll); err != nil {
		t.Fatalf("all can grant all: %v", err)
	}
	if err := AssertCanGrantDataScope(&rbac.DataScopeResult{}, rolemodel.DataScopeAll); err == nil {
		t.Fatal("non-all cannot grant all")
	}
	if err := AssertCanGrantDataScope(&rbac.DataScopeResult{SelfOnly: true}, rolemodel.DataScopeDept); err != nil {
		t.Fatalf("dept grant ok: %v", err)
	}
}

func TestIsProtectedRoleCode(t *testing.T) {
	if !IsProtectedRoleCode(CodeSuperAdmin) {
		t.Fatal("super_admin protected")
	}
	if IsProtectedRoleCode("sys_admin") {
		t.Fatal("sys_admin not protected in this round")
	}
}
