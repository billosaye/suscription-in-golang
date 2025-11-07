package routes

import (
	"github.com/billosaye/subscription-tracker/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()
	api := router.Group("/api")
	{
		api.GET("/subscriptions", controllers.GetSubscriptions)
	}
	return router
}
