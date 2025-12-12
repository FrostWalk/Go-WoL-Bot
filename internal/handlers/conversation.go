package handlers

import (
	"sync"
)

// ConversationState represents the state of an ongoing conversation
type ConversationState string

const (
	StateNone                  ConversationState = ""
	StateWaitingForDeviceName  ConversationState = "waiting_for_device_name"
	StateWaitingForMACAddress  ConversationState = "waiting_for_mac_address"
	StateWaitingForIPAddress   ConversationState = "waiting_for_ip_address"
	StateWaitingForWakeTimeout ConversationState = "waiting_for_wake_timeout"
	StateWaitingForEditField   ConversationState = "waiting_for_edit_field"
	StateWaitingForEditValue   ConversationState = "waiting_for_edit_value"
)

// ConversationData holds temporary data during a conversation
type ConversationData struct {
	State       ConversationState
	DeviceID    string // For editing
	FieldName   string // For editing
	DeviceName  string
	MACAddress  string
	IPAddress   string
	WakeTimeout *int
}

// ConversationManager manages conversation states for users
type ConversationManager struct {
	mu    sync.RWMutex
	state map[int64]*ConversationData // userID -> conversation data
}

// NewConversationManager creates a new conversation manager
func NewConversationManager() *ConversationManager {
	return &ConversationManager{
		state: make(map[int64]*ConversationData),
	}
}

// GetState returns the conversation state for a user
func (cm *ConversationManager) GetState(userID int64) ConversationState {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	data, exists := cm.state[userID]
	if !exists {
		return StateNone
	}

	return data.State
}

// GetData returns the conversation data for a user
func (cm *ConversationManager) GetData(userID int64) *ConversationData {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	return cm.state[userID]
}

// SetState sets the conversation state for a user
func (cm *ConversationManager) SetState(userID int64, state ConversationState) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.state[userID] == nil {
		cm.state[userID] = &ConversationData{}
	}
	cm.state[userID].State = state
}

// SetData sets conversation data for a user
func (cm *ConversationManager) SetData(userID int64, data *ConversationData) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cm.state[userID] = data
}

// ClearState clears the conversation state for a user
func (cm *ConversationManager) ClearState(userID int64) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	delete(cm.state, userID)
}

// StartAddDevice starts the add device conversation flow
func (cm *ConversationManager) StartAddDevice(userID int64) {
	cm.SetData(userID, &ConversationData{
		State: StateWaitingForDeviceName,
	})
}

// StartEditDevice starts the edit device conversation flow
func (cm *ConversationManager) StartEditDevice(userID int64, deviceID string) {
	cm.SetData(userID, &ConversationData{
		State:    StateWaitingForEditField,
		DeviceID: deviceID,
	})
}
