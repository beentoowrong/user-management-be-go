package main

import (
	"backend-api/config"
	"backend-api/database"

	"github.com/gin-gonic/gin"
)

func main() {

	// load config .env
	config.LoadEnv()

	// inisialisasi database
	database.InitDB()

	// inisialisasi Gin
	router := gin.Default()

	//membuat route dengang method get
	router.GET("/", func(c *gin.Context) {

		c.JSON(200, gin.H{
			"message": "Hello World",
		})
	})

	// port mulai dengan 3000
	router.Run(":" + config.GetEnv("APP_PORT", "3000"))
}
