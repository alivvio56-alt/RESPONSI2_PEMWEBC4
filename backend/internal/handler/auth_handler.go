package handler

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"

	"inventaris-lab/internal/auth"
	"inventaris-lab/internal/config"
	"inventaris-lab/internal/model"
	"inventaris-lab/internal/repository"
)

// POST /api/auth/registrasi (publik)
func Registrasi(c fiber.Ctx) error {
	var permintaan PermintaanRegistrasi

	if valid, err := BacaBody(c, &permintaan); !valid {
		return err
	}

	permintaan.Email = strings.ToLower(strings.TrimSpace(permintaan.Email))

	if repository.EmailSudahDipakai(permintaan.Email) {
		return GalatField(c, "email", "Email sudah terdaftar")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(permintaan.KataSandi), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Role selalu mahasiswa. Field "peran" dari body tidak pernah dibaca,
	// jadi registrasi publik tidak bisa menjadi admin.
	pengguna := model.Pengguna{
		Nama:      strings.TrimSpace(permintaan.Nama),
		Email:     permintaan.Email,
		KataSandi: string(hash),
		Peran:     model.PeranMahasiswa,
	}

	if err := repository.SimpanPengguna(&pengguna); err != nil {
		return err
	}

	return ResponSukses(c, fiber.StatusCreated, "Registrasi berhasil, silakan login", pengguna)
}

// POST /api/auth/login (publik, dibatasi laju)
func Login(c fiber.Ctx) error {
	var permintaan PermintaanLogin

	if valid, err := BacaBody(c, &permintaan); !valid {
		return err
	}

	pengguna, err := repository.AmbilPenggunaPerEmail(strings.ToLower(strings.TrimSpace(permintaan.Email)))
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Email atau kata sandi tidak sesuai")
	}

	err = bcrypt.CompareHashAndPassword([]byte(pengguna.KataSandi), []byte(permintaan.KataSandi))
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Email atau kata sandi tidak sesuai")
	}

	konf := config.Muat()

	token, kedaluwarsa, err := auth.TerbitkanToken(pengguna.ID, pengguna.Peran, konf.JwtSecret, konf.JwtTtlMenit)
	if err != nil {
		return err
	}

	return ResponSukses(c, fiber.StatusOK, "Login berhasil", fiber.Map{
		"pengguna":    pengguna,
		"token":       token,
		"tipe":        "Bearer",
		"kedaluwarsa": kedaluwarsa,
	})
}

// GET /api/auth/profil (login)
func Profil(c fiber.Ctx) error {
	pengguna, err := repository.AmbilPenggunaPerId(IDPengguna(c))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Pengguna tidak ditemukan")
	}

	return ResponSukses(c, fiber.StatusOK, "Profil pengguna", pengguna)
}

// POST /api/auth/logout (login)
// JWT bersifat stateless, token dihapus di sisi frontend.
func Logout(c fiber.Ctx) error {
	return ResponSukses(c, fiber.StatusOK, "Logout berhasil, hapus token di sisi klien", nil)
}
