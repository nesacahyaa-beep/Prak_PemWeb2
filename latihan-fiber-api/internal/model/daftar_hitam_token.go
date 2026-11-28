package model

import "time"

type DaftarHitamToken struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Token     string    `gorm:"size:500;index" json:"token"`
	CreatedAt time.Time `json:"dibuat_pada"`
}