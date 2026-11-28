package repository

import (
	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/model"
)

func AmbilMataKuliah() ([]model.MataKuliah, error) {
	var daftar []model.MataKuliah
	err := config.DB.Order("nama ASC").Find(&daftar).Error
	return daftar, err
}

func AmbilMataKuliahPerId(id uint) (model.MataKuliah, error) {
	var mk model.MataKuliah
	err := config.DB.First(&mk, id).Error
	return mk, err
}

func SimpanMataKuliah(mk *model.MataKuliah) error {
	return config.DB.Create(mk).Error
}

func PerbaruiMataKuliah(mk *model.MataKuliah) error {
	return config.DB.Save(mk).Error
}

func HapusMataKuliah(mk *model.MataKuliah) error {
	return config.DB.Delete(mk).Error
}