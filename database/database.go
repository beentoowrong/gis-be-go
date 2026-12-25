package database

import (
	"fmt"
	"golang-project/backend-gis/config"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// variable global dengan nama DB yang berisi objek koneksi database dan berfungsi agar bisa digunakan di package lain
var DB *gorm.DB

func InitDB() {
	// load konfigurasi database dari .env
	dbUser := config.GetEnv("DB_USER", "")
	dbPass := config.GetEnv("DB_PASS", "")
	dbHost := config.GetEnv("DB_HOST", "localhost")
	dbPort := config.GetEnv("DB_PORT", "3306")
	dbName := config.GetEnv("DB_NAME", "")

	// Format DSN untuk MySQL
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", dbUser, dbPass, dbHost, dbPort, dbName)

	// Koneksi ke Database
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	fmt.Println("Database connected successfully")
}
