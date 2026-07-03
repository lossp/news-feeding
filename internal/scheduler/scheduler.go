package scheduler

import (
	"context"
	"fmt"
	"html"
	"log/slog"
	"strings"
	"time"

	"macro-alert/internal/ai"
	"macro-alert/internal/notify"
	"macro-alert/internal/sources"
	"macro-alert/internal/store"
)

type Scheduler struct {
	source          sources.Source
	interpreter     ai.Interpreter
	notifier        notify.Notifier
	state           *store.State
	location        *time.Location
	pollInterval    time.Duration
	dailyDigestHour int
}

type Config struct {
	Source          sources.Source
	Interpreter     ai.Interpreter
	Notifier        notify.Notifier
	State           *store.State
	Location        *time.Location
	PollInterval    time.Duration
	DailyDigestHour int
}

func New(cfg Config) *Scheduler {
	return &Scheduler{
		source:          cfg.Source,
		interpreter:     cfg.Interpreter,
		notifier:        cfg.Notifier,
		state:           cfg.State,
		location:        cfg.Location,
		pollInterval:    cfg.PollInterval,
		dailyDigestHour: cfg.DailyDigestHour,
	}
}

func (s *Scheduler) Run(ctx context.Context) error {
	slog.Info("scheduler started", "poll_interval", s.pollInterval, "daily_digest_hour", s.dailyDigestHour)

	if err := s.sendDailyDigest(ctx, time.Now().In(s.location)); err != nil {
		slog.Error("initial digest failed", "error", err)
	}
	if err := s.checkReleased(ctx, time.Now().In(s.location)); err != nil {
		slog.Error("initial release check failed", "error", err)
	}

	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("scheduler stopping")
			return ctx.Err()
		case now := <-ticker.C:
			localNow := now.In(s.location)
			slog.Debug("scheduler tick", "now", localNow.Format(time.RFC3339))
			if localNow.Hour() == s.dailyDigestHour && localNow.Minute() == 0 {
				if err := s.sendDailyDigest(ctx, localNow); err != nil {
					slog.Error("daily digest failed", "error", err)
				}
			}
			if err := s.checkReleased(ctx, localNow); err != nil {
				slog.Error("release check failed", "error", err)
			}
		}
	}
}

func (s *Scheduler) sendDailyDigest(ctx context.Context, now time.Time) error {
	key := "digest:" + now.Format("2006-01-02")
	if s.state.WasSent(key) {
		slog.Debug("daily digest already sent", "key", key)
		return nil
	}

	start := beginningOfDay(now)
	end := start.Add(48 * time.Hour)
	events, err := s.source.ListEvents(ctx, start, end)
	if err != nil {
		return err
	}
	slog.Info("daily digest prepared", "key", key, "events", len(events), "from", start.Format(time.RFC3339), "to", end.Format(time.RFC3339))

	text := formatDigest(now, events, s.location)
	if err := s.notifier.Send(ctx, text); err != nil {
		return err
	}

	if err := s.state.MarkSent(key, now); err != nil {
		return err
	}
	slog.Info("daily digest sent", "key", key, "events", len(events))
	return nil
}

func (s *Scheduler) checkReleased(ctx context.Context, now time.Time) error {
	from := now.Add(-24 * time.Hour)
	to := now.Add(24 * time.Hour)
	events, err := s.source.ListEvents(ctx, from, to)
	if err != nil {
		return err
	}
	slog.Debug("release check loaded events", "events", len(events), "from", from.Format(time.RFC3339), "to", to.Format(time.RFC3339))

	for _, event := range events {
		if !event.Released(now) || !event.HasActual() {
			continue
		}

		key := "released:" + event.ID + ":" + event.Actual
		if s.state.WasSent(key) {
			slog.Debug("release alert already sent", "event_id", event.ID, "key", key)
			continue
		}

		slog.Info("released event detected",
			"event_id", event.ID,
			"title", event.Title,
			"actual", event.Actual,
			"forecast", event.Forecast,
			"previous", event.Previous,
		)

		summary, err := s.interpreter.Interpret(ctx, event)
		if err != nil {
			return err
		}

		if err := s.notifier.Send(ctx, formatRelease(event, summary, s.location)); err != nil {
			return err
		}

		if err := s.state.MarkSent(key, now); err != nil {
			return err
		}
		slog.Info("release alert sent", "event_id", event.ID, "key", key)
	}

	return nil
}

func formatDigest(now time.Time, events []sources.Event, location *time.Location) string {
	var builder strings.Builder
	builder.WriteString("<b>美国宏观事件雷达</b>\n")
	builder.WriteString(html.EscapeString(now.Format("2006-01-02")))
	builder.WriteString(" 今日/明日重点\n\n")

	if len(events) == 0 {
		builder.WriteString("未来 48 小时暂无已配置的重要事件。")
		return builder.String()
	}

	for _, event := range events {
		builder.WriteString("• ")
		builder.WriteString(html.EscapeString(event.ReleaseTime.In(location).Format("01-02 15:04")))
		builder.WriteString(" ")
		builder.WriteString(html.EscapeString(event.Title))
		builder.WriteString(" [")
		builder.WriteString(html.EscapeString(event.Importance))
		builder.WriteString("]\n")
		if event.Forecast != "" || event.Previous != "" {
			builder.WriteString("  预期: ")
			builder.WriteString(html.EscapeString(emptyDash(event.Forecast)))
			builder.WriteString(" / 前值: ")
			builder.WriteString(html.EscapeString(emptyDash(event.Previous)))
			builder.WriteString("\n")
		}
	}

	return builder.String()
}

func formatRelease(event sources.Event, summary string, location *time.Location) string {
	return fmt.Sprintf(`<b>%s 公布</b>
时间: %s
周期: %s
实际: %s
预期: %s
前值: %s

%s`,
		html.EscapeString(event.Title),
		html.EscapeString(event.ReleaseTime.In(location).Format("2006-01-02 15:04")),
		html.EscapeString(emptyDash(event.Period)),
		html.EscapeString(emptyDash(event.Actual)),
		html.EscapeString(emptyDash(event.Forecast)),
		html.EscapeString(emptyDash(event.Previous)),
		html.EscapeString(summary),
	)
}

func beginningOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func emptyDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}
