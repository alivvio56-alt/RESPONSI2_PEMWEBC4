package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func aplikasiUji(peran string) *fiber.App {
	app := fiber.New()

	app.Use(func(c fiber.Ctx) error {
		c.Locals("peran", peran)
		return c.Next()
	})

	// Urutan benar: HanyaPeran sebelum handler.
	app.Delete("/barang/:id", HanyaPeran("admin"), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	return app
}

func TestMahasiswaDitolak403(t *testing.T) {
	respons, err := aplikasiUji("mahasiswa").Test(httptest.NewRequest("DELETE", "/barang/1", nil))
	if err != nil {
		t.Fatal(err)
	}

	if respons.StatusCode != fiber.StatusForbidden {
		t.Errorf("diharapkan 403, diperoleh %d", respons.StatusCode)
	}
}

func TestAdminDiizinkan(t *testing.T) {
	respons, err := aplikasiUji("admin").Test(httptest.NewRequest("DELETE", "/barang/1", nil))
	if err != nil {
		t.Fatal(err)
	}

	if respons.StatusCode != fiber.StatusOK {
		t.Errorf("diharapkan 200, diperoleh %d", respons.StatusCode)
	}
}
