package repository

import (
	"inventaris-lab/internal/config"
	"inventaris-lab/internal/model"
)

type FilterLaboratorium struct {
	Cari       string
	Halaman    int
	PerHalaman int
}

func AmbilLaboratorium(filter FilterLaboratorium) ([]model.Laboratorium, int64, error) {
	daftar := []model.Laboratorium{}
	var total int64

	kueri := config.DB.Model(&model.Laboratorium{})

	if filter.Cari != "" {
		pola := "%" + filter.Cari + "%"
		kueri = kueri.Where("nama LIKE ? OR kode LIKE ? OR lokasi LIKE ?", pola, pola, pola)
	}

	if err := kueri.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	lompat := (filter.Halaman - 1) * filter.PerHalaman

	err := kueri.Order("nama ASC").Limit(filter.PerHalaman).Offset(lompat).Find(&daftar).Error

	return daftar, total, err
}

func AmbilLaboratoriumPerId(id uint) (model.Laboratorium, error) {
	var lab model.Laboratorium

	err := config.DB.Preload("Barang").First(&lab, id).Error

	return lab, err
}

// HitungBarangDiLaboratorium menghitung jumlah barang aktif (bukan soft delete) di satu laboratorium.
func HitungBarangDiLaboratorium(laboratoriumID uint) int64 {
	var jumlah int64

	config.DB.Model(&model.Barang{}).Where("laboratorium_id = ?", laboratoriumID).Count(&jumlah)

	return jumlah
}

func LaboratoriumAda(id uint) bool {
	var jumlah int64

	config.DB.Model(&model.Laboratorium{}).Where("id = ?", id).Count(&jumlah)

	return jumlah > 0
}

func KodeLaboratoriumDipakai(kode string, kecualiID uint) bool {
	var jumlah int64

	// Unscoped agar data soft delete juga ikut dicek (indeks unik tetap berlaku di DB).
	config.DB.Unscoped().Model(&model.Laboratorium{}).
		Where("kode = ? AND id <> ?", kode, kecualiID).
		Count(&jumlah)

	return jumlah > 0
}

func SimpanLaboratorium(lab *model.Laboratorium) error {
	return config.DB.Create(lab).Error
}

func PerbaruiLaboratorium(lab *model.Laboratorium) error {
	return config.DB.Save(lab).Error
}

func HapusLaboratorium(lab *model.Laboratorium) error {
	return config.DB.Delete(lab).Error
}
