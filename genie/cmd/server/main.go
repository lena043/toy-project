package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/lena043/toyproject/genie/internal/analysis"
	"github.com/lena043/toyproject/genie/internal/config"
	"github.com/lena043/toyproject/genie/internal/grafana"
	"github.com/lena043/toyproject/genie/internal/loki"
	"github.com/lena043/toyproject/genie/internal/slack"
)

type Server struct {
	config      *config.Config
	lokiClient  *loki.Client
	slackClient *slack.Client
}

func main() {
	cfg := config.Load()

	server := &Server{
		config:      cfg,
		lokiClient:  loki.NewClient(cfg.LokiURL),
		slackClient: slack.NewClient(cfg.SlackWebhookURL, cfg.SlackChannel),
	}

	http.HandleFunc("/health", server.handleHealth)
	http.HandleFunc("/grafana-webhook", server.handleGrafanaWebhook)

	log.Printf("🚀 Starting Genie server on port %s...", cfg.Port)
	log.Printf("📊 Loki URL: %s", cfg.LokiURL)
	log.Printf("💬 Slack Channel: %s", cfg.SlackChannel)

	if err := http.ListenAndServe(":"+cfg.Port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
	})
}

func (s *Server) handleGrafanaWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Println("📨 Received Grafana webhook")

	// Parse Grafana webhook
	grafanaWebhook, err := grafana.ParseGrafanaWebhook(r)
	if err != nil {
		log.Printf("❌ Failed to parse webhook: %v", err)
		http.Error(w, "Failed to parse webhook", http.StatusBadRequest)
		return
	}

	// Process each alert
	alerts := grafanaWebhook.ProcessAlerts()
	log.Printf("📋 Processing %d alert(s)", len(alerts))

	for i, alert := range alerts {
		log.Printf("🔍 [%d/%d] Processing alert: %s (Pod: %s)", i+1, len(alerts), alert.Title, alert.PodName)

		if alert.PodName == "" {
			log.Printf("⚠️  No pod name found in alert, skipping log analysis")
			continue
		}

		// Query Loki for pod logs
		log.Printf("📊 Querying Loki for pod '%s' in namespace '%s'", alert.PodName, alert.Namespace)
		logEntries, err := s.lokiClient.QueryPodLogs(alert.PodName, alert.Namespace, s.config.LogLimit, 10)
		if err != nil {
			log.Printf("❌ Failed to query Loki: %v", err)
			// Continue to send alert even if log query fails
		} else {
			log.Printf("✅ Retrieved %d log entries", len(logEntries))
		}

		// Analyze logs
		analysisResult := analysis.AnalyzeLogs(logEntries)
		log.Printf("🔬 Analysis complete: %s", analysisResult.Summary)

		// Send to Slack
		log.Printf("💬 Sending alert to Slack...")
		if err := s.slackClient.SendAlert(alert.Title, alert.PodName, alert.Namespace, analysisResult); err != nil {
			log.Printf("❌ Failed to send Slack message: %v", err)
			http.Error(w, "Failed to send Slack message", http.StatusInternalServerError)
			return
		}
		log.Printf("✅ Alert sent to Slack successfully")
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":           "success",
		"alerts_processed": string(rune(len(alerts))),
	})
}
