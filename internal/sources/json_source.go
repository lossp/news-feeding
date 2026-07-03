package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"time"
)

type Source interface {
	ListEvents(ctx context.Context, from time.Time, to time.Time) ([]Event, error)
}

type JSONSource struct {
	path string
}

func NewJSONSource(path string) *JSONSource {
	return &JSONSource{path: path}
}

func (s *JSONSource) ListEvents(_ context.Context, from time.Time, to time.Time) ([]Event, error) {
	content, err := os.ReadFile(s.path)
	if err != nil {
		return nil, fmt.Errorf("read events file: %w", err)
	}

	var events []Event
	if err := json.Unmarshal(content, &events); err != nil {
		return nil, fmt.Errorf("decode events file: %w", err)
	}

	filtered := make([]Event, 0, len(events))
	for _, event := range events {
		if event.ReleaseTime.Before(from) || event.ReleaseTime.After(to) {
			continue
		}
		filtered = append(filtered, event)
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].ReleaseTime.Before(filtered[j].ReleaseTime)
	})

	slog.Debug("events loaded from json source",
		"path", s.path,
		"total_events", len(events),
		"filtered_events", len(filtered),
		"from", from.Format(time.RFC3339),
		"to", to.Format(time.RFC3339),
	)

	return filtered, nil
}
