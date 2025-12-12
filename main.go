package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/frostwalk/go-wol-bot/cmd/bot"
	"github.com/frostwalk/go-wol-bot/internal/config"
)

const (
	defaultConfigPath = "/etc/wol-bot/config.toml"
)

func main() {
	log.Println("INFO: Starting wol-bot...")

	configPath := flag.String("config", defaultConfigPath, "Path to configuration file")
	flag.Parse()

	log.Printf("INFO: Loading configuration from %s", *configPath)

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Printf("ERROR: Failed to load configuration from %s: %v", *configPath, err)
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Println("INFO: Configuration loaded successfully")

	// Run bot
	if err := bot.Run(cfg); err != nil {
		log.Printf("ERROR: Bot run failed: %v", err)
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
