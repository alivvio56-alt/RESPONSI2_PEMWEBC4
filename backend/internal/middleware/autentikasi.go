package middleware

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"

	"inventaris-lab/internal/auth"
	"inventaris-lab/internal/config"
)

// Autentikasi memeriksa header "Authorization: Bearer <token>".
// Bila valid, id dan peran pengguna disimpan di c.Locals untuk dipakai handler.
func Autentikasi() fiber.Handler {
	return func(c fiber.Ctx) error {
		rahasia := config.Muat().JwtSecret

		header := c.Get("Authorization")

		if header == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "Silakan login terlebih dahulu")
		}

		bagian := strings.SplitN(header, " ", 2)

		if len(bagian) != 2 || bagian[0] != "Bearer" || bagian[1] == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "Format header Authorization harus Bearer <token>")
		}

		klaim, err := auth.PeriksaToken(bagian[1], rahasia)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "Token tidak valid atau sudah kedaluwarsa")
		}

		id, err := strconv.ParseUint(klaim.Subject, 10, 64)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "Isi token tidak sesuai")
		}

		c.Locals("id_pengguna", uint(id))
		c.Locals("peran", klaim.Peran)

		return c.Next()
	}
}
