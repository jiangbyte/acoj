//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestHostBusinessFailover exercises authenticated HTTP entry points in an
// operator-provisioned deployment. The supplied fault program is non-interactive
// and must fence a single host. Its invocation is the start of the RTO window.
func TestHostBusinessFailover(t *testing.T) {
	if os.Getenv("ACOJ_TEST_HOST_FAILOVER") != "1" {
		t.Skip("make test-host-failover")
	}
	required := func(key string) string {
		t.Helper()
		value := os.Getenv(key)
		if value == "" {
			t.Fatalf("missing %s", key)
		}
		return value
	}
	gateway := strings.TrimRight(required("ACOJ_HA_PORTAL_URL"), "/")
	admin := strings.TrimRight(required("ACOJ_HA_SYSTEM_URL"), "/")
	portalAuth, adminAuth := required("ACOJ_HA_PORTAL_TOKEN"), required("ACOJ_HA_SYSTEM_TOKEN")
	fixture, contest := required("ACOJ_HA_SANDBOX_FIXTURE"), required("ACOJ_HA_CONTEST_ID")
	program := required("ACOJ_HA_FENCE_PROGRAM")
	budget := 60 * time.Second
	if value := os.Getenv("HA_RECOVERY_TARGET"); value != "" {
		var err error
		budget, err = time.ParseDuration(value)
		if err != nil {
			t.Fatal(err)
		}
	}
	httpClient := &http.Client{Timeout: 4 * time.Second}
	call := func(ctx context.Context, method, url, token string, payload map[string]any) (map[string]any, error) {
		body, _ := json.Marshal(payload)
		req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		resp, err := httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		var envelope struct {
			Code int
			Data map[string]any
		}
		err = json.NewDecoder(resp.Body).Decode(&envelope)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != 200 || envelope.Code != 200 {
			return nil, fmt.Errorf("HTTP %d, code %d", resp.StatusCode, envelope.Code)
		}
		return envelope.Data, nil
	}
	type work struct {
		endpoint, token, idField, detail string
		data                             map[string]any
		id                               string
	}
	var accepted []work
	for range 8 {
		var judge map[string]any
		if err := json.Unmarshal([]byte(fixture), &judge); err != nil {
			t.Fatal(err)
		}
		judge["request_id"] = uuid.NewString()
		similarity := map[string]any{"contest_id": contest, "request_id": uuid.NewString()}
		for _, task := range []work{
			{endpoint: gateway + "/oj/submission/create", token: portalAuth, idField: "id", detail: gateway + "/oj/submission/detail?id=", data: judge},
			{endpoint: admin + "/oj/contest/similarity/run", token: adminAuth, idField: "batch_id", detail: admin + "/oj/contest/similarity/status?contest_id=" + contest + "&batch_id=", data: similarity},
		} {
			data, err := call(t.Context(), "POST", task.endpoint, task.token, task.data)
			if err != nil {
				t.Fatal(err)
			}
			task.id, _ = data[task.idField].(string)
			if task.id == "" {
				t.Fatal("missing acknowledged ID")
			}
			accepted = append(accepted, task)
		}
	}
	start := time.Now()
	recovery, cancel := context.WithTimeout(t.Context(), budget)
	defer cancel()
	fault := exec.CommandContext(recovery, program)
	if err := fault.Run(); err != nil {
		t.Fatalf("isolate host: %v", err)
	}
	for _, ix := range []int{0, 1} {
		original := accepted[ix]
		payload := make(map[string]any, len(original.data))
		for k, v := range original.data {
			payload[k] = v
		}
		payload["request_id"] = uuid.NewString()
		for {
			if _, err := call(recovery, "POST", original.endpoint, original.token, payload); err == nil {
				break
			}
			select {
			case <-recovery.Done():
				t.Fatalf("new admissions did not recover: %v", recovery.Err())
			case <-time.After(250 * time.Millisecond):
			}
		}
	}
	t.Logf("both business admissions recovered in %s", time.Since(start))
	for _, task := range accepted {
		data, err := call(recovery, "POST", task.endpoint, task.token, task.data)
		if err != nil || data[task.idField] != task.id {
			t.Fatalf("acknowledged %s disappeared or was duplicated: %v", task.id, err)
		}
		if _, err := call(recovery, "GET", task.detail+task.id, task.token, nil); err != nil {
			t.Fatalf("cannot read %s: %v", task.id, err)
		}
	}
	t.Logf("confirmed %d/%d acknowledgements after host fencing", len(accepted), len(accepted))
}
