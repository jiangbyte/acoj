package audit

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSplitModuleAction(t *testing.T) {
	cases := []struct {
		path       string
		wantModule string
		wantAction string
	}{
		{"/api/v1/user/page", "user", "page"},
		{"/api/v1/auth/password/change", "auth", "password/change"},
		{"/api/v1/auth/email/bind/confirm", "auth", "email/bind/confirm"},
		{"user/page", "user", "page"},
		{"/notice", "notice", "notice"},
		{"", "", ""},
	}
	for _, c := range cases {
		m, a := SplitModuleAction(c.path)
		if m != c.wantModule || a != c.wantAction {
			t.Fatalf("%q => (%q,%q), want (%q,%q)", c.path, m, a, c.wantModule, c.wantAction)
		}
	}
}

func TestReadBodyPreviewPreservesLargeBody(t *testing.T) {
	// 超过 maxBodyCapture 的 body 必须完整回填给 handler，不能被截断
	big := bytes.Repeat([]byte("a"), maxBodyCapture+1024)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(big))
	_ = ReadBodyPreview(req)
	raw, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != len(big) {
		t.Fatalf("body truncated: got %d want %d", len(raw), len(big))
	}
}

func TestReadBodyPreviewMaxTruncatesAndZeroKeepsBody(t *testing.T) {
	body := `{"username":"alice","note":"abcdefghijklmnopqrstuvwxyz"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader([]byte(body)))
	got := ReadBodyPreviewMax(req, 8)
	if utf8Len(got) > 8 {
		t.Fatalf("preview too long: %q", got)
	}
	raw, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != body {
		t.Fatalf("body not restored: %q", raw)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader([]byte(body)))
	if got := ReadBodyPreviewMax(req2, 0); got != "" {
		t.Fatalf("maxLen 0 should drop preview, got %q", got)
	}
	raw, err = io.ReadAll(req2.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != body {
		t.Fatalf("body not restored after zero max: %q", raw)
	}
}

func utf8Len(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}
