package config

import (
    "fmt"
    "os"
    "strconv"
)

// Config holds all runtime configuration.
// In production: loaded from env vars, validated at startup.
// Fail fast — if GROQ_API_KEY is missing, crash immediately with a clear message.
type Config struct {
    GroqAPIKey        string
    EventIntervalSec  int
    LogLevel          string
}

// Load reads config from environment variables.
// Call this once at startup in main.go.
func Load() (*Config, error) {
    apiKey := os.Getenv("GROQ_API_KEY")
    if apiKey == "" {
        return nil, fmt.Errorf("GROQ_API_KEY environment variable is required\n" +
            "  Get a free key at: https://console.groq.com\n" +
            "  Then: export GROQ_API_KEY=your_key_here")
    }

    interval := 5 // default
    if v := os.Getenv("RATR_EVENT_INTERVAL_SEC"); v != "" {
        parsed, err := strconv.Atoi(v)
        if err != nil {
            return nil, fmt.Errorf("RATR_EVENT_INTERVAL_SEC must be an integer, got: %s", v)
        }
        interval = parsed
    }

    logLevel := os.Getenv("RATR_LOG_LEVEL")
    if logLevel == "" {
        logLevel = "info"
    }

    return &Config{
        GroqAPIKey:       apiKey,
        EventIntervalSec: interval,
        LogLevel:         logLevel,
    }, nil
}
