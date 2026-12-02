package sandbox

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

// Config 沙箱客户端配置。
type Config struct {
	BaseURL   string
	AccessKey string
	Secret    string
	Timeout   time.Duration
	Enabled   bool // false 时跳过签名（本地 Auth.Enabled=false）
}

// Client light-sandbox HTTP 客户端。
type Client struct {
	cfg  Config
	http *http.Client
}

func NewClient(cfg Config) *Client {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 60 * time.Second
	}
	return &Client{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

// Limits 运行限额。
type Limits struct {
	CPUMs      int64 `json:"cpu_ms,omitempty"`
	ClockMs    int64 `json:"clock_ms,omitempty"`
	MemoryKb   int64 `json:"memory_kb,omitempty"`
	StackKb    int64 `json:"stack_kb,omitempty"`
	OutputKb   int64 `json:"output_kb,omitempty"`
	Proc       int64 `json:"proc,omitempty"`
	FileSizeKb int64 `json:"file_size_kb,omitempty"`
}

// FileContent 写入工作目录的文件。
type FileContent struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// Step 编译/运行步骤。
type Step struct {
	Name    string   `json:"name,omitempty"`
	Command []string `json:"command"`
}

// RunRequest 同步/异步请求体。
type RunRequest struct {
	Language    string        `json:"language,omitempty"`
	Files       []FileContent `json:"files,omitempty"`
	Steps       []Step        `json:"steps"`
	Artifacts   []string      `json:"artifacts,omitempty"`
	Stdin       string        `json:"stdin,omitempty"`
	TestCaseDir string        `json:"test_case_dir,omitempty"`
	StopOnFail  bool          `json:"stop_on_fail,omitempty"`
	Limits      Limits        `json:"limits"`
}

// ExecResult 单点/步骤结果。
type ExecResult struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	ExitCode   int    `json:"exit_code"`
	Signal     int    `json:"signal"`
	TimeMs     int64  `json:"time_ms"`
	WallTimeMs int64  `json:"wall_time_ms"`
	MemoryKb   int64  `json:"memory_kb"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	Message    string `json:"message"`
	OOMKilled  bool   `json:"oom_killed"`
	StdoutFile string `json:"stdout_file,omitempty"`
	StderrFile string `json:"stderr_file,omitempty"`
}

// StepResult 流水线一步。
type StepResult struct {
	Index      int          `json:"index"`
	Name       string       `json:"name"`
	Cached     bool         `json:"cached"`
	Status     string       `json:"status"`
	ExitCode   int          `json:"exit_code"`
	TimeMs     int64        `json:"time_ms"`
	WallTimeMs int64        `json:"wall_time_ms"`
	MemoryKb   int64        `json:"memory_kb"`
	Stdout     string       `json:"stdout"`
	Stderr     string       `json:"stderr"`
	Message    string       `json:"message"`
	OOMKilled  bool         `json:"oom_killed"`
	Cases      []ExecResult `json:"cases"`
}

// RunResult 运行结果。
type RunResult struct {
	Status       string       `json:"status"`
	Message      string       `json:"message"`
	CaseCount    int          `json:"case_count,omitempty"`
	CaseFinished int          `json:"case_finished,omitempty"`
	CasesFile    string       `json:"cases_file,omitempty"`
	OutputDir    string       `json:"output_dir,omitempty"`
	Steps        []StepResult `json:"steps"`
}

// TaskSubmitResp 异步提交响应。
type TaskSubmitResp struct {
	TaskID string `json:"task_id"`
	State  string `json:"state"`
}

// TaskGetResp 任务查询。
type TaskGetResp struct {
	TaskID    string     `json:"task_id"`
	State     string     `json:"state"`
	Error     string     `json:"error,omitempty"`
	CreatedAt int64      `json:"created_at"`
	UpdatedAt int64      `json:"updated_at"`
	Result    *RunResult `json:"result,omitempty"`
}

type envelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// SubmitTask 异步提交。
func (c *Client) SubmitTask(ctx context.Context, req *RunRequest) (*TaskSubmitResp, error) {
	var out TaskSubmitResp
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/tasks", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetTask 查询任务。
func (c *Client) GetTask(ctx context.Context, taskID string) (*TaskGetResp, error) {
	var out TaskGetResp
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/tasks/"+taskID, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Run 同步执行。
func (c *Client) Run(ctx context.Context, req *RunRequest) (*RunResult, error) {
	var out RunResult
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/run", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, body any, out any) error {
	var raw []byte
	var err error
	if body != nil {
		raw, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	url := stringsTrimRight(c.cfg.BaseURL, "/") + path
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.cfg.Enabled {
		if err := signRequest(req, raw, c.cfg.AccessKey, c.cfg.Secret); err != nil {
			return err
		}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var env envelope
	if err := json.Unmarshal(respBody, &env); err != nil {
		return fmt.Errorf("sandbox 响应非 JSON: %s", truncate(string(respBody), 200))
	}
	if env.Code != 0 && env.Code != 200 {
		return fmt.Errorf("sandbox code=%d msg=%s", env.Code, env.Message)
	}
	if out == nil || len(env.Data) == 0 || string(env.Data) == "null" {
		return nil
	}
	return json.Unmarshal(env.Data, out)
}

func signRequest(req *http.Request, body []byte, accessKey, secret string) error {
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	nonce, err := randomNonce(16)
	if err != nil {
		return err
	}
	bodyHash := sha256Hex(body)
	canonical := fmt.Sprintf("access_key=%s&body_sha256=%s&nonce=%s&timestamp=%s", accessKey, bodyHash, nonce, ts)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(canonical))
	sign := hex.EncodeToString(mac.Sum(nil))
	req.Header.Set("X-Access-Key", accessKey)
	req.Header.Set("X-Timestamp", ts)
	req.Header.Set("X-Nonce", nonce)
	req.Header.Set("X-Sign", sign)
	return nil
}

func sha256Hex(b []byte) string {
	if b == nil {
		b = []byte{}
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func randomNonce(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func stringsTrimRight(s, cut string) string {
	for len(s) > 0 && len(cut) > 0 && s[len(s)-1] == cut[0] {
		s = s[:len(s)-1]
	}
	return s
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// LangSteps 返回语言编译运行模板。
func LangSteps(lang string) (files []FileContent, steps []Step, artifacts []string, sourcePath string, ok bool) {
	switch lang {
	case "c":
		return nil, []Step{
			{Name: "compile", Command: []string{"gcc", "-O2", "main.c", "-o", "main"}},
			{Name: "run", Command: []string{"./main"}},
		}, []string{"main"}, "main.c", true
	case "cpp", "c++":
		return nil, []Step{
			{Name: "compile", Command: []string{"g++", "-O2", "-std=c++17", "main.cpp", "-o", "main"}},
			{Name: "run", Command: []string{"./main"}},
		}, []string{"main"}, "main.cpp", true
	case "go":
		return nil, []Step{
			{Name: "compile", Command: []string{"go", "build", "-o", "main", "main.go"}},
			{Name: "run", Command: []string{"./main"}},
		}, []string{"main"}, "main.go", true
	default:
		return nil, nil, nil, "", false
	}
}
