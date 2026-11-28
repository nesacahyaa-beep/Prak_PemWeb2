import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { ambilDaftarMahasiswa, hapusMahasiswa } from '../api/layananMahasiswa'
import { logout } from '../api/layananAuth'
import { normalisasiMeta } from '../api/adaptorBackend'

export default function DaftarMahasiswa() {
  const [daftar, setDaftar] = useState([])
  const [meta, setMeta] = useState(null)
  const [halaman, setHalaman] = useState(1)
  const [cari, setCari] = useState('')
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const [pesanGalat, setPesanGalat] = useState('')
  const [pemicuMuatUlang, setPemicuMuatUlang] = useState(0)
  const navigasi = useNavigate()

  useEffect(() => {
    let dibatalkan = false

    async function muatData() {
      setSedangMemuat(true)
      setPesanGalat('')

      try {
        const hasil = await ambilDaftarMahasiswa({
          page: halaman,
          cari: cari,
          per_halaman: 10,
        })

        if (dibatalkan === false) {
          const dataMahasiswa = Array.isArray(hasil.data)
            ? hasil.data
            : hasil.data?.data || []
          setDaftar(dataMahasiswa)
          setMeta(normalisasiMeta(hasil.meta))
        }
      } catch (galat) {
        if (dibatalkan === false) {
          setPesanGalat('Gagal memuat data mahasiswa')
        }
      } finally {
        if (dibatalkan === false) {
          setSedangMemuat(false)
        }
      }
    }

    const penunda = setTimeout(muatData, 400)

    return () => {
      dibatalkan = true
      clearTimeout(penunda)
    }
  }, [halaman, cari, pemicuMuatUlang])

  async function tanganiHapus(id, nama) {
    const konfirmasi = window.confirm(
      `Apakah Anda yakin ingin menghapus mahasiswa "${nama}"?`
    )
    if (!konfirmasi) return

    try {
      await hapusMahasiswa(id)
      setPemicuMuatUlang((nilai) => nilai + 1)
    } catch (galat) {
      const pesan =
        galat?.response?.data?.pesan ||
        galat?.response?.data?.message ||
        'Gagal menghapus data mahasiswa'
      alert(pesan)
    }
  }

  async function tanganiLogout() {
    try {
      await logout()
    } catch {
      // Abaikan jika token sudah kedaluwarsa
    } finally {
      sessionStorage.removeItem('token')
      navigasi('/login')
    }
  }

  return (
    <div style={{ maxWidth: 900, margin: '40px auto', fontFamily: 'sans-serif' }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <h1>Daftar Mahasiswa</h1>
        <div style={{ display: 'flex', gap: 8 }}>
          <Link to="/mahasiswa/tambah">
            <button type="button" style={{ padding: '8px 14px' }}>
              + Tambah Mahasiswa
            </button>
          </Link>
          <button type="button" onClick={tanganiLogout} style={{ padding: '8px 14px' }}>
            Keluar
          </button>
        </div>
      </div>

      <input
        type="search"
        placeholder="Cari nama atau NIM"
        value={cari}
        onChange={(peristiwa) => {
          setHalaman(1)
          setCari(peristiwa.target.value)
        }}
        style={{ padding: 8, width: 280 }}
      />

      {sedangMemuat && <p>Memuat data...</p>}
      {pesanGalat && <p style={{ color: 'crimson' }}>{pesanGalat}</p>}
      {sedangMemuat === false && daftar.length === 0 && <p>Data tidak ditemukan</p>}

      <table
        border="1"
        cellPadding="8"
        style={{ width: '100%', marginTop: 16, borderCollapse: 'collapse' }}
      >
        <thead>
          <tr>
            <th>NIM</th>
            <th>Nama</th>
            <th>Email</th>
            <th>Angkatan</th>
            <th>IPK</th>
            <th>Aksi</th>
          </tr>
        </thead>
        <tbody>
          {daftar.map((mahasiswa) => (
            <tr key={mahasiswa.id}>
              <td>{mahasiswa.nim}</td>
              <td>{mahasiswa.nama}</td>
              <td>{mahasiswa.email}</td>
              <td>{mahasiswa.angkatan}</td>
              <td>{mahasiswa.ipk}</td>
              <td>
                <button
                  type="button"
                  onClick={() => tanganiHapus(mahasiswa.id, mahasiswa.nama)}
                  style={{ color: 'crimson' }}
                >
                  Hapus
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {meta && (
        <div style={{ marginTop: 16 }}>
          <button
            type="button"
            onClick={() => setHalaman(halaman - 1)}
            disabled={halaman <= 1}
          >
            Sebelumnya
          </button>
          <span style={{ margin: '0 12px' }}>
            Halaman {meta.halamanSaatIni} dari {meta.totalHalaman}
          </span>
          <button
            type="button"
            onClick={() => setHalaman(halaman + 1)}
            disabled={meta.halamanSaatIni >= meta.totalHalaman}
          >
            Berikutnya
          </button>
        </div>
      )}
    </div>
  )
}