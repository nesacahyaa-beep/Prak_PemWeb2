package handler

import (
	"strconv"

	"latihan-fiber-api/internal/model"
	"latihan-fiber-api/internal/repository"
	"latihan-fiber-api/internal/validasi"

	"github.com/gofiber/fiber/v3"
)

func AmbilMahasiswa(c fiber.Ctx) error {
	var filter repository.FilterMahasiswa
	if err := c.Bind().Query(&filter); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Query filter tidak valid")
	}

	daftar, total, err := repository.Ambil(filter)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil data mahasiswa")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"total":  total,
		"data":   daftar,
	})
}

func AmbilMahasiswaPerId(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID tidak valid")
	}

	mhs, err := repository.AmbilPerId(uint(id))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Mahasiswa tidak ditemukan")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   mhs,
	})
}

func SimpanMahasiswa(c fiber.Ctx) error {
	var req PermintaanMahasiswa
	if err := c.Bind().Body(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body tidak valid")
	}

	if galat := validasi.Periksa(req); galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Data yang dikirim tidak valid",
			"galat":  galat,
		})
	}

	mhs := model.Mahasiswa{
		ProgramStudiID: req.ProgramStudiID,
		Nim:            req.Nim,
		Nama:           req.Nama,
		Email:          req.Email,
		Angkatan:       req.Angkatan,
		Ipk:            req.Ipk,
	}
	if req.Aktif != nil {
		mhs.Aktif = *req.Aktif
	}

	if err := repository.Simpan(&mhs); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal menyimpan data mahasiswa")
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"sukses": true,
		"data":   mhs,
	})
}

func PerbaruiMahasiswa(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID tidak valid")
	}

	mhs, err := repository.AmbilPerId(uint(id))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Mahasiswa tidak ditemukan")
	}

	var req PermintaanMahasiswa
	if err := c.Bind().Body(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body tidak valid")
	}

	if galat := validasi.Periksa(req); galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Data yang dikirim tidak valid",
			"galat":  galat,
		})
	}

	mhs.ProgramStudiID = req.ProgramStudiID
	mhs.Nim = req.Nim
	mhs.Nama = req.Nama
	mhs.Email = req.Email
	mhs.Angkatan = req.Angkatan
	mhs.Ipk = req.Ipk
	if req.Aktif != nil {
		mhs.Aktif = *req.Aktif
	}

	if err := repository.Perbarui(&mhs); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal memperbarui data mahasiswa")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   mhs,
	})
}

func HapusMahasiswa(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID tidak valid")
	}

	mhs, err := repository.AmbilPerId(uint(id))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Mahasiswa tidak ditemukan")
	}

	if err := repository.Hapus(&mhs); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal menghapus data mahasiswa")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Data mahasiswa berhasil dihapus",
	})
}

func PulihkanMahasiswa(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID tidak valid")
	}

	_, err = repository.Pulihkan(uint(id))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal memulihkan data mahasiswa")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Data mahasiswa berhasil dipulihkan",
	})
}