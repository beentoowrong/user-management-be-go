package main

import (
	"backend-api/config"
	"backend-api/database"
	"backend-api/routes"
	// "github.com/gin-gonic/gin"
)

func main() {

	// load config .env
	config.LoadEnv()

	// inisialisasi database
	database.InitDB()

	// inisialisasi Gin
	// router := gin.Default()

	// //membuat route dengang method get
	// router.GET("/", func(c *gin.Context) {

	// 	c.JSON(200, gin.H{
	// 		"message": "Hello World",
	// 	})
	// })

	r := routes.SetupRouter()

	// port mulai dengan 3000
	r.Run(":" + config.GetEnv("APP_PORT", "3000"))
}
