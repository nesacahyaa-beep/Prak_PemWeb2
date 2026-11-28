const jenisBackend = (import.meta.env.VITE_BACKEND || 'laravel').toLowerCase()

export const adalahFiber = jenisBackend === 'fiber'

export function ambilBaseURL() {
  return adalahFiber
    ? import.meta.env.VITE_API_FIBER
    : import.meta.env.VITE_API_LARAVEL
}

// Menyesuaikan payload login (Laravel: password, Fiber: kata_sandi)
export function formatPayloadLogin(email, kataSandi) {
  if (adalahFiber) {
    return { email, kata_sandi: kataSandi }
  }
  return { email, password: kataSandi }
}

// Menyesuaikan parameter paginasi & pencarian
export function formatParamDaftar({ page, cari, per_halaman }) {
  if (adalahFiber) {
    return { halaman: page, cari, per_halaman }
  }
  return { page, cari, per_halaman }
}

// Menyeragamkan metadata paginasi dari Laravel maupun Fiber
export function normalisasiMeta(meta) {
  if (!meta) return null
  return {
    halamanSaatIni: meta.halaman ?? meta.current_page ?? 1,
    totalHalaman: meta.total_halaman ?? meta.last_page ?? 1,
  }
}

// Menyeragamkan pesan galat validasi 422 dari Laravel (errors) dan Fiber (galat)
export function ekstrakGalatValidasi(galat) {
  const data = galat?.response?.data
  if (!data) return ['Tidak dapat menghubungi server']

  // Format Fiber: { pesan: "...", galat: [{ field: "Nim", pesan: "..." }] }
  if (Array.isArray(data.galat) && data.galat.length > 0) {
    return data.galat.map((item) => `${item.field}: ${item.pesan}`)
  }

  // Format Laravel: { message: "...", errors: { nim: ["..."] } }
  if (data.errors && typeof data.errors === 'object') {
    return Object.entries(data.errors).flatMap(([field, daftarPesan]) =>
      daftarPesan.map((pesan) => `${field}: ${pesan}`)
    )
  }

  return [data.pesan || data.message || 'Terjadi kesalahan validasi']
}