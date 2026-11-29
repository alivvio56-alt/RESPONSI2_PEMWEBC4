package handler

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"inventaris-lab/internal/model"
	"inventaris-lab/internal/repository"
)

// GET /api/laboratorium?cari=&halaman=&per_halaman=
func DaftarLaboratorium(c fiber.Ctx) error {
	halaman, perHalaman := BacaPaginasi(c)

	daftar, total, err := repository.AmbilLaboratorium(repository.FilterLaboratorium{
		Cari:       strings.TrimSpace(c.Query("cari", "")),
		Halaman:    halaman,
		PerHalaman: perHalaman,
	})
	if err != nil {
		return err
	}

	return ResponDaftar(c, daftar, SusunMeta(halaman, perHalaman, total))
}

// GET /api/laboratorium/:id
func DetailLaboratorium(c fiber.Ctx) error {
	id, err := BacaID(c)
	if err != nil {
		return err
	}

	lab, err := repository.AmbilLaboratoriumPerId(id)
	if err != nil {
		return galatTidakDitemukan(err, "Laboratorium tidak ditemukan")
	}

	return ResponSukses(c, fiber.StatusOK, "Detail laboratorium", lab)
}

// POST /api/laboratorium (admin)
func BuatLaboratorium(c fiber.Ctx) error {
	var permintaan PermintaanLaboratorium

	if valid, err := BacaBody(c, &permintaan); !valid {
		return err
	}

	kode := strings.ToUpper(strings.TrimSpace(permintaan.Kode))

	if repository.KodeLaboratoriumDipakai(kode, 0) {
		return GalatField(c, "kode", "Kode laboratorium sudah dipakai")
	}

	lab := model.Laboratorium{
		Kode:            kode,
		Nama:            strings.TrimSpace(permintaan.Nama),
		Lokasi:          strings.TrimSpace(permintaan.Lokasi),
		PenanggungJawab: strings.TrimSpace(permintaan.PenanggungJawab),
		Keterangan:      strings.TrimSpace(permintaan.Keterangan),
	}

	if err := repository.SimpanLaboratorium(&lab); err != nil {
		return err
	}

	return ResponSukses(c, fiber.StatusCreated, "Laboratorium berhasil ditambahkan", lab)
}

// PUT /api/laboratorium/:id (admin)
func PerbaruiLaboratorium(c fiber.Ctx) error {
	id, err := BacaID(c)
	if err != nil {
		return err
	}

	lab, err := repository.AmbilLaboratoriumPerId(id)
	if err != nil {
		return galatTidakDitemukan(err, "Laboratorium tidak ditemukan")
	}

	var permintaan PermintaanLaboratorium

	if valid, err := BacaBody(c, &permintaan); !valid {
		return err
	}

	kode := strings.ToUpper(strings.TrimSpace(permintaan.Kode))

	if repository.KodeLaboratoriumDipakai(kode, lab.ID) {
		return GalatField(c, "kode", "Kode laboratorium sudah dipakai")
	}

	lab.Kode = kode
	lab.Nama = strings.TrimSpace(permintaan.Nama)
	lab.Lokasi = strings.TrimSpace(permintaan.Lokasi)
	lab.PenanggungJawab = strings.TrimSpace(permintaan.PenanggungJawab)
	lab.Keterangan = strings.TrimSpace(permintaan.Keterangan)

	if err := repository.PerbaruiLaboratorium(&lab); err != nil {
		return err
	}

	return ResponSukses(c, fiber.StatusOK, "Laboratorium berhasil diperbarui", lab)
}

// DELETE /api/laboratorium/:id (admin)
func HapusLaboratorium(c fiber.Ctx) error {
	id, err := BacaID(c)
	if err != nil {
		return err
	}

	lab, err := repository.AmbilLaboratoriumPerId(id)
	if err != nil {
		return galatTidakDitemukan(err, "Laboratorium tidak ditemukan")
	}

	if repository.HitungBarangDiLaboratorium(lab.ID) > 0 {
		return GalatField(c, "laboratorium_id", "Laboratorium masih memiliki barang")
	}

	if err := repository.HapusLaboratorium(&lab); err != nil {
		return err
	}

	return ResponSukses(c, fiber.StatusOK, "Laboratorium berhasil dihapus", nil)
}

// galatTidakDitemukan membedakan 404 (data memang tidak ada) dari galat basis data (500).
func galatTidakDitemukan(err error, pesan string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fiber.NewError(fiber.StatusNotFound, pesan)
	}

	return err
}
