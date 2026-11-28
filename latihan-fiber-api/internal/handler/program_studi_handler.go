package handler

import (
	"latihan-fiber-api/internal/repository"

	"github.com/gofiber/fiber/v3"
)

func AmbilProgramStudiDenganJumlah(c fiber.Ctx) error {
	hasil, err := repository.AmbilProgramStudiDenganJumlah()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil data program studi")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   hasil,
	})
}