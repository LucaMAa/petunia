package service

import (
	"encoding/json"
	"errors"
	"petunia/internal/dto"
	"petunia/internal/model"
	"petunia/internal/repository"
	"petunia/internal/ws"
	"time"

	"github.com/google/uuid"
)

type ReminderService interface {
	Create(userID uuid.UUID, input dto.CreateReminderDto) (*model.Reminder, error)
	GetByFamily(familyID, requesterID uuid.UUID, petID *uuid.UUID) ([]model.Reminder, error)
	Update(id, requesterID uuid.UUID, input dto.UpdateReminderDto) (*model.Reminder, error)
	Delete(id, requesterID uuid.UUID) error
	Ack(reminderID uuid.UUID, userID uuid.UUID, occurrenceKey string) (bool, error)
	FireReminder(reminder *model.Reminder, occurrenceKey string)
	GetAcksByFamily(familyID, requesterID uuid.UUID) ([]model.ReminderAck, error)
	GetPendingAlerts(userID uuid.UUID) ([]model.ReminderFiredLog, error)
	GetOccurrences(familyID, requesterID uuid.UUID) ([]model.AlertOccurrence, error)
	CompleteOccurrence(reminderID, occurrenceID, userID uuid.UUID) (*model.AlertOccurrence, bool, error)
}

type reminderService struct {
	reminderRepo repository.ReminderRepository
	familyRepo   repository.FamilyRepository
	userRepo     repository.UserRepository
	firedLogRepo repository.ReminderFiredLogRepository
	pushSvc      PushService
}

func NewReminderService(
	reminderRepo repository.ReminderRepository,
	familyRepo repository.FamilyRepository,
	userRepo repository.UserRepository,
	firedLogRepo repository.ReminderFiredLogRepository,
	pushSvc PushService,
) ReminderService {
	return &reminderService{
		reminderRepo: reminderRepo,
		familyRepo:   familyRepo,
		userRepo:     userRepo,
		firedLogRepo: firedLogRepo,
		pushSvc:      pushSvc,
	}
}

func (s *reminderService) Create(userID uuid.UUID, input dto.CreateReminderDto) (*model.Reminder, error) {
	familyID, err := uuid.Parse(input.FamilyID)
	if err != nil {
		return nil, errors.New("invalid family_id")
	}

	isMember, err := s.familyRepo.IsMember(familyID, userID)
	if err != nil || !isMember {
		return nil, errors.New("access denied")
	}

	rem := &model.Reminder{
		FamilyID:    familyID,
		CreatedBy:   userID,
		Type:        input.Type,
		Title:       input.Title,
		Notes:       input.Notes,
		Repeat:      input.Repeat,
		CronExpr:    input.CronExpr,
		ScheduledAt: input.ScheduledAt,
		TimeOfDay:   input.TimeOfDay,
		DayOfWeek:   input.DayOfWeek,
		Enabled:     true,
	}

	if input.PetID != "" {
		pid, err := uuid.Parse(input.PetID)
		if err == nil {
			rem.PetID = &pid
		}
	}

	if input.Repeat == "" {
		rem.Repeat = model.ReminderRepeatNone
	}
	if len(input.Times) > 0 {
		b, _ := json.Marshal(input.Times)
		rem.TimesJSON = string(b)
		if rem.TimeOfDay == "" {
			rem.TimeOfDay = input.Times[0]
		}
	}
	if len(input.Weekdays) > 0 {
		b, _ := json.Marshal(input.Weekdays)
		rem.WeekdaysJSON = string(b)
	}

	if err := s.reminderRepo.Create(rem); err != nil {
		return nil, err
	}
	return rem, nil
}

func (s *reminderService) GetByFamily(familyID, requesterID uuid.UUID, petID *uuid.UUID) ([]model.Reminder, error) {
	isMember, err := s.familyRepo.IsMember(familyID, requesterID)
	if err != nil || !isMember {
		return nil, errors.New("access denied")
	}
	if petID != nil {
		return s.reminderRepo.FindByFamilyAndPet(familyID, *petID)
	}
	return s.reminderRepo.FindByFamilyID(familyID)
}

func (s *reminderService) Update(id, requesterID uuid.UUID, input dto.UpdateReminderDto) (*model.Reminder, error) {
	rem, err := s.reminderRepo.FindByID(id)
	if err != nil || rem == nil {
		return nil, errors.New("reminder not found")
	}

	isMember, err := s.familyRepo.IsMember(rem.FamilyID, requesterID)
	if err != nil || !isMember {
		return nil, errors.New("access denied")
	}

	rem.Title = input.Title
	rem.Notes = input.Notes
	rem.Repeat = input.Repeat
	rem.CronExpr = input.CronExpr
	rem.ScheduledAt = input.ScheduledAt
	rem.TimeOfDay = input.TimeOfDay
	rem.DayOfWeek = input.DayOfWeek
	rem.Enabled = input.Enabled
	if len(input.Times) > 0 {
		b, _ := json.Marshal(input.Times)
		rem.TimesJSON = string(b)
		if rem.TimeOfDay == "" {
			rem.TimeOfDay = input.Times[0]
		}
	} else {
		rem.TimesJSON = ""
	}
	if len(input.Weekdays) > 0 {
		b, _ := json.Marshal(input.Weekdays)
		rem.WeekdaysJSON = string(b)
	} else {
		rem.WeekdaysJSON = ""
	}

	if err := s.reminderRepo.Save(rem); err != nil {
		return nil, err
	}
	return rem, nil
}

func (s *reminderService) Delete(id, requesterID uuid.UUID) error {
	rem, err := s.reminderRepo.FindByID(id)
	if err != nil || rem == nil {
		return errors.New("reminder not found")
	}

	isMember, err := s.familyRepo.IsMember(rem.FamilyID, requesterID)
	if err != nil || !isMember {
		return errors.New("access denied")
	}

	return s.reminderRepo.Delete(id)
}

func (s *reminderService) Ack(reminderID uuid.UUID, userID uuid.UUID, occurrenceKey string) (bool, error) {
	rem, err := s.reminderRepo.FindByID(reminderID)
	if err != nil || rem == nil {
		return false, errors.New("reminder not found")
	}
	isMember, err := s.familyRepo.IsMember(rem.FamilyID, userID)
	if err != nil || !isMember {
		return false, errors.New("access denied")
	}

	occ, err := s.reminderRepo.FindOccurrence(reminderID, occurrenceKey)
	if err != nil {
		return false, err
	}
	if occ == nil {
		now := time.Now()
		occ = &model.AlertOccurrence{AlertID: reminderID, OccurrenceKey: occurrenceKey, ScheduledAt: now, Status: model.AlertOccurrencePending}
		if err := s.reminderRepo.CreateOccurrence(occ); err != nil {
			// A concurrent request may have created it first.
			occ, err = s.reminderRepo.FindOccurrence(reminderID, occurrenceKey)
			if err != nil || occ == nil {
				return false, err
			}
		}
	}

	completed, won, err := s.reminderRepo.CompleteOccurrence(occ.ID, reminderID, userID)
	if err != nil {
		return false, err
	}
	if !won {
		userName := "Un membro"
		if completed.User != nil {
			userName = completed.User.FirstName + " " + completed.User.LastName
		}
		when := ""
		if completed.CompletedAt != nil {
			when = completed.CompletedAt.Format("15:04")
		}
		return false, errors.New("Already completed by " + userName + " at " + when)
	}

	ack := &model.ReminderAck{ReminderID: reminderID, OccurrenceKey: occurrenceKey, AckedBy: userID, AckedAt: time.Now()}
	_ = s.reminderRepo.CreateAck(ack)

	user, _ := s.userRepo.FindByID(userID)
	userName := "Un membro"
	if user != nil {
		userName = user.FirstName + " " + user.LastName
	}
	s.broadcastAck(rem, occurrenceKey, userName)
	return true, nil
}

func (s *reminderService) FireReminder(reminder *model.Reminder, occurrenceKey string) {
	hasFired, err := s.firedLogRepo.HasFired(reminder.ID, occurrenceKey)
	if err != nil || hasFired {
		return
	}
	_ = s.firedLogRepo.Create(&model.ReminderFiredLog{ReminderID: reminder.ID, OccurrenceKey: occurrenceKey, FiredAt: time.Now()})

	if occ, _ := s.reminderRepo.FindOccurrence(reminder.ID, occurrenceKey); occ == nil {
		scheduled := time.Now().UTC().Truncate(time.Minute)
		_ = s.reminderRepo.CreateOccurrence(&model.AlertOccurrence{
			AlertID: reminder.ID, OccurrenceKey: occurrenceKey, ScheduledAt: scheduled, Status: model.AlertOccurrencePending,
		})
	}

	petName := ""
	if reminder.Pet != nil {
		petName = reminder.Pet.Name
	}

	payload := map[string]interface{}{
		"reminder_id":    reminder.ID.String(),
		"occurrence_key": occurrenceKey,
		"type":           reminder.Type,
		"title":          reminder.Title,
		"notes":          reminder.Notes,
		"pet_name":       petName,
		"family_id":      reminder.FamilyID.String(),
	}

	s.broadcastToFamily(reminder.FamilyID, ws.Message{
		Event:   ws.EventReminderFired,
		Payload: payload,
	})
}

func (s *reminderService) GetPendingAlerts(userID uuid.UUID) ([]model.ReminderFiredLog, error) {
	return s.firedLogRepo.FindPendingForUser(userID)
}

func (s *reminderService) broadcastAck(rem *model.Reminder, occurrenceKey, userName string) {
	payload := map[string]interface{}{
		"reminder_id":    rem.ID.String(),
		"occurrence_key": occurrenceKey,
		"title":          rem.Title,
		"type":           rem.Type,
		"acked_by_name":  userName,
		"family_id":      rem.FamilyID.String(),
	}
	s.broadcastToFamily(rem.FamilyID, ws.Message{
		Event:   ws.EventReminderAcked,
		Payload: payload,
	})
}

func (s *reminderService) broadcastToFamily(familyID uuid.UUID, msg ws.Message) {
	family, err := s.familyRepo.FindByID(familyID)
	if err != nil || family == nil {
		return
	}
	var userIDs []string
	for _, m := range family.Members {
		ws.GlobalHub.SendToUser(m.UserID, msg)
		userIDs = append(userIDs, m.UserID.String())
	}

	if msg.Event == ws.EventReminderFired {
		payload := msg.Payload.(map[string]interface{})
		petName, _ := payload["pet_name"].(string)
		body := "It's time for: " + payload["title"].(string)
		if petName != "" {
			body = "It's time for " + petName + ": " + payload["title"].(string)
		}
		s.pushSvc.SendToUsers(userIDs, ""+payload["title"].(string), body, map[string]string{
			"type": "reminder_fired", "reminder_id": payload["reminder_id"].(string),
			"occurrence_key": payload["occurrence_key"].(string), "family_id": payload["family_id"].(string),
		})
	}
	if msg.Event == ws.EventReminderAcked {
		payload := msg.Payload.(map[string]interface{})
		s.pushSvc.SendToUsers(userIDs, "Completed", payload["acked_by_name"].(string)+" completed "+payload["title"].(string), map[string]string{
			"type": "reminder_acked", "reminder_id": payload["reminder_id"].(string),
			"occurrence_key": payload["occurrence_key"].(string), "family_id": payload["family_id"].(string),
			"silent": "true",
		})
	}
}

func (s *reminderService) GetOccurrences(familyID, requesterID uuid.UUID) ([]model.AlertOccurrence, error) {
	isMember, err := s.familyRepo.IsMember(familyID, requesterID)
	if err != nil || !isMember {
		return nil, errors.New("access denied")
	}
	return s.reminderRepo.FindOccurrencesByFamily(familyID)
}

func (s *reminderService) CompleteOccurrence(reminderID, occurrenceID, userID uuid.UUID) (*model.AlertOccurrence, bool, error) {
	rem, err := s.reminderRepo.FindByID(reminderID)
	if err != nil || rem == nil {
		return nil, false, errors.New("reminder not found")
	}
	isMember, err := s.familyRepo.IsMember(rem.FamilyID, userID)
	if err != nil || !isMember {
		return nil, false, errors.New("access denied")
	}
	completed, won, err := s.reminderRepo.CompleteOccurrence(occurrenceID, reminderID, userID)
	if err == nil && won {
		user, _ := s.userRepo.FindByID(userID)
		userName := "Un membro"
		if user != nil {
			userName = user.FirstName + " " + user.LastName
		}
		s.broadcastAck(rem, completed.OccurrenceKey, userName)
	}
	return completed, won, err
}

func (s *reminderService) GetAcksByFamily(familyID, requesterID uuid.UUID) ([]model.ReminderAck, error) {
	isMember, err := s.familyRepo.IsMember(familyID, requesterID)
	if err != nil || !isMember {
		return nil, errors.New("access denied")
	}
	return s.reminderRepo.FindAcksByFamilyID(familyID)
}
