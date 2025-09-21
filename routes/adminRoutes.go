package routes

import (
	"go-crud-articles/controllers"

	"github.com/gin-gonic/gin"
)

func AdminRoutes(r *gin.Engine) {
	r.GET("/", controllers.Index)
	r.GET("/users", controllers.Users)
}
