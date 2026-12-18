package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"mediova/internal/cache"
)

type webhookPayload struct {
	Username string  `json:"username,omitempty"`
	Embeds   []embed `json:"embeds"`
}

type embed struct {
	Title       string       `json:"title"`
	Description string       `json:"description,omitempty"`
	Color       int          `json:"color"`
	Fields      []embedField `json:"fields,omitempty"`
	Timestamp   string       `json:"timestamp,omitempty"`
}

type embedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}

// NotifyDownload sends a rich Discord embed for a completed download.
func NotifyDownload(webhookURL, platform, kind string, size int64, stats *cache.Stats) {
	url := strings.TrimSpace(webhookURL)
	if url == "" {
		return
	}
	if platform == "" {
		platform = "other"
	}
	if kind == "" {
		kind = "video"
	}

	fields := []embedField{
		{Name: "Platform", Value: platform, Inline: true},
		{Name: "Type", Value: kind, Inline: true},
		{Name: "Size", Value: formatBytes(size), Inline: true},
	}
	if stats != nil {
		day := time.Now().UTC().Format("2006-01-02")
		todayDL := stats.Daily[day]
		fields = append(fields,
			embedField{Name: "Downloads Today", Value: fmt.Sprintf("%d", todayDL), Inline: true},
			embedField{Name: "Total Downloads", Value: fmt.Sprintf("%d", stats.TotalDownloads), Inline: true},
			embedField{Name: "Unique Users", Value: fmt.Sprintf("%d today / %d total", stats.UniqueUsersToday, stats.UniqueUsersTotal), Inline: true},
		)
	}

	send(url, webhookPayload{
		Username: "Mediova Stats",
		Embeds: []embed{{
			Title:     "New Download",
			Color:     0x0088FF,
			Fields:    fields,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		}},
	})
}

// NotifyDailySummary sends a daily summary embed of Mediova usage to Discord.
func NotifyDailySummary(webhookURL string, day string, stats *cache.Stats) {
	url := strings.TrimSpace(webhookURL)
	if url == "" || stats == nil {
		return
	}
	topPlatform := "none"
	var topCount int64
	for p, c := range stats.ByPlatform {
		if c > topCount {
			topCount = c
			topPlatform = p
		}
	}

	send(url, webhookPayload{
		Username: "Mediova Stats",
		Embeds: []embed{{
			Title:       "Daily Summary — " + day,
			Description: "Aggregate usage metrics for Mediova.",
			Color:       0x10B981,
			Fields: []embedField{
				{Name: "Downloads (" + day + ")", Value: fmt.Sprintf("%d", stats.Daily[day]), Inline: true},
				{Name: "Total Downloads", Value: fmt.Sprintf("%d", stats.TotalDownloads), Inline: true},
				{Name: "Total Volume", Value: formatBytes(stats.TotalBytes), Inline: true},
				{Name: "Unique Users Today", Value: fmt.Sprintf("%d", stats.UniqueUsersToday), Inline: true},
				{Name: "Unique Users Total", Value: fmt.Sprintf("%d", stats.UniqueUsersTotal), Inline: true},
				{Name: "Top Platform", Value: fmt.Sprintf("%s (%d)", topPlatform, topCount), Inline: true},
			},
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		}},
	})
}

func send(webhookURL string, payload webhookPayload) {
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("[discord] webhook error: %v", err)
		return
	}
	_ = resp.Body.Close()
}

func formatBytes(b int64) string {
	if b <= 0 {
		return "n/a"
	}
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
