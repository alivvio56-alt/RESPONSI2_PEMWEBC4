package model

import (
	"time"

	"gorm.io/gorm"
)

const (
	KondisiBaik        = "baik"
	KondisiRusakRingan = "rusak_ringan"
	KondisiRusakBerat  = "rusak_berat"
)

type Barang struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	LaboratoriumID uint           `gorm:"index;not null" json:"laboratorium_id"`
	Laboratorium   *Laboratorium  `gorm:"foreignKey:LaboratoriumID" json:"laboratorium,omitempty"`
	Kode           string         `gorm:"size:30;uniqueIndex;not null" json:"kode"`
	Nama           string         `gorm:"size:100;not null" json:"nama"`
	Kategori       string         `gorm:"size:50;index" json:"kategori"`
	Merek          string         `gorm:"size:50" json:"merek"`
	Jumlah         int            `gorm:"not null;default:0" json:"jumlah"`
	Kondisi        string         `gorm:"size:20;default:baik" json:"kondisi"`
	Keterangan     string         `gorm:"size:255" json:"keterangan"`
	CreatedAt      time.Time      `json:"dibuat_pada"`
	UpdatedAt      time.Time      `json:"diubah_pada"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}
