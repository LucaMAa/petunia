package migration

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"petunia/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func BootstrapSuperAdmin(db *gorm.DB) error {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("SUPER_ADMIN_EMAIL")))
	password := os.Getenv("SUPER_ADMIN_PASSWORD")
	if email == "" && password == "" {
		return nil
	}
	if email == "" || password == "" {
		return errors.New("SUPER_ADMIN_EMAIL and SUPER_ADMIN_PASSWORD must both be configured")
	}
	if len(password) < 16 {
		return errors.New("SUPER_ADMIN_PASSWORD must contain at least 16 characters")
	}
	if len(password) > 72 {
		return errors.New("SUPER_ADMIN_PASSWORD must not exceed 72 bytes")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash configured super admin password: %w", err)
	}
	admin := model.User{
		FirstName: envOrDefault("SUPER_ADMIN_FIRST_NAME", "Petunia"),
		LastName:  envOrDefault("SUPER_ADMIN_LAST_NAME", "Admin"),
		Email:     email,
		Password:  string(passwordHash),
		Role:      model.RoleSuperAdmin,
		Status:    model.StatusEnabled,
	}
	if err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "email"}},
		DoUpdates: clause.AssignmentColumns([]string{"first_name", "last_name", "password", "role", "status", "updated_at"}),
	}).Create(&admin).Error; err != nil {
		return fmt.Errorf("save configured super admin in users table: %w", err)
	}
	return nil
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
