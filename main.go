package main

import (
	"golang-project/backend-gis/config"
	"golang-project/backend-gis/database"
	"golang-project/backend-gis/database/seeders"

	"github.com/gin-gonic/gin"
)

func main() {

	// load config .env
	config.LoadEnv()

	// inisialisasi database
	database.InitDB()

	// run seeders
	seeders.Seed()

	// inisialisasi gin
	router := gin.Default()

	// membuat router dengan method GET
	router.GET("/", func(ctx *gin.Context) {

		// return response JSON
		ctx.JSON(200, gin.H{
			"message": "Hello World",
		})
	})

	// mulai server dengan port 3000
	router.Run(":" + config.GetEnv("APP_PORT", ":3000"))
}
