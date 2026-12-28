package core

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestClassifyExecutionOutcome(t *testing.T) {
	exitErr := commandExitError(t, 7)

	tests := []struct {
		name       string
		in         executionOutcomeInput
		wantStatus string
		wantScore  float64
		wantCode   int
		wantMsg    string
	}{
		{
			name: "oom killed",
			in: executionOutcomeInput{
				OOMKilled:     true,
				TestCaseScore: 20,
			},
			wantStatus: "MEMORY_LIMIT_EXCEEDED",
			wantScore:  0,
		},
		{
			name: "memory limit exceeded",
			in: executionOutcomeInput{
				MemoryBytes:      2 << 20,
				MemoryLimitBytes: 1 << 20,
				TestCaseScore:    20,
			},
			wantStatus: "MEMORY_LIMIT_EXCEEDED",
			wantScore:  0,
		},
		{
			name: "time limit exceeded",
			in: executionOutcomeInput{
				CPUTime:       1500 * time.Millisecond,
				TimeLimit:     1000 * time.Millisecond,
				TestCaseScore: 20,
			},
			wantStatus: "TIME_LIMIT_EXCEEDED",
			wantScore:  0,
		},
		{
			name: "output limit exceeded",
			in: executionOutcomeInput{
				StdoutTruncated:  true,
				StdoutWritten:    2097153,
				OutputLimitBytes: 2097152,
				TestCaseScore:    20,
			},
			wantStatus: "OUTPUT_LIMIT_EXCEEDED",
			wantScore:  0,
			wantMsg:    "output truncated",
		},
		{
			name: "runtime error keeps stderr",
			in: executionOutcomeInput{
				CmdErr:        exitErr,
				Stderr:        "Traceback (most recent call last):\nIndexError: list index out of range",
				TestCaseScore: 20,
			},
			wantStatus: "RUNTIME_ERROR",
			wantScore:  0,
			wantCode:   7,
			wantMsg:    "IndexError",
		},
		{
			name: "runtime error falls back to command error",
			in: executionOutcomeInput{
				CmdErr:        errors.New("exit status 1"),
				TestCaseScore: 20,
			},
			wantStatus: "RUNTIME_ERROR",
			wantScore:  0,
			wantCode:   1,
			wantMsg:    "exit status 1",
		},
		{
			name: "normal exit ignores stderr warning",
			in: executionOutcomeInput{
				CmdErr:        nil,
				Stderr:        "warning: deprecated call",
				TestCaseScore: 20,
			},
			wantStatus: "RUN_SUCCESS",
			wantScore:  20,
			wantCode:   0,
		},
		{
			name: "normal success",
			in: executionOutcomeInput{
				TestCaseScore: 20,
			},
			wantStatus: "RUN_SUCCESS",
			wantScore:  20,
			wantCode:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyExecutionOutcome(tt.in)
			if got.Status != tt.wantStatus {
				t.Fatalf("Status = %q, want %q", got.Status, tt.wantStatus)
			}
			if got.Score != tt.wantScore {
				t.Fatalf("Score = %v, want %v", got.Score, tt.wantScore)
			}
			if got.ExitCode != tt.wantCode {
				t.Fatalf("ExitCode = %d, want %d", got.ExitCode, tt.wantCode)
			}
			if tt.wantMsg == "" {
				if got.Message != "" {
					t.Fatalf("Message = %q, want empty", got.Message)
				}
			} else if !strings.Contains(got.Message, tt.wantMsg) {
				t.Fatalf("Message = %q, want substring %q", got.Message, tt.wantMsg)
			}
		})
	}
}
