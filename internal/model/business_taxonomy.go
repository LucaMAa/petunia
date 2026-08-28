package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	BusinessCategoryApprovalApproved = "APPROVED"
	BusinessCategoryApprovalPending  = "PENDING_APPROVAL"
)

const (
	CapabilityBooking        = "BOOKING"
	CapabilityProductCatalog = "PRODUCT_CATALOG"
	CapabilityServiceCatalog = "SERVICE_CATALOG"
	CapabilityPromotions     = "PROMOTIONS"
	CapabilityCoupons        = "COUPONS"
	CapabilityLoyalty        = "LOYALTY"
	CapabilityEvents         = "EVENTS"
	CapabilityStaff          = "STAFF"
	CapabilityMedicalRecords = "MEDICAL_RECORDS"
	CapabilityDelivery       = "DELIVERY"
	CapabilityAds            = "ADS"
)

var AllCapabilities = []string{
	CapabilityBooking,
	CapabilityProductCatalog,
	CapabilityServiceCatalog,
	CapabilityPromotions,
	CapabilityCoupons,
	CapabilityLoyalty,
	CapabilityEvents,
	CapabilityStaff,
	CapabilityMedicalRecords,
	CapabilityDelivery,
	CapabilityAds,
}

type BusinessCategory struct {
	ID             uuid.UUID         `gorm:"type:text;primaryKey" json:"id"`
	Slug           string            `gorm:"type:text;uniqueIndex;not null" json:"slug"`
	Name           string            `gorm:"type:text;not null" json:"name"`
	Icon           string            `gorm:"type:text" json:"icon"`
	ParentID       *uuid.UUID        `gorm:"type:text;index" json:"parent_id,omitempty"`
	Parent         *BusinessCategory `gorm:"foreignKey:ParentID" json:"-"`
	Active         bool              `gorm:"not null;default:true" json:"active"`
	Custom         bool              `gorm:"not null;default:false" json:"custom"`
	ApprovalStatus string            `gorm:"type:text;not null;default:'APPROVED'" json:"approval_status"`
	ProposedByID   *uuid.UUID        `gorm:"type:text;index" json:"-"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	DeletedAt      gorm.DeletedAt    `gorm:"index" json:"-"`
}

func (c *BusinessCategory) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

type BusinessCategoryCapability struct {
	CategoryID uuid.UUID `gorm:"type:text;primaryKey" json:"category_id"`
	Capability string    `gorm:"type:text;primaryKey" json:"capability"`
}

type BusinessProfile struct {
	UserID               uuid.UUID            `gorm:"type:text;primaryKey" json:"user_id"`
	CustomCategoryName   string               `gorm:"type:text" json:"custom_category_name,omitempty"`
	CustomCategoryStatus string               `gorm:"type:text;not null;default:'APPROVED'" json:"custom_category_status"`
	Categories           []BusinessCategory   `gorm:"many2many:business_profile_categories;" json:"categories"`
	Capabilities         []BusinessCapability `gorm:"foreignKey:BusinessProfileID" json:"capabilities"`
	CreatedAt            time.Time            `json:"created_at"`
	UpdatedAt            time.Time            `json:"updated_at"`
}

type BusinessProfileCategory struct {
	BusinessProfileID  uuid.UUID `gorm:"type:text;primaryKey"`
	BusinessCategoryID uuid.UUID `gorm:"type:text;primaryKey"`
}

type BusinessCapability struct {
	BusinessProfileID uuid.UUID `gorm:"type:text;primaryKey" json:"-"`
	Capability        string    `gorm:"type:text;primaryKey" json:"capability"`
	Enabled           bool      `gorm:"not null;default:true" json:"enabled"`
}
