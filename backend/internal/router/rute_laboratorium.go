package router

import (
	"github.com/gofiber/fiber/v3"

	"inventaris-lab/internal/handler"
	"inventaris-lab/internal/middleware"
	"inventaris-lab/internal/model"
)

func ruteLaboratorium(api fiber.Router) {
	lab := api.Group("/laboratorium", middleware.Autentikasi())

	lab.Get("/", handler.DaftarLaboratorium)
	lab.Get("/:id", handler.DetailLaboratorium)

	// Role diperiksa SEBELUM handler.
	lab.Post("/", middleware.HanyaPeran(model.PeranAdmin), handler.BuatLaboratorium)
	lab.Put("/:id", middleware.HanyaPeran(model.PeranAdmin), handler.PerbaruiLaboratorium)
	lab.Delete("/:id", middleware.HanyaPeran(model.PeranAdmin), handler.HapusLaboratorium)
}
