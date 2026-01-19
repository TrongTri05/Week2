package main

import (
	"BT_Week2/config"
	"os"

	"BT_Week2/controller"
	"BT_Week2/middleware"

	"BT_Week2/repository"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	db := config.InitDB(cfg.DatabaseDSN)

	userRepo := repository.NewUserRepo(db)
	taskRepo := repository.NewTaskRepo(db)
	auditRepo := repository.NewAuditRepo(db)

	authCtrl := controller.NewAuthController(userRepo, auditRepo, cfg)
	taskCtrl := controller.NewTaskController(taskRepo, auditRepo)

	r := gin.Default()

	ipLimiter := middleware.NewIPRateLimiter(cfg.RateLimitRPS, cfg.RateLimitBurst)
	r.Use(middleware.RateLimitMiddleware(ipLimiter))

	api := r.Group("/api")
	{
		api.POST("/register", authCtrl.Register)
		api.POST("/login", authCtrl.Login)

		auth := api.Group("/")
		auth.Use(middleware.AuthMiddleware(cfg.JWTSecret, userRepo))
		{
			auth.GET("/tasks", taskCtrl.List)
			auth.GET("/tasks/:id", taskCtrl.Get)
			auth.POST("/tasks", taskCtrl.Create)
			auth.PUT("/tasks/:id", taskCtrl.Update)
			auth.DELETE("/tasks/:id", taskCtrl.Delete)

			admin := auth.Group("/admin")
			admin.Use(middleware.RoleRequired("admin"))
			{
				admin.GET("/users", controller.MakeListUsersHandler(userRepo))
			}

		}

	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)

}
