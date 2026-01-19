package domain

import "time"

// LogEntry represents a log entry stored in the database.
type LogEntry struct {
	ID        string    `json:"id" bson:"_id,omitempty"`
	Name      string    `json:"name" bson:"name"`
	Data      string    `json:"data" bson:"data"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
}

// LogPayload represents the input for creating a log entry.
type LogPayload struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
	Data string `json:"data" validate:"required"`
}
