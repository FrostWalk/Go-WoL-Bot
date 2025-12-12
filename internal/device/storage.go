package device

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
)

// Storage manages device storage with file locking
type Storage struct {
	filePath string
	mu       sync.RWMutex
	devices  map[string]*Device
}

// NewStorage creates a new storage instance
func NewStorage(filePath string) *Storage {
	return &Storage{
		filePath: filePath,
		devices:  make(map[string]*Device),
	}
}

// Load loads devices from the JSON file
func (s *Storage) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if file exists
	if _, err := os.Stat(s.filePath); os.IsNotExist(err) {
		// File doesn't exist, create empty storage
		s.devices = make(map[string]*Device)
		return nil
	}

	// Read file
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		log.Printf("ERROR: Failed to read storage file %s: %v", s.filePath, err)
		return fmt.Errorf("failed to read storage file: %w", err)
	}

	// If file is empty, initialize empty map
	if len(data) == 0 {
		s.devices = make(map[string]*Device)
		return nil
	}

	// Parse JSON
	var devices []*Device
	if err := json.Unmarshal(data, &devices); err != nil {
		log.Printf("ERROR: Failed to parse storage file %s: %v", s.filePath, err)
		return fmt.Errorf("failed to parse storage file: %w", err)
	}

	// Convert slice to map
	s.devices = make(map[string]*Device)
	for _, d := range devices {
		s.devices[d.ID] = d
	}

	return nil
}

// save writes devices to the JSON file
func (s *Storage) save() error {
	// Convert map to slice
	devices := make([]*Device, 0, len(s.devices))
	for _, d := range s.devices {
		devices = append(devices, d)
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(devices, "", "  ")
	if err != nil {
		log.Printf("ERROR: Failed to marshal devices: %v", err)
		return fmt.Errorf("failed to marshal devices: %w", err)
	}

	// Write to file
	if err := os.WriteFile(s.filePath, data, 0644); err != nil {
		log.Printf("ERROR: Failed to write storage file %s: %v", s.filePath, err)
		return fmt.Errorf("failed to write storage file: %w", err)
	}

	return nil
}

// GetAll returns all devices
func (s *Storage) GetAll() []*Device {
	s.mu.RLock()
	defer s.mu.RUnlock()

	devices := make([]*Device, 0, len(s.devices))
	for _, d := range s.devices {
		devices = append(devices, d)
	}

	return devices
}

// GetByID returns a device by ID
func (s *Storage) GetByID(id string) (*Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	device, exists := s.devices[id]
	if !exists {
		return nil, fmt.Errorf("device not found: %s", id)
	}

	return device, nil
}

// Add adds a new device
func (s *Storage) Add(device *Device) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.devices[device.ID]; exists {
		return fmt.Errorf("device with ID %s already exists", device.ID)
	}

	s.devices[device.ID] = device
	return s.save()
}

// Update updates an existing device
func (s *Storage) Update(device *Device) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.devices[device.ID]; !exists {
		return fmt.Errorf("device not found: %s", device.ID)
	}

	s.devices[device.ID] = device
	return s.save()
}

// Delete removes a device by ID
func (s *Storage) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.devices[id]; !exists {
		return fmt.Errorf("device not found: %s", id)
	}

	delete(s.devices, id)
	return s.save()
}
