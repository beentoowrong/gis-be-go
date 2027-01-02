package admin

import (
	"golang-project/backend-gis/database"
	"golang-project/backend-gis/helpers"
	"golang-project/backend-gis/models"
	"golang-project/backend-gis/structs"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Dashboard(ctx *gin.Context) {
	var (
		categoriesCount   int64
		mapsCount         int64
		activeMapsCount   int64
		inactiveMapsCount int64
	)

	// Hitung jumlah kategori
	if err := database.DB.Model(&models.Category{}).Count(&categoriesCount).Error; err != nil {
		ctx.JSON(http.StatusInternalServerError, structs.ErrorResponse{
			Success: false,
			Message: "Failed to get categories count",
			Error: helpers.TranslateErrorMessage(err),
		}),
		return
	}



}
