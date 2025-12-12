package handlers

import (
	"context"
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/frostwalk/go-wol-bot/internal/config"
	"github.com/frostwalk/go-wol-bot/internal/device"
	"github.com/frostwalk/go-wol-bot/internal/ping"
	"github.com/frostwalk/go-wol-bot/internal/wol"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

// Handlers holds all handler dependencies
type Handlers struct {
	cfg             *config.Config
	storage         *device.Storage
	conversationMgr *ConversationManager
	statusCache     map[string]ping.Status
	statusCacheTime map[string]time.Time
	statusCacheMu   sync.RWMutex // Protects statusCache and statusCacheTime
}

// NewHandlers creates a new handlers instance
func NewHandlers(cfg *config.Config, storage *device.Storage) *Handlers {
	return &Handlers{
		cfg:             cfg,
		storage:         storage,
		conversationMgr: NewConversationManager(),
		statusCache:     make(map[string]ping.Status),
		statusCacheTime: make(map[string]time.Time),
	}
}

// Helper functions for error handling

// editMessageText safely edits a message and logs any errors
func (h *Handlers) editMessageText(ctx context.Context, b *bot.Bot, params *bot.EditMessageTextParams) {
	if _, err := b.EditMessageText(ctx, params); err != nil {
		log.Printf("ERROR: Failed to edit message (chatID: %d, messageID: %d): %v", params.ChatID, params.MessageID, err)
	}
}

// sendMessage safely sends a message and logs any errors
func (h *Handlers) sendMessage(ctx context.Context, b *bot.Bot, params *bot.SendMessageParams) {
	if _, err := b.SendMessage(ctx, params); err != nil {
		log.Printf("ERROR: Failed to send message (chatID: %d): %v", params.ChatID, err)
	}
}

// answerCallbackQuery safely answers a callback query and logs any errors
func (h *Handlers) answerCallbackQuery(ctx context.Context, b *bot.Bot, params *bot.AnswerCallbackQueryParams) {
	if _, err := b.AnswerCallbackQuery(ctx, params); err != nil {
		log.Printf("ERROR: Failed to answer callback query (ID: %s): %v", params.CallbackQueryID, err)
	}
}

// HandleStart handles the /start command
func (h *Handlers) HandleStart(ctx context.Context, b *bot.Bot, update *models.Update) {
	text := "Welcome to Wake-on-LAN Bot! 🚀\n\n" +
		"Use the menu below to manage your devices."

	h.sendMessage(ctx, b, &bot.SendMessageParams{
		ChatID:      update.Message.Chat.ID,
		Text:        text,
		ReplyMarkup: BuildMainMenuKeyboard(),
	})
}

// HandleMessage handles regular text messages (for conversation flows)
func (h *Handlers) HandleMessage(ctx context.Context, b *bot.Bot, update *models.Update) {
	userID := update.Message.From.ID
	data := h.conversationMgr.GetData(userID)

	if data == nil {
		// No active conversation, show main menu
		h.sendMessage(ctx, b, &bot.SendMessageParams{
			ChatID:      update.Message.Chat.ID,
			Text:        "Use the menu to interact with the bot.",
			ReplyMarkup: BuildMainMenuKeyboard(),
		})
		return
	}

	text := update.Message.Text

	switch data.State {
	case StateWaitingForDeviceName:
		data.DeviceName = text
		data.State = StateWaitingForMACAddress
		h.conversationMgr.SetData(userID, data)
		h.sendMessage(ctx, b, &bot.SendMessageParams{
			ChatID:      update.Message.Chat.ID,
			Text:        "Enter the MAC address (format: XX:XX:XX:XX:XX:XX or XX-XX-XX-XX-XX-XX):",
			ReplyMarkup: BuildCancelKeyboard(),
		})

	case StateWaitingForMACAddress:
		mac := normalizeMAC(text)
		if !isValidMAC(mac) {
			h.sendMessage(ctx, b, &bot.SendMessageParams{
				ChatID:      update.Message.Chat.ID,
				Text:        "Invalid MAC address format. Please enter a valid MAC address (XX:XX:XX:XX:XX:XX):",
				ReplyMarkup: BuildCancelKeyboard(),
			})
			return
		}
		data.MACAddress = mac
		data.State = StateWaitingForIPAddress
		h.conversationMgr.SetData(userID, data)
		h.sendMessage(ctx, b, &bot.SendMessageParams{
			ChatID:      update.Message.Chat.ID,
			Text:        "Enter the IP address (optional, press /skip to skip):",
			ReplyMarkup: BuildCancelKeyboard(),
		})

	case StateWaitingForIPAddress:
		if strings.ToLower(text) == "/skip" {
			data.IPAddress = ""
		} else {
			if !isValidIP(text) {
				h.sendMessage(ctx, b, &bot.SendMessageParams{
					ChatID:      update.Message.Chat.ID,
					Text:        "Invalid IP address format. Please enter a valid IP address or /skip:",
					ReplyMarkup: BuildCancelKeyboard(),
				})
				return
			}
			data.IPAddress = text
		}
		data.State = StateWaitingForWakeTimeout
		h.conversationMgr.SetData(userID, data)
		h.sendMessage(ctx, b, &bot.SendMessageParams{
			ChatID:      update.Message.Chat.ID,
			Text:        fmt.Sprintf("Enter wake timeout in seconds (optional, default: %d, press /skip to use default):", h.cfg.DefaultWakeTimeoutSec),
			ReplyMarkup: BuildCancelKeyboard(),
		})

	case StateWaitingForWakeTimeout:
		var timeout *int
		if strings.ToLower(text) == "/skip" {
			timeout = nil
		} else {
			val, err := strconv.Atoi(text)
			if err != nil || val < 0 {
				h.sendMessage(ctx, b, &bot.SendMessageParams{
					ChatID:      update.Message.Chat.ID,
					Text:        "Invalid timeout value. Please enter a positive number or /skip:",
					ReplyMarkup: BuildCancelKeyboard(),
				})
				return
			}
			timeout = &val
		}

		// Create device
		dev := device.NewDevice(data.DeviceName, data.MACAddress, data.IPAddress, timeout)
		if err := h.storage.Add(dev); err != nil {
			log.Printf("ERROR: Failed to add device %s: %v", dev.Name, err)
			h.sendMessage(ctx, b, &bot.SendMessageParams{
				ChatID:      update.Message.Chat.ID,
				Text:        fmt.Sprintf("Error adding device: %v", err),
				ReplyMarkup: BuildMainMenuKeyboard(),
			})
		} else {
			log.Printf("INFO: Added device %s (%s)", dev.Name, dev.MACAddress)
			h.sendMessage(ctx, b, &bot.SendMessageParams{
				ChatID:      update.Message.Chat.ID,
				Text:        fmt.Sprintf("✅ Device '%s' added successfully!", dev.Name),
				ReplyMarkup: BuildMainMenuKeyboard(),
			})
		}
		h.conversationMgr.ClearState(userID)

	case StateWaitingForEditValue:
		dev, err := h.storage.GetByID(data.DeviceID)
		if err != nil {
			h.sendMessage(ctx, b, &bot.SendMessageParams{
				ChatID:      update.Message.Chat.ID,
				Text:        fmt.Sprintf("Error: %v", err),
				ReplyMarkup: BuildMainMenuKeyboard(),
			})
			h.conversationMgr.ClearState(userID)
			return
		}

		switch data.FieldName {
		case "name":
			dev.Update(text, dev.MACAddress, dev.IPAddress, dev.WakeTimeoutSeconds)
		case "mac":
			mac := normalizeMAC(text)
			if !isValidMAC(mac) {
				h.sendMessage(ctx, b, &bot.SendMessageParams{
					ChatID:      update.Message.Chat.ID,
					Text:        "Invalid MAC address format. Please enter a valid MAC address:",
					ReplyMarkup: BuildCancelKeyboard(),
				})
				return
			}
			dev.Update(dev.Name, mac, dev.IPAddress, dev.WakeTimeoutSeconds)
		case "ip":
			if strings.ToLower(text) == "/skip" {
				dev.Update(dev.Name, dev.MACAddress, "", dev.WakeTimeoutSeconds)
			} else {
				if !isValidIP(text) {
					h.sendMessage(ctx, b, &bot.SendMessageParams{
						ChatID:      update.Message.Chat.ID,
						Text:        "Invalid IP address format. Please enter a valid IP address or /skip:",
						ReplyMarkup: BuildCancelKeyboard(),
					})
					return
				}
				dev.Update(dev.Name, dev.MACAddress, text, dev.WakeTimeoutSeconds)
			}
		case "timeout":
			var timeout *int
			if strings.ToLower(text) == "/skip" {
				timeout = nil
			} else {
				val, err := strconv.Atoi(text)
				if err != nil || val < 0 {
					h.sendMessage(ctx, b, &bot.SendMessageParams{
						ChatID:      update.Message.Chat.ID,
						Text:        "Invalid timeout value. Please enter a positive number or /skip:",
						ReplyMarkup: BuildCancelKeyboard(),
					})
					return
				}
				timeout = &val
			}
			dev.Update(dev.Name, dev.MACAddress, dev.IPAddress, timeout)
		}

		if err := h.storage.Update(dev); err != nil {
			log.Printf("ERROR: Failed to update device %s: %v", dev.ID, err)
			h.sendMessage(ctx, b, &bot.SendMessageParams{
				ChatID:      update.Message.Chat.ID,
				Text:        fmt.Sprintf("Error updating device: %v", err),
				ReplyMarkup: BuildMainMenuKeyboard(),
			})
		} else {
			log.Printf("INFO: Updated device %s (%s)", dev.Name, dev.ID)
			h.sendMessage(ctx, b, &bot.SendMessageParams{
				ChatID:      update.Message.Chat.ID,
				Text:        fmt.Sprintf("✅ Device '%s' updated successfully!", dev.Name),
				ReplyMarkup: BuildMainMenuKeyboard(),
			})
		}
		h.conversationMgr.ClearState(userID)
	}
}

// HandleCallbackQuery handles callback queries from inline keyboards
func (h *Handlers) HandleCallbackQuery(ctx context.Context, b *bot.Bot, update *models.Update) {
	callback := update.CallbackQuery
	data := callback.Data

	// Check if message is accessible
	if callback.Message.Message == nil {
		// Inline message, can't edit
		h.answerCallbackQuery(ctx, b, &bot.AnswerCallbackQueryParams{
			CallbackQueryID: callback.ID,
			Text:            "This action is not available for inline messages.",
			ShowAlert:       true,
		})
		return
	}

	msg := callback.Message.Message
	chatID := msg.Chat.ID
	messageID := msg.ID
	userID := callback.From.ID

	// Answer callback query
	h.answerCallbackQuery(ctx, b, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: callback.ID,
	})

	switch {
	case data == "main_menu":
		h.showMainMenu(ctx, b, chatID, messageID)

	case data == "list_devices":
		h.listDevices(ctx, b, chatID, messageID)

	case data == "add_device":
		h.startAddDeviceWithUser(ctx, b, chatID, messageID, userID)

	case data == "wake_device":
		h.showWakeDeviceMenu(ctx, b, chatID, messageID)

	case data == "help":
		h.showHelp(ctx, b, chatID, messageID)

	case data == "cancel":
		h.conversationMgr.ClearState(userID)
		h.editMessageText(ctx, b, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        "Operation cancelled.",
			ReplyMarkup: BuildMainMenuKeyboard(),
		})

	case strings.HasPrefix(data, "device_"):
		deviceID := strings.TrimPrefix(data, "device_")
		h.showDeviceDetails(ctx, b, chatID, messageID, deviceID)

	case strings.HasPrefix(data, "wake_"):
		deviceID := strings.TrimPrefix(data, "wake_")
		h.wakeDevice(ctx, b, chatID, messageID, deviceID)

	case strings.HasPrefix(data, "edit_field_"):
		// Format: "edit_field_<fieldName>_<deviceID>"
		// Remove "edit_field_" prefix (11 characters)
		if len(data) <= 11 {
			h.editMessageText(ctx, b, &bot.EditMessageTextParams{
				ChatID:      chatID,
				MessageID:   messageID,
				Text:        "Error: Invalid callback data format (too short)",
				ReplyMarkup: BuildMainMenuKeyboard(),
			})
			break
		}

		remaining := data[11:] // Skip "edit_field_"
		// Find the last underscore to separate field name from device ID
		// Field names are: name, mac, ip, timeout (all single words, no underscores)
		// Device IDs are UUIDs (contain hyphens, not underscores)
		lastUnderscore := strings.LastIndex(remaining, "_")
		if lastUnderscore > 0 && lastUnderscore < len(remaining)-1 {
			fieldName := remaining[:lastUnderscore]
			deviceID := remaining[lastUnderscore+1:]

			// Validate field name
			validFields := map[string]bool{"name": true, "mac": true, "ip": true, "timeout": true}
			if !validFields[fieldName] {
				h.editMessageText(ctx, b, &bot.EditMessageTextParams{
					ChatID:      chatID,
					MessageID:   messageID,
					Text:        fmt.Sprintf("Error: Invalid field name: %s", fieldName),
					ReplyMarkup: BuildMainMenuKeyboard(),
				})
				break
			}

			h.startEditFieldWithUser(ctx, b, chatID, messageID, deviceID, fieldName, userID)
		} else {
			// Invalid format - send error message
			h.editMessageText(ctx, b, &bot.EditMessageTextParams{
				ChatID:      chatID,
				MessageID:   messageID,
				Text:        fmt.Sprintf("Error: Invalid callback data format. Remaining: %s, LastIndex: %d", remaining, lastUnderscore),
				ReplyMarkup: BuildMainMenuKeyboard(),
			})
		}

	case strings.HasPrefix(data, "edit_"):
		deviceID := strings.TrimPrefix(data, "edit_")
		h.startEditDevice(ctx, b, chatID, messageID, deviceID)

	case strings.HasPrefix(data, "delete_"):
		deviceID := strings.TrimPrefix(data, "delete_")
		h.deleteDevice(ctx, b, chatID, messageID, deviceID)
	}
}

// Helper methods

func (h *Handlers) showMainMenu(ctx context.Context, b *bot.Bot, chatID int64, messageID int) {
	h.editMessageText(ctx, b, &bot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        "Welcome to Wake-on-LAN Bot! 🚀\n\nUse the menu below to manage your devices.",
		ReplyMarkup: BuildMainMenuKeyboard(),
	})
}

func (h *Handlers) listDevices(ctx context.Context, b *bot.Bot, chatID int64, messageID int) {
	devices := h.storage.GetAll()
	statuses := h.getDeviceStatuses(devices)

	if len(devices) == 0 {
		h.editMessageText(ctx, b, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        "No devices configured. Add a device to get started!",
			ReplyMarkup: BuildDeviceListKeyboard(devices, statuses),
		})
		return
	}

	var text strings.Builder
	text.WriteString("📋 *Devices:*\n\n")

	for _, d := range devices {
		status := statuses[d.ID]
		var statusIcon, statusText string
		switch status {
		case ping.StatusOnline:
			statusIcon = "🟢"
			statusText = "Online"
		case ping.StatusOffline:
			statusIcon = "🔴"
			statusText = "Offline"
		default:
			statusIcon = "❓"
			statusText = "Unknown"
		}

		timeout := d.GetWakeTimeout(h.cfg.DefaultWakeTimeoutSec)
		text.WriteString(fmt.Sprintf("%s *%s*\n", statusIcon, d.Name))
		text.WriteString(fmt.Sprintf("   Status: %s\n", statusText))
		text.WriteString(fmt.Sprintf("   MAC: `%s`\n", d.MACAddress))
		if d.IPAddress != "" {
			text.WriteString(fmt.Sprintf("   IP: `%s`\n", d.IPAddress))
		} else {
			text.WriteString("   IP: Not set\n")
		}
		text.WriteString(fmt.Sprintf("   Wake Timeout: %d seconds\n\n", timeout))
	}

	h.editMessageText(ctx, b, &bot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        text.String(),
		ParseMode:   models.ParseModeMarkdown,
		ReplyMarkup: BuildDeviceListKeyboard(devices, statuses),
	})
}

func (h *Handlers) showDeviceDetails(ctx context.Context, b *bot.Bot, chatID int64, messageID int, deviceID string) {
	dev, err := h.storage.GetByID(deviceID)
	if err != nil {
		h.editMessageText(ctx, b, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        fmt.Sprintf("Error: %v", err),
			ReplyMarkup: BuildMainMenuKeyboard(),
		})
		return
	}

	status := h.getDeviceStatus(dev)
	var statusIcon, statusText string
	switch status {
	case ping.StatusOnline:
		statusIcon = "🟢"
		statusText = "Online"
	case ping.StatusOffline:
		statusIcon = "🔴"
		statusText = "Offline"
	default:
		statusIcon = "❓"
		statusText = "Unknown"
	}

	timeout := dev.GetWakeTimeout(h.cfg.DefaultWakeTimeoutSec)

	text := fmt.Sprintf(
		"%s *%s*\n\n"+
			"Status: %s\n"+
			"MAC Address: `%s`\n"+
			"IP Address: `%s`\n"+
			"Wake Timeout: %d seconds",
		statusIcon, dev.Name,
		statusText,
		dev.MACAddress,
		func() string {
			if dev.IPAddress != "" {
				return dev.IPAddress
			}
			return "Not set"
		}(),
		timeout,
	)

	h.editMessageText(ctx, b, &bot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        text,
		ParseMode:   models.ParseModeMarkdown,
		ReplyMarkup: BuildDeviceActionsKeyboard(deviceID),
	})
}

func (h *Handlers) startAddDeviceWithUser(ctx context.Context, b *bot.Bot, chatID int64, messageID int, userID int64) {
	h.conversationMgr.StartAddDevice(userID)

	h.editMessageText(ctx, b, &bot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        "Let's add a new device!\n\nEnter the device name:",
		ReplyMarkup: BuildCancelKeyboard(),
	})
}

func (h *Handlers) showWakeDeviceMenu(ctx context.Context, b *bot.Bot, chatID int64, messageID int) {
	devices := h.storage.GetAll()

	if len(devices) == 0 {
		h.editMessageText(ctx, b, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        "No devices configured. Add a device first!",
			ReplyMarkup: BuildMainMenuKeyboard(),
		})
		return
	}

	h.editMessageText(ctx, b, &bot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        "Select a device to wake:",
		ReplyMarkup: BuildWakeDeviceKeyboard(devices),
	})
}

func (h *Handlers) wakeDevice(ctx context.Context, b *bot.Bot, chatID int64, messageID int, deviceID string) {
	dev, err := h.storage.GetByID(deviceID)
	if err != nil {
		log.Printf("ERROR: Failed to get device %s: %v", deviceID, err)
		h.editMessageText(ctx, b, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        fmt.Sprintf("Error: %v", err),
			ReplyMarkup: BuildMainMenuKeyboard(),
		})
		return
	}

	// Send WoL packet
	if err := wol.SendMagicPacket(dev.MACAddress); err != nil {
		log.Printf("ERROR: Failed to send WoL packet to device %s (%s): %v", dev.Name, dev.MACAddress, err)
		h.editMessageText(ctx, b, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        fmt.Sprintf("❌ Error sending Wake-on-LAN packet: %v", err),
			ReplyMarkup: BuildDeviceActionsKeyboard(deviceID),
		})
		return
	}

	log.Printf("INFO: Sent WoL packet to device %s (%s)", dev.Name, dev.MACAddress)

	timeout := time.Duration(dev.GetWakeTimeout(h.cfg.DefaultWakeTimeoutSec)) * time.Second

	// Update message to show "Waking up..."
	h.editMessageText(ctx, b, &bot.EditMessageTextParams{
		ChatID:    chatID,
		MessageID: messageID,
		Text:      fmt.Sprintf("⚡ Sending Wake-on-LAN packet to %s...\n\nWaiting %d seconds before checking status...", dev.Name, int(timeout.Seconds())),
	})

	// Wait for timeout
	time.Sleep(timeout)

	// Check status
	if dev.IPAddress == "" {
		h.editMessageText(ctx, b, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        fmt.Sprintf("✅ Wake-on-LAN packet sent to %s!\n\n⚠️ Cannot verify status (no IP address configured).", dev.Name),
			ReplyMarkup: BuildDeviceActionsKeyboard(deviceID),
		})
		return
	}

	// Ping device at intervals
	status := h.checkDeviceStatusWithRetries(dev, h.cfg.PingIntervalSeconds, h.cfg.MaxPingAttempts)

	if status == ping.StatusOnline {
		h.editMessageText(ctx, b, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        fmt.Sprintf("✅ Device '%s' is now online! 🟢", dev.Name),
			ReplyMarkup: BuildDeviceActionsKeyboard(deviceID),
		})
	} else {
		h.editMessageText(ctx, b, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        fmt.Sprintf("⚠️ Wake-on-LAN packet sent to '%s', but device is not responding to pings yet. It may still be booting up. 🔴", dev.Name),
			ReplyMarkup: BuildDeviceActionsKeyboard(deviceID),
		})
	}
}

func (h *Handlers) startEditDevice(ctx context.Context, b *bot.Bot, chatID int64, messageID int, deviceID string) {
	dev, err := h.storage.GetByID(deviceID)
	if err != nil {
		h.editMessageText(ctx, b, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        fmt.Sprintf("Error: %v", err),
			ReplyMarkup: BuildMainMenuKeyboard(),
		})
		return
	}

	h.editMessageText(ctx, b, &bot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        fmt.Sprintf("Select which field to edit for '%s':", dev.Name),
		ReplyMarkup: BuildEditFieldKeyboard(deviceID),
	})
}

func (h *Handlers) startEditFieldWithUser(ctx context.Context, b *bot.Bot, chatID int64, messageID int, deviceID, fieldName string, userID int64) {
	// Validate deviceID format (should be a UUID)
	if len(deviceID) != 36 || strings.Count(deviceID, "-") != 4 {
		log.Printf("ERROR: Invalid device ID format: %s", deviceID)
		h.editMessageText(ctx, b, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        fmt.Sprintf("Error: Invalid device ID format: %s", deviceID),
			ReplyMarkup: BuildMainMenuKeyboard(),
		})
		return
	}

	dev, err := h.storage.GetByID(deviceID)
	if err != nil {
		log.Printf("ERROR: Failed to get device %s for editing: %v", deviceID, err)
		h.editMessageText(ctx, b, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        fmt.Sprintf("Error: %v", err),
			ReplyMarkup: BuildMainMenuKeyboard(),
		})
		return
	}

	data := &ConversationData{
		State:     StateWaitingForEditValue,
		DeviceID:  deviceID,
		FieldName: fieldName,
	}
	h.conversationMgr.SetData(userID, data)

	var prompt string
	switch fieldName {
	case "name":
		prompt = fmt.Sprintf("Enter new name for '%s' (current: %s):", dev.Name, dev.Name)
	case "mac":
		prompt = fmt.Sprintf("Enter new MAC address (current: %s):", dev.MACAddress)
	case "ip":
		prompt = fmt.Sprintf("Enter new IP address (current: %s, or /skip to remove):", func() string {
			if dev.IPAddress != "" {
				return dev.IPAddress
			}
			return "Not set"
		}())
	case "timeout":
		currentTimeout := dev.GetWakeTimeout(h.cfg.DefaultWakeTimeoutSec)
		prompt = fmt.Sprintf("Enter new wake timeout in seconds (current: %d, or /skip to use default):", currentTimeout)
	default:
		h.editMessageText(ctx, b, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        "Invalid field",
			ReplyMarkup: BuildDeviceActionsKeyboard(deviceID),
		})
		return
	}

	h.editMessageText(ctx, b, &bot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        prompt,
		ReplyMarkup: BuildCancelKeyboard(),
	})
}

func (h *Handlers) deleteDevice(ctx context.Context, b *bot.Bot, chatID int64, messageID int, deviceID string) {
	dev, err := h.storage.GetByID(deviceID)
	if err != nil {
		log.Printf("ERROR: Failed to get device %s for deletion: %v", deviceID, err)
		h.editMessageText(ctx, b, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        fmt.Sprintf("Error: %v", err),
			ReplyMarkup: BuildMainMenuKeyboard(),
		})
		return
	}

	if err := h.storage.Delete(deviceID); err != nil {
		log.Printf("ERROR: Failed to delete device %s: %v", deviceID, err)
		h.editMessageText(ctx, b, &bot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Text:        fmt.Sprintf("Error deleting device: %v", err),
			ReplyMarkup: BuildMainMenuKeyboard(),
		})
		return
	}

	log.Printf("INFO: Deleted device %s (%s)", dev.Name, deviceID)

	h.editMessageText(ctx, b, &bot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        fmt.Sprintf("✅ Device '%s' deleted successfully!", dev.Name),
		ReplyMarkup: BuildMainMenuKeyboard(),
	})
}

func (h *Handlers) showHelp(ctx context.Context, b *bot.Bot, chatID int64, messageID int) {
	text := "📖 *Help*\n\n" +
		"*Commands:*\n" +
		"/start - Show main menu\n\n" +
		"*Features:*\n" +
		"• Add devices with name, MAC address, IP (optional), and wake timeout\n" +
		"• View device status (online/offline) via ping\n" +
		"• Wake devices remotely using Wake-on-LAN\n" +
		"• Edit device settings including per-device wake timeout\n" +
		"• Delete devices\n\n" +
		"*Wake Timeout:*\n" +
		"Each device can have its own wake timeout. This is how long the bot waits after sending the WoL packet before checking if the device is online.\n\n" +
		"*Status Checking:*\n" +
		"Devices with IP addresses are pinged to determine their status. Devices without IP addresses show 'Unknown' status."

	h.editMessageText(ctx, b, &bot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        text,
		ParseMode:   models.ParseModeMarkdown,
		ReplyMarkup: BuildMainMenuKeyboard(),
	})
}

// Status checking helpers

func (h *Handlers) getDeviceStatuses(devices []*device.Device) map[string]ping.Status {
	statuses := make(map[string]ping.Status)
	for _, d := range devices {
		statuses[d.ID] = h.getDeviceStatus(d)
	}
	return statuses
}

func (h *Handlers) getDeviceStatus(dev *device.Device) ping.Status {
	// Check cache (5 minute TTL) with read lock
	h.statusCacheMu.RLock()
	cached, cachedExists := h.statusCache[dev.ID]
	cacheTime, timeExists := h.statusCacheTime[dev.ID]
	h.statusCacheMu.RUnlock()

	if cachedExists && timeExists {
		if time.Since(cacheTime) < 5*time.Minute {
			return cached
		}
	}

	if dev.IPAddress == "" {
		return ping.StatusUnknown
	}

	status, _ := ping.CheckStatus(dev.IPAddress, 3*time.Second)

	// Update cache with write lock
	h.statusCacheMu.Lock()
	h.statusCache[dev.ID] = status
	h.statusCacheTime[dev.ID] = time.Now()
	h.statusCacheMu.Unlock()

	return status
}

func (h *Handlers) checkDeviceStatusWithRetries(dev *device.Device, intervalSeconds, maxAttempts int) ping.Status {
	if dev.IPAddress == "" {
		return ping.StatusUnknown
	}

	interval := time.Duration(intervalSeconds) * time.Second
	for i := 0; i < maxAttempts; i++ {
		status, _ := ping.CheckStatus(dev.IPAddress, 3*time.Second)

		// Update cache with write lock
		h.statusCacheMu.Lock()
		h.statusCache[dev.ID] = status
		h.statusCacheTime[dev.ID] = time.Now()
		h.statusCacheMu.Unlock()

		if status == ping.StatusOnline {
			return status
		}
		if i < maxAttempts-1 {
			time.Sleep(interval)
		}
	}

	return ping.StatusOffline
}

// StartBackgroundMonitoring starts a background goroutine that periodically pings all devices
// to keep their status updated. It runs until the context is cancelled.
func (h *Handlers) StartBackgroundMonitoring(ctx context.Context) {
	interval := time.Duration(h.cfg.BackgroundPingIntervalSec) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Run immediately on start, then at intervals
	go func() {
		h.updateAllDeviceStatuses()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				h.updateAllDeviceStatuses()
			}
		}
	}()
}

// updateAllDeviceStatuses pings all devices with IP addresses and updates the status cache
func (h *Handlers) updateAllDeviceStatuses() {
	devices := h.storage.GetAll()

	for _, dev := range devices {
		// Only ping devices with IP addresses
		if dev.IPAddress == "" {
			continue
		}

		// Ping device with a short timeout
		status, err := ping.CheckStatus(dev.IPAddress, 3*time.Second)
		if err != nil {
			log.Printf("ERROR: Failed to ping device %s (%s): %v", dev.Name, dev.IPAddress, err)
			// On error, mark as offline
			status = ping.StatusOffline
		}

		// Update cache atomically
		h.statusCacheMu.Lock()
		oldStatus := h.statusCache[dev.ID]
		h.statusCache[dev.ID] = status
		h.statusCacheTime[dev.ID] = time.Now()
		h.statusCacheMu.Unlock()

		// Log status changes
		if oldStatus != status {
			log.Printf("INFO: Device %s (%s) status changed: %s -> %s", dev.Name, dev.IPAddress, oldStatus, status)
		}
	}
}

// Validation helpers

func normalizeMAC(mac string) string {
	// Replace dashes with colons
	mac = strings.ReplaceAll(mac, "-", ":")
	// Remove spaces
	mac = strings.ReplaceAll(mac, " ", "")
	return strings.ToUpper(mac)
}

func isValidMAC(mac string) bool {
	_, err := net.ParseMAC(mac)
	return err == nil
}

func isValidIP(ip string) bool {
	return net.ParseIP(ip) != nil
}
