package config

import "testing"

func lookupFromMap(m map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		v, ok := m[key]
		return v, ok
	}
}

func TestFromEnvDefaults(t *testing.T) {
	cfg, err := FromEnv(lookupFromMap(map[string]string{
		"SUPERBOWL_TEAMS_WEBHOOK_URL": "https://example.com/hook",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Instance != DefaultInstance {
		t.Errorf("Instance = %q, want %q", cfg.Instance, DefaultInstance)
	}
	if cfg.Community != DefaultCommunity {
		t.Errorf("Community = %q, want %q", cfg.Community, DefaultCommunity)
	}
	if cfg.Sort != DefaultSort {
		t.Errorf("Sort = %q, want %q", cfg.Sort, DefaultSort)
	}
	if cfg.FetchLimit != DefaultFetchLimit {
		t.Errorf("FetchLimit = %d, want %d", cfg.FetchLimit, DefaultFetchLimit)
	}
	if cfg.CardText != DefaultCardText {
		t.Errorf("CardText = %q, want %q", cfg.CardText, DefaultCardText)
	}
	if cfg.DryRun {
		t.Error("DryRun = true, want false")
	}
}

func TestFromEnvRequiresWebhookUnlessDryRun(t *testing.T) {
	if _, err := FromEnv(lookupFromMap(map[string]string{})); err == nil {
		t.Fatal("expected error when webhook missing and not dry run")
	}

	cfg, err := FromEnv(lookupFromMap(map[string]string{"SUPERBOWL_DRY_RUN": "1"}))
	if err != nil {
		t.Fatalf("unexpected error in dry run: %v", err)
	}
	if !cfg.DryRun {
		t.Error("DryRun = false, want true")
	}
}

func TestFromEnvTrimsInstanceTrailingSlash(t *testing.T) {
	cfg, err := FromEnv(lookupFromMap(map[string]string{
		"SUPERBOWL_DRY_RUN":  "1",
		"SUPERBOWL_INSTANCE": "https://piefed.social/",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Instance != "https://piefed.social" {
		t.Errorf("Instance = %q, want trailing slash trimmed", cfg.Instance)
	}
}

func TestFromEnvInvalidFetchLimit(t *testing.T) {
	cases := []string{"abc", "0", "-5"}
	for _, value := range cases {
		_, err := FromEnv(lookupFromMap(map[string]string{
			"SUPERBOWL_DRY_RUN":     "1",
			"SUPERBOWL_FETCH_LIMIT": value,
		}))
		if err == nil {
			t.Errorf("expected error for fetch limit %q", value)
		}
	}
}
