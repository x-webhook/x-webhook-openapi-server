package dtos

type CreateApp struct {
	Name        string         `json:"name" validate:"required,min=1,max=256"`
	Uid         *string        `json:"uid,omitempty" validate:"omitempty,min=1,max=256,idpattern=^[a-zA-Z0-9\\-_.]+$"`
	Ratelimit   *int           `json:"rateLimit,omitempty" validate:"omitempty,min=1"`
	Description *string        `json:"description,omitempty" validate:"omitempty,min=1,max=256"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	AuthType    *string        `json:"AuthType,omitempty"`
}

type UpdateApp struct {
	Name        *string        `json:"name,omitempty" validate:"omitempty,min=1,max=256,idpattern=^[a-zA-Z0-9\\-_.]+$"`
	Uid         *string        `json:"uid,omitempty" validate:"omitempty,min=1,max=256,idpattern=^[a-zA-Z0-9\\-_.]+$"`
	Ratelimit   *int           `json:"rateLimit,omitempty" validate:"omitempty,min=1"`
	Description *string        `json:"description"`
	Metadata    map[string]any `json:"metadata"`
	AuthType    *string        `json:"AuthType,omitempty"`
}

type App struct {
	Base
	Id          string         `json:"id"`
	Uid         *string        `json:"uid,omitempty"`
	Name        string         `json:"name"`
	Ratelimit   int            `json:"rateLimit"`
	Description string         `json:"description"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	AuthType    string         `json:"AuthType,omitempty"`
}
