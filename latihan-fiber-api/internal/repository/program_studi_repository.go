package repository

import (
	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/model"
)

type ProgramStudiDenganJumlah struct {
	model.ProgramStudi
	JumlahMahasiswa int64 `json:"jumlah_mahasiswa"`
}

func AmbilProgramStudiDenganJumlah() ([]ProgramStudiDenganJumlah, error) {
	var prodi []model.ProgramStudi
	err := config.DB.Find(&prodi).Error
	if err != nil {
		return nil, err
	}

	var hasil []ProgramStudiDenganJumlah
	for _, p := range prodi {
		var count int64
		config.DB.Model(&model.Mahasiswa{}).Where("program_studi_id = ?", p.ID).Count(&count)
		hasil = append(hasil, ProgramStudiDenganJumlah{
			ProgramStudi:    p,
			JumlahMahasiswa: count,
		})
	}
	return hasil, nil
}