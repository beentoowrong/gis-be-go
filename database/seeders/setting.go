package seeders

import (
	"golang-project/backend-gis/models"
	"log"

	"gorm.io/gorm"
)

func SeedSetting(db *gorm.DB) {
	// default values
	defaults := models.Setting{
		Title:           "GIS Desa Rajeg",
		Description:     "Eksplorasi Desa Rajeg secara interaktif melalui peta GIS",
		MapCenterLat:    "-6.10778",
		MapCenterLng:    "106.51088",
		MapZoom:         16,
		VillageBoundary: "[]",
	}

	var out models.Setting
	if err := db.Where(&models.Setting{Id: 1}).Attrs(defaults).FirstOrCreate(&out).Error; err != nil {
		log.Fatalf("Failed seeding setting %v", err)
	}
}
