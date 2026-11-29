// Klien HTTP terpusat: menyisipkan token, menyeragamkan galat,
// dan mengarahkan ke login bila server menjawab 401.

const KUNCI_TOKEN = 'inventaris_token'
const KUNCI_PENGGUNA = 'inventaris_pengguna'

function ambilToken() {
  return localStorage.getItem(KUNCI_TOKEN)
}

function simpanSesi(token, pengguna) {
  localStorage.setItem(KUNCI_TOKEN, token)
  localStorage.setItem(KUNCI_PENGGUNA, JSON.stringify(pengguna))
}

function perbaruiPengguna(pengguna) {
  localStorage.setItem(KUNCI_PENGGUNA, JSON.stringify(pengguna))
}

function hapusSesi() {
  localStorage.removeItem(KUNCI_TOKEN)
  localStorage.removeItem(KUNCI_PENGGUNA)
}

function penggunaAktif() {
  try {
    return JSON.parse(localStorage.getItem(KUNCI_PENGGUNA))
  } catch (e) {
    return null
  }
}

function adalahAdmin() {
  const pengguna = penggunaAktif()
  return pengguna !== null && pengguna.peran === 'admin'
}

class GalatApi extends Error {
  constructor(status, pesan, galat) {
    super(pesan)
    this.status = status
    this.galat = galat || []
  }
}

function halamanPublik() {
  const jalur = window.location.pathname
  return jalur.endsWith('login.html') || jalur.endsWith('/login') ||
    jalur.endsWith('registrasi.html') || jalur.endsWith('/registrasi')
}

async function panggilApi(metode, jalur, body, parameter) {
  const url = new URL(API_URL + jalur)

  if (parameter) {
    Object.entries(parameter).forEach(([kunci, nilai]) => {
      if (nilai !== '' && nilai !== null && nilai !== undefined) {
        url.searchParams.set(kunci, nilai)
      }
    })
  }

  const header = { Accept: 'application/json' }
  const token = ambilToken()

  if (token) header.Authorization = `Bearer ${token}`
  if (body !== null && body !== undefined) header['Content-Type'] = 'application/json'

  let respons
  try {
    respons = await fetch(url, {
      method: metode,
      headers: header,
      body: body !== null && body !== undefined ? JSON.stringify(body) : undefined,
    })
  } catch (e) {
    throw new GalatApi(0, 'Tidak dapat menghubungi server. Periksa koneksi atau URL API.')
  }

  let isi = null
  try {
    isi = await respons.json()
  } catch (e) {
    isi = null
  }

  // Token tidak ada/kedaluwarsa: hapus sesi dan arahkan ke login.
  if (respons.status === 401 && !halamanPublik()) {
    hapusSesi()
    window.location.replace('login.html?sesi=habis')
    throw new GalatApi(401, 'Sesi berakhir, silakan login kembali')
  }

  if (!respons.ok) {
    throw new GalatApi(
      respons.status,
      (isi && isi.pesan) || `Permintaan gagal (${respons.status})`,
      isi && isi.galat
    )
  }

  return isi
}

const api = {
  get: (jalur, parameter) => panggilApi('GET', jalur, null, parameter),
  post: (jalur, body) => panggilApi('POST', jalur, body || {}),
  put: (jalur, body) => panggilApi('PUT', jalur, body),
  patch: (jalur, body) => panggilApi('PATCH', jalur, body),
  hapus: (jalur) => panggilApi('DELETE', jalur),
}
