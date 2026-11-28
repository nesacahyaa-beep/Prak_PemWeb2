package validasi

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var pemeriksa = validator.New()

func init() {
	// Tugas 2: Aturan kustom NIM diawali huruf H diikuti angka (contoh: H1D022001)
	_ = pemeriksa.RegisterValidation("nim_h", func(fl validator.FieldLevel) bool {
		match, _ := regexp.MatchString(`^H\d+$`, fl.Field().String())
		return match
	})
}

type PesanGalat struct {
	Field string `json:"field"`
	Pesan string `json:"pesan"`
}

func Periksa(data any) []PesanGalat {
	err := pemeriksa.Struct(data)
	if err == nil {
		return nil
	}

	var daftar []PesanGalat
	for _, item := range err.(validator.ValidationErrors) {
		daftar = append(daftar, PesanGalat{
			Field: item.Field(),
			Pesan: susunPesan(item),
		})
	}
	return daftar
}

func susunPesan(item validator.FieldError) string {
	switch item.Tag() {
	case "required":
		return "Field ini wajib diisi"
	case "email":
		return "Format email tidak valid"
	case "min":
		return "Nilai minimal adalah " + item.Param()
	case "max":
		return "Nilai maksimal adalah " + item.Param()
	case "gte":
		return "Nilai tidak boleh kurang dari " + item.Param()
	case "lte":
		return "Nilai tidak boleh lebih dari " + item.Param()
	case "nim_h":
		return "NIM harus diawali huruf 'H' dan diikuti oleh angka (contoh: H1D022001)"
	default:
		return "Nilai tidak memenuhi aturan " + item.Tag()
	}
}