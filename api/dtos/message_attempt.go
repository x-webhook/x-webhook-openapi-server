package dtos

import (
	"encoding/json"
	"time"
)

type MessageAttempt struct {
	Base
	Id                     string            `json:"id"`
	AppId                  string            `json:"appId"`
	MsgId                  string            `json:"msgId"`
	OrgId                  string            `json:"orgId"` // redundant field
	EventType              string            `json:"eventType"`
	Payload                map[string]any    `json:"payload"`
	PayloadRetentionPeriod int               `json:"payloadRetensionPeriod"` // days, redundant field
	EndpointId             string            `json:"endpointId"`
	EndpointUrl            string            `json:"endpointUrl"`
	CustomHeaders          map[string]string `json:"customHeaders"`
	Secret                 string            `json:"secret"` // redundant field
	Status                 string            `json:"status"`
	ResponseStatusCode     int               `json:"responseStatusCode"`
	Response               string            `json:"response"`
	Timestamp              time.Time         `json:"timestamp"`
}

func (item MessageAttempt) String() string {
	bytes, _ := json.Marshal(item)
	return string(bytes)
}

type ListMessageAttemptByMsg struct {
	BaseList
	EventTypes []string `json:"eventTypes" schema:"event_types,omitempty"`
	EndpointId *string  `json:"endpointId" validate:"omitempty,min=1,max=256,idpattern=^[a-zA-Z0-9\\-_.]+$" schema:"endpoint_id,omitempty"`
	Status     *string  `json:"status" schema:"status,omitempty"`
}

type ListMessageAttemptByEndpoint struct {
	BaseList
	MsgId      *string  `json:"msgId,omitempty" validate:"omitempty,min=1,max=256,idpattern=^[a-zA-Z0-9\\-_.]+$" schema:"msg_id,omitempty"`
	EventTypes []string `json:"eventTypes" schema:"event_types,omitempty"`
	Status     *string  `json:"status" schema:"status,omitempty"`
}

type ResendWebhookReply struct {
	Success bool `json:"success"`
}
