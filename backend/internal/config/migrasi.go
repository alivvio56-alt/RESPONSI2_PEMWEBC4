package config

import (
	"log"

	"golang.org/x/crypto/bcrypt"

	"inventaris-lab/internal/model"
)

func Migrasi() {
	err := DB.AutoMigrate(
		&model.Pengguna{},
		&model.Laboratorium{},
		&model.Barang{},
	)
	if err != nil {
		log.Fatal("Gagal menjalankan migrasi: ", err)
	}

	log.Println("Migrasi selesai")
}

// DataAwal membuat akun admin pertama dari environment variable.
// Registrasi publik selalu menghasilkan role mahasiswa, jadi admin hanya bisa dibuat di sini.
func DataAwal(konf Konfigurasi) {
	if konf.AdminEmail == "" || konf.AdminSandi == "" {
		log.Println("ADMIN_EMAIL/ADMIN_PASSWORD kosong, akun admin awal tidak dibuat")
		return
	}

	var jumlah int64
	DB.Model(&model.Pengguna{}).Where("email = ?", konf.AdminEmail).Count(&jumlah)

	if jumlah > 0 {
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(konf.AdminSandi), bcrypt.DefaultCost)
	if err != nil {
		log.Println("Gagal membuat hash kata sandi admin")
		return
	}

	admin := model.Pengguna{
		Nama:      konf.AdminNama,
		Email:     konf.AdminEmail,
		KataSandi: string(hash),
		Peran:     model.PeranAdmin,
	}

	if err := DB.Create(&admin).Error; err != nil {
		log.Println("Gagal membuat akun admin awal: ", err)
		return
	}

	log.Println("Akun admin awal dibuat:", konf.AdminEmail)
}
