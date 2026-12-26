// Package teams builds and sends Adaptive Card messages to a Microsoft Teams
// Power Automate ("Workflows") webhook.
package teams

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/otto-ec/superbowl-service/internal/lemmy"
)

const requestTimeout = 20 * time.Second

const adaptiveCardContentType = "application/vnd.microsoft.card.adaptive"

// BuildCard builds the Teams message payload (an Adaptive Card attachment).
// The card shows a fixed greeting title, the owl image, and the given text label.
func BuildCard(post lemmy.Post, title, text string) map[string]any {
	altText := post.Title
	if altText == "" {
		altText = "A superb owl"
	}

	cardBody := []map[string]any{
		{
			"type":   "TextBlock",
			"text":   title,
			"weight": "Bolder",
			"size":   "Large",
			"wrap":   true,
		},
		{
			"type":    "Image",
			"url":     post.URL,
			"altText": altText,
			"size":    "Stretch",
		},
		{
			"type":     "TextBlock",
			"text":     text,
			"isSubtle": true,
			"spacing":  "Small",
			"wrap":     true,
		},
	}

	return map[string]any{
		"type": "message",
		"attachments": []map[string]any{
			{
				"contentType": adaptiveCardContentType,
				"content": map[string]any{
					"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
					"type":    "AdaptiveCard",
					"version": "1.4",
					"body":    cardBody,
				},
			},
		},
	}
}

// PostCard POSTs the Adaptive Card payload to the Teams Workflows webhook. If
// httpClient is nil, a default client with a timeout is used.
func PostCard(ctx context.Context, webhookURL string, payload map[string]any, httpClient *http.Client) error {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: requestTimeout}
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to encode Teams payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to build Teams request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to post message to Teams webhook: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.ErrorContext(ctx, "failed to close Teams response body", "error", err)
		}
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("teams webhook returned status %d", resp.StatusCode)
	}
	return nil
}
