package similarity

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
	"strings"
	"time"
)

// Config light-similarity HTTP 客户端配置。
type Config struct {
	BaseURL   string
	AccessKey string
	Secret    string
	Timeout   time.Duration
	Enabled   bool // AuthEnabled：false 时跳过签名
}

// Client light-similarity HTTP 客户端。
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

// FileContent 提交内的单个源文件。
type FileContent struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// Submission 一次比对中的一份提交。
type Submission struct {
	Id    string        `json:"id"`
	Files []FileContent `json:"files"`
}

// JobSubmitReq 异步任务请求体。
type JobSubmitReq struct {
	Language    string       `json:"language"`
	Threshold   float64      `json:"threshold,omitempty"`
	TopK        int          `json:"top_k,omitempty"`
	OmitMatches *bool        `json:"omit_matches,omitempty"`
	Submissions []Submission `json:"submissions"`
}

// JobSubmitResp 异步提交响应。
type JobSubmitResp struct {
	Id     string `json:"id"`
	Status string `json:"status"`
}

// JobStatus 任务状态。
type JobStatus struct {
	Id               string  `json:"id"`
	Status           string  `json:"status"`
	Phase            string  `json:"phase"`
	SubmissionTotal  int     `json:"submission_total"`
	SubmissionDone   int     `json:"submission_done"`
	PairTotal        int     `json:"pair_total"`
	PairDone         int     `json:"pair_done"`
	PairCount        int     `json:"pair_count"`
	ParseErrorCount  int     `json:"parse_error_count"`
	MaxSimilarity    float64 `json:"max_similarity"`
	OutputDir        string  `json:"output_dir"`
	PairsFile        string  `json:"pairs_file"`
	ManifestFile     string  `json:"manifest_file"`
	ParseErrorsFile  string  `json:"parse_errors_file"`
	Error            string  `json:"error"`
	CreatedAt        int64   `json:"created_at"`
	UpdatedAt        int64   `json:"updated_at"`
}

type envelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// ErrTooManyJobs 对方在途任务过多（429）。
type ErrTooManyJobs struct {
	Message string
}

func (e *ErrTooManyJobs) Error() string {
	if e.Message == "" {
		return "similarity 任务过多"
	}
	return e.Message
}

// SubmitJob 提交异步比对任务。
func (c *Client) SubmitJob(ctx context.Context, req *JobSubmitReq) (*JobSubmitResp, error) {
	var out JobSubmitResp
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/jobs", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetJob 查询任务状态。
func (c *Client) GetJob(ctx context.Context, jobID string) (*JobStatus, error) {
	var out JobStatus
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/jobs/"+jobID, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetResultFile 下载结果文件（成功时为原始文件体，无包络）。
func (c *Client) GetResultFile(ctx context.Context, runID, file string) ([]byte, error) {
	path := "/api/v1/results/" + runID
	if file != "" {
		path += "?file=" + file
	}
	url := strings.TrimRight(c.cfg.BaseURL, "/") + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if c.cfg.Enabled {
		if err := signRequest(req, nil, c.cfg.AccessKey, c.cfg.Secret); err != nil {
			return nil, err
		}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	// 失败时仍可能是包络 JSON
	ct := resp.Header.Get("Content-Type")
	if strings.Contains(ct, "application/json") || looksLikeEnvelope(body) {
		var env envelope
		if err := json.Unmarshal(body, &env); err == nil && env.Code != 0 {
			return nil, fmt.Errorf("similarity code=%d msg=%s", env.Code, env.Message)
		}
	}
	return body, nil
}

func looksLikeEnvelope(body []byte) bool {
	trim := bytes.TrimSpace(body)
	return len(trim) > 0 && trim[0] == '{' && bytes.Contains(trim, []byte(`"code"`)) && bytes.Contains(trim, []byte(`"message"`))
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
	url := strings.TrimRight(c.cfg.BaseURL, "/") + path
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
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
		return fmt.Errorf("similarity 响应非 JSON: %s", truncate(string(respBody), 200))
	}
	if env.Code == 429 {
		return &ErrTooManyJobs{Message: env.Message}
	}
	if env.Code != 0 {
		return fmt.Errorf("similarity code=%d msg=%s", env.Code, env.Message)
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

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
