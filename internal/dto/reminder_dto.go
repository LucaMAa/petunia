package dto

import (
	"petunia/internal/model"
	"time"
)

type CreateReminderDto struct {
	FamilyID            string               `json:"family_id"    binding:"required,uuid"`
	PetID               string               `json:"pet_id"`
	Type                model.ReminderType   `json:"type"         binding:"required"`
	Title               string               `json:"title"        binding:"required"`
	Notes               string               `json:"notes"`
	Repeat              model.ReminderRepeat `json:"repeat"`
	CronExpr            string               `json:"cron_expr"`
	ScheduledAt         *time.Time           `json:"scheduled_at"`
	EventAt             *time.Time           `json:"event_at"`
	NotifyBeforeMinutes int                  `json:"notify_before_minutes"`
	TimeOfDay           string               `json:"time_of_day"`
	DayOfWeek           *int                 `json:"day_of_week"`
	Times               []string             `json:"times"`
	Weekdays            []int                `json:"weekdays"`
}

type UpdateReminderDto struct {
	Title               string               `json:"title"        binding:"required"`
	Notes               string               `json:"notes"`
	Repeat              model.ReminderRepeat `json:"repeat"`
	CronExpr            string               `json:"cron_expr"`
	ScheduledAt         *time.Time           `json:"scheduled_at"`
	EventAt             *time.Time           `json:"event_at"`
	NotifyBeforeMinutes int                  `json:"notify_before_minutes"`
	TimeOfDay           string               `json:"time_of_day"`
	DayOfWeek           *int                 `json:"day_of_week"`
	Times               []string             `json:"times"`
	Weekdays            []int                `json:"weekdays"`
	Enabled             bool                 `json:"enabled"`
}

type AckReminderDto struct {
	OccurrenceKey string `json:"occurrence_key"`
	OccurrenceID  string `json:"occurrence_id"`
}

type GetRemindersParams struct {
	PetID string `form:"pet_id"`
}
