package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"macro-alert/internal/ai"
	"macro-alert/internal/config"
	"macro-alert/internal/notify"
	"macro-alert/internal/scheduler"
	"macro-alert/internal/sources"
	"macro-alert/internal/store"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{})))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}
	if err := configureLogger(cfg.LogLevel, cfg.LogFormat); err != nil {
		slog.Error("configure logger", "error", err)
		os.Exit(1)
	}

	slog.Info("service booting",
		"env", cfg.AppEnv,
		"timezone", cfg.Location.String(),
		"events_file", cfg.EventsFile,
		"state_file", cfg.StateFile,
		"poll_interval", cfg.PollInterval,
		"daily_digest_hour", cfg.DailyDigestHour,
		"telegram_configured", cfg.TelegramBotToken != "" && cfg.TelegramChatID != "",
		"ai_configured", cfg.AIAPIKey != "",
		"ai_provider", cfg.AIProvider,
		"ai_model", cfg.AIModel,
	)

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
	slog.Info("service stopped")
}

func configureLogger(level string, format string) error {
	var parsed slog.Level
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		parsed = slog.LevelDebug
	case "info", "":
		parsed = slog.LevelInfo
	case "warn", "warning":
		parsed = slog.LevelWarn
	case "error":
		parsed = slog.LevelError
	default:
		return fmt.Errorf("unsupported LOG_LEVEL %q", level)
	}

	options := &slog.HandlerOptions{Level: parsed}
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "json":
		slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, options)))
	case "text", "":
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, options)))
	default:
		return fmt.Errorf("unsupported LOG_FORMAT %q", format)
	}

	return nil
}
