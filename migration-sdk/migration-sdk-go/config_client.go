package migration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultFailureBackoff = 5 * time.Second
	maxConfigBodyBytes    = 4 << 20 // 限制配置响应体最大 4MB，防止异常大包耗尽内存
)

// ConfigClient 定义拉取迁移任务阶段与灰度规则的客户端接口。
type ConfigClient interface {
	GetTask(migrationKey string) (*MigrationTask, error)
	GetGrayRules(migrationKey string) ([]GrayRule, error)
	Close() error
}

type apiResult[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

// HTTPConfigClient 通过 HTTP 调用 migration-server 的 /api/internal/sdk/* 接口。
type HTTPConfigClient struct {
	baseURL       string
	internalToken string
	httpClient    *http.Client
}

// NewHTTPConfigClient 创建带连接池的 HTTP 配置客户端。
func NewHTTPConfigClient(address, internalToken string, timeout time.Duration) *HTTPConfigClient {
	addr := strings.TrimRight(strings.TrimSpace(address), "/")
	if addr == "" {
		addr = "http://localhost:8080"
	}
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	transport := &http.Transport{
		MaxIdleConns:        64,
		MaxIdleConnsPerHost: 32,
		IdleConnTimeout:     60 * time.Second,
	}
	return &HTTPConfigClient{
		baseURL:       addr,
		internalToken: internalToken,
		httpClient:    &http.Client{Timeout: timeout, Transport: transport},
	}
}

// GetTask 按 migration_key 查询迁移任务当前阶段。
func (c *HTTPConfigClient) GetTask(migrationKey string) (*MigrationTask, error) {
	body, err := json.Marshal(map[string]string{"migration_key": migrationKey})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/internal/sdk/migration_task/query", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.internalToken != "" {
		req.Header.Set("X-Internal-Token", c.internalToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxConfigBodyBytes))
	if err != nil {
		return nil, err
	}
	var parsed apiResult[MigrationTask]
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	if parsed.Code != 200 {
		return nil, fmt.Errorf("config query failed: code=%d msg=%s", parsed.Code, parsed.Message)
	}
	return &parsed.Data, nil
}

// GetGrayRules 按 migration_key 拉取灰度规则列表。
func (c *HTTPConfigClient) GetGrayRules(migrationKey string) ([]GrayRule, error) {
	endpoint := c.baseURL + "/api/internal/sdk/gray_rule/list?migration_key=" + url.QueryEscape(migrationKey)
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if c.internalToken != "" {
		req.Header.Set("X-Internal-Token", c.internalToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxConfigBodyBytes))
	if err != nil {
		return nil, err
	}
	var parsed apiResult[[]GrayRule]
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	if parsed.Code != 200 {
		return nil, fmt.Errorf("gray rules query failed: code=%d msg=%s", parsed.Code, parsed.Message)
	}
	if parsed.Data == nil {
		return []GrayRule{}, nil
	}
	return parsed.Data, nil
}

// Close 释放底层 HTTP 空闲连接。
func (c *HTTPConfigClient) Close() error {
	c.httpClient.CloseIdleConnections()
	return nil
}
