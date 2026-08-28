package repository

import (
	"petunia/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BusinessTaxonomyRepository struct {
	db *gorm.DB
}

func NewBusinessTaxonomyRepository(db *gorm.DB) *BusinessTaxonomyRepository {
	return &BusinessTaxonomyRepository{db: db}
}

func (r *BusinessTaxonomyRepository) Categories() ([]model.BusinessCategory, error) {
	var categories []model.BusinessCategory
	err := r.db.Where("active = ? AND approval_status = ?", true, model.BusinessCategoryApprovalApproved).
		Preload("Parent").Order("name ASC").Find(&categories).Error
	return categories, err
}

func (r *BusinessTaxonomyRepository) FindCategoryIDs(ids []uuid.UUID) ([]model.BusinessCategory, error) {
	var categories []model.BusinessCategory
	if len(ids) == 0 {
		return categories, nil
	}
	err := r.db.Where("id IN ? AND active = ? AND approval_status = ?", ids, true, model.BusinessCategoryApprovalApproved).
		Find(&categories).Error
	return categories, err
}

func (r *BusinessTaxonomyRepository) CreateCustomCategory(name string, proposedBy uuid.UUID) (*model.BusinessCategory, error) {
	category := &model.BusinessCategory{
		Name:           name,
		Slug:           "altro-personalizzata-" + uuid.NewString(),
		Icon:           "more",
		Active:         true,
		Custom:         true,
		ApprovalStatus: model.BusinessCategoryApprovalPending,
		ProposedByID:   &proposedBy,
	}
	if err := r.db.Create(category).Error; err != nil {
		return nil, err
	}
	return category, nil
}

func (r *BusinessTaxonomyRepository) ApproveCategory(categoryID uuid.UUID) error {
	return r.db.Model(&model.BusinessCategory{}).
		Where("id = ?", categoryID).
		Updates(map[string]any{"active": true, "approval_status": model.BusinessCategoryApprovalApproved}).Error
}

func (r *BusinessTaxonomyRepository) GetProfile(userID uuid.UUID) (*model.BusinessProfile, error) {
	var profile model.BusinessProfile
	err := r.db.Where("user_id = ?", userID).
		Preload("Categories").Preload("Capabilities").First(&profile).Error
	if err == gorm.ErrRecordNotFound {
		profile = model.BusinessProfile{UserID: userID}
		return &profile, nil
	}
	return &profile, err
}

func (r *BusinessTaxonomyRepository) SaveProfile(profile *model.BusinessProfile, categoryIDs []uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(profile).Error; err != nil {
			return err
		}
		var categories []model.BusinessCategory
		if len(categoryIDs) > 0 {
			if err := tx.Where("id IN ?", categoryIDs).Find(&categories).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(profile).Association("Categories").Replace(categories); err != nil {
			return err
		}
		return nil
	})
}

func (r *BusinessTaxonomyRepository) DefaultCapabilities(categoryIDs []uuid.UUID) ([]string, error) {
	var links []model.BusinessCategoryCapability
	if len(categoryIDs) == 0 {
		return nil, nil
	}
	if err := r.db.Where("category_id IN ?", categoryIDs).Find(&links).Error; err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	capabilities := make([]string, 0)
	for _, link := range links {
		if !seen[link.Capability] {
			seen[link.Capability] = true
			capabilities = append(capabilities, link.Capability)
		}
	}
	return capabilities, nil
}

func (r *BusinessTaxonomyRepository) SaveCapabilities(profileID uuid.UUID, capabilities []string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("business_profile_id = ?", profileID).Delete(&model.BusinessCapability{}).Error; err != nil {
			return err
		}
		if len(capabilities) == 0 {
			return nil
		}
		rows := make([]model.BusinessCapability, 0, len(capabilities))
		for _, capability := range capabilities {
			rows = append(rows, model.BusinessCapability{BusinessProfileID: profileID, Capability: capability, Enabled: true})
		}
		return tx.Create(&rows).Error
	})
}
