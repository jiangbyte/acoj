package appcfg

import "testing"

func TestAuditDefaults(t *testing.T) {
	if !DefaultAuditEnabled || !DefaultAuditLoginEnabled || !DefaultAuditParamsEnabled || !DefaultAuditReadEnabled {
		t.Fatal("audit switches should default to enabled")
	}
	if DefaultAuditParamMaxLength != 2000 {
		t.Fatalf("param max length default=%d", DefaultAuditParamMaxLength)
	}
	if KeyAuditEnabled != "audit.enabled" || KeyAuditLoginEnabled != "audit.login.enabled" {
		t.Fatal("audit keys mismatch")
	}
}
