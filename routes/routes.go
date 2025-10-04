package routes

import (
    "github.com/gin-gonic/gin"
    "iGreenFeed-backend/controllers"
    "iGreenFeed-backend/middleware"
)

func SetupRouter() *gin.Engine {
    r := gin.Default()

    r.POST("/register", controllers.Register)
    r.POST("/login", controllers.Login)

    // User only
    user := r.Group("/")
    user.Use(middleware.AuthRole("user"))
    {
        user.GET("/me", controllers.GetMyProfile)
    }

    // Admin only
    admin := r.Group("/admin")
    admin.Use(middleware.AuthRole("admin"))
    {
        admin.GET("/get_all_users", controllers.GetUsers)
    }
    return r
}
