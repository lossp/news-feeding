package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"macro-alert/internal/sources"
)

type Interpreter interface {
	Interpret(ctx context.Context, event sources.Event) (string, error)
}

type Client struct {
	apiKey  string
	model   string
	baseURL string
	client  *http.Client
}

func NewClient(apiKey string, model string, baseURL string) *Client {
	return &Client{
		apiKey:  apiKey,
		model:   model,
		baseURL: baseURL,
		client:  &http.Client{Timeout: 25 * time.Second},
	}
}

func (c *Client) Interpret(ctx context.Context, event sources.Event) (string, error) {
	if c.apiKey == "" {
		slog.Info("ai api key not configured, using fallback summary", "event_id", event.ID, "title", event.Title)
		return fallbackSummary(event), nil
	}

	slog.Info("requesting ai interpretation", "event_id", event.ID, "title", event.Title, "model", c.model)

	prompt := fmt.Sprintf(`你是一个宏观经济交易提醒助手。请用中文简洁解读这个美国经济数据事件。

要求：
- 不要承诺确定性涨跌
- 说明实际值相对预期/前值的方向
- 说明美股、美元、美债收益率、黄金可能的短线反应
- 控制在 120 个中文字符内

事件：
名称：%s
周期：%s
重要性：%s
发布时间：%s
前值：%s
预期：%s
实际：%s`,
		event.Title,
		event.Period,
		event.Importance,
		event.ReleaseTime.Format(time.RFC3339),
		event.Previous,
		event.Forecast,
		event.Actual,
	)

	payload := map[string]any{
		"model": c.model,
		"input": prompt,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encode ai payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create ai request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("call ai provider: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("ai provider returned status %s", resp.Status)
	}

	var decoded struct {
		OutputText string `json:"output_text"`
		Output     []struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return "", fmt.Errorf("decode ai response: %w", err)
	}

	if strings.TrimSpace(decoded.OutputText) != "" {
		slog.Info("ai interpretation received", "event_id", event.ID)
		return strings.TrimSpace(decoded.OutputText), nil
	}
	for _, output := range decoded.Output {
		for _, content := range output.Content {
			if strings.TrimSpace(content.Text) != "" {
				slog.Info("ai interpretation received", "event_id", event.ID)
				return strings.TrimSpace(content.Text), nil
			}
		}
	}

	slog.Warn("ai response did not contain text, using fallback summary", "event_id", event.ID)
	return fallbackSummary(event), nil
}

func fallbackSummary(event sources.Event) string {
	if event.Actual == "" {
		return "数据即将公布，短线波动可能放大。重点观察美股、美元、美债收益率和黄金的同步反应。"
	}
	return "数据已公布，请结合实际值、预期和前值判断偏离程度。短线影响通常先反映在美元、美债收益率和股指期货。"
}
