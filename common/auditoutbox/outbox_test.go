package auditoutbox

import "testing"

func TestShouldAsyncOnlyForOrdinaryModules(t *testing.T) {
	tests := map[string]bool{
		"/api/v1/file/manage/delete": true,
		"/api/v1/notice/update":      true,
		"/api/v1/shortcut/update":    true,
		"/api/v1/user/update":        false,
		"/api/v1/auth/logout":        false,
		"/api/v1/config/update":      false,
	}
	for path, want := range tests {
		if got := ShouldAsync(path); got != want {
			t.Errorf("ShouldAsync(%q)=%v want=%v", path, got, want)
		}
	}
}
