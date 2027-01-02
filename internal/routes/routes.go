package routes

import (
	"database/sql"

	"github.com/Yapindo-Labs/PKL-PelajarinAI-API/internal/config"
	"github.com/Yapindo-Labs/PKL-PelajarinAI-API/internal/handlers"
	"github.com/Yapindo-Labs/PKL-PelajarinAI-API/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(db *sql.DB, jwtCfg config.JWTConfig) *gin.Engine {
	r := gin.Default()

	healthHandler := handlers.NewHealthHandler(db)
	authHandler := handlers.NewAuthHandler(db, jwtCfg)
	authMiddleware := middleware.AuthMiddleware(jwtCfg.Secret)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", healthHandler.Check)

		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.GET("/me", authMiddleware, authHandler.GetMe)
		}
	}

	return r
}