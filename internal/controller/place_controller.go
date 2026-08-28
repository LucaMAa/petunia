package controller

import (
	"net/http"
	"strings"

	"petunia/internal/service"
	response "petunia/utils"

	"github.com/gin-gonic/gin"
)

type PlaceController struct {
	svc service.PlaceSearchService
}

func NewPlaceController(svc service.PlaceSearchService) *PlaceController {
	return &PlaceController{svc: svc}
}

func (ctrl *PlaceController) Search(c *gin.Context) {
	query := strings.TrimSpace(c.Query("q"))
	if len([]rune(query)) < 3 || len([]rune(query)) > 200 {
		response.BadRequest(c, "q must contain between 3 and 200 characters")
		return
	}

	places, err := ctrl.svc.Search(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"success": false, "error": "place search unavailable"})
		return
	}
	response.OK(c, places)
}
