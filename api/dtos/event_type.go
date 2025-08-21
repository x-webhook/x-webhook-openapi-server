package dtos

type EventType struct {
	Base
	Id          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Schema      map[string]any `json:"schema"`
}

type CreateEventType struct {
	AppId       *string        `json:"appId" validate:"omitempty,min=1,max=256,idpattern=^[a-zA-Z0-9\\-_.]+$"`
	Name        string         `json:"name" validate:"required,min=1,max=256,idpattern=^[a-zA-ZA-Z0-9\\-_.]+$"`
	Description string         `json:"description"`
	Schema      map[string]any `json:"schema"`
}

type UpdateEventType struct {
	Description *string        `json:"description"`
	Schema      map[string]any `json:"schema"`
}
