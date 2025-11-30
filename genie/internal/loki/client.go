package loki

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

type QueryResponse struct {
	Status string `json:"status"`
	Data   Data   `json:"data"`
}

type Data struct {
	ResultType string   `json:"resultType"`
	Result     []Result `json:"result"`
}

type Result struct {
	Stream map[string]string `json:"stream"`
	Values [][]string        `json:"values"`
}

type LogEntry struct {
	Timestamp time.Time
	Line      string
}

func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL:    baseURL,
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) QueryPodLogs(podName, namespace string, limit int, lookbackMinutes int) ([]LogEntry, error) {
	// LogQL query: {pod="pod-name", namespace="namespace"} |= "error" or "panic" or "fatal"
	query := fmt.Sprintf(`{pod="%s", namespace="%s"}`, podName, namespace)

	// Query range for the last N minutes
	end := time.Now()
	start := end.Add(-time.Duration(lookbackMinutes) * time.Minute)

	queryURL := fmt.Sprintf("%s/loki/api/v1/query_range", c.BaseURL)
	params := url.Values{}
	params.Add("query", query)
	params.Add("limit", fmt.Sprintf("%d", limit))
	params.Add("start", fmt.Sprintf("%d", start.UnixNano()))
	params.Add("end", fmt.Sprintf("%d", end.UnixNano()))

	fullURL := fmt.Sprintf("%s?%s", queryURL, params.Encode())

	resp, err := c.HTTPClient.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("loki query failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("loki returned status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var queryResp QueryResponse
	if err := json.Unmarshal(body, &queryResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return parseLogEntries(queryResp), nil
}

func parseLogEntries(resp QueryResponse) []LogEntry {
	var entries []LogEntry

	for _, result := range resp.Data.Result {
		for _, value := range result.Values {
			if len(value) >= 2 {
				// value[0] is timestamp in nanoseconds, value[1] is log line
				tsNano := value[0]
				logLine := value[1]

				// Parse timestamp
				var ts time.Time
				if len(tsNano) == 19 { // nanoseconds
					nsec := int64(0)
					fmt.Sscanf(tsNano, "%d", &nsec)
					ts = time.Unix(0, nsec)
				}

				entries = append(entries, LogEntry{
					Timestamp: ts,
					Line:      logLine,
				})
			}
		}
	}

	return entries
}
