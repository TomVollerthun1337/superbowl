// Command superbowl posts a random superb owl image from the fediverse to a
// Microsoft Teams channel via a Power Automate ("Workflows") webhook.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/otto-ec/superbowl-service/internal/config"
	"github.com/otto-ec/superbowl-service/internal/service"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	cfg, err := config.FromEnv(os.LookupEnv)
	if err != nil {
		logger.Error("configuration error", "error", err)
		os.Exit(2)
	}

	if err := service.Run(context.Background(), cfg, logger); err != nil {
		logger.Error("run failed", "error", err)
		os.Exit(1)
	}
}
