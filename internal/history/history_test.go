package history

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLoadMissingFileIsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	h, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := h.RecentIDs(time.Now(), time.Hour); len(got) != 0 {
		t.Fatalf("expected empty recent ids, got %v", got)
	}
}

func TestAddSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	now := time.Now()

	h, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	h.Add(42, "ap://42", "Owl", now)
	if err := h.Save(now, 7*24*time.Hour); err != nil {
		t.Fatalf("save: %v", err)
	}

	reloaded, err := Load(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	recent := reloaded.RecentIDs(now, 7*24*time.Hour)
	if !recent[42] {
		t.Fatalf("expected id 42 in recent set, got %v", recent)
	}
}

func TestRecentIDsRespectsWindow(t *testing.T) {
	now := time.Now()
	h := &History{}
	h.Add(1, "", "old", now.Add(-8*24*time.Hour))
	h.Add(2, "", "fresh", now.Add(-1*time.Hour))

	recent := h.RecentIDs(now, 7*24*time.Hour)
	if recent[1] {
		t.Error("id 1 should be outside the window")
	}
	if !recent[2] {
		t.Error("id 2 should be inside the window")
	}
}

func TestSavePrunesOldEntries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	now := time.Now()

	h := &History{path: path}
	h.Add(1, "", "old", now.Add(-8*24*time.Hour))
	h.Add(2, "", "fresh", now.Add(-1*time.Hour))
	if err := h.Save(now, 7*24*time.Hour); err != nil {
		t.Fatalf("save: %v", err)
	}

	reloaded, err := Load(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if len(reloaded.entries) != 1 || reloaded.entries[0].ID != 2 {
		t.Fatalf("expected only fresh entry to survive, got %+v", reloaded.entries)
	}
}
