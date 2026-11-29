package model

import (
	"time"

	"gorm.io/gorm"
)

type Laboratorium struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	Kode            string         `gorm:"size:20;uniqueIndex;not null" json:"kode"`
	Nama            string         `gorm:"size:100;not null" json:"nama"`
	Lokasi          string         `gorm:"size:150" json:"lokasi"`
	PenanggungJawab string         `gorm:"size:100" json:"penanggung_jawab"`
	Keterangan      string         `gorm:"size:255" json:"keterangan"`
	Barang          []Barang       `json:"barang,omitempty"`
	CreatedAt       time.Time      `json:"dibuat_pada"`
	UpdatedAt       time.Time      `json:"diubah_pada"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}
