package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"macro-alert/internal/ai"
	"macro-alert/internal/config"
	"macro-alert/internal/notify"
	"macro-alert/internal/scheduler"
	"macro-alert/internal/sources"
	"macro-alert/internal/store"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}

	state, err := store.Open(cfg.StateFile)
	if err != nil {
		slog.Error("open state", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	service := scheduler.New(scheduler.Config{
		Source:          sources.NewJSONSource(cfg.EventsFile),
		Interpreter:     ai.NewClient(cfg.AIAPIKey, cfg.AIModel, cfg.AIBaseURL),
		Notifier:        notify.NewTelegram(cfg.TelegramBotToken, cfg.TelegramChatID),
		State:           state,
		Location:        cfg.Location,
		PollInterval:    cfg.PollInterval,
		DailyDigestHour: cfg.DailyDigestHour,
	})

	if err := service.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("service stopped", "error", err)
		os.Exit(1)
	}
}
