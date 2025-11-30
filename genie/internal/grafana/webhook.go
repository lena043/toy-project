package grafana

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
)

// Grafana Alert Manager webhook payload structure
type GrafanaWebhook struct {
	Receiver string        `json:"receiver"`
	Status   string        `json:"status"`
	Alerts   []AlertDetail `json:"alerts"`
	GroupKey string        `json:"groupKey"`
}

type AlertDetail struct {
	Status       string            `json:"status"`
	Labels       map[string]string `json:"labels"`
	Annotations  map[string]string `json:"annotations"`
	StartsAt     string            `json:"startsAt"`
	EndsAt       string            `json:"endsAt"`
	GeneratorURL string            `json:"generatorURL"`
}

type ProcessedAlert struct {
	Title       string
	Description string
	PodName     string
	Namespace   string
	Status      string
	Severity    string
}

func ParseGrafanaWebhook(r *http.Request) (*GrafanaWebhook, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()

	var webhook GrafanaWebhook
	if err := json.Unmarshal(body, &webhook); err != nil {
		return nil, err
	}
	return &webhook, nil
}

func (w *GrafanaWebhook) ProcessAlerts() []ProcessedAlert {
	var processed []ProcessedAlert

	for _, alert := range w.Alerts {
		pa := ProcessedAlert{
			Title:       alert.Labels["alertname"],
			Description: alert.Annotations["description"],
			PodName:     extractPodName(alert.Labels),
			Namespace:   alert.Labels["namespace"],
			Status:      alert.Status,
			Severity:    alert.Labels["severity"],
		}
		processed = append(processed, pa)
	}

	return processed
}

func extractPodName(labels map[string]string) string {
	// pod, pod_name, container, instance 등에서 pod 이름 추출
	if pod := labels["pod"]; pod != "" {
		return pod
	}
	if pod := labels["pod_name"]; pod != "" {
		return pod
	}
	if container := labels["container"]; container != "" {
		return container
	}
	// instance에서 pod 이름 추출 (예: pod-name-abc123:8080)
	if instance := labels["instance"]; instance != "" {
		re := regexp.MustCompile(`^([^:]+)`)
		if matches := re.FindStringSubmatch(instance); len(matches) > 1 {
			return matches[1]
		}
	}
	return ""
}
