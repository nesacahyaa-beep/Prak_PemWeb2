package handler

import (
	"strconv"

	"latihan-fiber-api/internal/model"
	"latihan-fiber-api/internal/repository"

	"github.com/gofiber/fiber/v3"
)

func AmbilMataKuliah(c fiber.Ctx) error {
	daftar, err := repository.AmbilMataKuliah()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil data mata kuliah")
	}
	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   daftar,
	})
}

func AmbilMataKuliahPerId(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID tidak valid")
	}

	mk, err := repository.AmbilMataKuliahPerId(uint(id))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Mata kuliah tidak ditemukan")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   mk,
	})
}

func SimpanMataKuliah(c fiber.Ctx) error {
	var req PermintaanMataKuliah
	if err := c.Bind().Body(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body tidak valid")
	}

	mk := model.MataKuliah{
		Kode: req.Kode,
		Nama: req.Nama,
		Sks:  req.Sks,
	}

	if err := repository.SimpanMataKuliah(&mk); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal menyimpan mata kuliah")
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"sukses": true,
		"data":   mk,
	})
}

func PerbaruiMataKuliah(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID tidak valid")
	}

	mk, err := repository.AmbilMataKuliahPerId(uint(id))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Mata kuliah tidak ditemukan")
	}

	var req PermintaanMataKuliah
	if err := c.Bind().Body(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body tidak valid")
	}

	mk.Kode = req.Kode
	mk.Nama = req.Nama
	mk.Sks = req.Sks

	if err := repository.PerbaruiMataKuliah(&mk); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal memperbarui mata kuliah")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   mk,
	})
}

func HapusMataKuliah(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID tidak valid")
	}

	mk, err := repository.AmbilMataKuliahPerId(uint(id))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Mata kuliah tidak ditemukan")
	}

	if err := repository.HapusMataKuliah(&mk); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal menghapus mata kuliah")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Mata kuliah berhasil dihapus",
	})
}