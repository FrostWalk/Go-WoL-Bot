package auth

import (
	"context"
	"log"

	"wol-bot/internal/config"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

// Middleware creates an authentication middleware that checks user IDs
func Middleware(cfg *config.Config) bot.Middleware {
	return func(next bot.HandlerFunc) bot.HandlerFunc {
		return func(ctx context.Context, b *bot.Bot, update *models.Update) {
			// Get user ID from update
			var userID int64

			if update.Message != nil && update.Message.From != nil {
				userID = update.Message.From.ID
			} else if update.CallbackQuery != nil {
				userID = update.CallbackQuery.From.ID
			} else {
				// No user information, skip
				return
			}

			// Check if user is allowed
			if !cfg.IsUserAllowed(userID) {
				log.Printf("WARN: Unauthorized access attempt from user ID %d", userID)
				// Send polite rejection message
				if update.Message != nil {
					b.SendMessage(ctx, &bot.SendMessageParams{
						ChatID: update.Message.Chat.ID,
						Text:   "Sorry, you are not authorized to use this bot.",
					})
				} else if update.CallbackQuery != nil {
					b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
						CallbackQueryID: update.CallbackQuery.ID,
						Text:            "You are not authorized to use this bot.",
						ShowAlert:       true,
					})
				}
				return
			}

			// User is authorized, proceed
			next(ctx, b, update)
		}
	}
}
