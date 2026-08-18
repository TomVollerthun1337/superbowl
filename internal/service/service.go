// Package service orchestrates a single run: fetch posts, pick an image, post
// to Teams.
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/otto-ec/superbowl-service/internal/config"
	"github.com/otto-ec/superbowl-service/internal/history"
	"github.com/otto-ec/superbowl-service/internal/piefed"
	"github.com/otto-ec/superbowl-service/internal/teams"
)

// Run executes one fetch-and-post cycle.
func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	client := piefed.NewClient(cfg.Instance, nil)

	logger.Info("fetching posts",
		"limit", cfg.FetchLimit,
		"community", cfg.Community,
		"sort", cfg.Sort,
	)
	posts, err := client.FetchPosts(ctx, cfg.Community, cfg.Sort, cfg.FetchLimit)
	if err != nil {
		return err
	}
	logger.Info("fetched posts", "count", len(posts))

	now := time.Now()
	hist, err := history.Load(cfg.HistoryPath)
	if err != nil {
		return err
	}
	recent := hist.RecentIDs(now, cfg.DedupWindow)

	post, err := piefed.SelectFirstImageExcluding(posts, recent)
	if err != nil {
		logger.Warn("no fresh image posts after excluding recent history; falling back to first available",
			"excluded", len(recent),
			"window", cfg.DedupWindow.String(),
		)
		post, err = piefed.SelectFirstImage(posts)
		if err != nil {
			return err
		}
	}
	title := post.Title
	if title == "" {
		title = "(no title)"
	}
	logger.Info("selected post", "id", post.ID, "title", title, "score", post.Score)

	payload := teams.BuildCard(post, cfg.CardTitle, cfg.CardText)

	if cfg.DryRun {
		logger.Info("dry run — not posting")
		pretty, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to encode payload for dry run: %w", err)
		}
		fmt.Println(string(pretty))
		return nil
	}

	if err := teams.PostCard(ctx, cfg.TeamsWebhookURL, payload, nil); err != nil {
		return err
	}
	logger.Info("posted to Teams")

	hist.Add(post.ID, post.APID, post.Title, now)
	if err := hist.Save(now, cfg.DedupWindow); err != nil {
		logger.Error("failed to persist history", "error", err, "path", cfg.HistoryPath)
		return err
	}
	return nil
}
