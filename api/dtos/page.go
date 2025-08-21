package dtos

type Page[T any] struct {
	Data        []*T   `json:"data"`
	Total       int64  `json:"total"`
	HasNext     bool   `json:"-"`
	HasPrevious bool   `json:"-"`
	EndCursor   string `json:"-"`
	StartCursor string `json:"-"`
	Done        bool   `json:"done"`
	Iterator    string `json:"iterator"`
}
