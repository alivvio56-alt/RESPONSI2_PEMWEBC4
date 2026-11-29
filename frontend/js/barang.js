// CRUD Barang: GET/POST /barang, GET/PUT/DELETE /barang/:id
// Daftar memakai pagination, pencarian, dan filter laboratorium/kondisi.

const keadaanBarang = { halaman: 1, cari: '', laboratorium_id: '', kondisi: '' }

const tbodyBarang = document.getElementById('isi-tabel')
const formBarang = document.getElementById('form-barang')
const dialogFormBarang = document.getElementById('dialog-form')
const dialogDetailBarang = document.getElementById('dialog-detail')
const pesanFormBarang = document.getElementById('pesan-form')

async function muatPilihanLab() {
  try {
    const hasil = await api.get('/laboratorium', { per_halaman: 100 })
    const opsi = hasil.data.map((lab) => `<option value="${lab.id}">${esc(lab.kode)} - ${esc(lab.nama)}</option>`).join('')

    document.getElementById('filter-lab').insertAdjacentHTML('beforeend', opsi)
    document.getElementById('laboratorium_id').insertAdjacentHTML('beforeend', opsi)
  } catch (galat) {
    notifikasi('Gagal memuat daftar laboratorium: ' + galat.message, 'gagal')
  }
}

async function muatBarang() {
  tampilMemuatTabel(tbodyBarang, 7)

  try {
    const hasil = await api.get('/barang', {
      halaman: keadaanBarang.halaman,
      per_halaman: 10,
      cari: keadaanBarang.cari,
      laboratorium_id: keadaanBarang.laboratorium_id,
      kondisi: keadaanBarang.kondisi,
    })

    renderPaginasi(document.getElementById('paginasi'), hasil.meta, (halaman) => {
      keadaanBarang.halaman = halaman
      muatBarang()
    })

    if (hasil.data.length === 0) {
      tampilKosongTabel(tbodyBarang, 7, 'Barang tidak ditemukan')
      return
    }

    tbodyBarang.innerHTML = hasil.data.map((b) => `
      <tr>
        <td>${esc(b.kode)}</td>
        <td>${esc(b.nama)}<br><small>${esc(b.merek)}</small></td>
        <td>${esc(b.kategori)}</td>
        <td>${b.laboratorium ? esc(b.laboratorium.nama) : '-'}</td>
        <td>${b.jumlah}</td>
        <td>${lencanaKondisi(b.kondisi)}</td>
        <td class="aksi">
          <button class="kecil" data-detail="${b.id}">Detail</button>
          <button class="kecil hanya-admin" data-ubah="${b.id}">Ubah</button>
          <button class="kecil bahaya hanya-admin" data-hapus="${b.id}" data-nama="${esc(b.nama)}">Hapus</button>
        </td>
      </tr>`).join('')
  } catch (galat) {
    tampilKosongTabel(tbodyBarang, 7, galat.message)
  }
}

function bukaFormBarang(barang) {
  formBarang.reset()
  bersihkanGalatForm(formBarang)
  pesanDiElemen(pesanFormBarang, '', '')

  formBarang.dataset.id = barang ? barang.id : ''
  document.getElementById('judul-form').textContent = barang ? 'Ubah Barang' : 'Tambah Barang'

  if (barang) isiForm(formBarang, barang)

  dialogFormBarang.showModal()
}

async function lihatDetailBarang(id) {
  const isi = document.getElementById('isi-detail')
  isi.innerHTML = '<p class="status-muat">Memuat detail...</p>'
  dialogDetailBarang.showModal()

  try {
    const { data: b } = await api.get(`/barang/${id}`)
    isi.innerHTML = `
      <dl class="detail">
        <dt>Kode</dt><dd>${esc(b.kode)}</dd>
        <dt>Nama</dt><dd>${esc(b.nama)}</dd>
        <dt>Merek</dt><dd>${esc(b.merek) || '-'}</dd>
        <dt>Kategori</dt><dd>${esc(b.kategori)}</dd>
        <dt>Laboratorium</dt><dd>${b.laboratorium ? `${esc(b.laboratorium.nama)} (${esc(b.laboratorium.lokasi)})` : '-'}</dd>
        <dt>Stok tersedia</dt><dd>${b.jumlah}</dd>
        <dt>Kondisi</dt><dd>${lencanaKondisi(b.kondisi)}</dd>
        <dt>Keterangan</dt><dd>${esc(b.keterangan) || '-'}</dd>
        <dt>Diubah</dt><dd>${formatTanggal(b.diubah_pada)}</dd>
      </dl>`
  } catch (galat) {
    isi.innerHTML = `<div class="pesan gagal">${esc(galat.message)}</div>`
  }
}

async function ubahBarang(id) {
  try {
    const { data } = await api.get(`/barang/${id}`)
    bukaFormBarang(data)
  } catch (galat) {
    notifikasi(galat.message, 'gagal')
  }
}

async function hapusBarang(id, nama) {
  if (!confirm(`Hapus barang "${nama}"?`)) return

  try {
    const hasil = await api.hapus(`/barang/${id}`)
    notifikasi(hasil.pesan, 'sukses')
    muatBarang()
  } catch (galat) {
    notifikasi(galat.message, 'gagal')
  }
}

formBarang.addEventListener('submit', async (peristiwa) => {
  peristiwa.preventDefault()

  const tombol = formBarang.querySelector('button[type="submit"]')
  const id = formBarang.dataset.id
  bersihkanGalatForm(formBarang)
  setMemuat(tombol, true, 'Menyimpan...')

  try {
    const data = dataForm(formBarang)
    const hasil = id ? await api.put(`/barang/${id}`, data) : await api.post('/barang', data)

    dialogFormBarang.close()
    notifikasi(hasil.pesan, 'sukses')
    muatBarang()
  } catch (galat) {
    tanganiGalatSimpan(galat, formBarang, pesanFormBarang)
  } finally {
    setMemuat(tombol, false)
  }
})

tbodyBarang.addEventListener('click', (peristiwa) => {
  const t = peristiwa.target
  if (t.dataset.detail) lihatDetailBarang(t.dataset.detail)
  if (t.dataset.ubah) ubahBarang(t.dataset.ubah)
  if (t.dataset.hapus) hapusBarang(t.dataset.hapus, t.dataset.nama)
})

document.getElementById('tombol-tambah').addEventListener('click', () => bukaFormBarang(null))

document.getElementById('cari').addEventListener('input', tunda((peristiwa) => {
  keadaanBarang.cari = peristiwa.target.value.trim()
  keadaanBarang.halaman = 1
  muatBarang()
}))

document.getElementById('filter-lab').addEventListener('change', (peristiwa) => {
  keadaanBarang.laboratorium_id = peristiwa.target.value
  keadaanBarang.halaman = 1
  muatBarang()
})

document.getElementById('filter-kondisi').addEventListener('change', (peristiwa) => {
  keadaanBarang.kondisi = peristiwa.target.value
  keadaanBarang.halaman = 1
  muatBarang()
})

document.querySelectorAll('[data-tutup]').forEach((tombol) => {
  tombol.addEventListener('click', () => tombol.closest('dialog').close())
})

wajibLogin('barang').then((pengguna) => {
  if (pengguna) {
    muatPilihanLab()
    muatBarang()
  }
})
