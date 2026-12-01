package idconvert

import "testing"

func TestParseIDsPreservesNil(t *testing.T) {
	got, err := ParseIDs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatalf("nil in => nil out, got %#v", got)
	}
}

func TestParseIDsEmptySlice(t *testing.T) {
	got, err := ParseIDs([]string{})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("empty in => empty non-nil, got %#v", got)
	}
}
