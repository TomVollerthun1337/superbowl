package service

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/otto-ec/superbowl-service/internal/config"
)

// TestRunSmoke exercises the full run path end-to-end with a stubbed PieFed
// instance and a stubbed Teams webhook.
func TestRunSmoke(t *testing.T) {
	piefedServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/api/alpha/post/list") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"posts":[
			{"post":{"id":1,"title":"Hooty","url":"https://example.com/owl.jpg","nsfw":false,"post_type":"Image","ap_id":"https://x/1"},"creator":{"user_name":"owl1"}},
			{"post":{"id":2,"title":"NSFW owl","url":"https://example.com/secret.jpg","nsfw":true,"post_type":"Image","ap_id":"https://x/2"},"creator":{"user_name":"owl2"}}
		]}`))
	}))
	defer piefedServer.Close()

	var posted map[string]any
	teamsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &posted)
		w.WriteHeader(http.StatusOK)
	}))
	defer teamsServer.Close()

	cfg := config.Config{
		TeamsWebhookURL: teamsServer.URL,
		Instance:        piefedServer.URL,
		Community:       "superbowl@lemmy.world",
		Sort:            "Hot",
		FetchLimit:      50,
		CardTitle:       "Good morning",
		CardText:        "superbowl",
		HistoryPath:     filepath.Join(t.TempDir(), "history.json"),
		DedupWindow:     7 * 24 * time.Hour,
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := Run(context.Background(), cfg, logger); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if posted["type"] != "message" {
		t.Fatalf("Teams did not receive a message payload, got %v", posted)
	}

	// The only valid (non-NSFW image) post is #1, so its URL must be in the card.
	raw, _ := json.Marshal(posted)
	if !strings.Contains(string(raw), "https://example.com/owl.jpg") {
		t.Errorf("posted card did not contain the expected owl image URL")
	}
	if strings.Contains(string(raw), "secret.jpg") {
		t.Errorf("posted card contained the NSFW post that should have been filtered")
	}
}

func TestRunDryRunDoesNotPost(t *testing.T) {
	piefedServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"posts":[{"post":{"id":1,"title":"Hooty","url":"https://example.com/owl.jpg","nsfw":false,"post_type":"Image","ap_id":"x"},"creator":{"user_name":"owl1"}}]}`))
	}))
	defer piefedServer.Close()

	cfg := config.Config{
		Instance:   piefedServer.URL,
		Community:  "c",
		Sort:       "Hot",
		FetchLimit: 50,
		CardTitle:  "Good morning",
		CardText:   "superbowl",
		DryRun:     true,
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := Run(context.Background(), cfg, logger); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
}
