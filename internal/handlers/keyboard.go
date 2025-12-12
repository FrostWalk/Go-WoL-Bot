package handlers

import (
	"github.com/frostwalk/go-wol-bot/internal/device"
	"github.com/frostwalk/go-wol-bot/internal/ping"

	"github.com/go-telegram/bot/models"
)

// BuildMainMenuKeyboard builds the main menu inline keyboard
func BuildMainMenuKeyboard() *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: "📋 List Devices", CallbackData: "list_devices"},
			},
			{
				{Text: "➕ Add Device", CallbackData: "add_device"},
			},
			{
				{Text: "⚡ Wake Device", CallbackData: "wake_device"},
			},
			{
				{Text: "ℹ️ Help", CallbackData: "help"},
			},
		},
	}
}

// BuildDeviceListKeyboard builds a keyboard for device list actions
func BuildDeviceListKeyboard(devices []*device.Device, statuses map[string]ping.Status) *models.InlineKeyboardMarkup {
	if len(devices) == 0 {
		return &models.InlineKeyboardMarkup{
			InlineKeyboard: [][]models.InlineKeyboardButton{
				{
					{Text: "🔙 Back to Menu", CallbackData: "main_menu"},
				},
			},
		}
	}

	var keyboard [][]models.InlineKeyboardButton

	for _, d := range devices {
		status := statuses[d.ID]
		var statusIcon string
		switch status {
		case ping.StatusOnline:
			statusIcon = "🟢"
		case ping.StatusOffline:
			statusIcon = "🔴"
		default:
			statusIcon = "❓"
		}

		keyboard = append(keyboard, []models.InlineKeyboardButton{
			{
				Text:         statusIcon + " " + d.Name,
				CallbackData: "device_" + d.ID,
			},
		})
	}

	keyboard = append(keyboard, []models.InlineKeyboardButton{
		{Text: "🔙 Back to Menu", CallbackData: "main_menu"},
	})

	return &models.InlineKeyboardMarkup{
		InlineKeyboard: keyboard,
	}
}

// BuildDeviceActionsKeyboard builds a keyboard for device-specific actions
func BuildDeviceActionsKeyboard(deviceID string) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: "⚡ Wake", CallbackData: "wake_" + deviceID},
			},
			{
				{Text: "✏️ Edit", CallbackData: "edit_" + deviceID},
			},
			{
				{Text: "🗑️ Delete", CallbackData: "delete_" + deviceID},
			},
			{
				{Text: "🔙 Back to List", CallbackData: "list_devices"},
			},
		},
	}
}

// BuildEditFieldKeyboard builds a keyboard for selecting which field to edit
func BuildEditFieldKeyboard(deviceID string) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: "📝 Name", CallbackData: "edit_field_name_" + deviceID},
			},
			{
				{Text: "🔌 MAC Address", CallbackData: "edit_field_mac_" + deviceID},
			},
			{
				{Text: "🌐 IP Address", CallbackData: "edit_field_ip_" + deviceID},
			},
			{
				{Text: "⏱️ Wake Timeout", CallbackData: "edit_field_timeout_" + deviceID},
			},
			{
				{Text: "🔙 Cancel", CallbackData: "device_" + deviceID},
			},
		},
	}
}

// BuildWakeDeviceKeyboard builds a keyboard for selecting a device to wake
func BuildWakeDeviceKeyboard(devices []*device.Device) *models.InlineKeyboardMarkup {
	if len(devices) == 0 {
		return &models.InlineKeyboardMarkup{
			InlineKeyboard: [][]models.InlineKeyboardButton{
				{
					{Text: "🔙 Back to Menu", CallbackData: "main_menu"},
				},
			},
		}
	}

	var keyboard [][]models.InlineKeyboardButton

	for _, d := range devices {
		keyboard = append(keyboard, []models.InlineKeyboardButton{
			{
				Text:         "⚡ " + d.Name,
				CallbackData: "wake_" + d.ID,
			},
		})
	}

	keyboard = append(keyboard, []models.InlineKeyboardButton{
		{Text: "🔙 Back to Menu", CallbackData: "main_menu"},
	})

	return &models.InlineKeyboardMarkup{
		InlineKeyboard: keyboard,
	}
}

// BuildCancelKeyboard builds a simple cancel keyboard
func BuildCancelKeyboard() *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: "❌ Cancel", CallbackData: "cancel"},
			},
		},
	}
}
