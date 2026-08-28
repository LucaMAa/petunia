package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AlertOccurrenceStatus string

const (
	AlertOccurrencePending   AlertOccurrenceStatus = "PENDING"
	AlertOccurrenceCompleted AlertOccurrenceStatus = "COMPLETED"
	AlertOccurrenceMissed    AlertOccurrenceStatus = "MISSED"
)

type AlertOccurrence struct {
	ID                uuid.UUID             `gorm:"type:text;primaryKey" json:"id"`
	AlertID           uuid.UUID             `gorm:"type:text;index;uniqueIndex:idx_alert_occurrence,priority:1;not null" json:"alert_id"`
	OccurrenceKey     string                `gorm:"index;uniqueIndex:idx_alert_occurrence,priority:2;not null" json:"occurrence_key"`
	ScheduledAt       time.Time             `gorm:"index;not null" json:"scheduled_at"`
	Status            AlertOccurrenceStatus `gorm:"type:text;index;not null;default:'PENDING'" json:"status"`
	CompletedByUserID *uuid.UUID            `gorm:"type:text;index" json:"completed_by_user_id,omitempty"`
	CompletedAt       *time.Time            `json:"completed_at,omitempty"`
	CreatedAt         time.Time             `json:"created_at"`
	UpdatedAt         time.Time             `json:"updated_at"`

	Alert *Reminder `gorm:"foreignKey:AlertID" json:"alert,omitempty"`
	User  *User     `gorm:"foreignKey:CompletedByUserID" json:"completed_by,omitempty"`
}

func (o *AlertOccurrence) BeforeCreate(tx *gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	if o.Status == "" {
		o.Status = AlertOccurrencePending
	}
	return nil
}
