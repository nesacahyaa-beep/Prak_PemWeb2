package config

import (
	"latihan-fiber-api/internal/model"
)

func Migrasi() error {
	return DB.AutoMigrate(
		&model.ProgramStudi{},
		&model.Mahasiswa{},
		&model.Pengguna{},
		&model.DaftarHitamToken{},
	)
}