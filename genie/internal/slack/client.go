package slack

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/lena043/toyproject/genie/internal/analysis"
)

type Client struct {
	WebhookURL string
	Channel    string
	HTTPClient *http.Client
}

type SlackMessage struct {
	Channel  string  `json:"channel,omitempty"`
	ThreadTs string  `json:"thread_ts,omitempty"`
	Username string  `json:"username,omitempty"`
	Text     string  `json:"text,omitempty"`
	Blocks   []Block `json:"blocks,omitempty"`
}

type Block struct {
	Type     string         `json:"type"`
	Text     *BlockText     `json:"text,omitempty"`
	Elements []BlockElement `json:"elements,omitempty"`
}

type BlockText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type BlockElement struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

func NewClient(webhookURL, channel string) *Client {
	return &Client{
		WebhookURL: webhookURL,
		Channel:    channel,
		HTTPClient: &http.Client{},
	}
}

func (c *Client) SendAlert(alertTitle, podName, namespace string, analysis *analysis.AnalysisResult) error {
	// Send main alert message
	mainMsg := c.buildMainMessage(alertTitle, podName, namespace, analysis)

	resp, err := c.send(mainMsg)
	if err != nil {
		return fmt.Errorf("failed to send main message: %w", err)
	}

	// If there are error samples, send them in a thread
	if len(analysis.ErrorSamples) > 0 {
		threadMsg := c.buildThreadMessage(analysis, resp.ThreadTs)
		if _, err := c.send(threadMsg); err != nil {
			return fmt.Errorf("failed to send thread message: %w", err)
		}
	}

	return nil
}

func (c *Client) buildMainMessage(alertTitle, podName, namespace string, analysis *analysis.AnalysisResult) SlackMessage {
	text := fmt.Sprintf("🔔 *Grafana Alert*: %s\n", alertTitle)
	text += fmt.Sprintf("📦 Pod: `%s`\n", podName)
	text += fmt.Sprintf("📍 Namespace: `%s`\n\n", namespace)
	text += fmt.Sprintf("*분석 결과:*\n%s\n\n", analysis.Summary)
	text += fmt.Sprintf("*권장사항:* %s", analysis.Recommendation)

	return SlackMessage{
		Channel:  c.Channel,
		Username: "Genie Alert Bot",
		Text:     text,
	}
}

func (c *Client) buildThreadMessage(analysis *analysis.AnalysisResult, threadTs string) SlackMessage {
	var text strings.Builder
	text.WriteString("*🔍 로그 샘플:*\n```\n")

	for i, sample := range analysis.ErrorSamples {
		if i > 0 {
			text.WriteString("\n")
		}
		// Truncate long lines
		if len(sample) > 500 {
			text.WriteString(sample[:500] + "...")
		} else {
			text.WriteString(sample)
		}
	}

	text.WriteString("\n```")

	return SlackMessage{
		Channel:  c.Channel,
		ThreadTs: threadTs,
		Username: "Genie Alert Bot",
		Text:     text.String(),
	}
}

type slackResponse struct {
	Ok       bool   `json:"ok"`
	ThreadTs string `json:"ts"`
	Error    string `json:"error,omitempty"`
}

func (c *Client) send(msg SlackMessage) (*slackResponse, error) {
	payload, err := json.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal message: %w", err)
	}

	resp, err := c.HTTPClient.Post(c.WebhookURL, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to post to slack: %w", err)
	}
	defer resp.Body.Close()

	var slackResp slackResponse
	if err := json.NewDecoder(resp.Body).Decode(&slackResp); err != nil {
		// Webhook URLs return "ok" as plain text, not JSON
		if resp.StatusCode == http.StatusOK {
			return &slackResponse{Ok: true}, nil
		}
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if !slackResp.Ok {
		return nil, fmt.Errorf("slack returned error: %s", slackResp.Error)
	}

	return &slackResp, nil
}
