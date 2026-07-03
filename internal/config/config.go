package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv           string
	Location         *time.Location
	LogLevel         string
	LogFormat        string
	EventsFile       string
	StateFile        string
	PollInterval     time.Duration
	DailyDigestHour  int
	TelegramBotToken string
	TelegramChatID   string
	AIProvider       string
	AIAPIKey         string
	AIModel          string
	AIBaseURL        string
}

func Load() (Config, error) {
	_ = loadDotEnv(".env")

	tz := getenv("TZ", "Asia/Shanghai")
	location, err := time.LoadLocation(tz)
	if err != nil {
		return Config{}, fmt.Errorf("load timezone %q: %w", tz, err)
	}

	pollSeconds, err := getenvInt("POLL_INTERVAL_SECONDS", 60)
	if err != nil {
		return Config{}, err
	}

	digestHour, err := getenvInt("DAILY_DIGEST_HOUR", 8)
	if err != nil {
		return Config{}, err
	}
	if digestHour < 0 || digestHour > 23 {
		return Config{}, fmt.Errorf("DAILY_DIGEST_HOUR must be between 0 and 23")
	}

	return Config{
		AppEnv:           getenv("APP_ENV", "local"),
		Location:         location,
		LogLevel:         getenv("LOG_LEVEL", "info"),
		LogFormat:        getenv("LOG_FORMAT", "text"),
		EventsFile:       getenv("EVENTS_FILE", "data/events.sample.json"),
		StateFile:        getenv("STATE_FILE", "data/state.json"),
		PollInterval:     time.Duration(pollSeconds) * time.Second,
		DailyDigestHour:  digestHour,
		TelegramBotToken: os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramChatID:   os.Getenv("TELEGRAM_CHAT_ID"),
		AIProvider:       getenv("AI_PROVIDER", "openai"),
		AIAPIKey:         os.Getenv("AI_API_KEY"),
		AIModel:          getenv("AI_MODEL", "gpt-4.1-mini"),
		AIBaseURL:        getenv("AI_BASE_URL", "https://api.openai.com/v1/responses"),
	}, nil
}

func getenv(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getenvInt(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return value, nil
}

func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}

	return scanner.Err()
}
