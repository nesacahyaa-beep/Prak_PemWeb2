package router

import (
	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/handler"
	"latihan-fiber-api/internal/middleware"
)

func Daftarkan(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/status", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"sukses": true,
			"pesan":  "API Fiber aktif",
		})
	})

	// Rute Autentikasi Publik
	api.Post("/auth/registrasi", handler.Registrasi)
	api.Post("/auth/login", handler.Login)

	// Rute Terlindungi JWT
	terlindungi := api.Group("", middleware.Autentikasi())
	terlindungi.Get("/auth/profil", handler.Profil)
	terlindungi.Post("/auth/segarkan", handler.SegarkanToken)
	terlindungi.Post("/auth/logout", handler.Logout)

	// Rute Mahasiswa (Middleware HanyaPeran diletakkan SEBELUM Handler)
	mahasiswa := terlindungi.Group("/mahasiswa")
	mahasiswa.Get("/", handler.AmbilMahasiswa)
	mahasiswa.Get("/:id", handler.AmbilMahasiswaPerId)
	mahasiswa.Post("/", middleware.HanyaPeran("admin", "dosen"), handler.SimpanMahasiswa)
	mahasiswa.Put("/:id", middleware.HanyaPeran("admin", "dosen"), handler.PerbaruiMahasiswa)
	mahasiswa.Delete("/:id", middleware.HanyaPeran("admin"), handler.HapusMahasiswa)
	mahasiswa.Post("/:id/restore", middleware.HanyaPeran("admin"), handler.PulihkanMahasiswa)
}