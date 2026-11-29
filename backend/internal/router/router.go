package router

import (
	"github.com/gofiber/fiber/v3"
)

// Daftarkan memanggil rute milik masing-masing anggota.
// Setiap resource punya berkas rute sendiri agar tidak terjadi konflik saat merge.
func Daftarkan(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/status", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"sukses": true,
			"pesan":  "API Inventaris Laboratorium aktif",
		})
	})

	rutePengguna(api)
	ruteLaboratorium(api)
	ruteBarang(api)
}
