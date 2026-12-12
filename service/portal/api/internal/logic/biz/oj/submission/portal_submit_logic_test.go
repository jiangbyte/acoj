package submission

import (
	"testing"

	ojmodel "github.com/jiangbyte/acoj/common/biz/oj"
)

func TestResolveSourcePublic(t *testing.T) {
	tests := []struct {
		name      string
		kind      int64
		contestId uint64
		raw       string
		want      int64
		wantErr   bool
	}{
		{name: "practice formal defaults public", kind: ojmodel.SubmitKindFormal, want: 1},
		{name: "practice formal explicit private", kind: ojmodel.SubmitKindFormal, raw: "0", want: 0},
		{name: "practice sample forced private", kind: ojmodel.SubmitKindSample, raw: "1", want: 0},
		{name: "contest formal forced private", kind: ojmodel.SubmitKindFormal, contestId: 1, raw: "1", want: 0},
		{name: "invalid value rejected", kind: ojmodel.SubmitKindFormal, raw: "yes", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveSourcePublic(tt.kind, tt.contestId, tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}
