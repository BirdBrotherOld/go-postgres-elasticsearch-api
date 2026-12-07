# Product Catalog API (Go + PostgreSQL + Elasticsearch)

REST API katalog produk. PostgreSQL menjadi sumber data utama, Elasticsearch
dipakai untuk pencarian (fuzzy search, filter harga, pagination).

## Teknologi
- Go, Gin
- PostgreSQL (pgx)
- Elasticsearch 8

## Menjalankan
1. Jalankan PostgreSQL dan Elasticsearch (mis. `docker compose up -d`).
2. Salin konfigurasi lalu isi nilainya:
   ```
   cp .env.example .env
   ```
3. Jalankan server:
   ```
   go run .
   ```
   Index Elasticsearch dibuat otomatis saat startup.

## Konfigurasi (`.env`)
| Variabel | Keterangan |
|---|---|
| `DB_DSN` | Connection string PostgreSQL |
| `ELASTIC_URL` | Alamat Elasticsearch |
| `SERVER_PORT` | Port server (default 8080) |
| `CORS_ORIGIN` | Origin frontend yang diizinkan |
| `ADMIN_TOKEN` | Token untuk endpoint `/admin` |

## Endpoint
| Method | Path | Keterangan |
|---|---|---|
| POST | `/products` | Buat produk |
| GET | `/products?page=1&limit=10` | Daftar produk (dari PostgreSQL) |
| PUT | `/products/:id` | Ubah produk |
| DELETE | `/products/:id` | Hapus produk |
| GET | `/search?q=...&min_price=&max_price=&page=&limit=` | Cari produk (Elasticsearch) |
| POST | `/admin/reindex[?purge=true]` | Sinkronkan ulang PostgreSQL ke Elasticsearch (butuh header `X-Admin-Token`) |

### Contoh body produk
```json
{ "name": "Laptop Asus", "description": "Laptop gaming", "price": 8000000 }
```

## Catatan desain
- Tulis ke PostgreSQL dulu, baru Elasticsearch. Jika Elasticsearch gagal,
  request tetap sukses dan kegagalan dicatat di log (`WARN ... perlu reindex`).
- Gunakan `/admin/reindex` untuk memulihkan sinkronisasi. Dengan `?purge=true`,
  index dikosongkan dulu sehingga dokumen yatim ikut bersih.