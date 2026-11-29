package repository

import (
	"inventaris-lab/internal/config"
	"inventaris-lab/internal/model"
)

type FilterBarang struct {
	Cari           string
	LaboratoriumID uint
	Kondisi        string
	Kategori       string
	Halaman        int
	PerHalaman     int
}

// AmbilBarang: pagination + pencarian (nama/kode/merek) + filter (lab, kondisi, kategori).
func AmbilBarang(filter FilterBarang) ([]model.Barang, int64, error) {
	daftar := []model.Barang{}
	var total int64

	kueri := config.DB.Model(&model.Barang{})

	if filter.Cari != "" {
		pola := "%" + filter.Cari + "%"
		kueri = kueri.Where("nama LIKE ? OR kode LIKE ? OR merek LIKE ?", pola, pola, pola)
	}

	if filter.LaboratoriumID > 0 {
		kueri = kueri.Where("laboratorium_id = ?", filter.LaboratoriumID)
	}

	if filter.Kondisi != "" {
		kueri = kueri.Where("kondisi = ?", filter.Kondisi)
	}

	if filter.Kategori != "" {
		kueri = kueri.Where("kategori = ?", filter.Kategori)
	}

	if err := kueri.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	lompat := (filter.Halaman - 1) * filter.PerHalaman

	err := kueri.Preload("Laboratorium").
		Order("nama ASC").
		Limit(filter.PerHalaman).
		Offset(lompat).
		Find(&daftar).Error

	return daftar, total, err
}

func AmbilBarangPerId(id uint) (model.Barang, error) {
	var barang model.Barang

	err := config.DB.Preload("Laboratorium").First(&barang, id).Error

	return barang, err
}

func KodeBarangDipakai(kode string, kecualiID uint) bool {
	var jumlah int64

	config.DB.Unscoped().Model(&model.Barang{}).
		Where("kode = ? AND id <> ?", kode, kecualiID).
		Count(&jumlah)

	return jumlah > 0
}

func SimpanBarang(barang *model.Barang) error {
	return config.DB.Create(barang).Error
}

func PerbaruiBarang(barang *model.Barang) error {
	return config.DB.Omit("Laboratorium").Save(barang).Error
}

func HapusBarang(barang *model.Barang) error {
	return config.DB.Delete(barang).Error
}
