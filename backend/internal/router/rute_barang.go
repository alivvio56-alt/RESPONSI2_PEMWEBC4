package router

import (
	"github.com/gofiber/fiber/v3"

	"inventaris-lab/internal/handler"
	"inventaris-lab/internal/middleware"
	"inventaris-lab/internal/model"
)

func ruteBarang(api fiber.Router) {
	barang := api.Group("/barang", middleware.Autentikasi())

	barang.Get("/", handler.DaftarBarang)
	barang.Get("/:id", handler.DetailBarang)

	// Role diperiksa SEBELUM handler.
	barang.Post("/", middleware.HanyaPeran(model.PeranAdmin), handler.BuatBarang)
	barang.Put("/:id", middleware.HanyaPeran(model.PeranAdmin), handler.PerbaruiBarang)
	barang.Delete("/:id", middleware.HanyaPeran(model.PeranAdmin), handler.HapusBarang)
}
