package client

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type apiEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

func New(baseURL, token string) *Client {
	addr := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if addr == "" {
		addr = "http://127.0.0.1:8080"
	}
	return &Client{
		baseURL:    addr,
		token:      token,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) SetToken(token string) {
	c.token = token
}

func (c *Client) Do(method, path string, query map[string]string, body any, out any) error {
	endpoint := c.baseURL + path
	if len(query) > 0 {
		q := url.Values{}
		for k, v := range query {
			if v != "" {
				q.Set(k, v)
			}
		}
		if enc := q.Encode(); enc != "" {
			endpoint += "?" + enc
		}
	}

	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(method, endpoint, reader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	rawResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("http %d: %s", resp.StatusCode, string(rawResp))
	}

	var env apiEnvelope
	if err := json.Unmarshal(rawResp, &env); err != nil {
		return fmt.Errorf("invalid json response: %w", err)
	}
	if env.Code != 200 {
		return fmt.Errorf("api error (code=%d): %s", env.Code, env.Message)
	}
	if out != nil && len(env.Data) > 0 {
		return json.Unmarshal(env.Data, out)
	}
	return nil
}

// --- Auth ---

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func (c *Client) Login(username, password string) (string, error) {
	var ch struct {
		Nonce string `json:"nonce"`
	}
	if err := c.Do(http.MethodGet, "/api/v1/auth/challenge", nil, nil, &ch); err != nil {
		return "", err
	}
	passHash := sha256Hex(username + ":" + password)
	proof := sha256Hex(passHash + ":" + ch.Nonce)

	var data struct {
		Token string `json:"token"`
	}
	err := c.Do(http.MethodPost, "/api/v1/auth/login", nil, map[string]string{
		"username":      username,
		"nonce":         ch.Nonce,
		"password_hash": proof,
	}, &data)
	return data.Token, err
}

func (c *Client) Logout() error {
	return c.Do(http.MethodPost, "/api/v1/auth/logout", nil, nil, nil)
}

func (c *Client) WhoAmI() (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodGet, "/api/v1/auth/query_current_user", nil, nil, &out)
}

// --- MigrationTask ---

func (c *Client) ListTasks() ([]map[string]any, error) {
	var out []map[string]any
	return out, c.Do(http.MethodGet, "/api/v1/migration_task/list_all", nil, nil, &out)
}

func (c *Client) ListTasksPage(keyword string, page, pageSize int) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodGet, "/api/v1/migration_task/list", map[string]string{
		"migration_key": keyword,
		"page":          fmt.Sprintf("%d", page),
		"page_size":     fmt.Sprintf("%d", pageSize),
	}, nil, &out)
}

func (c *Client) GetTask(key string) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/migration_task/query", nil, map[string]any{"migration_key": key}, &out)
}

func (c *Client) CreateTask(key string, status int, desc string) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/migration_task/create", nil, map[string]any{
		"migration_key": key,
		"status":        status,
		"description":   desc,
	}, &out)
}

func (c *Client) UpdateTask(key string, status int, desc string) (map[string]any, error) {
	var out map[string]any
	body := map[string]any{
		"migration_key": key,
		"description":   desc,
	}
	if status > 0 {
		body["status"] = status
	}
	return out, c.Do(http.MethodPost, "/api/v1/migration_task/update", nil, body, &out)
}

func (c *Client) UpdateTaskStatus(key string, status int) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/migration_task/update_status", nil, map[string]any{
		"migration_key": key,
		"status":        status,
	}, &out)
}

func (c *Client) DeleteTask(key string) error {
	return c.Do(http.MethodPost, "/api/v1/migration_task/delete", nil, map[string]any{"migration_key": key}, nil)
}

// --- GrayRule ---

func (c *Client) ListGrayRules(key string) ([]map[string]any, error) {
	var out []map[string]any
	return out, c.Do(http.MethodGet, "/api/v1/gray_rule/list", map[string]string{"migration_key": key}, nil, &out)
}

func (c *Client) CreateGrayRule(key, ruleType, ruleValue string, enable bool) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/gray_rule/create", nil, map[string]any{
		"migration_key": key,
		"rule_type":     ruleType,
		"rule_value":    ruleValue,
		"enable":        enable,
	}, &out)
}

func (c *Client) UpdateGrayRule(key, ruleID, ruleType, ruleValue string, enable bool) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/gray_rule/update", nil, map[string]any{
		"migration_key": key,
		"rule_id":       ruleID,
		"rule_type":     ruleType,
		"rule_value":    ruleValue,
		"enable":        enable,
	}, &out)
}

func (c *Client) UpdateGrayRuleEnable(key, ruleID string, enable bool) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/gray_rule/update_enable", nil, map[string]any{
		"migration_key": key,
		"rule_id":       ruleID,
		"enable":        enable,
	}, &out)
}

func (c *Client) DeleteGrayRule(key, ruleID string) error {
	return c.Do(http.MethodPost, "/api/v1/gray_rule/delete", nil, map[string]any{
		"migration_key": key,
		"rule_id":       ruleID,
	}, nil)
}

// --- DiffRule ---

func (c *Client) ListDiffRules(key string) ([]map[string]any, error) {
	var out []map[string]any
	return out, c.Do(http.MethodGet, "/api/v1/diff_rule/list", map[string]string{"migration_key": key}, nil, &out)
}

func (c *Client) CreateDiffRule(key, ruleType, fieldPath, ruleValue string, weight int, enable bool) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/diff_rule/create", nil, map[string]any{
		"migration_key": key,
		"rule_type":     ruleType,
		"field_path":    fieldPath,
		"rule_value":    ruleValue,
		"weight":        weight,
		"enable":        enable,
	}, &out)
}

func (c *Client) UpdateDiffRule(key, ruleID, ruleType, fieldPath, ruleValue string, weight int, enable bool) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/diff_rule/update", nil, map[string]any{
		"migration_key": key,
		"rule_id":       ruleID,
		"rule_type":     ruleType,
		"field_path":    fieldPath,
		"rule_value":    ruleValue,
		"weight":        weight,
		"enable":        enable,
	}, &out)
}

func (c *Client) UpdateDiffRuleEnable(key, ruleID string, enable bool) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/diff_rule/update_enable", nil, map[string]any{
		"migration_key": key,
		"rule_id":       ruleID,
		"enable":        enable,
	}, &out)
}

func (c *Client) DeleteDiffRule(key, ruleID string) error {
	return c.Do(http.MethodPost, "/api/v1/diff_rule/delete", nil, map[string]any{
		"migration_key": key,
		"rule_id":       ruleID,
	}, nil)
}

// --- DiffRecord ---

func (c *Client) ListDiffRecords(key, traceID, hasDiff string, page, pageSize int) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodGet, "/api/v1/diff_record/list", map[string]string{
		"migration_key": key,
		"trace_id":      traceID,
		"has_diff":      hasDiff,
		"page":          fmt.Sprintf("%d", page),
		"page_size":     fmt.Sprintf("%d", pageSize),
	}, nil, &out)
}

func (c *Client) DiffRecordDetail(id int64) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodGet, "/api/v1/diff_record/detail", map[string]string{"id": fmt.Sprintf("%d", id)}, nil, &out)
}

func (c *Client) DiffStatistics(key, startTime, endTime string) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodGet, "/api/v1/diff_record/statistics", map[string]string{
		"migration_key": key,
		"start_time":    startTime,
		"end_time":      endTime,
	}, nil, &out)
}

// --- AlertRule ---

func (c *Client) ListAlertRules(key string) ([]map[string]any, error) {
	var out []map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/alert-rules/list", nil, map[string]any{"migration_key": key}, &out)
}

func (c *Client) CreateAlertRule(key, name, channel, templateKey string, receivers []string, enable bool) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/alert-rules/create", nil, map[string]any{
		"migration_key": key,
		"name":          name,
		"channel":       channel,
		"template_key":  templateKey,
		"receivers":     receivers,
		"enable":        enable,
	}, &out)
}

func (c *Client) UpdateAlertRule(key, ruleID, name, channel, templateKey string, receivers []string, enable bool) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/alert-rules/update", nil, map[string]any{
		"migration_key": key,
		"rule_id":       ruleID,
		"name":          name,
		"channel":       channel,
		"template_key":  templateKey,
		"receivers":     receivers,
		"enable":        enable,
	}, &out)
}

func (c *Client) UpdateAlertRuleEnable(key, ruleID string, enable bool) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/alert-rules/update-enable", nil, map[string]any{
		"migration_key": key,
		"rule_id":       ruleID,
		"enable":        enable,
	}, &out)
}

func (c *Client) DeleteAlertRule(key, ruleID string) error {
	return c.Do(http.MethodPost, "/api/v1/alert-rules/delete", nil, map[string]any{
		"migration_key": key,
		"rule_id":       ruleID,
	}, nil)
}

// --- AlertTemplate ---

func (c *Client) ListAlertTemplates() ([]map[string]any, error) {
	var out []map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/alert-templates/list", nil, map[string]any{}, &out)
}

func (c *Client) CreateAlertTemplate(templateKey, name, channel, template string) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/alert-templates/create", nil, map[string]any{
		"template_key": templateKey,
		"name":         name,
		"channel":      channel,
		"template":     template,
	}, &out)
}

func (c *Client) UpdateAlertTemplate(templateKey, name, channel, template string) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/alert-templates/update", nil, map[string]any{
		"template_key": templateKey,
		"name":         name,
		"channel":      channel,
		"template":     template,
	}, &out)
}

// --- SDKToken ---

// ListSDKTokens 获取全部线上服务 SDK 凭证列表（仅包含脱敏前缀）。
func (c *Client) ListSDKTokens() ([]map[string]any, error) {
	var out []map[string]any
	return out, c.Do(http.MethodGet, "/api/v1/sdk_token/list", nil, nil, &out)
}

// CreateSDKToken 为线上服务签发新的 SDK 凭证，一次性返回明文令牌。
func (c *Client) CreateSDKToken(name, description, expiresAt string) (map[string]any, error) {
	var out map[string]any
	body := map[string]any{
		"name":        name,
		"description": description,
	}
	if expiresAt != "" {
		body["expires_at"] = expiresAt
	}
	return out, c.Do(http.MethodPost, "/api/v1/sdk_token/create", nil, body, &out)
}

// UpdateSDKTokenEnable 启用或停用指定的 SDK 凭证。
func (c *Client) UpdateSDKTokenEnable(tokenID string, enable bool) (map[string]any, error) {
	var out map[string]any
	return out, c.Do(http.MethodPost, "/api/v1/sdk_token/update_enable", nil, map[string]any{
		"token_id": tokenID,
		"enable":   enable,
	}, &out)
}

// DeleteSDKToken 永久吊销并删除指定的 SDK 凭证。
func (c *Client) DeleteSDKToken(tokenID string) error {
	return c.Do(http.MethodPost, "/api/v1/sdk_token/delete", nil, map[string]any{
		"token_id": tokenID,
	}, nil)
}
