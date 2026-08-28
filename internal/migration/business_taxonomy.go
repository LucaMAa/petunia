package migration

import (
	"fmt"

	"petunia/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var seedBusinessCategories = []struct {
	Slug         string
	Name         string
	Icon         string
	Capabilities []string
}{
	{"veterinario", "Veterinario", "medical", []string{model.CapabilityBooking, model.CapabilityServiceCatalog, model.CapabilityPromotions, model.CapabilityMedicalRecords, model.CapabilityStaff}},
	{"clinica-ospedale", "Clinica / ospedale", "hospital", []string{model.CapabilityBooking, model.CapabilityServiceCatalog, model.CapabilityMedicalRecords, model.CapabilityStaff, model.CapabilityPromotions}},
	{"pet-shop", "Pet shop", "store", []string{model.CapabilityProductCatalog, model.CapabilityPromotions, model.CapabilityCoupons, model.CapabilityLoyalty, model.CapabilityDelivery}},
	{"toelettatore", "Toelettatore", "scissors", []string{model.CapabilityBooking, model.CapabilityServiceCatalog, model.CapabilityPromotions, model.CapabilityStaff}},
	{"pensione-hotel", "Pensione / hotel", "hotel", []string{model.CapabilityBooking, model.CapabilityServiceCatalog, model.CapabilityPromotions, model.CapabilityStaff}},
	{"asilo-daycare", "Asilo / daycare", "school", []string{model.CapabilityBooking, model.CapabilityServiceCatalog, model.CapabilityPromotions, model.CapabilityStaff}},
	{"pet-sitter", "Dog sitter / pet sitter", "paw", []string{model.CapabilityBooking, model.CapabilityServiceCatalog, model.CapabilityDelivery, model.CapabilityPromotions}},
	{"addestratore", "Addestratore / educatore cinofilo", "graduation", []string{model.CapabilityBooking, model.CapabilityServiceCatalog, model.CapabilityEvents, model.CapabilityPromotions}},
	{"pet-taxi", "Pet taxi / trasporto", "car", []string{model.CapabilityBooking, model.CapabilityServiceCatalog, model.CapabilityDelivery, model.CapabilityPromotions}},
	{"fotografo", "Fotografo", "camera", []string{model.CapabilityBooking, model.CapabilityServiceCatalog, model.CapabilityPromotions}},
	{"allevatore", "Allevatore", "paw", []string{model.CapabilityProductCatalog, model.CapabilityEvents, model.CapabilityPromotions}},
	{"canile-gattile-associazione", "Canile / gattile / associazione", "heart", []string{model.CapabilityEvents, model.CapabilityPromotions, model.CapabilityProductCatalog}},
	{"nutrizionista-dietista", "Nutrizionista / dietista", "nutrition", []string{model.CapabilityBooking, model.CapabilityServiceCatalog, model.CapabilityPromotions}},
	{"fisioterapista-osteopata", "Fisioterapista / osteopata", "therapy", []string{model.CapabilityBooking, model.CapabilityServiceCatalog, model.CapabilityMedicalRecords, model.CapabilityPromotions}},
	{"comportamentalista", "Comportamentalista", "behavior", []string{model.CapabilityBooking, model.CapabilityServiceCatalog, model.CapabilityEvents, model.CapabilityPromotions}},
	{"farmacia-veterinaria", "Farmacia veterinaria", "pharmacy", []string{model.CapabilityProductCatalog, model.CapabilityPromotions, model.CapabilityCoupons, model.CapabilityDelivery}},
	{"crematorio-funebre", "Crematorio / servizi funebri", "memorial", []string{model.CapabilityBooking, model.CapabilityServiceCatalog, model.CapabilityPromotions}},
	{"assicurazioni-pet", "Assicurazioni pet", "shield", []string{model.CapabilityServiceCatalog, model.CapabilityPromotions}},
	{"ristoranti-pet-friendly", "Ristoranti / locali pet friendly", "restaurant", []string{model.CapabilityBooking, model.CapabilityPromotions, model.CapabilityEvents, model.CapabilityCoupons}},
	{"hotel-pet-friendly", "Hotel / strutture pet friendly", "hotel", []string{model.CapabilityBooking, model.CapabilityPromotions, model.CapabilityEvents}},
	{"eventi-dog-park", "Eventi / dog park", "calendar", []string{model.CapabilityEvents, model.CapabilityPromotions}},
	{"produttore-brand", "Produttore / brand", "brand", []string{model.CapabilityProductCatalog, model.CapabilityPromotions, model.CapabilityCoupons, model.CapabilityDelivery}},
	{"altro", "Altro / personalizzata", "more", []string{model.CapabilityPromotions}},
}

func BootstrapBusinessTaxonomy(db *gorm.DB) error {
	for _, seed := range seedBusinessCategories {
		category := model.BusinessCategory{
			ID: uuid.New(), Slug: seed.Slug, Name: seed.Name, Icon: seed.Icon,
			Active: true, Custom: seed.Slug == "altro", ApprovalStatus: model.BusinessCategoryApprovalApproved,
		}
		if err := db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "slug"}},
			DoUpdates: clause.AssignmentColumns([]string{"name", "icon", "active", "custom", "approval_status", "updated_at"}),
		}).Create(&category).Error; err != nil {
			return fmt.Errorf("seed business category %s: %w", seed.Slug, err)
		}

		var saved model.BusinessCategory
		if err := db.Where("slug = ?", seed.Slug).First(&saved).Error; err != nil {
			return err
		}
		for _, capability := range seed.Capabilities {
			link := model.BusinessCategoryCapability{CategoryID: saved.ID, Capability: capability}
			if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&link).Error; err != nil {
				return err
			}
		}
	}
	return nil
}
