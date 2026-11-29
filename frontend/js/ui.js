// Helper tampilan yang dipakai semua halaman.

function esc(teks) {
  if (teks === null || teks === undefined) return ''
  return String(teks)
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;')
}

function formatTanggal(iso) {
  return iso ? String(iso).slice(0, 10) : '-'
}

// Proteksi halaman: tanpa token langsung ke login.
// Profil diambil ulang dari server agar role selalu sesuai (dan token tervalidasi).
async function wajibLogin(menuAktif) {
  if (!ambilToken()) {
    window.location.replace('login.html')
    return null
  }

  pasangNavbar(menuAktif)

  try {
    const hasil = await api.get('/auth/profil')
    perbaruiPengguna(hasil.data)
    pasangNavbar(menuAktif)
    return hasil.data
  } catch (galat) {
    notifikasi(galat.message, 'gagal')
    return penggunaAktif()
  }
}

function pasangNavbar(menuAktif) {
  const nav = document.getElementById('navbar')
  if (!nav) return

  const pengguna = penggunaAktif() || { nama: '', peran: '' }
  document.body.classList.toggle('admin', pengguna.peran === 'admin')

  const menu = [
    ['index.html', 'beranda', 'Beranda'],
    ['laboratorium.html', 'laboratorium', 'Laboratorium'],
    ['barang.html', 'barang', 'Barang'],
    ['peminjaman.html', 'peminjaman', 'Peminjaman'],
  ]

  nav.className = 'navbar'
  nav.innerHTML = `
    <a class="merek" href="index.html">Inventaris Lab</a>
    ${menu.map(([href, kunci, label]) =>
      `<a class="menu ${kunci === menuAktif ? 'aktif' : ''}" href="${href}">${label}</a>`).join('')}
    <div class="kanan">
      <span>${esc(pengguna.nama)}</span>
      <span class="lencana ${pengguna.peran === 'admin' ? 'kuning' : 'biru'}">${esc(pengguna.peran)}</span>
      <button type="button" id="tombol-logout" class="kecil">Logout</button>
    </div>`

  document.getElementById('tombol-logout').addEventListener('click', keluar)
}

async function keluar() {
  try {
    await api.post('/auth/logout')
  } catch (e) {
    // Abaikan galat; token tetap dihapus di frontend.
  }
  hapusSesi()
  window.location.replace('login.html')
}

function notifikasi(pesan, jenis) {
  let wadah = document.getElementById('notifikasi')
  if (!wadah) {
    wadah = document.createElement('div')
    wadah.id = 'notifikasi'
    document.body.appendChild(wadah)
  }

  const kotak = document.createElement('div')
  kotak.className = `pesan ${jenis || 'info'}`
  kotak.textContent = pesan
  wadah.appendChild(kotak)

  setTimeout(() => kotak.remove(), 4000)
}

function pesanDiElemen(elemen, pesan, jenis) {
  if (!elemen) return
  elemen.innerHTML = pesan ? `<div class="pesan ${jenis}">${esc(pesan)}</div>` : ''
}

// Menampilkan galat validasi 422 dari server di bawah input yang sesuai.
function tampilGalatForm(form, galat) {
  bersihkanGalatForm(form)

  const sisa = []

  ;(galat || []).forEach((item) => {
    const input = form.querySelector(`[name="${item.field}"]`)
    if (!input) {
      sisa.push(item.pesan)
      return
    }
    input.classList.add('salah')
    const tempat = input.parentElement.querySelector('.galat-field')
    if (tempat) tempat.textContent = item.pesan
  })

  return sisa
}

function bersihkanGalatForm(form) {
  form.querySelectorAll('.salah').forEach((el) => el.classList.remove('salah'))
  form.querySelectorAll('.galat-field').forEach((el) => { el.textContent = '' })
}

// Mengambil isi form menjadi objek. Input bertipe number dan select[data-angka] diubah ke angka.
function dataForm(form) {
  const hasil = {}

  form.querySelectorAll('input[name], select[name], textarea[name]').forEach((el) => {
    let nilai = el.value.trim()
    if (el.type === 'number' || el.dataset.angka !== undefined) {
      nilai = nilai === '' ? 0 : Number(nilai)
    }
    hasil[el.name] = nilai
  })

  return hasil
}

function isiForm(form, data) {
  form.querySelectorAll('input[name], select[name], textarea[name]').forEach((el) => {
    let nilai = data[el.name]
    if (el.type === 'date') nilai = nilai ? formatTanggal(nilai) : ''
    el.value = nilai === undefined || nilai === null ? '' : nilai
  })
}

function setMemuat(tombol, memuat, teksMemuat) {
  if (!tombol) return
  if (memuat) {
    tombol.dataset.teksAsli = tombol.textContent
    tombol.textContent = teksMemuat || 'Memproses...'
    tombol.disabled = true
  } else {
    tombol.textContent = tombol.dataset.teksAsli || tombol.textContent
    tombol.disabled = false
  }
}

function tampilMemuatTabel(tbody, kolom) {
  tbody.innerHTML = `<tr><td colspan="${kolom}" class="status-muat">Memuat data...</td></tr>`
}

function tampilKosongTabel(tbody, kolom, pesan) {
  tbody.innerHTML = `<tr><td colspan="${kolom}" class="kosong">${esc(pesan || 'Data tidak ditemukan')}</td></tr>`
}

function renderPaginasi(elemen, meta, saatPindah) {
  if (!meta) {
    elemen.innerHTML = ''
    return
  }

  const totalHalaman = Math.max(meta.total_halaman, 1)

  elemen.innerHTML = `
    <span>Total ${meta.total} data</span>
    <button type="button" class="kecil" data-arah="-1" ${meta.halaman <= 1 ? 'disabled' : ''}>&laquo; Sebelumnya</button>
    <span>Halaman ${meta.halaman} dari ${totalHalaman}</span>
    <button type="button" class="kecil" data-arah="1" ${meta.halaman >= totalHalaman ? 'disabled' : ''}>Berikutnya &raquo;</button>`

  elemen.querySelectorAll('button').forEach((tombol) => {
    tombol.addEventListener('click', () => saatPindah(meta.halaman + Number(tombol.dataset.arah)))
  })
}

// Debounce untuk input pencarian agar tidak mengirim request di setiap ketukan.
function tunda(fungsi, ms) {
  let pewaktu
  return (...arg) => {
    clearTimeout(pewaktu)
    pewaktu = setTimeout(() => fungsi(...arg), ms || 400)
  }
}

function lencanaKondisi(kondisi) {
  const peta = {
    baik: ['hijau', 'Baik'],
    rusak_ringan: ['kuning', 'Rusak ringan'],
    rusak_berat: ['merah', 'Rusak berat'],
  }
  const [warna, label] = peta[kondisi] || ['', kondisi]
  return `<span class="lencana ${warna}">${esc(label)}</span>`
}

function lencanaStatus(status) {
  const peta = { diajukan: 'biru', dipinjam: 'kuning', dikembalikan: 'hijau', ditolak: 'merah' }
  return `<span class="lencana ${peta[status] || ''}">${esc(status)}</span>`
}

// Menangani galat dari aksi simpan pada form: 422 ke field, lainnya ke notifikasi.
function tanganiGalatSimpan(galat, form, elemenPesan) {
  if (galat.status === 422) {
    const sisa = tampilGalatForm(form, galat.galat)
    pesanDiElemen(elemenPesan, [galat.message, ...sisa].join('. '), 'gagal')
  } else {
    pesanDiElemen(elemenPesan, galat.message, 'gagal')
  }
}
