import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { login } from '../api/layananAuth'

export default function Login() {
  const [email, setEmail] = useState('')
  const [kataSandi, setKataSandi] = useState('')
  const [pesanGalat, setPesanGalat] = useState('')
  const [sedangMemuat, setSedangMemuat] = useState(false)
  const navigasi = useNavigate()

  async function tanganiKirim(peristiwa) {
    peristiwa.preventDefault()
    setPesanGalat('')
    setSedangMemuat(true)

    try {
      const hasil = await login(email, kataSandi)
      const token = hasil?.data?.token || hasil?.token || hasil?.data?.access_token
      sessionStorage.setItem('token', token)
      navigasi('/mahasiswa')
    } catch (galat) {
      if (galat.response) {
        setPesanGalat(
          galat.response.data.pesan ||
            galat.response.data.message ||
            'Email atau kata sandi salah'
        )
      } else {
        setPesanGalat('Tidak dapat menghubungi server')
      }
    } finally {
      setSedangMemuat(false)
    }
  }

  return (
    <div style={{ maxWidth: 360, margin: '80px auto', fontFamily: 'sans-serif' }}>
      <h1>Masuk</h1>
      <p style={{ fontSize: 13, color: '#555' }}>
        Backend aktif:{' '}
        <strong>{(import.meta.env.VITE_BACKEND || 'laravel').toUpperCase()}</strong>
      </p>

      {pesanGalat && <p style={{ color: 'crimson' }}>{pesanGalat}</p>}

      <form onSubmit={tanganiKirim}>
        <div style={{ marginBottom: 12 }}>
          <label htmlFor="email" style={{ display: 'block', marginBottom: 4 }}>
            Email
          </label>
          <input
            id="email"
            type="email"
            value={email}
            onChange={(peristiwa) => setEmail(peristiwa.target.value)}
            style={{ width: '100%', padding: 8, boxSizing: 'border-box' }}
            required
          />
        </div>

        <div style={{ marginBottom: 16 }}>
          <label htmlFor="kata-sandi" style={{ display: 'block', marginBottom: 4 }}>
            Kata Sandi
          </label>
          <input
            id="kata-sandi"
            type="password"
            value={kataSandi}
            onChange={(peristiwa) => setKataSandi(peristiwa.target.value)}
            style={{ width: '100%', padding: 8, boxSizing: 'border-box' }}
            required
          />
        </div>

        <button type="submit" disabled={sedangMemuat} style={{ padding: '8px 16px' }}>
          {sedangMemuat ? 'Memproses...' : 'Masuk'}
        </button>
      </form>
    </div>
  )
}