package auditchain

import "testing"

func TestLengthPrefixedHashAvoidsDelimiterAmbiguity(t *testing.T) {
	a := LoginRowHashV2(1, "a|b", "c", "", "success", "", "")
	b := LoginRowHashV2(1, "a", "b|c", "", "success", "", "")
	if a == b {
		t.Fatal("length-prefixed fields must not collide on delimiter boundaries")
	}
}
