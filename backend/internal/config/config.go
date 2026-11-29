package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Konfigurasi struct {
	NamaAplikasi string
	Port         string
	Lingkungan   string

	DbHost   string
	DbPort   string
	DbNama   string
	DbUser   string
	DbSandi  string
	DbParams string

	JwtSecret   string
	JwtTtlMenit int

	CorsOrigins []string

	AdminNama  string
	AdminEmail string
	AdminSandi string
}

var konfigurasiAktif *Konfigurasi

// Muat membaca konfigurasi dari environment variable (dan .env bila ada).
// Hasilnya disimpan agar tidak dibaca ulang di setiap request.
func Muat() Konfigurasi {
	if konfigurasiAktif != nil {
		return *konfigurasiAktif
	}

	godotenv.Load()

	ttl, err := strconv.Atoi(ambil("JWT_TTL_MENIT", "120"))
	if err != nil || ttl < 1 {
		ttl = 120
	}

	// Sebagian hosting (Railway, Render, Koyeb) memberi port lewat PORT.
	port := ambil("PORT", "")
	if port == "" {
		port = ambil("APP_PORT", "3000")
	}

	konf := Konfigurasi{
		NamaAplikasi: ambil("APP_NAME", "Inventaris Lab API"),
		Port:         port,
		Lingkungan:   ambil("APP_ENV", "local"),

		DbHost:   ambil("DB_HOST", "127.0.0.1"),
		DbPort:   ambil("DB_PORT", "3306"),
		DbNama:   ambil("DB_NAME", "inventaris_lab"),
		DbUser:   ambil("DB_USER", "root"),
		DbSandi:  ambil("DB_PASS", ""),
		DbParams: ambil("DB_PARAMS", "charset=utf8mb4&parseTime=True&loc=Local"),

		JwtSecret:   ambil("JWT_SECRET", ""),
		JwtTtlMenit: ttl,

		CorsOrigins: pisahKoma(ambil("CORS_ORIGINS", "http://localhost:5500,http://127.0.0.1:5500")),

		AdminNama:  ambil("ADMIN_NAME", "Admin Laboratorium"),
		AdminEmail: ambil("ADMIN_EMAIL", ""),
		AdminSandi: ambil("ADMIN_PASSWORD", ""),
	}

	if len(konf.JwtSecret) < 32 {
		log.Fatal("JWT_SECRET wajib diisi dengan nilai acak minimal 32 karakter")
	}

	konfigurasiAktif = &konf

	return konf
}

func ambil(kunci string, bawaan string) string {
	nilai := strings.TrimSpace(os.Getenv(kunci))

	if nilai == "" {
		return bawaan
	}

	return nilai
}

func pisahKoma(teks string) []string {
	hasil := []string{}

	for _, bagian := range strings.Split(teks, ",") {
		bagian = strings.TrimSpace(bagian)
		if bagian != "" {
			hasil = append(hasil, strings.TrimSuffix(bagian, "/"))
		}
	}

	return hasil
}
