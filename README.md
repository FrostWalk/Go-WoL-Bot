# Wake-on-LAN Telegram Bot

A Golang Telegram bot that enables remote Wake-on-LAN functionality for devices on your local network.

## Features

- User authentication via Telegram user IDs
- Device management (add, edit, delete)
- Real-time device status monitoring via ICMP pings
- Wake-on-LAN packet sending with status verification
- Interactive UI with inline keyboards and conversation flows
- Per-device configurable wake timeout
- Systemd integration for auto-start at boot
- Debian package for easy installation

## Building

```bash
# Build Debian package using Docker (for ARM/Raspberry Pi)
./build-deb.sh
```

The script will:

- Build the Go binary for ARM architecture
- Create a Debian package
- Ensure the generated .deb file has correct user permissions

## Installation

```bash
sudo dpkg -i wol-bot.deb
```

## Configuration

Edit `/etc/wol-bot/config.toml` to configure the bot:

- `bot_token`: Your Telegram bot token from @BotFather
- `allowed_user_ids`: Array of authorized Telegram user IDs
- `data_file`: Path to device storage JSON file
- `default_wake_timeout_seconds`: Default wait time after WoL before checking status
- `ping_interval_seconds`: Interval between ping checks
- `max_ping_attempts`: Maximum ping attempts before giving up

## Usage

Start a conversation with your bot on Telegram and use the menu buttons to:

- List all devices and their status
- Add new devices
- Wake devices
- Edit device settings (including per-device wake timeout)
- Delete devices

