package seeders

import (
	"golang-project/backend-gis/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedUsers(db *gorm.DB) {
	// Hash password default, dimana password = menyimpan hasil dari password sementara _ hilangkan bagian errornya
	password, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)

	// Dapatkan role
	var adminRole, userRole models.Role
	db.Where("name = ?", "admin").First(&adminRole)
	db.Where("name = ?", "user").First(&userRole)

	// Data user awal
	users := []models.User{
		{
			Name:     "Admin",
			Username: "admin",
			Email:    "admin@gmail.com",
			Password: string(password),
			Roles:    []models.Role{adminRole},
		},
		{
			Name:     "Admin",
			Username: "admin",
			Email:    "admin@gmail.com",
			Password: string(password),
			Roles:    []models.Role{adminRole},
		},
	}

	for _, u := range users {
		var user models.User
		err := db.Where("username = ?", u.Username).First(&user).Error

		if err != nil {
			if err == gorm.ErrRecordNotFound {
				// Data belum ada, buat baru
				db.Create(&u)
			} else {
				// Error lain, misalnya koneksi atau query
				panic(err)
			}
		} else {
			// Jika sudah ada, update data dan roles
			db.Model(&user).Updates(models.User{
				Email:    u.Email,
				Password: string(password),
			})
			db.Model(&user).Association("Roles").Replace(u.Roles)
		}
	}
}
