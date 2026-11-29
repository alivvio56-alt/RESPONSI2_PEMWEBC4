package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"inventaris-lab/internal/validasi"
)

// Kumpulan helper agar format respons seluruh endpoint seragam:
// { "sukses": bool, "pesan": string, "data": any, "meta": any, "galat": [] }

func ResponSukses(c fiber.Ctx, kode int, pesan string, data any) error {
	isi := fiber.Map{
		"sukses": true,
		"pesan":  pesan,
	}

	if data != nil {
		isi["data"] = data
	}

	return c.Status(kode).JSON(isi)
}

func ResponDaftar(c fiber.Ctx, data any, meta fiber.Map) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Data berhasil diambil",
		"data":   data,
		"meta":   meta,
	})
}

func ResponValidasi(c fiber.Ctx, galat []validasi.PesanGalat) error {
	return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
		"sukses": false,
		"pesan":  "Data yang dikirim tidak valid",
		"galat":  galat,
	})
}

// GalatField dipakai untuk aturan bisnis yang gagal pada satu field tertentu (mis. kode sudah dipakai).
func GalatField(c fiber.Ctx, field string, pesan string) error {
	return ResponValidasi(c, []validasi.PesanGalat{{Field: field, Pesan: pesan}})
}

// BacaBody mem-parse body JSON lalu menjalankan validasi struct.
// Mengembalikan (true, nil) bila valid. Bila tidak valid, respons 400/422 sudah dikirim.
func BacaBody(c fiber.Ctx, tujuan any) (bool, error) {
	if err := c.Bind().Body(tujuan); err != nil {
		return false, fiber.NewError(fiber.StatusBadRequest, "Format body tidak valid, kirim JSON yang benar")
	}

	if galat := validasi.Periksa(tujuan); galat != nil {
		return false, ResponValidasi(c, galat)
	}

	return true, nil
}

func BacaID(c fiber.Ctx) (uint, error) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, fiber.NewError(fiber.StatusBadRequest, "ID harus berupa angka positif")
	}

	return uint(id), nil
}

func BacaPaginasi(c fiber.Ctx) (int, int) {
	halaman, _ := strconv.Atoi(c.Query("halaman", "1"))
	perHalaman, _ := strconv.Atoi(c.Query("per_halaman", "10"))

	if halaman < 1 {
		halaman = 1
	}

	if perHalaman < 1 || perHalaman > 100 {
		perHalaman = 10
	}

	return halaman, perHalaman
}

func SusunMeta(halaman int, perHalaman int, total int64) fiber.Map {
	totalHalaman := int(total) / perHalaman

	if int(total)%perHalaman != 0 {
		totalHalaman++
	}

	return fiber.Map{
		"halaman":       halaman,
		"per_halaman":   perHalaman,
		"total":         total,
		"total_halaman": totalHalaman,
	}
}

func IDPengguna(c fiber.Ctx) uint {
	id, _ := c.Locals("id_pengguna").(uint)
	return id
}

func PeranPengguna(c fiber.Ctx) string {
	peran, _ := c.Locals("peran").(string)
	return peran
}
