package bot

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/frostwalk/go-wol-bot/internal/auth"
	"github.com/frostwalk/go-wol-bot/internal/config"
	"github.com/frostwalk/go-wol-bot/internal/device"
	"github.com/frostwalk/go-wol-bot/internal/handlers"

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
	log.Println("INFO: Initializing handlers...")
	h := handlers.NewHandlers(cfg, storage)

	// Create bot with middleware
	log.Println("INFO: Creating Telegram bot...")
	opts := []bot.Option{
		bot.WithMiddlewares(auth.Middleware(cfg)),
	}

	if cfg.BotToken == "" {
		log.Printf("ERROR: Bot token is empty")
		return fmt.Errorf("bot token is empty")
	}

	b, err := bot.New(cfg.BotToken, opts...)
	if err != nil {
		log.Printf("ERROR: Failed to create bot: %v", err)
		return fmt.Errorf("failed to create bot: %w", err)
	}

	log.Printf("INFO: Bot created successfully (ID: %d)", b.ID())

	// Register handlers
	log.Println("INFO: Registering handlers...")
	b.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeExact, h.HandleStart)
	b.RegisterHandler(bot.HandlerTypeMessageText, "", bot.MatchTypePrefix, h.HandleMessage)
	b.RegisterHandler(bot.HandlerTypeCallbackQueryData, "", bot.MatchTypePrefix, h.HandleCallbackQuery)
	log.Println("INFO: Handlers registered")

	// Start bot
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	// Start background status monitoring
	log.Println("INFO: Starting background status monitoring...")
	h.StartBackgroundMonitoring(ctx)
	log.Println("INFO: Background monitoring started")

	log.Println("INFO: Bot started. Press Ctrl+C to stop.")

	// Start is blocking and will return when context is cancelled
	b.Start(ctx)

	log.Println("INFO: Bot stopped")
	return nil
}
