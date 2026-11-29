package handler

type PermintaanLaboratorium struct {
	Kode            string `json:"kode" validate:"required,min=2,max=20"`
	Nama            string `json:"nama" validate:"required,min=3,max=100"`
	Lokasi          string `json:"lokasi" validate:"required,max=150"`
	PenanggungJawab string `json:"penanggung_jawab" validate:"required,min=3,max=100"`
	Keterangan      string `json:"keterangan" validate:"max=255"`
}
