package dtos

import "time"

type CreateMessageRequest struct {
	EventType              string            `json:"eventType" validate:"required,max=256,min=1,idpattern=^[a-zA-Z0-9\\-_.]+$"`
	Payload                map[string]any    `json:"payload" validate:"required"`
	PayloadRetentionPeriod int               `json:"payloadRetentionPeriod"` // unit: days
	Headers                map[string]string `json:"headers,omitempty"`
	Channels               []string          `json:"channels,omitempty"`
}

type Message struct {
	Id                     string            `json:"id"`
	EventType              string            `json:"eventType"`
	Payload                map[string]any    `json:"payload"`
	PayloadRetentionPeriod int               `json:"payloadRetentionPeriod"` // unit: days
	Timestamp              time.Time         `json:"timestamp"`
	Headers                map[string]string `json:"headers,omitempty"`
	Channels               []string          `json:"channels,omitempty"`
}

type ListMessage struct {
	BaseList
	EventTypes []string `json:"eventTypes" validate:"omitempty,dive,max=256,idpattern=^[a-zA-Z0-9\\-_.]+$" schema:"event_types,omitempty"`
}
