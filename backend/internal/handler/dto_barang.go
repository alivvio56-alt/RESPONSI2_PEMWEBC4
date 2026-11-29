package handler

type PermintaanBarang struct {
	LaboratoriumID uint   `json:"laboratorium_id" validate:"required,gte=1"`
	Kode           string `json:"kode" validate:"required,min=2,max=30"`
	Nama           string `json:"nama" validate:"required,min=2,max=100"`
	Kategori       string `json:"kategori" validate:"required,max=50"`
	Merek          string `json:"merek" validate:"max=50"`
	Jumlah         int    `json:"jumlah" validate:"gte=0,lte=100000"`
	Kondisi        string `json:"kondisi" validate:"required,oneof=baik rusak_ringan rusak_berat"`
	Keterangan     string `json:"keterangan" validate:"max=255"`
}
