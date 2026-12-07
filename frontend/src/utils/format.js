const formatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
})

const compactFormatter = new Intl.NumberFormat('id-ID', {
  notation: 'compact',
  maximumFractionDigits: 1,
})

const numberFormatter = new Intl.NumberFormat('id-ID')

export const rupiah = (n) => formatter.format(Number(n) || 0)

// 1500000 -> "1,5 jt" (dipakai untuk label sumbu grafik)
export const compact = (n) => compactFormatter.format(Number(n) || 0)

export const number = (n) => numberFormatter.format(Number(n) || 0)

// Warna avatar berbeda per produk (0-359)
export const hueFor = (p) => ((p.id ?? (p.name || '').length) * 47) % 360
