package repository

import (
	"inventaris-lab/internal/config"
	"inventaris-lab/internal/model"
)

func AmbilPenggunaPerEmail(email string) (model.Pengguna, error) {
	var pengguna model.Pengguna

	err := config.DB.Where("email = ?", email).First(&pengguna).Error

	return pengguna, err
}

func AmbilPenggunaPerId(id uint) (model.Pengguna, error) {
	var pengguna model.Pengguna

	err := config.DB.First(&pengguna, id).Error

	return pengguna, err
}

func EmailSudahDipakai(email string) bool {
	var jumlah int64

	config.DB.Model(&model.Pengguna{}).Where("email = ?", email).Count(&jumlah)

	return jumlah > 0
}

func SimpanPengguna(pengguna *model.Pengguna) error {
	return config.DB.Create(pengguna).Error
}
