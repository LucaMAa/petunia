package controller

import (
	"net/http"

	"petunia/internal/dto"
	"petunia/internal/repository"
	"petunia/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BusinessTaxonomyController struct {
	repository *repository.BusinessTaxonomyRepository
}

func NewBusinessTaxonomyController(repository *repository.BusinessTaxonomyRepository) *BusinessTaxonomyController {
	return &BusinessTaxonomyController{repository: repository}
}

func (ctrl *BusinessTaxonomyController) Categories(c *gin.Context) {
	categories, err := ctrl.repository.Categories()
	if err != nil {
		utils.InternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": categories})
}

func (ctrl *BusinessTaxonomyController) ProposeCustomCategory(c *gin.Context) {
	var input dto.CustomBusinessCategoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	userID, err := uuid.Parse(c.GetString("user_id"))
	if err != nil {
		utils.BadRequest(c, "invalid user")
		return
	}
	category, err := ctrl.repository.CreateCustomCategory(input.Name, userID)
	if err != nil {
		utils.InternalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": category})
}

func (ctrl *BusinessTaxonomyController) ApproveCategory(c *gin.Context) {
	categoryID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.BadRequest(c, "invalid category id")
		return
	}
	if err := ctrl.repository.ApproveCategory(categoryID); err != nil {
		utils.InternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func (ctrl *BusinessTaxonomyController) GetProfile(c *gin.Context) {
	userID, err := uuid.Parse(c.GetString("user_id"))
	if err != nil {
		utils.BadRequest(c, "invalid user")
		return
	}
	profile, err := ctrl.repository.GetProfile(userID)
	if err != nil {
		utils.InternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": profile})
}

func (ctrl *BusinessTaxonomyController) SaveProfile(c *gin.Context) {
	var input dto.BusinessProfileInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}
	userID, err := uuid.Parse(c.GetString("user_id"))
	if err != nil {
		utils.BadRequest(c, "invalid user")
		return
	}
	profile, err := ctrl.repository.GetProfile(userID)
	if err != nil {
		utils.InternalError(c, err)
		return
	}
	profile.CustomCategoryName = input.CustomCategoryName
	if input.CustomCategoryName != "" {
		profile.CustomCategoryStatus = "PENDING_APPROVAL"
	}
	if err := ctrl.repository.SaveProfile(profile, input.CategoryIDs); err != nil {
		utils.InternalError(c, err)
		return
	}
	if err := ctrl.repository.SaveCapabilities(userID, input.Capabilities); err != nil {
		utils.InternalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": profile})
}
