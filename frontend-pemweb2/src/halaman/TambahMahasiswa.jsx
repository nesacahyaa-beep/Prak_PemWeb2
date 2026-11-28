import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { simpanMahasiswa } from '../api/layananMahasiswa'
import { ekstrakGalatValidasi } from '../api/adaptorBackend'

export default function TambahMahasiswa() {
  const [form, setForm] = useState({
    program_studi_id: 1,
    nim: '',
    nama: '',
    email: '',
    angkatan: 2024,
    ipk: 3.5,
    aktif: true,
  })
  const [daftarGalat, setDaftarGalat] = useState([])
  const [sedangMenyimpan, setSedangMenyimpan] = useState(false)
  const navigasi = useNavigate()

  function ubahInput(event) {
    const { name, value, type, checked } = event.target
    setForm((sebelumnya) => ({
      ...sebelumnya,
      [name]:
        type === 'checkbox'
          ? checked
          : type === 'number'
            ? Number(value)
            : value,
    }))
  }

  async function tanganiSimpan(event) {
    event.preventDefault()
    setDaftarGalat([])
    setSedangMenyimpan(true)

    try {
      await simpanMahasiswa(form)
      navigasi('/mahasiswa')
    } catch (galat) {
      setDaftarGalat(ekstrakGalatValidasi(galat))
    } finally {
      setSedangMenyimpan(false)
    }
  }

  return (
    <div style={{ maxWidth: 480, margin: '40px auto', fontFamily: 'sans-serif' }}>
      <h1>Tambah Mahasiswa</h1>

      {daftarGalat.length > 0 && (
        <div
          style={{
            background: '#ffe6e6',
            border: '1px solid crimson',
            padding: 12,
            marginBottom: 16,
          }}
        >
          <strong>Validasi Gagal:</strong>
          <ul style={{ margin: '8px 0 0 18px', color: 'crimson' }}>
            {daftarGalat.map((pesan, indeks) => (
              <li key={indeks}>{pesan}</li>
            ))}
          </ul>
        </div>
      )}

      <form onSubmit={tanganiSimpan}>
        <div style={{ marginBottom: 10 }}>
          <label>ID Program Studi</label>
          <input
            type="number"
            name="program_studi_id"
            value={form.program_studi_id}
            onChange={ubahInput}
            style={{ width: '100%', padding: 8, boxSizing: 'border-box' }}
            required
          />
        </div>

        <div style={{ marginBottom: 10 }}>
          <label>NIM (Contoh valid Fiber: H1D024001)</label>
          <input
            type="text"
            name="nim"
            value={form.nim}
            onChange={ubahInput}
            style={{ width: '100%', padding: 8, boxSizing: 'border-box' }}
            required
          />
        </div>

        <div style={{ marginBottom: 10 }}>
          <label>Nama Lengkap</label>
          <input
            type="text"
            name="nama"
            value={form.nama}
            onChange={ubahInput}
            style={{ width: '100%', padding: 8, boxSizing: 'border-box' }}
            required
          />
        </div>

        <div style={{ marginBottom: 10 }}>
          <label>Email</label>
          <input
            type="email"
            name="email"
            value={form.email}
            onChange={ubahInput}
            style={{ width: '100%', padding: 8, boxSizing: 'border-box' }}
            required
          />
        </div>

        <div style={{ marginBottom: 10 }}>
          <label>Angkatan</label>
          <input
            type="number"
            name="angkatan"
            value={form.angkatan}
            onChange={ubahInput}
            style={{ width: '100%', padding: 8, boxSizing: 'border-box' }}
            required
          />
        </div>

        <div style={{ marginBottom: 10 }}>
          <label>IPK</label>
          <input
            type="number"
            step="0.01"
            name="ipk"
            value={form.ipk}
            onChange={ubahInput}
            style={{ width: '100%', padding: 8, boxSizing: 'border-box' }}
            required
          />
        </div>

        <div style={{ marginBottom: 16 }}>
          <label>
            <input
              type="checkbox"
              name="aktif"
              checked={form.aktif}
              onChange={ubahInput}
            />{' '}
            Status Aktif
          </label>
        </div>

        <div style={{ display: 'flex', gap: 8 }}>
          <button type="submit" disabled={sedangMenyimpan} style={{ padding: '8px 16px' }}>
            {sedangMenyimpan ? 'Menyimpan...' : 'Simpan'}
          </button>
          <Link to="/mahasiswa">
            <button type="button" style={{ padding: '8px 16px' }}>
              Batal
            </button>
          </Link>
        </div>
      </form>
    </div>
  )
}