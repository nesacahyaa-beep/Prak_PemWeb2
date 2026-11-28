package middleware

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v3"
)

// CekApiKey memeriksa header X-Api-Key
func CekApiKey(c fiber.Ctx) error {
	apiKey := c.Get("X-Api-Key")
	if apiKey != "secret123" {
		return fiber.NewError(fiber.StatusUnauthorized, "API Key tidak valid atau tidak ditemukan")
	}
	return c.Next()
}

// CatatWaktu mencatat waktu eksekusi request
func CatatWaktu(c fiber.Ctx) error {
	mulai := time.Now()
	err := c.Next()
	selesai := time.Since(mulai)
	log.Printf("[%s] %s - %v", c.Method(), c.Path(), selesai)
	return err
}

// Pulihkan menangkap panic agar server tidak crash
func Pulihkan(c fiber.Ctx) error {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Terjadi panic: %v", r)
			_ = c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"sukses": false,
				"pesan":  "Internal Server Error",
			})
		}
	}()
	return c.Next()
}

// PenangananGalat mengubah error Fiber menjadi response JSON
func PenangananGalat(c fiber.Ctx, err error) error {
	kode := fiber.StatusInternalServerError
	pesan := "Terjadi kesalahan server"

	if e, ok := err.(*fiber.Error); ok {
		kode = e.Code
		pesan = e.Message
	}

	return c.Status(kode).JSON(fiber.Map{
		"sukses": false,
		"pesan":  pesan,
	})
}