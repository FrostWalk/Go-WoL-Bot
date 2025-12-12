package bot

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"wol-bot/internal/auth"
	"wol-bot/internal/config"
	"wol-bot/internal/device"
	"wol-bot/internal/handlers"

	"github.com/go-telegram/bot"
)

// Run starts the bot
func Run(cfg *config.Config) error {
	// Initialize storage
	storage := device.NewStorage(cfg.DataFile)
	if err := storage.Load(); err != nil {
		log.Printf("ERROR: Failed to load device storage: %v", err)
		return fmt.Errorf("failed to load device storage: %w", err)
	}
	log.Printf("INFO: Loaded device storage from %s", cfg.DataFile)

	// Initialize handlers
	h := handlers.NewHandlers(cfg, storage)

	// Create bot with middleware
	opts := []bot.Option{
		bot.WithMiddlewares(auth.Middleware(cfg)),
	}

	b, err := bot.New(cfg.BotToken, opts...)
	if err != nil {
		log.Printf("ERROR: Failed to create bot: %v", err)
		return fmt.Errorf("failed to create bot: %w", err)
	}

	// Register handlers
	b.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeExact, h.HandleStart)
	b.RegisterHandler(bot.HandlerTypeMessageText, "", bot.MatchTypePrefix, h.HandleMessage)
	b.RegisterHandler(bot.HandlerTypeCallbackQueryData, "", bot.MatchTypePrefix, h.HandleCallbackQuery)

	// Start bot
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	// Start background status monitoring
	h.StartBackgroundMonitoring(ctx)

	log.Println("Bot started. Press Ctrl+C to stop.")
	b.Start(ctx)

	return nil
}
