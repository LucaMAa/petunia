package repository

import (
	"errors"
	"petunia/internal/config"
	"petunia/internal/model"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ReminderRepository interface {
	Create(r *model.Reminder) error
	FindByID(id uuid.UUID) (*model.Reminder, error)
	FindByFamilyID(familyID uuid.UUID) ([]model.Reminder, error)
	FindAllEnabled() ([]model.Reminder, error)
	Save(r *model.Reminder) error
	Delete(id uuid.UUID) error
	CreateAck(a *model.ReminderAck) error
	FindAck(reminderID uuid.UUID, occurrenceKey string) (*model.ReminderAck, error)
	FindByFamilyAndPet(familyID uuid.UUID, petID uuid.UUID) ([]model.Reminder, error)
	FindAcksByFamilyID(familyID uuid.UUID) ([]model.ReminderAck, error)
	CreateOccurrence(o *model.AlertOccurrence) error
	FindOccurrence(reminderID uuid.UUID, occurrenceKey string) (*model.AlertOccurrence, error)
	FindOccurrencesByFamily(familyID uuid.UUID) ([]model.AlertOccurrence, error)
	CompleteOccurrence(id, reminderID uuid.UUID, userID uuid.UUID) (*model.AlertOccurrence, bool, error)
}

type reminderRepository struct{ db *gorm.DB }

func NewReminderRepository() ReminderRepository {
	return &reminderRepository{db: config.DB}
}

func (r *reminderRepository) Create(rem *model.Reminder) error {
	return r.db.Create(rem).Error
}

func (r *reminderRepository) FindByID(id uuid.UUID) (*model.Reminder, error) {
	var rem model.Reminder
	err := r.db.Preload("Pet").Preload("Family").First(&rem, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &rem, err
}

func (r *reminderRepository) FindByFamilyID(familyID uuid.UUID) ([]model.Reminder, error) {
	var list []model.Reminder
	err := r.db.
		Preload("Pet").
		Where("family_id = ? AND deleted_at IS NULL", familyID).
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}

func (r *reminderRepository) FindAllEnabled() ([]model.Reminder, error) {
	var list []model.Reminder
	err := r.db.
		Preload("Family").
		Preload("Pet").
		Where("enabled = true AND deleted_at IS NULL").
		Find(&list).Error
	return list, err
}

func (r *reminderRepository) Save(rem *model.Reminder) error {
	return r.db.Save(rem).Error
}

func (r *reminderRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Reminder{}, "id = ?", id).Error
}

func (r *reminderRepository) CreateAck(a *model.ReminderAck) error {
	return r.db.Create(a).Error
}

func (r *reminderRepository) FindAck(reminderID uuid.UUID, occurrenceKey string) (*model.ReminderAck, error) {
	var a model.ReminderAck
	err := r.db.
		Preload("User").
		Where("reminder_id = ? AND occurrence_key = ?", reminderID, occurrenceKey).
		First(&a).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &a, err
}

func (r *reminderRepository) FindByFamilyAndPet(familyID uuid.UUID, petID uuid.UUID) ([]model.Reminder, error) {
	var list []model.Reminder
	err := r.db.
		Preload("Pet").
		Where("family_id = ? AND pet_id = ? AND deleted_at IS NULL", familyID, petID).
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}

func (r *reminderRepository) CreateOccurrence(o *model.AlertOccurrence) error {
	return r.db.Create(o).Error
}

func (r *reminderRepository) FindOccurrence(reminderID uuid.UUID, occurrenceKey string) (*model.AlertOccurrence, error) {
	var o model.AlertOccurrence
	err := r.db.Preload("User").Preload("Alert").Where("alert_id = ? AND occurrence_key = ?", reminderID, occurrenceKey).First(&o).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &o, err
}

func (r *reminderRepository) FindOccurrencesByFamily(familyID uuid.UUID) ([]model.AlertOccurrence, error) {
	var occurrences []model.AlertOccurrence
	err := r.db.
		Preload("User").
		Preload("Alert").
		Preload("Alert.Pet").
		Joins("JOIN reminders ON reminders.id = alert_occurrences.alert_id").
		Where("reminders.family_id = ? AND reminders.deleted_at IS NULL", familyID).
		Order("alert_occurrences.scheduled_at DESC").
		Find(&occurrences).Error
	return occurrences, err
}

func (r *reminderRepository) CompleteOccurrence(id, reminderID uuid.UUID, userID uuid.UUID) (*model.AlertOccurrence, bool, error) {
	var occurrence model.AlertOccurrence
	won := false
	err := r.db.Transaction(func(tx *gorm.DB) error {
		var target model.AlertOccurrence
		if err := tx.Preload("User").Where("id = ? AND alert_id = ?", id, reminderID).First(&target).Error; err != nil {
			return err
		}
		if target.Status == model.AlertOccurrenceCompleted {
			occurrence = target
			return nil
		}
		if target.Status != model.AlertOccurrencePending {
			return errors.New("occurrence is not pending")
		}
		now := time.Now()
		result := tx.Model(&model.AlertOccurrence{}).
			Where("id = ? AND status = ?", id, model.AlertOccurrencePending).
			Updates(map[string]interface{}{
				"status":               model.AlertOccurrenceCompleted,
				"completed_by_user_id": userID,
				"completed_at":         now,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return tx.Preload("User").Where("id = ?", id).First(&occurrence).Error
		}
		won = true
		ack := &model.ReminderAck{
			ReminderID:    reminderID,
			OccurrenceKey: target.OccurrenceKey,
			AckedBy:       userID,
			AckedAt:       now,
		}
		if err := tx.Create(ack).Error; err != nil {
			return err
		}
		if err := tx.Preload("User").Where("id = ?", id).First(&occurrence).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return &occurrence, won, nil
}

func (r *reminderRepository) FindAcksByFamilyID(familyID uuid.UUID) ([]model.ReminderAck, error) {
	var acks []model.ReminderAck
	err := r.db.
		Joins("JOIN reminders ON reminders.id = reminder_acks.reminder_id").
		Where("reminders.family_id = ? AND reminders.deleted_at IS NULL", familyID).
		Preload("User").
		Preload("Reminder").
		Preload("Reminder.Pet").
		Order("reminder_acks.acked_at DESC").
		Limit(200).
		Find(&acks).Error
	return acks, err
}
