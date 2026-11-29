package main

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"

	"inventaris-lab/internal/config"
	"inventaris-lab/internal/router"
)

func main() {
	konf := config.Muat()

	config.HubungkanBasisData(konf)
	config.Migrasi()
	config.DataAwal(konf)

	app := BuatAplikasi(konf)

	log.Fatal(app.Listen(":" + konf.Port))
}

// BuatAplikasi dipisah dari main agar bisa dipakai pada pengujian.
func BuatAplikasi(konf config.Konfigurasi) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      konf.NamaAplikasi,
		ErrorHandler: PenanganGalat,
	})

	app.Use(recoverer.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: konf.CorsOrigins,
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
	}))

	router.Daftarkan(app)

	// Penangkap rute yang tidak terdaftar (harus paling akhir).
	app.Use(func(c fiber.Ctx) error {
		return fiber.NewError(fiber.StatusNotFound, "Endpoint tidak tersedia")
	})

	return app
}

// PenanganGalat adalah error handler global. Detail galat internal hanya dicatat di log,
// klien hanya menerima pesan umum.
func PenanganGalat(c fiber.Ctx, err error) error {
	kode := fiber.StatusInternalServerError
	pesan := "Terjadi kesalahan pada server"

	var galatFiber *fiber.Error

	if errors.As(err, &galatFiber) {
		kode = galatFiber.Code
		pesan = galatFiber.Message
	}

	if kode == fiber.StatusInternalServerError {
		log.Println("Galat internal:", err.Error())
		pesan = "Terjadi kesalahan pada server"
	}

	return c.Status(kode).JSON(fiber.Map{
		"sukses": false,
		"pesan":  pesan,
	})
}
