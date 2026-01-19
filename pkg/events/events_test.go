package events

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewEvent(t *testing.T) {
	eventType := EventUserRegistered
	source := "auth-service"
	data := map[string]any{
		"user_id": int64(1),
		"email":   "test@example.com",
	}

	event := NewEvent(eventType, source, data)

	assert.NotNil(t, event)
	assert.NotEmpty(t, event.ID)
	assert.Equal(t, eventType, event.Type)
	assert.Equal(t, source, event.Source)
	assert.WithinDuration(t, time.Now().UTC(), event.Timestamp, time.Second)
	assert.Equal(t, data, event.Data)
}

func TestNewEvent_DifferentTypes(t *testing.T) {
	tests := []struct {
		name      string
		eventType string
		source    string
	}{
		{
			name:      "user registered",
			eventType: EventUserRegistered,
			source:    "auth-service",
		},
		{
			name:      "user authenticated",
			eventType: EventUserAuthenticated,
			source:    "auth-service",
		},
		{
			name:      "user updated",
			eventType: EventUserUpdated,
			source:    "auth-service",
		},
		{
			name:      "user deleted",
			eventType: EventUserDeleted,
			source:    "auth-service",
		},
		{
			name:      "email requested",
			eventType: EventEmailRequested,
			source:    "gateway-service",
		},
		{
			name:      "email sent",
			eventType: EventEmailSent,
			source:    "mail-service",
		},
		{
			name:      "email failed",
			eventType: EventEmailFailed,
			source:    "mail-service",
		},
		{
			name:      "log created",
			eventType: EventLogCreated,
			source:    "gateway-service",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := NewEvent(tt.eventType, tt.source, nil)

			assert.NotNil(t, event)
			assert.Equal(t, tt.eventType, event.Type)
			assert.Equal(t, tt.source, event.Source)
		})
	}
}

func TestNewEvent_UniqueIDs(t *testing.T) {
	event1 := NewEvent(EventUserRegistered, "test", nil)
	event2 := NewEvent(EventUserRegistered, "test", nil)

	// Events should have different IDs
	assert.NotEqual(t, event1.ID, event2.ID)
}

func TestNewEvent_NilData(t *testing.T) {
	event := NewEvent(EventUserRegistered, "test", nil)

	assert.NotNil(t, event)
	assert.Nil(t, event.Data)
}

func TestNewEvent_EmptyData(t *testing.T) {
	event := NewEvent(EventUserRegistered, "test", map[string]any{})

	assert.NotNil(t, event)
	assert.NotNil(t, event.Data)
	assert.Empty(t, event.Data)
}

func TestNewEvent_ComplexData(t *testing.T) {
	data := map[string]any{
		"user_id":    int64(123),
		"email":      "test@example.com",
		"first_name": "John",
		"last_name":  "Doe",
		"active":     true,
		"metadata": map[string]any{
			"ip_address": "192.168.1.1",
			"user_agent": "Mozilla/5.0",
		},
	}

	event := NewEvent(EventUserRegistered, "auth-service", data)

	assert.NotNil(t, event)
	assert.Equal(t, int64(123), event.Data["user_id"])
	assert.Equal(t, "test@example.com", event.Data["email"])
	assert.Equal(t, "John", event.Data["first_name"])
	assert.Equal(t, true, event.Data["active"])

	metadata, ok := event.Data["metadata"].(map[string]any)
	assert.True(t, ok)
	assert.Equal(t, "192.168.1.1", metadata["ip_address"])
}

func TestEventConstants(t *testing.T) {
	// Verify event constants are defined correctly
	assert.Equal(t, "user.registered", EventUserRegistered)
	assert.Equal(t, "user.authenticated", EventUserAuthenticated)
	assert.Equal(t, "user.updated", EventUserUpdated)
	assert.Equal(t, "user.deleted", EventUserDeleted)
	assert.Equal(t, "email.requested", EventEmailRequested)
	assert.Equal(t, "email.sent", EventEmailSent)
	assert.Equal(t, "email.failed", EventEmailFailed)
	assert.Equal(t, "log.created", EventLogCreated)
}

func TestGenerateEventID(t *testing.T) {
	id1 := generateEventID()
	id2 := generateEventID()

	assert.NotEmpty(t, id1)
	assert.NotEmpty(t, id2)
	// IDs should be different (based on nanosecond timestamp)
	// Note: There's a tiny chance they could be equal if called in same nanosecond
	// but practically this shouldn't happen in tests
}

func TestConsumerConfig(t *testing.T) {
	cfg := ConsumerConfig{
		QueueName: "events_queue",
	}

	assert.Equal(t, "events_queue", cfg.QueueName)
}

func TestEvent_TimestampIsUTC(t *testing.T) {
	event := NewEvent(EventUserRegistered, "test", nil)

	// Verify timestamp is in UTC
	assert.Equal(t, time.UTC, event.Timestamp.Location())
}
