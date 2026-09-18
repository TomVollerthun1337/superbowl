// Package config resolves runtime configuration from environment variables.
package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Defaults for optional configuration values.
const (
	DefaultInstance    = "https://lemmy.world"
	DefaultCommunity   = "superbowl@lemmy.world"
	DefaultSort        = "Hot"
	DefaultFetchLimit  = 200
	DefaultCardTitle   = "Good morning"
	DefaultCardText    = "Ich bin jetzt in [Zoom (Breakout room 'Teeschnack')](https://eu01web.zoom.us/j/65630049358?pwd=kZ1Um0u4cJopaConnJ53CQVdhyqTcb.1)"
	DefaultHistoryPath = "superbowl-history.json"
	DefaultDedupWindow = 90 * 24 * time.Hour
)

// Config holds the resolved configuration for a single run.
type Config struct {
	TeamsWebhookURL string
	Instance        string
	Community       string
	Sort            string
	FetchLimit      int
	CardTitle       string
	CardText        string
	HistoryPath     string
	DedupWindow     time.Duration
	DryRun          bool
}

// FromEnv builds a Config from a lookup function (e.g. os.LookupEnv).
func FromEnv(lookup func(string) (string, bool)) (Config, error) {
	dryRun := parseBool(get(lookup, "SUPERBOWL_DRY_RUN", "0"))

	webhook := strings.TrimSpace(get(lookup, "SUPERBOWL_TEAMS_WEBHOOK_URL", ""))
	if webhook == "" && !dryRun {
		return Config{}, fmt.Errorf("SUPERBOWL_TEAMS_WEBHOOK_URL is required (or set SUPERBOWL_DRY_RUN=1)")
	}

	fetchLimit, err := parsePositiveInt(
		get(lookup, "SUPERBOWL_FETCH_LIMIT", ""), DefaultFetchLimit, "SUPERBOWL_FETCH_LIMIT",
	)
	if err != nil {
		return Config{}, err
	}

	dedupWindow, err := parsePositiveDuration(
		get(lookup, "SUPERBOWL_DEDUP_WINDOW", ""), DefaultDedupWindow, "SUPERBOWL_DEDUP_WINDOW",
	)
	if err != nil {
		return Config{}, err
	}

	return Config{
		TeamsWebhookURL: webhook,
		Instance:        strings.TrimRight(strings.TrimSpace(get(lookup, "SUPERBOWL_INSTANCE", DefaultInstance)), "/"),
		Community:       strings.TrimSpace(get(lookup, "SUPERBOWL_COMMUNITY", DefaultCommunity)),
		Sort:            strings.TrimSpace(get(lookup, "SUPERBOWL_SORT", DefaultSort)),
		FetchLimit:      fetchLimit,
		CardTitle:       strings.TrimSpace(get(lookup, "SUPERBOWL_CARD_TITLE", DefaultCardTitle)),
		CardText:        strings.TrimSpace(get(lookup, "SUPERBOWL_CARD_TEXT", DefaultCardText)),
		HistoryPath:     strings.TrimSpace(get(lookup, "SUPERBOWL_HISTORY_PATH", DefaultHistoryPath)),
		DedupWindow:     dedupWindow,
		DryRun:          dryRun,
	}, nil
}

func get(lookup func(string) (string, bool), key, fallback string) string {
	if v, ok := lookup(key); ok && v != "" {
		return v
	}
	return fallback
}

func parseBool(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func parsePositiveInt(value string, fallback int, name string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer, got %q", name, value)
	}
	if parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer, got %d", name, parsed)
	}
	return parsed, nil
}

func parsePositiveDuration(value string, fallback time.Duration, name string) (time.Duration, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a Go duration (e.g. 168h), got %q", name, value)
	}
	if parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration, got %s", name, parsed)
	}
	return parsed, nil
}
