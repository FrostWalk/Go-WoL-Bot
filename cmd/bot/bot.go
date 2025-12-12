package bot

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/go-telegram/bot"
	"wol-bot/internal/auth"
	"wol-bot/internal/config"
	"wol-bot/internal/device"
	"wol-bot/internal/handlers"
)

// Run starts the bot
func Run(cfg *config.Config) error {
	// Initialize storage
	storage := device.NewStorage(cfg.DataFile)
	if err := storage.Load(); err != nil {
		return err
	}

	// Initialize handlers
	h := handlers.NewHandlers(cfg, storage)

	// Create bot with middleware
	opts := []bot.Option{
		bot.WithMiddlewares(auth.Middleware(cfg)),
	}

	b, err := bot.New(cfg.BotToken, opts...)
	if err != nil {
		return err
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
