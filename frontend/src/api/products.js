const BASE = '/api'

async function request(path, options = {}) {
  const res = await fetch(BASE + path, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`)
  return data
}

// `signal` (AbortSignal) opsional: dipakai untuk membatalkan request lama
// saat user mengetik cepat, supaya hasil lama tidak menimpa hasil baru.
export function searchProducts({ q, minPrice, maxPrice, page = 1, limit = 12, signal }) {
  const params = new URLSearchParams({ q, page, limit })
  if (minPrice) params.set('min_price', minPrice)
  if (maxPrice) params.set('max_price', maxPrice)
  return request(`/search?${params}`, { signal })
}

export const listProducts = ({ page = 1, limit = 12, signal } = {}) =>
  request(`/products?page=${page}&limit=${limit}`, { signal })

// Ringkasan untuk dashboard (dihitung PostgreSQL di backend)
export const getStats = () => request('/stats')

export const createProduct = (p) =>
  request('/products', { method: 'POST', body: JSON.stringify(p) })

export const updateProduct = (id, p) =>
  request(`/products/${id}`, { method: 'PUT', body: JSON.stringify(p) })

export const deleteProduct = (id) =>
  request(`/products/${id}`, { method: 'DELETE' })
