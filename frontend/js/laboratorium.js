// CRUD Laboratorium: GET/POST /laboratorium, GET/PUT/DELETE /laboratorium/:id

const keadaanLab = { halaman: 1, cari: '' }

const tbodyLab = document.getElementById('isi-tabel')
const formLab = document.getElementById('form-lab')
const dialogFormLab = document.getElementById('dialog-form')
const dialogDetailLab = document.getElementById('dialog-detail')
const pesanFormLab = document.getElementById('pesan-form')

async function muatLaboratorium() {
  tampilMemuatTabel(tbodyLab, 5)

  try {
    const hasil = await api.get('/laboratorium', {
      halaman: keadaanLab.halaman,
      per_halaman: 10,
      cari: keadaanLab.cari,
    })

    renderPaginasi(document.getElementById('paginasi'), hasil.meta, (halaman) => {
      keadaanLab.halaman = halaman
      muatLaboratorium()
    })

    if (hasil.data.length === 0) {
      tampilKosongTabel(tbodyLab, 5, 'Belum ada data laboratorium')
      return
    }

    tbodyLab.innerHTML = hasil.data.map((lab) => `
      <tr>
        <td>${esc(lab.kode)}</td>
        <td>${esc(lab.nama)}</td>
        <td>${esc(lab.lokasi)}</td>
        <td>${esc(lab.penanggung_jawab)}</td>
        <td class="aksi">
          <button class="kecil" data-detail="${lab.id}">Detail</button>
          <button class="kecil hanya-admin" data-ubah="${lab.id}">Ubah</button>
          <button class="kecil bahaya hanya-admin" data-hapus="${lab.id}" data-nama="${esc(lab.nama)}">Hapus</button>
        </td>
      </tr>`).join('')
  } catch (galat) {
    tampilKosongTabel(tbodyLab, 5, galat.message)
  }
}

function bukaFormLab(lab) {
  formLab.reset()
  bersihkanGalatForm(formLab)
  pesanDiElemen(pesanFormLab, '', '')

  formLab.dataset.id = lab ? lab.id : ''
  document.getElementById('judul-form').textContent = lab ? 'Ubah Laboratorium' : 'Tambah Laboratorium'

  if (lab) isiForm(formLab, lab)

  dialogFormLab.showModal()
}

async function lihatDetailLab(id) {
  const isi = document.getElementById('isi-detail')
  isi.innerHTML = '<p class="status-muat">Memuat detail...</p>'
  dialogDetailLab.showModal()

  try {
    const { data: lab } = await api.get(`/laboratorium/${id}`)
    const barang = lab.barang || []

    isi.innerHTML = `
      <dl class="detail">
        <dt>Kode</dt><dd>${esc(lab.kode)}</dd>
        <dt>Nama</dt><dd>${esc(lab.nama)}</dd>
        <dt>Lokasi</dt><dd>${esc(lab.lokasi)}</dd>
        <dt>Penanggung Jawab</dt><dd>${esc(lab.penanggung_jawab)}</dd>
        <dt>Keterangan</dt><dd>${esc(lab.keterangan) || '-'}</dd>
        <dt>Jumlah jenis barang</dt><dd>${barang.length}</dd>
      </dl>
      ${barang.length ? `<h2 style="margin-top:16px">Barang di laboratorium ini</h2>
        <ul>${barang.map((b) => `<li>${esc(b.kode)} - ${esc(b.nama)} (${b.jumlah})</li>`).join('')}</ul>` : ''}`
  } catch (galat) {
    isi.innerHTML = `<div class="pesan gagal">${esc(galat.message)}</div>`
  }
}

async function ubahLab(id) {
  try {
    const { data } = await api.get(`/laboratorium/${id}`)
    bukaFormLab(data)
  } catch (galat) {
    notifikasi(galat.message, 'gagal')
  }
}

async function hapusLab(id, nama) {
  if (!confirm(`Hapus laboratorium "${nama}"?`)) return

  try {
    const hasil = await api.hapus(`/laboratorium/${id}`)
    notifikasi(hasil.pesan, 'sukses')
    muatLaboratorium()
  } catch (galat) {
    notifikasi(galat.message, 'gagal')
  }
}

formLab.addEventListener('submit', async (peristiwa) => {
  peristiwa.preventDefault()

  const tombol = formLab.querySelector('button[type="submit"]')
  const id = formLab.dataset.id
  bersihkanGalatForm(formLab)
  setMemuat(tombol, true, 'Menyimpan...')

  try {
    const data = dataForm(formLab)
    const hasil = id ? await api.put(`/laboratorium/${id}`, data) : await api.post('/laboratorium', data)

    dialogFormLab.close()
    notifikasi(hasil.pesan, 'sukses')
    muatLaboratorium()
  } catch (galat) {
    tanganiGalatSimpan(galat, formLab, pesanFormLab)
  } finally {
    setMemuat(tombol, false)
  }
})

tbodyLab.addEventListener('click', (peristiwa) => {
  const t = peristiwa.target
  if (t.dataset.detail) lihatDetailLab(t.dataset.detail)
  if (t.dataset.ubah) ubahLab(t.dataset.ubah)
  if (t.dataset.hapus) hapusLab(t.dataset.hapus, t.dataset.nama)
})

document.getElementById('tombol-tambah').addEventListener('click', () => bukaFormLab(null))

document.getElementById('cari').addEventListener('input', tunda((peristiwa) => {
  keadaanLab.cari = peristiwa.target.value.trim()
  keadaanLab.halaman = 1
  muatLaboratorium()
}))

document.querySelectorAll('[data-tutup]').forEach((tombol) => {
  tombol.addEventListener('click', () => tombol.closest('dialog').close())
})

wajibLogin('laboratorium').then((pengguna) => {
  if (pengguna) muatLaboratorium()
})
