package handler

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"

	"inventaris-lab/internal/model"
	"inventaris-lab/internal/repository"
)

// GET /api/barang?cari=&laboratorium_id=&kondisi=&kategori=&halaman=&per_halaman=
func DaftarBarang(c fiber.Ctx) error {
	halaman, perHalaman := BacaPaginasi(c)

	labID, _ := strconv.ParseUint(c.Query("laboratorium_id", "0"), 10, 64)

	daftar, total, err := repository.AmbilBarang(repository.FilterBarang{
		Cari:           strings.TrimSpace(c.Query("cari", "")),
		LaboratoriumID: uint(labID),
		Kondisi:        c.Query("kondisi", ""),
		Kategori:       strings.TrimSpace(c.Query("kategori", "")),
		Halaman:        halaman,
		PerHalaman:     perHalaman,
	})
	if err != nil {
		return err
	}

	return ResponDaftar(c, daftar, SusunMeta(halaman, perHalaman, total))
}

// GET /api/barang/:id
func DetailBarang(c fiber.Ctx) error {
	id, err := BacaID(c)
	if err != nil {
		return err
	}

	barang, err := repository.AmbilBarangPerId(id)
	if err != nil {
		return galatTidakDitemukan(err, "Barang tidak ditemukan")
	}

	return ResponSukses(c, fiber.StatusOK, "Detail barang", barang)
}

// POST /api/barang (admin)
func BuatBarang(c fiber.Ctx) error {
	var permintaan PermintaanBarang

	if valid, err := BacaBody(c, &permintaan); !valid {
		return err
	}

	barang := model.Barang{}
	isiBarang(&barang, permintaan)

	if !repository.LaboratoriumAda(barang.LaboratoriumID) {
		return GalatField(c, "laboratorium_id", "Laboratorium tidak ditemukan")
	}

	if repository.KodeBarangDipakai(barang.Kode, 0) {
		return GalatField(c, "kode", "Kode barang sudah dipakai")
	}

	if err := repository.SimpanBarang(&barang); err != nil {
		return err
	}

	// Ambil ulang agar relasi laboratorium ikut tampil.
	barang, _ = repository.AmbilBarangPerId(barang.ID)

	return ResponSukses(c, fiber.StatusCreated, "Barang berhasil ditambahkan", barang)
}

// PUT /api/barang/:id (admin)
func PerbaruiBarang(c fiber.Ctx) error {
	id, err := BacaID(c)
	if err != nil {
		return err
	}

	barang, err := repository.AmbilBarangPerId(id)
	if err != nil {
		return galatTidakDitemukan(err, "Barang tidak ditemukan")
	}

	var permintaan PermintaanBarang

	if valid, err := BacaBody(c, &permintaan); !valid {
		return err
	}

	isiBarang(&barang, permintaan)

	if !repository.LaboratoriumAda(barang.LaboratoriumID) {
		return GalatField(c, "laboratorium_id", "Laboratorium tidak ditemukan")
	}

	if repository.KodeBarangDipakai(barang.Kode, barang.ID) {
		return GalatField(c, "kode", "Kode barang sudah dipakai")
	}

	if err := repository.PerbaruiBarang(&barang); err != nil {
		return err
	}

	barang, _ = repository.AmbilBarangPerId(barang.ID)

	return ResponSukses(c, fiber.StatusOK, "Barang berhasil diperbarui", barang)
}

// DELETE /api/barang/:id (admin) - soft delete
func HapusBarang(c fiber.Ctx) error {
	id, err := BacaID(c)
	if err != nil {
		return err
	}

	barang, err := repository.AmbilBarangPerId(id)
	if err != nil {
		return galatTidakDitemukan(err, "Barang tidak ditemukan")
	}

	if err := repository.HapusBarang(&barang); err != nil {
		return err
	}

	return ResponSukses(c, fiber.StatusOK, "Barang berhasil dihapus", nil)
}

func isiBarang(barang *model.Barang, p PermintaanBarang) {
	barang.LaboratoriumID = p.LaboratoriumID
	barang.Laboratorium = nil
	barang.Kode = strings.ToUpper(strings.TrimSpace(p.Kode))
	barang.Nama = strings.TrimSpace(p.Nama)
	barang.Kategori = strings.TrimSpace(p.Kategori)
	barang.Merek = strings.TrimSpace(p.Merek)
	barang.Jumlah = p.Jumlah
	barang.Kondisi = p.Kondisi
	barang.Keterangan = strings.TrimSpace(p.Keterangan)
}
