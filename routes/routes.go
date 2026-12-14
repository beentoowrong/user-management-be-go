package routes

import (
	"backend-api/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	//initialize gin
	router := gin.Default()

	// router register
	router.POST("/api/register", controllers.Register)

	return router
}
