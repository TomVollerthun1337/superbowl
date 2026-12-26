package teams

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/otto-ec/superbowl-service/internal/lemmy"
)

func TestBuildCardStructure(t *testing.T) {
	post := lemmy.Post{Title: "Hooty", URL: "https://x/owl.jpg", Author: "owl1"}
	payload := BuildCard(post, "Good morning", "superbowl")

	if payload["type"] != "message" {
		t.Fatalf("type = %v, want message", payload["type"])
	}

	// Round-trip through JSON to assert it serializes and contains the image URL.
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	body := string(raw)
	for _, want := range []string{
		"application/vnd.microsoft.card.adaptive",
		"AdaptiveCard",
		"https://x/owl.jpg",
		"Good morning",
		"superbowl",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("payload missing %q", want)
		}
	}
}

func TestPostCardSuccess(t *testing.T) {
	var received map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %q", r.Header.Get("Content-Type"))
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode Teams request: %v", err)
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	payload := BuildCard(lemmy.Post{URL: "https://x/owl.jpg"}, "t", "a")
	if err := PostCard(context.Background(), server.URL, payload, server.Client()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if received["type"] != "message" {
		t.Errorf("server did not receive expected payload, got %v", received)
	}
}

func TestPostCardErrorOnBadStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	payload := BuildCard(lemmy.Post{URL: "https://x/owl.jpg"}, "t", "a")
	if err := PostCard(context.Background(), server.URL, payload, server.Client()); err == nil {
		t.Fatal("expected error on 400 response")
	}
}
