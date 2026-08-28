package model

import (
	"time"

	"github.com/google/uuid"
)

type FamilyChat struct {
	ID        uuid.UUID `gorm:"type:text;primaryKey" json:"id"`
	FamilyID  uuid.UUID `gorm:"type:text;uniqueIndex;not null" json:"family_id"`
	CreatedBy uuid.UUID `gorm:"type:text;not null" json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

type FamilyChatMessage struct {
	ID        uuid.UUID `gorm:"type:text;primaryKey" json:"id"`
	ChatID    uuid.UUID `gorm:"type:text;index;not null" json:"chat_id"`
	SenderID  uuid.UUID `gorm:"type:text;not null" json:"sender_id"`
	CreatedAt time.Time `json:"created_at"`
	Body      string    `gorm:"type:text;not null" json:"body"`
}
