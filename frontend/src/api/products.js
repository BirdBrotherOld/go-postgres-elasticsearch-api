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

export function searchProducts({ q, minPrice, maxPrice }) {
  const params = new URLSearchParams({ q })
  if (minPrice) params.set('min_price', minPrice)
  if (maxPrice) params.set('max_price', maxPrice)
  return request(`/search?${params}`)
}

export const createProduct = (p) =>
  request('/products', { method: 'POST', body: JSON.stringify(p) })

export const updateProduct = (id, p) =>
  request(`/products/${id}`, { method: 'PUT', body: JSON.stringify(p) })

export const deleteProduct = (id) =>
  request(`/products/${id}`, { method: 'DELETE' })

export const listProducts = ({ page = 1, limit = 10 } = {}) =>
  request(`/products?page=${page}&limit=${limit}`)