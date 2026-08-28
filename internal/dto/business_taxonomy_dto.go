package dto

import "github.com/google/uuid"

type BusinessProfileInput struct {
	CategoryIDs        []uuid.UUID `json:"category_ids"`
	CustomCategoryName string      `json:"custom_category_name"`
	Capabilities       []string    `json:"capabilities"`
}

type CustomBusinessCategoryInput struct {
	Name string `json:"name" binding:"required,min=2,max=120"`
}
