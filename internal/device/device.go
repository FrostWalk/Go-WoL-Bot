package device

import (
	"time"

	"github.com/google/uuid"
)

// Device represents a network device that can be woken via Wake-on-LAN
type Device struct {
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	MACAddress         string    `json:"mac_address"`
	IPAddress          string    `json:"ip_address,omitempty"`
	WakeTimeoutSeconds *int      `json:"wake_timeout_seconds,omitempty"` // Per-device timeout, nil uses default
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// GetWakeTimeout returns the device's wake timeout, or the default if not set
func (d *Device) GetWakeTimeout(defaultTimeout int) int {
	if d.WakeTimeoutSeconds != nil {
		return *d.WakeTimeoutSeconds
	}
	return defaultTimeout
}

// NewDevice creates a new device with the given parameters
func NewDevice(name, macAddress, ipAddress string, wakeTimeoutSeconds *int) *Device {
	now := time.Now()
	return &Device{
		ID:                 uuid.New().String(),
		Name:               name,
		MACAddress:         macAddress,
		IPAddress:          ipAddress,
		WakeTimeoutSeconds: wakeTimeoutSeconds,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
}

// Update updates the device fields
func (d *Device) Update(name, macAddress, ipAddress string, wakeTimeoutSeconds *int) {
	d.Name = name
	d.MACAddress = macAddress
	d.IPAddress = ipAddress
	d.WakeTimeoutSeconds = wakeTimeoutSeconds
	d.UpdatedAt = time.Now()
}
