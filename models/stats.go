package models

// PriceBucket adalah satu batang pada grafik sebaran harga.
type PriceBucket struct {
	Min   int `json:"min"`
	Max   int `json:"max"`
	Count int `json:"count"`
}

// Stats adalah ringkasan katalog untuk dashboard.
type Stats struct {
	Total        int           `json:"total"`
	AvgPrice     float64       `json:"avg_price"`
	MinPrice     int           `json:"min_price"`
	MaxPrice     int           `json:"max_price"`
	CheapestName string        `json:"cheapest_name"`
	PriciestName string        `json:"priciest_name"`
	PriceBuckets []PriceBucket `json:"price_buckets"`
}
