package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/joho/godotenv"

	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/router"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Muat()
	config.HubungkanBasisData(cfg)

	if err := config.Migrasi(); err != nil {
		log.Fatal("Gagal melakukan migrasi basis data: ", err)
	}

	app := fiber.New()

	// Konfigurasi CORS untuk Frontend Vite (wajib sebelum router)
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:5173"},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
	}))

	router.Daftarkan(app)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000"
	}

	log.Fatal(app.Listen(":" + port))
}