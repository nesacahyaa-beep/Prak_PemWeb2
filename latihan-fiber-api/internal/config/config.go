package config

import (
	"os"
	"strconv"
)

type Konfigurasi struct {
	DbHost      string
	DbPort      string
	DbUser      string
	DbSandi     string
	DbNama      string
	JwtSecret   string
	JwtTtlMenit int
}

func ambil(kunci, bawaan string) string {
	nilai := os.Getenv(kunci)
	if nilai == "" {
		return bawaan
	}
	return nilai
}

func Muat() Konfigurasi {
	ttl, err := strconv.Atoi(ambil("JWT_TTL_MENIT", "120"))
	if err != nil {
		ttl = 120
	}

	return Konfigurasi{
		DbHost:      ambil("DB_HOST", "127.0.0.1"),
		DbPort:      ambil("DB_PORT", "3306"),
		DbUser:      ambil("DB_USER", "root"),
		DbSandi:     ambil("DB_PASS", ""),
		DbNama:      ambil("DB_NAME", "pemweb2_fiber"),
		JwtSecret:   ambil("JWT_SECRET", "rahasia-bawaan"),
		JwtTtlMenit: ttl,
	}
}