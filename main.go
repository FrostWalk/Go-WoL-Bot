package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"wol-bot/cmd/bot"
	"wol-bot/internal/config"
)

const (
	defaultConfigPath = "/etc/wol-bot/wol-bot.toml"
)

func main() {
	configPath := flag.String("config", defaultConfigPath, "Path to configuration file")
	flag.Parse()

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Run bot
	if err := bot.Run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
