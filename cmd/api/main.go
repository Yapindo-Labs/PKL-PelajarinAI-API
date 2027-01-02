package main

import (
	"log"
	"os"

	"github.com/Yapindo-Labs/PKL-PelajarinAI-API/internal/config"
	"github.com/Yapindo-Labs/PKL-PelajarinAI-API/internal/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("File .env tidak ditemukan, menggunakan environment variable sistem")
	}

	if mode := os.Getenv("GIN_MODE"); mode != "" {
		gin.SetMode(mode)
	}

	jwtCfg, err := config.LoadJWTConfig()
	if err != nil {
		log.Fatalf("Konfigurasi JWT tidak valid: %v", err)
	}

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}
	defer db.Close()
	log.Println("Berhasil terhubung ke MySQL")

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	r := routes.SetupRouter(db, jwtCfg)

	log.Printf("Server berjalan di port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server gagal dijalankan: %v", err)
	}
}