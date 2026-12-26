package seeders

import (
	"golang-project/backend-gis/models"

	"gorm.io/gorm"
)

func SeedRoles(db *gorm.DB) {
	// Data role dasar dengan nama
	roles := []models.Role{
		{Name: "admin"},
		{Name: "user"},
	}

	// loop dan assign permissions sesuai role
	for _, role := range roles {
		// cek / insert role
		db.FirstOrCreate(&role, models.Role{Name: role.Name})

		// ambil semua permission dari database
		var allPermissions []models.Permission
		db.Find(&allPermissions)

		switch role.Name {
		case "admin":
			// Admin: assign semua permission
			db.Model(&role).Association("Permissions").Replace(allPermissions)
		case "user":
			// User: assign sebagian permission
			var viewOnly []models.Permission
			db.Where("name IN ?", []string{"categories-index", "categories-create", "categories-show", "categories-edit", "maps-index", "maps-create", "maps-show", "maps-edit"}).Find(&viewOnly)
		}
	}
}
