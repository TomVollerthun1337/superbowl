// Package service orchestrates a single run: fetch posts, pick an image, post
// to Teams.
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/otto-ec/superbowl-service/internal/config"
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

	post, err := piefed.SelectBestImage(posts)
	if err != nil {
		return err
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
	return nil
}
