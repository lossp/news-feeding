package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type State struct {
	path string
	mu   sync.Mutex
	Sent map[string]time.Time `json:"sent"`
}

func Open(path string) (*State, error) {
	state := &State{
		path: path,
		Sent: map[string]time.Time{},
	}

	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return state, nil
		}
		return nil, fmt.Errorf("read state: %w", err)
	}

	if len(content) == 0 {
		return state, nil
	}

	if err := json.Unmarshal(content, state); err != nil {
		return nil, fmt.Errorf("decode state: %w", err)
	}
	if state.Sent == nil {
		state.Sent = map[string]time.Time{}
	}

	return state, nil
}

func (s *State) WasSent(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.Sent[key]
	return ok
}

func (s *State) MarkSent(key string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Sent[key] = at
	return s.saveLocked()
}

func (s *State) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create state dir: %w", err)
	}

	content, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}

	if err := os.WriteFile(s.path, content, 0o600); err != nil {
		return fmt.Errorf("write state: %w", err)
	}

	return nil
}
