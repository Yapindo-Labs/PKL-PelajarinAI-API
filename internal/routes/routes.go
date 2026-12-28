package routes

import (
	"database/sql"

	"github.com/Yapindo-Labs/PKL-PelajarinAI-API/internal/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRouter(db *sql.DB) *gin.Engine {
	r := gin.Default()

	healthHandler := handlers.NewHealthHandler(db)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", healthHandler.Check)
	}

	return r
}