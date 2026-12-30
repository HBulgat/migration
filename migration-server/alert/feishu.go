package alert

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/HBulgat/migration-server/model"
)

const defaultFeishuTemplate = `{
  "msg_type": "interactive",
  "card": {
    "config": {
      "wide_screen_mode": true,
      "enable_forward": true
    },
    "header": {
      "template": "${alertTheme}",
      "title": {
        "tag": "plain_text",
        "content": "🚨 接口迁移告警｜${migrationKey}"
      }
    },
    "elements": [
      {
        "tag": "div",
        "fields": [
          {
            "is_short": true,
            "text": {
              "tag": "lark_md",
              "content": "**告警级别**\n${alertLevel}"
            }
          },
          {
            "is_short": true,
            "text": {
              "tag": "lark_md",
              "content": "**迁移阶段**\n${stageLabel}"
            }
          },
          {
            "is_short": true,
            "text": {
              "tag": "lark_md",
              "content": "**旧接口状态**\n${oldStatusLabel}（${oldCostTimeMs} ms）"
            }
          },
          {
            "is_short": true,
            "text": {
              "tag": "lark_md",
              "content": "**新接口状态**\n${newStatusLabel}（${newCostTimeMs} ms）"
            }
          },
          {
            "is_short": true,
            "text": {
              "tag": "lark_md",
              "content": "**差异项数**\n**${diffItemCount}** 项"
            }
          },
          {
            "is_short": true,
            "text": {
              "tag": "lark_md",
              "content": "**灰度命中**\n${grayHitLabel}"
            }
          }
        ]
      },
      {
        "tag": "hr"
      },
      {
        "tag": "markdown",
        "content": "**异常汇总**：${errorSummary}\n\n**差异明细**：\n${diffDetails}"
      },
      {
        "tag": "hr"
      },
      {
        "tag": "note",
        "elements": [
          {
            "tag": "plain_text",
            "content": "TraceID: ${traceId}  ｜  时间: ${alertTime}  ｜  Powered by bulgat"
          }
        ]
      }
    ]
  }
}`

// RenderDefaultFeishuCard 使用内置交互式飞书卡片模板渲染指定告警事件；配置了 ConsoleURL 时自动附加跳转按钮。
func RenderDefaultFeishuCard(event *Event) ([]byte, error) {
	return renderDefaultFeishuCardFromVars(buildTemplateVars(event))
}

func renderDefaultFeishuCardFromVars(vars map[string]string) ([]byte, error) {
	var node map[string]any
	if err := json.Unmarshal([]byte(defaultFeishuTemplate), &node); err != nil {
		return nil, err
	}
	rendered := replaceStrings(node, vars).(map[string]any)
	if detailURL := strings.TrimSpace(vars["diffDetailUrl"]); detailURL != "" {
		if card, ok := rendered["card"].(map[string]any); ok {
			if elems, ok := card["elements"].([]any); ok {
				actionElem := map[string]any{
					"tag": "action",
					"actions": []any{
						map[string]any{
							"tag":  "button",
							"type": "primary",
							"url":  detailURL,
							"text": map[string]any{
								"tag":     "plain_text",
								"content": "🔍 前往控制台查看 Diff 详情",
							},
						},
					},
				}
				// 将按钮插入到底部 note 之前，视觉层次更自然
				if len(elems) > 0 {
					last := elems[len(elems)-1]
					elems = append(elems[:len(elems)-1], actionElem, last)
				} else {
					elems = append(elems, actionElem)
				}
				card["elements"] = elems
			}
		}
	}
	return json.Marshal(rendered)
}

// TemplateReader 定义读取告警模板所需的最小只读接口。
type TemplateReader interface {
	GetAlertTemplate(ctx context.Context, templateKey string) (*model.AlertTemplate, error)
}

// FeishuSender 实现飞书自定义机器人 Webhook 告警通道。
type FeishuSender struct {
	templates  TemplateReader
	httpClient *http.Client
}

// NewFeishuSender 创建飞书告警发送器。
func NewFeishuSender(templates TemplateReader, httpClient *http.Client) *FeishuSender {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 5 * time.Second}
	}
	return &FeishuSender{
		templates:  templates,
		httpClient: httpClient,
	}
}

type feishuResponse struct {
	Code       int    `json:"code"`
	Msg        string `json:"msg"`
	StatusCode int    `json:"StatusCode"`
	StatusMsg  string `json:"StatusMessage"`
}

// Send 渲染飞书 JSON 消息模板并推送至规则配置的全部 Webhook 地址，同时校验飞书接口返回状态。
func (s *FeishuSender) Send(ctx context.Context, rule *model.AlertRule, vars map[string]string) error {
	var (
		payload []byte
		err     error
	)
	customTpl := ""
	if rule.TemplateKey != "" && s.templates != nil {
		if tpl, err := s.templates.GetAlertTemplate(ctx, rule.TemplateKey); err == nil && tpl != nil && strings.TrimSpace(tpl.Template) != "" {
			customTpl = tpl.Template
		}
	}
	if customTpl != "" {
		payload, err = renderJSONTemplate(customTpl, vars)
	} else {
		payload, err = renderDefaultFeishuCardFromVars(vars)
	}
	if err != nil {
		return err
	}

	var firstErr error
	for _, webhook := range rule.Receivers {
		if strings.TrimSpace(webhook) == "" {
			continue
		}
		if err := s.postWebhook(ctx, webhook, payload); err != nil {
			slog.Warn("feishu webhook send failed", "rule", rule.Name, "err", err)
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

func (s *FeishuSender) postWebhook(ctx context.Context, webhook string, payload []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("invalid feishu webhook url: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("feishu webhook request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("read feishu response failed: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("feishu webhook http %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var parsed feishuResponse
	if err := json.Unmarshal(body, &parsed); err == nil {
		if parsed.Code != 0 {
			return fmt.Errorf("feishu webhook error code=%d msg=%s", parsed.Code, parsed.Msg)
		}
		if parsed.StatusCode != 0 {
			return fmt.Errorf("feishu webhook status_code=%d msg=%s", parsed.StatusCode, parsed.StatusMsg)
		}
	}
	return nil
}

func renderJSONTemplate(raw string, vars map[string]string) ([]byte, error) {
	var node any
	if err := json.Unmarshal([]byte(raw), &node); err != nil {
		return nil, err
	}
	rendered := replaceStrings(node, vars)
	return json.Marshal(rendered)
}

func replaceStrings(node any, vars map[string]string) any {
	switch v := node.(type) {
	case string:
		out := v
		for k, val := range vars {
			out = strings.ReplaceAll(out, "${"+k+"}", val)
		}
		return out
	case map[string]any:
		res := make(map[string]any, len(v))
		for k, val := range v {
			res[k] = replaceStrings(val, vars)
		}
		return res
	case []any:
		res := make([]any, len(v))
		for i, val := range v {
			res[i] = replaceStrings(val, vars)
		}
		return res
	default:
		return node
	}
}
