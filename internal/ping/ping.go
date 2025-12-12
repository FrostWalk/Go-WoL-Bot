package ping

import (
	"context"
	"fmt"
	"time"

	probing "github.com/prometheus-community/pro-bing"
)

// Status represents the online status of a device
type Status string

const (
	StatusOnline  Status = "online"
	StatusOffline Status = "offline"
	StatusUnknown Status = "unknown"
)

// CheckStatus checks if a device is online by pinging its IP address
func CheckStatus(ipAddress string, timeout time.Duration) (Status, error) {
	if ipAddress == "" {
		return StatusUnknown, nil
	}

	// Create pinger
	pinger, err := probing.NewPinger(ipAddress)
	if err != nil {
		return StatusUnknown, fmt.Errorf("failed to create pinger: %w", err)
	}

	// Configure pinger
	pinger.SetPrivileged(true) // Required for ICMP on Linux
	pinger.Count = 1
	pinger.Timeout = timeout

	// Run ping (ignore error, check statistics instead)
	_ = pinger.Run()

	// Check statistics to determine if packets were received
	// This is more reliable than checking the error, as pinger.Run() might
	// return an error even if packets were successfully received
	stats := pinger.Statistics()
	if stats.PacketsRecv > 0 {
		return StatusOnline, nil
	}

	return StatusOffline, nil
}

// CheckStatusWithContext checks device status with a context for cancellation
func CheckStatusWithContext(ctx context.Context, ipAddress string, timeout time.Duration) (Status, error) {
	if ipAddress == "" {
		return StatusUnknown, nil
	}

	// Create pinger
	pinger, err := probing.NewPinger(ipAddress)
	if err != nil {
		return StatusUnknown, fmt.Errorf("failed to create pinger: %w", err)
	}

	// Configure pinger
	pinger.SetPrivileged(true) // Required for ICMP on Linux
	pinger.Count = 1
	pinger.Timeout = timeout

	// Run ping in a goroutine
	done := make(chan error, 1)
	go func() {
		done <- pinger.Run()
	}()

	// Wait for completion or context cancellation
	select {
	case <-ctx.Done():
		pinger.Stop()
		return StatusUnknown, ctx.Err()
	case <-done:
		// Check statistics regardless of error
		// pinger.Run() might return an error even if packets were received
		stats := pinger.Statistics()
		if stats.PacketsRecv > 0 {
			return StatusOnline, nil
		}
		return StatusOffline, nil
	}
}
