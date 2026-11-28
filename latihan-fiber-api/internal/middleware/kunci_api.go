package middleware

import (
	"github.com/gofiber/fiber/v3"
)

func KunciApi(kunciAplikasi string) fiber.Handler {
	return func(c fiber.Ctx) error {
		kunciHeader := c.Get("X-Api-Key")
		if kunciHeader == "" || kunciHeader != kunciAplikasi {
			return fiber.NewError(fiber.StatusUnauthorized, "API Key tidak valid atau tidak ditemukan")
		}
		return c.Next()
	}
}