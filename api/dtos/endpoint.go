package dtos

/**
 *
 **/
type Endpoint struct {
	Base
	Id          string            `json:"id"`
	Uid         string            `json:"uid"`
	Url         string            `json:"url"`
	Description string            `json:"description"`
	FilterTypes []string          `json:"filterTypes"`
	Secret      string            `json:"secret"` // JSON dictionary storage, maximum 10 items
	Metadata    map[string]any    `json:"metadata"`
	Headers     map[string]string `json:"headers,omitempty"`
	Version     int               `json:"version"`
	Disabled    bool              `json:"disabled"`
	Channels    []string          `json:"channels"`
	Rules       map[string]any    `json:"rules"`
}

type CreateEndpoint struct {
	Url         string            `json:"url" validate:"required,min=1,max=65536,url"`
	Uid         *string           `json:"uid" validate:"omitempty,min=1,max=256,idpattern=^[a-zA-Z0-9\\-_.]+$"`
	Description string            `json:"description"`
	FilterTypes []string          `json:"filterTypes" validate:"required,dive,max=256,idpattern=^[a-zA-Z0-9\\-_.]+$"`
	Secret      string            `json:"secret" validate:"omitempty,min=1,max=256,secretpattern=^(whsec_)?[a-zA-Z0-9+/=]+$"` // JSON dictionary storage, maximum 10 items
	Metadata    map[string]any    `json:"metadata"`
	Headers     map[string]string `json:"headers,omitempty"`
	Version     int               `json:"version"`
	Disabled    bool              `json:"disabled"`
	Channels    []string          `json:"channels,omitempty"`
	Rules       map[string]any    `json:"rules,omitempty"`
}

type UpdateEndpoint struct {
	Url         *string           `json:"url,omitempty" validate:"omitempty,min=1,max=65536,url"`
	Uid         *string           `json:"uid,omitempty" validate:"omitempty,min=1,max=256,idpattern=^[a-zA-Z0-9\\-_.]+$"`
	Description *string           `json:"description,omitempty"`
	FilterTypes []string          `json:"filterTypes,omitempty" validate:"omitempty,dive,max=256,idpattern=^[a-zA-Z0-9\\-_.]+$"`
	Secret      *string           `json:"secret,omitempty" validate:"omitempty,min=1,max=256,secretpattern=^(whsec_)?[a-zA-Z0-9+/=]+$"` // JSON dictionary storage, maximum 10 items
	Metadata    map[string]any    `json:"metadata,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	Version     *int32            `json:"version,omitempty"`
	Disabled    *bool             `json:"disabled,omitempty"`
	Channels    []string          `json:"channels,omitempty"`
	Rules       map[string]any    `json:"rules,omitempty"`
}
