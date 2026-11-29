package handler_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"inventaris-lab/internal/handler"
)

func TestDetailBarangIdBukanAngka(t *testing.T) {
	app := fiber.New()
	app.Get("/api/barang/:id", handler.DetailBarang)

	respons, err := app.Test(httptest.NewRequest("GET", "/api/barang/abc", nil))
	if err != nil {
		t.Fatal(err)
	}

	if respons.StatusCode != fiber.StatusBadRequest {
		t.Errorf("diharapkan 400, diperoleh %d", respons.StatusCode)
	}
}

func TestBuatBarangTidakValid422(t *testing.T) {
	app := fiber.New()
	app.Post("/api/barang", handler.BuatBarang)

	permintaan := httptest.NewRequest("POST", "/api/barang", strings.NewReader(`{"nama":"A","kondisi":"hilang"}`))
	permintaan.Header.Set("Content-Type", "application/json")

	respons, err := app.Test(permintaan)
	if err != nil {
		t.Fatal(err)
	}

	if respons.StatusCode != fiber.StatusUnprocessableEntity {
		t.Errorf("diharapkan 422, diperoleh %d", respons.StatusCode)
	}
}
