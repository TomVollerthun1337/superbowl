// Package history records which posts have already been sent to Teams so that
// recent posts can be filtered out on subsequent runs. State is persisted as a
// JSON file on disk; a missing file is treated as empty history.
package history

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Entry records a single post that was sent to Teams.
type Entry struct {
	ID     int       `json:"id"`
	APID   string    `json:"ap_id,omitempty"`
	Title  string    `json:"title,omitempty"`
	SentAt time.Time `json:"sent_at"`
}

// History is an on-disk record of previously sent posts.
type History struct {
	path    string
	entries []Entry
}

// Load reads history from path. A missing file yields empty history and no
// error, so first runs work without any setup.
func Load(path string) (*History, error) {
	h := &History{path: path}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return h, nil
		}
		return nil, fmt.Errorf("failed to read history file %s: %w", path, err)
	}

	if len(data) == 0 {
		return h, nil
	}

	if err := json.Unmarshal(data, &h.entries); err != nil {
		return nil, fmt.Errorf("failed to parse history file %s: %w", path, err)
	}
	return h, nil
}

// RecentIDs returns the set of post IDs sent within window before now.
func (h *History) RecentIDs(now time.Time, window time.Duration) map[int]bool {
	cutoff := now.Add(-window)
	ids := make(map[int]bool)
	for _, e := range h.entries {
		if e.SentAt.After(cutoff) {
			ids[e.ID] = true
		}
	}
	return ids
}

// Add appends a record for a sent post.
func (h *History) Add(id int, apID, title string, now time.Time) {
	h.entries = append(h.entries, Entry{
		ID:     id,
		APID:   apID,
		Title:  title,
		SentAt: now,
	})
}

// Save prunes entries older than window and writes history back to disk.
func (h *History) Save(now time.Time, window time.Duration) error {
	cutoff := now.Add(-window)
	kept := make([]Entry, 0, len(h.entries))
	for _, e := range h.entries {
		if e.SentAt.After(cutoff) {
			kept = append(kept, e)
		}
	}
	h.entries = kept

	data, err := json.MarshalIndent(h.entries, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode history: %w", err)
	}

	if err := os.WriteFile(h.path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write history file %s: %w", h.path, err)
	}
	return nil
}
