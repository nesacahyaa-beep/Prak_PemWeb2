package handler

import "github.com/gofiber/fiber/v3"

func StatusApi(c fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "API Server Fiber v3 berjalan dengan baik",
	})
}