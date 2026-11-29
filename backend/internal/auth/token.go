package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Klaim struct {
	Peran string `json:"peran"`
	jwt.RegisteredClaims
}

func TerbitkanToken(idPengguna uint, peran string, rahasia string, ttlMenit int) (string, time.Time, error) {
	sekarang := time.Now()
	kedaluwarsa := sekarang.Add(time.Duration(ttlMenit) * time.Minute)

	klaim := Klaim{
		Peran: peran,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(idPengguna), 10),
			IssuedAt:  jwt.NewNumericDate(sekarang),
			ExpiresAt: jwt.NewNumericDate(kedaluwarsa),
			Issuer:    "inventaris-lab-api",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, klaim)

	nilai, err := token.SignedString([]byte(rahasia))

	return nilai, kedaluwarsa, err
}

func PeriksaToken(nilaiToken string, rahasia string) (*Klaim, error) {
	token, err := jwt.ParseWithClaims(nilaiToken, &Klaim{}, func(t *jwt.Token) (any, error) {
		if _, cocok := t.Method.(*jwt.SigningMethodHMAC); !cocok {
			return nil, errors.New("metode penandatanganan tidak didukung")
		}

		return []byte(rahasia), nil
	})

	if err != nil {
		return nil, err
	}

	klaim, cocok := token.Claims.(*Klaim)

	if !cocok || !token.Valid {
		return nil, errors.New("token tidak valid")
	}

	return klaim, nil
}
