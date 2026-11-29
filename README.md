# Inventaris Laboratorium

https://cc4.athafa.cloud

Aplikasi web untuk mencatat laboratorium, barang inventaris di setiap laboratorium, dan peminjaman barang oleh mahasiswa. Admin (laboran) mengelola data laboratorium dan barang serta menyetujui, menolak, dan mencatat pengembalian peminjaman. Mahasiswa dapat melihat inventaris dan mengajukan peminjaman. Stok barang berkurang otomatis saat peminjaman disetujui dan bertambah lagi saat barang dikembalikan.

Responsi Praktikum Pemrograman Web II, Teknik Komputer Universitas Jenderal Soedirman.

## Anggota dan Job Desk

| Nama | NIM | Job desk | Endpoint atau halaman yang dikerjakan |
|---|---|---|---|
| Ardhis Alicio Rajendra | H1H024031 | Fondasi proyek (config, error handler global, format respons, validasi), autentikasi JWT dan middleware role, CRUD Laboratorium | `/api/auth/*`, `/api/laboratorium`, halaman `login.html`, `registrasi.html`, `laboratorium.html` |
| Anggota 2 | H1H0240xx | CRUD Barang (pagination, pencarian, filter, Preload Laboratorium), integrasi frontend (klien API, proteksi halaman, redirect 401, helper UI) | `/api/barang`, halaman `barang.html`, `index.html`, `js/api.js`, `js/ui.js`, `css/style.css` |
| Anggota 3 | H1H0240xx | CRUD Peminjaman (service stok dan transisi status), deployment (Dockerfile, CORS dan PORT produksi, CI), dokumentasi OpenAPI | `/api/peminjaman`, halaman `peminjaman.html`, `Dockerfile`, `openapi.yaml`, `js/config.js` |

Rincian berkas milik setiap anggota dan urutan commit ada di [PEMBAGIAN_TUGAS.md](PEMBAGIAN_TUGAS.md).

## Teknologi

| Bagian | Teknologi |
|---|---|
| Backend | Go 1.26, Fiber v3 |
| ORM dan basis data | GORM, MySQL/MariaDB |
| Validasi dan autentikasi | go-playground/validator v10, golang-jwt/jwt v5, bcrypt |
| Frontend | HTML, CSS, dan JavaScript biasa (fetch API) |
| Deployment | Railway (backend + MySQL, Docker), Vercel (frontend) |

## Struktur Proyek

```
inventaris-lab/
├── backend/
│   ├── cmd/api/main.go            # titik masuk, middleware recover/logger/CORS, error handler global
│   ├── internal/
│   │   ├── config/                # env, koneksi DB, migrasi, admin awal
│   │   ├── model/                 # Pengguna, Laboratorium, Barang, Peminjaman
│   │   ├── repository/            # akses basis data (GORM)
│   │   ├── service/               # aturan bisnis peminjaman (stok, status)
│   │   ├── handler/               # handler HTTP, DTO, helper respons
│   │   ├── middleware/            # Autentikasi (JWT), HanyaPeran (role)
│   │   ├── auth/                  # terbit dan periksa JWT
│   │   ├── validasi/              # pesan validasi berbahasa Indonesia
│   │   └── router/                # rute per resource
│   ├── .env.example
│   └── Dockerfile
├── frontend/                      # halaman statis (multi-page, refresh tidak 404)
├── openapi.yaml
└── .github/workflows/uji.yml      # go vet + go test otomatis
```

## Cara Menjalankan (Lokal)

Kebutuhan: Go 1.26 atau lebih baru, MySQL/MariaDB, dan ekstensi Live Server atau Python untuk frontend.

```bash
# 1. Basis data
mysql -u root -e "CREATE DATABASE inventaris_lab CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# 2. Backend
cd backend
cp .env.example .env
# isi JWT_SECRET (openssl rand -hex 32), DB_PASS, ADMIN_EMAIL, ADMIN_PASSWORD
go mod tidy
go run ./cmd/api              # http://localhost:3000/api/status

# 3. Frontend (terminal lain)
cd frontend
python3 -m http.server 5500   # buka http://localhost:5500/login.html
```

Migrasi tabel berjalan otomatis saat backend start. Akun admin dibuat dari `ADMIN_EMAIL` dan `ADMIN_PASSWORD` jika belum ada.

Pengujian otomatis (tidak butuh database):

```bash
cd backend
go test ./... -cover
```

## URL Deployment

| Bagian | URL |
|---|---|
| Frontend | https://GANTI.vercel.app |
| Backend | https://GANTI.up.railway.app/api |
| Status API | https://GANTI.up.railway.app/api/status |

## Akun Uji (khusus demo)

| Role | Email | Kata sandi |
|---|---|---|
| admin | admin@lab.test | GANTI (sama dengan ADMIN_PASSWORD di hosting) |
| mahasiswa | mahasiswa@lab.test | GANTI (daftar lewat halaman registrasi) |

## Role dan Hak Akses

| Aksi | admin | mahasiswa |
|---|---|---|
| Lihat laboratorium dan barang | ya | ya |
| Tambah, ubah, hapus laboratorium dan barang | ya | 403 |
| Ajukan peminjaman | ya | ya |
| Lihat dan ubah peminjaman | semua | hanya milik sendiri (selain itu 403) |
| Setujui, tolak, kembalikan (ubah status) | ya | 403 |
| Hapus peminjaman | ya | 403 |

Registrasi publik selalu menghasilkan role `mahasiswa`. Field `peran` dari body tidak dibaca, jadi registrasi tidak bisa memilih admin.

## Dokumentasi API

Base URL: `/api`. Endpoint bertanda "Ya" pada kolom Auth wajib mengirim header `Authorization: Bearer <token>`. Spesifikasi lengkap ada di [openapi.yaml](openapi.yaml).

| Method | Endpoint | Keterangan | Auth | Role |
|---|---|---|---|---|
| GET | `/api/status` | Cek API aktif | Tidak | - |
| POST | `/api/auth/registrasi` | Registrasi akun (role mahasiswa) | Tidak | - |
| POST | `/api/auth/login` | Login, menghasilkan JWT (dibatasi 10 kali/menit) | Tidak | - |
| GET | `/api/auth/profil` | Profil pengguna login | Ya | semua |
| POST | `/api/auth/logout` | Logout (token dihapus di frontend) | Ya | semua |
| GET | `/api/laboratorium` | Daftar lab (`cari`, `halaman`, `per_halaman`) | Ya | semua |
| GET | `/api/laboratorium/:id` | Detail lab beserta barangnya | Ya | semua |
| POST | `/api/laboratorium` | Tambah lab | Ya | admin |
| PUT | `/api/laboratorium/:id` | Ubah lab | Ya | admin |
| DELETE | `/api/laboratorium/:id` | Hapus lab (soft delete, ditolak bila masih ada barang) | Ya | admin |
| GET | `/api/barang` | Daftar barang (`cari`, `laboratorium_id`, `kondisi`, `kategori`, `halaman`, `per_halaman`) | Ya | semua |
| GET | `/api/barang/:id` | Detail barang beserta laboratorium | Ya | semua |
| POST | `/api/barang` | Tambah barang | Ya | admin |
| PUT | `/api/barang/:id` | Ubah barang | Ya | admin |
| DELETE | `/api/barang/:id` | Hapus barang (soft delete) | Ya | admin |
| GET | `/api/peminjaman` | Daftar peminjaman (`status`, `barang_id`, `halaman`, `per_halaman`) | Ya | admin: semua, mahasiswa: milik sendiri |
| GET | `/api/peminjaman/:id` | Detail peminjaman | Ya | admin atau pemilik |
| POST | `/api/peminjaman` | Ajukan peminjaman | Ya | semua |
| PUT | `/api/peminjaman/:id` | Ubah pengajuan (hanya status `diajukan`) | Ya | admin atau pemilik |
| PATCH | `/api/peminjaman/:id/status` | Ubah status: `dipinjam`, `ditolak`, `dikembalikan` | Ya | admin |
| DELETE | `/api/peminjaman/:id` | Hapus peminjaman (stok dikembalikan bila masih dipinjam) | Ya | admin |

### Format Respons

```json
{ "sukses": true, "pesan": "Data berhasil diambil", "data": [], "meta": { "halaman": 1, "per_halaman": 10, "total": 25, "total_halaman": 3 } }
```

Validasi gagal (422):

```json
{ "sukses": false, "pesan": "Data yang dikirim tidak valid", "galat": [ { "field": "kode", "pesan": "Field ini wajib diisi" } ] }
```

Status code yang dipakai: 200, 201, 400 (body/ID salah), 401 (belum login/token salah), 403 (role tidak berhak), 404, 422 (validasi), 429 (terlalu banyak login), dan 500 (pesan umum, detail hanya di log server).

## Deployment

### Backend dan MySQL di Railway

1. Push repositori ke GitHub.
2. Di Railway, buat project baru, lalu tambahkan **MySQL**.
3. Tambahkan service dari repo GitHub dengan **Root Directory** `backend`. Railway otomatis memakai `Dockerfile`.
4. Isi variables pada service backend:
   - `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASS` dari variabel MySQL Railway (`MYSQLHOST`, `MYSQLPORT`, `MYSQLDATABASE`, `MYSQLUSER`, `MYSQLPASSWORD`).
   - `JWT_SECRET`: hasil `openssl rand -hex 32`. Jangan memakai secret dari modul.
   - `APP_ENV=production`
   - `CORS_ORIGINS=https://nama-frontend.vercel.app` (tanpa `/` di akhir).
   - `ADMIN_EMAIL` dan `ADMIN_PASSWORD`.
   - `PORT` tidak perlu diisi karena Railway mengisinya sendiri dan aplikasi membacanya.
5. Settings, lalu Networking, lalu **Generate Domain** untuk mendapat URL HTTPS. Cek `https://.../api/status`.

### Frontend di Vercel

1. Ubah `API_PRODUKSI` di `frontend/js/config.js` menjadi URL backend Railway + `/api`, lalu commit.
2. Di Vercel, buat project baru dari repo dengan **Root Directory** `frontend`, framework **Other**, tanpa build command.
3. Salin domain Vercel ke `CORS_ORIGINS` di Railway, lalu redeploy backend.

### Daftar Periksa Sebelum Mengumpulkan

- [ ] `GET /api/status` menjawab 200 dari URL produksi.
- [ ] Frontend memanggil URL API produksi, bukan localhost.
- [ ] CORS mengizinkan domain frontend produksi.
- [ ] Frontend dan backend memakai HTTPS.
- [ ] Tabel terbentuk di MySQL produksi (migrasi berjalan).
- [ ] `JWT_SECRET` acak dan panjang.
- [ ] Registrasi, login, tiga CRUD, dan penolakan role (403) sudah diuji dari URL produksi, termasuk di jendela incognito.
- [ ] Refresh `barang.html` atau `/barang` tidak menghasilkan 404.

## Video Presentasi

https://youtu.be/GANTI
