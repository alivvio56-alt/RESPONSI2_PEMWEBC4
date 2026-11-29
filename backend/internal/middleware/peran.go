package middleware

import (
	"github.com/gofiber/fiber/v3"
)

// HanyaPeran WAJIB ditulis SEBELUM handler pada definisi rute, contoh:
//
//	barang.Delete("/:id", middleware.HanyaPeran("admin"), handler.HapusBarang)
//
// Fiber v3 menjalankan handler sesuai urutan penulisan. Bila ditulis setelah handler,
// handler langsung menjawab tanpa c.Next() sehingga role tidak pernah diperiksa.
func HanyaPeran(peranDiizinkan ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		peran, cocok := c.Locals("peran").(string)

		if !cocok || peran == "" {
			return fiber.NewError(fiber.StatusForbidden, "Peran pengguna tidak diketahui")
		}

		for _, p := range peranDiizinkan {
			if p == peran {
				return c.Next()
			}
		}

		return fiber.NewError(fiber.StatusForbidden, "Anda tidak berwenang melakukan aksi ini")
	}
}
