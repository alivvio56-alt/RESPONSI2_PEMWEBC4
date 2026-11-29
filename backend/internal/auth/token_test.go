package auth

import "testing"

const rahasiaUji = "rahasia-uji-yang-panjang-sekali-minimal-32-karakter"

func TestTokenBisaDiterbitkanDanDiperiksa(t *testing.T) {
	token, _, err := TerbitkanToken(7, "admin", rahasiaUji, 5)
	if err != nil {
		t.Fatal(err)
	}

	klaim, err := PeriksaToken(token, rahasiaUji)
	if err != nil {
		t.Fatal(err)
	}

	if klaim.Subject != "7" || klaim.Peran != "admin" {
		t.Errorf("klaim tidak sesuai: sub=%s peran=%s", klaim.Subject, klaim.Peran)
	}
}

func TestTokenDenganRahasiaLainDitolak(t *testing.T) {
	token, _, _ := TerbitkanToken(1, "mahasiswa", rahasiaUji, 5)

	if _, err := PeriksaToken(token, "rahasia-lain-yang-juga-panjang-sekali-000"); err == nil {
		t.Error("token dengan rahasia berbeda seharusnya ditolak")
	}
}

func TestTokenKedaluwarsaDitolak(t *testing.T) {
	token, _, _ := TerbitkanToken(1, "mahasiswa", rahasiaUji, -1)

	if _, err := PeriksaToken(token, rahasiaUji); err == nil {
		t.Error("token kedaluwarsa seharusnya ditolak")
	}
}
