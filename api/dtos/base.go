package dtos

import (
	"time"
)

type Base struct {
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type BaseList struct {
	Limit    *int    `json:"limit,omitempty" validate:"omitempty,max=250" schema:"limit,omitempty"`
	Iterator *string `json:"iterator,omitempty" schema:"iterator,omitempty"`
	Order    *string `json:"order,omitempty" schema:"order,omitempty"`
}

type HttpErrorOut struct {
	Code   string `json:"code"`
	Detail string `json:"detail"`
}
