package validasi

import (
	"errors"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var pemeriksa = validator.New()

func init() {
	// Nama field pada pesan galat memakai nama di tag json (mis. "kata_sandi"),
	// sehingga frontend bisa langsung menempelkan pesan ke input yang sesuai.
	pemeriksa.RegisterTagNameFunc(func(f reflect.StructField) string {
		nama := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if nama == "-" || nama == "" {
			return f.Name
		}
		return nama
	})
}

type PesanGalat struct {
	Field string `json:"field"`
	Pesan string `json:"pesan"`
}

func Periksa(data any) []PesanGalat {
	err := pemeriksa.Struct(data)
	if err == nil {
		return nil
	}

	var daftarGalat validator.ValidationErrors
	if !errors.As(err, &daftarGalat) {
		return []PesanGalat{{Field: "body", Pesan: "Data tidak dapat divalidasi"}}
	}

	daftar := []PesanGalat{}

	for _, item := range daftarGalat {
		daftar = append(daftar, PesanGalat{
			Field: item.Field(),
			Pesan: susunPesan(item),
		})
	}

	return daftar
}

func susunPesan(item validator.FieldError) string {
	switch item.Tag() {
	case "required":
		return "Field ini wajib diisi"
	case "email":
		return "Format email tidak valid"
	case "min":
		if item.Kind() == reflect.String {
			return "Minimal " + item.Param() + " karakter"
		}
		return "Nilai minimal adalah " + item.Param()
	case "max":
		if item.Kind() == reflect.String {
			return "Maksimal " + item.Param() + " karakter"
		}
		return "Nilai maksimal adalah " + item.Param()
	case "gte":
		return "Nilai tidak boleh kurang dari " + item.Param()
	case "lte":
		return "Nilai tidak boleh lebih dari " + item.Param()
	case "oneof":
		return "Nilai harus salah satu dari: " + strings.ReplaceAll(item.Param(), " ", ", ")
	case "datetime":
		return "Format tanggal harus YYYY-MM-DD"
	default:
		return "Nilai tidak memenuhi aturan " + item.Tag()
	}
}
