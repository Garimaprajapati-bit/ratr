package main

import (
    "fmt"
    "log"

    "github.com/Garimaprajapati-bit/ratr/internal/events"
    "github.com/Garimaprajapati-bit/ratr/pkg/config"
)

func main() {
    cfg, err := config.Load()
    if err != nil {
        log.Fatalf("config error: %v", err)
    }

    fmt.Printf("RATR starting — API key: %s...\n", cfg.GroqAPIKey[:8])

    // Generate one event to prove the types work
    tenant := events.AllTenants[0]
    event := events.Generate(tenant)
    fmt.Printf("Generated event: %s | %s | %s\n",
        event.ID, event.Type, event.RawLog)
}
