package dto

import (
	"petunia/internal/model"

	"github.com/google/uuid"
)

type RegisterDto struct {
	FirstName          string      `json:"first_name" binding:"required"`
	LastName           string      `json:"last_name"  binding:"required"`
	Email              string      `json:"email"      binding:"required,email"`
	Password           string      `json:"password"   binding:"required,min=8"`
	CategoryIDs        []uuid.UUID `json:"category_ids,omitempty"`
	CustomCategoryName string      `json:"custom_category_name,omitempty"`
}

type LoginDto struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponseDto struct {
	Token        string      `json:"token"`
	RefreshToken string      `json:"refresh_token"`
	User         *model.User `json:"user"`
}

type GoogleAuthDto struct {
	Token string `json:"token" binding:"required"`
}

type ChangePasswordDto struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password" binding:"required,min=8"`
}
