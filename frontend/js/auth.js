// Logika halaman login dan registrasi.

const elemenPesan = document.getElementById('pesan')
const formLogin = document.getElementById('form-login')
const formRegistrasi = document.getElementById('form-registrasi')

// Sudah login? langsung ke beranda.
if (ambilToken()) {
  window.location.replace('index.html')
}

const parameterUrl = new URLSearchParams(window.location.search)

if (parameterUrl.get('sesi') === 'habis') {
  pesanDiElemen(elemenPesan, 'Sesi Anda berakhir, silakan login kembali.', 'info')
}

if (parameterUrl.get('terdaftar') === '1') {
  pesanDiElemen(elemenPesan, 'Registrasi berhasil, silakan login.', 'sukses')
}

if (formLogin) {
  formLogin.addEventListener('submit', async (peristiwa) => {
    peristiwa.preventDefault()

    const tombol = formLogin.querySelector('button[type="submit"]')
    bersihkanGalatForm(formLogin)
    pesanDiElemen(elemenPesan, '', '')
    setMemuat(tombol, true, 'Memproses...')

    try {
      const hasil = await api.post('/auth/login', dataForm(formLogin))
      simpanSesi(hasil.data.token, hasil.data.pengguna)
      window.location.replace('index.html')
    } catch (galat) {
      tanganiGalatSimpan(galat, formLogin, elemenPesan)
    } finally {
      setMemuat(tombol, false)
    }
  })
}

if (formRegistrasi) {
  formRegistrasi.addEventListener('submit', async (peristiwa) => {
    peristiwa.preventDefault()

    const tombol = formRegistrasi.querySelector('button[type="submit"]')
    bersihkanGalatForm(formRegistrasi)
    pesanDiElemen(elemenPesan, '', '')
    setMemuat(tombol, true, 'Mendaftarkan...')

    try {
      await api.post('/auth/registrasi', dataForm(formRegistrasi))
      window.location.replace('login.html?terdaftar=1')
    } catch (galat) {
      tanganiGalatSimpan(galat, formRegistrasi, elemenPesan)
    } finally {
      setMemuat(tombol, false)
    }
  })
}
