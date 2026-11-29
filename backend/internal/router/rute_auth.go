package router

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"

	"inventaris-lab/internal/handler"
	"inventaris-lab/internal/middleware"
)

func rutePengguna(api fiber.Router) {
	authGrup := api.Group("/auth")

	// Pembatasan laju login: maksimal 10 percobaan per menit per IP.
	batasLogin := limiter.New(limiter.Config{
		Max:        10,
		Expiration: time.Minute,
		LimitReached: func(c fiber.Ctx) error {
			return fiber.NewError(fiber.StatusTooManyRequests, "Terlalu banyak percobaan login, coba lagi 1 menit lagi")
		},
	})

	authGrup.Post("/registrasi", handler.Registrasi)
	authGrup.Post("/login", batasLogin, handler.Login)

	authGrup.Get("/profil", middleware.Autentikasi(), handler.Profil)
	authGrup.Post("/logout", middleware.Autentikasi(), handler.Logout)
}
