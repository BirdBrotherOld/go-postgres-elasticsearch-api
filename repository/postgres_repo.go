package repository

import (
	"belajar-go-pg-es/models"
	"context"
	"math"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepo struct {
	db *pgxpool.Pool
}

func NewPostgresRepo(db *pgxpool.Pool) *PostgresRepo {
	return &PostgresRepo{db: db}
}

func (r *PostgresRepo) Create(ctx context.Context, p *models.Product) error {
	query := `INSERT INTO products (name, description, price) VALUES ($1, $2, $3) RETURNING id`
	return r.db.QueryRow(ctx, query, p.Name, p.Description, p.Price).Scan(&p.ID)
}

func (r *PostgresRepo) Update(ctx context.Context, p models.Product) (int64, error) {
	query := `UPDATE products SET name=$1, description=$2, price=$3 WHERE id=$4`
	cmdTag, err := r.db.Exec(ctx, query, p.Name, p.Description, p.Price, p.ID)
	if err != nil {
		return 0, err
	}
	return cmdTag.RowsAffected(), nil
}

func (r *PostgresRepo) Delete(ctx context.Context, id int) (int64, error) {
	cmdTag, err := r.db.Exec(ctx, `DELETE FROM products WHERE id=$1`, id)
	if err != nil {
		return 0, err
	}
	return cmdTag.RowsAffected(), nil
}

func (r *PostgresRepo) List(ctx context.Context, limit, offset int) ([]models.Product, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM products`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx,
		`SELECT id, name, description, price FROM products ORDER BY id DESC LIMIT $1 OFFSET $2`,
		limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	products := []models.Product{} // slice kosong, bukan nil, supaya JSON-nya [] dan bukan null
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price); err != nil {
			return nil, 0, err
		}
		products = append(products, p)
	}
	return products, total, rows.Err()
}

// Stats menghitung ringkasan katalog langsung di PostgreSQL:
// jumlah, harga rata-rata/min/max, nama termurah dan termahal,
// serta sebaran harga dalam 5 rentang sama lebar.
func (r *PostgresRepo) Stats(ctx context.Context) (*models.Stats, error) {
	s := &models.Stats{PriceBuckets: []models.PriceBucket{}}

	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*),
		       COALESCE(AVG(price), 0)::float8,
		       COALESCE(MIN(price), 0),
		       COALESCE(MAX(price), 0),
		       COALESCE((SELECT name FROM products ORDER BY price ASC, id LIMIT 1), ''),
		       COALESCE((SELECT name FROM products ORDER BY price DESC, id LIMIT 1), '')
		FROM products`).
		Scan(&s.Total, &s.AvgPrice, &s.MinPrice, &s.MaxPrice, &s.CheapestName, &s.PriciestName)
	if err != nil {
		return nil, err
	}
	if s.Total == 0 {
		return s, nil
	}

	const n = 5
	lo := float64(s.MinPrice)
	hi := float64(s.MaxPrice + 1) // width_bucket: batas atas bersifat eksklusif

	rows, err := r.db.Query(ctx, `
		SELECT width_bucket(price::float8, $1::float8, $2::float8, $3::int) AS b, COUNT(*)
		FROM products
		GROUP BY b`, lo, hi, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make([]int, n)
	for rows.Next() {
		var b, c int
		if err := rows.Scan(&b, &c); err != nil {
			return nil, err
		}
		if b >= 1 && b <= n {
			counts[b-1] = c
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Harga bertipe integer: rentang ke-i adalah [lo + i*w, lo + (i+1)*w)
	w := (hi - lo) / n
	for i := 0; i < n; i++ {
		bMin := s.MinPrice + int(math.Ceil(float64(i)*w))
		bMax := s.MinPrice + int(math.Ceil(float64(i+1)*w)) - 1
		if i == n-1 {
			bMax = s.MaxPrice
		}
		if bMax < bMin { // rentang kosong (mis. semua produk berharga sama)
			continue
		}
		s.PriceBuckets = append(s.PriceBuckets, models.PriceBucket{Min: bMin, Max: bMax, Count: counts[i]})
	}
	return s, nil
}
