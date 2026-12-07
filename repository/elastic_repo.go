package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"belajar-go-pg-es/models"

	"github.com/elastic/go-elasticsearch/v8"
)

type ElasticRepo struct {
	es *elasticsearch.Client
}

func NewElasticRepo(es *elasticsearch.Client) *ElasticRepo {
	return &ElasticRepo{es: es}
}

// Upsert dipakai untuk Create maupun Update di Elasticsearch
func (r *ElasticRepo) Upsert(ctx context.Context, p models.Product) error {
	dataJSON, err := json.Marshal(p)
	if err != nil {
		return err
	}
	res, err := r.es.Index(
		"products",
		bytes.NewReader(dataJSON),
		r.es.Index.WithDocumentID(strconv.Itoa(p.ID)),
		r.es.Index.WithRefresh("true"),
		r.es.Index.WithContext(ctx),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.IsError() {
		return fmt.Errorf("ElasticSearch: %s", res.String())
	}
	return nil
}

func (r *ElasticRepo) Delete(ctx context.Context, id int) error {
	res, err := r.es.Delete(
		"products",
		strconv.Itoa(id),
		r.es.Delete.WithContext(ctx),
		r.es.Delete.WithRefresh("true"),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	// 404 = dokumen sudah tidak ada di ES, anggap sukses
	if res.StatusCode == http.StatusNotFound {
		return nil
	}
	if res.IsError() {
		return fmt.Errorf("elasticsearch delete: %s", res.String())
	}
	return nil
}

func (r *ElasticRepo) Search(ctx context.Context, keyword string, minPrice, maxPrice, page, limit int) ([]interface{}, int64, error) {
	// Kondisi wajib (kata kunci)
	mustQueries := []map[string]interface{}{
		{
			"multi_match": map[string]interface{}{
				"query":     keyword,
				"fields":    []string{"name", "description"},
				"fuzziness": "AUTO",
			},
		},
	}

	// Filter rentang harga (slice kosong, bukan nil)
	filterQueries := []map[string]interface{}{}
	priceRange := map[string]interface{}{}
	if minPrice > 0 {
		priceRange["gte"] = minPrice
	}
	if maxPrice > 0 {
		priceRange["lte"] = maxPrice
	}
	if len(priceRange) > 0 {
		filterQueries = append(filterQueries, map[string]interface{}{
			"range": map[string]interface{}{
				"price": priceRange,
			},
		})
	}

	esQuery := map[string]interface{}{
		"from":             (page - 1) * limit,
		"size":             limit,
		"track_total_hits": true, // tanpa ini total mentok di 10.000
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must":   mustQueries,
				"filter": filterQueries,
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(esQuery); err != nil {
		return nil, 0, err
	}

	res, err := r.es.Search(
		r.es.Search.WithContext(ctx),
		r.es.Search.WithIndex("products"),
		r.es.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()
	if res.IsError() {
		return nil, 0, fmt.Errorf("elasticsearch search: %s", res.String())
	}

	var rawResult map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&rawResult); err != nil {
		return nil, 0, err
	}

	products := []interface{}{} // kosong -> JSON "[]", bukan null
	var total int64

	if hitsObj, ok := rawResult["hits"].(map[string]interface{}); ok {
		if totalObj, ok := hitsObj["total"].(map[string]interface{}); ok {
			if v, ok := totalObj["value"].(float64); ok {
				total = int64(v)
			}
		}
		if hitsList, ok := hitsObj["hits"].([]interface{}); ok {
			for _, hit := range hitsList {
				if hitMap, ok := hit.(map[string]interface{}); ok {
					products = append(products, hitMap["_source"])
				}
			}
		}
	}
	return products, total, nil
}

// BulkUpsert memasukkan banyak produk sekaligus (1 request per batch)
func (r *ElasticRepo) BulkUpsert(ctx context.Context, products []models.Product) error {
	var buf bytes.Buffer
	for _, p := range products {
		meta := fmt.Sprintf(`{"index":{"_index":"products","_id":"%d"}}`+"\n", p.ID)
		buf.WriteString(meta)
		data, err := json.Marshal(p)
		if err != nil {
			return err
		}
		buf.Write(data)
		buf.WriteByte('\n')
	}

	res, err := r.es.Bulk(
		&buf,
		r.es.Bulk.WithContext(ctx),
		r.es.Bulk.WithRefresh("true"),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.IsError() {
		return fmt.Errorf("elasticsearch bulk: %s", res.String())
	}

	// Bulk bisa HTTP 200 tapi sebagian item gagal, jadi cek flag "errors"
	var out struct {
		Errors bool `json:"errors"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return err
	}
	if out.Errors {
		return fmt.Errorf("elasticsearch bulk: sebagian dokumen gagal di-index")
	}
	return nil
}

// Purge menghapus semua dokumen di index (dipakai reindex penuh)
func (r *ElasticRepo) Purge(ctx context.Context) error {
	res, err := r.es.DeleteByQuery(
		[]string{"products"},
		strings.NewReader(`{"query":{"match_all":{}}}`),
		r.es.DeleteByQuery.WithContext(ctx),
		r.es.DeleteByQuery.WithRefresh(true),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.IsError() {
		b, _ := io.ReadAll(res.Body)
		return fmt.Errorf("elasticsearch purge: %s", string(b))
	}
	return nil
}

// EnsureIndex membuat index "products" dengan mapping eksplisit kalau belum ada.
func (r *ElasticRepo) EnsureIndex(ctx context.Context) error {
	res, err := r.es.Indices.Exists(
		[]string{"products"},
		r.es.Indices.Exists.WithContext(ctx),
	)
	if err != nil {
		return err
	}
	res.Body.Close()

	if res.StatusCode == http.StatusOK {
		return nil // sudah ada
	}
	if res.StatusCode != http.StatusNotFound {
		return fmt.Errorf("elasticsearch: cek index gagal, status %d", res.StatusCode)
	}

	mapping := `{
	  "settings": { "number_of_shards": 1, "number_of_replicas": 0 },
	  "mappings": {
	    "properties": {
	      "id":          { "type": "integer" },
	      "name":        { "type": "text", "fields": { "keyword": { "type": "keyword" } } },
	      "description": { "type": "text" },
	      "price":       { "type": "long" }
	    }
	  }
	}`

	res, err = r.es.Indices.Create(
		"products",
		r.es.Indices.Create.WithContext(ctx),
		r.es.Indices.Create.WithBody(strings.NewReader(mapping)),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.IsError() {
		b, _ := io.ReadAll(res.Body)
		return fmt.Errorf("elasticsearch: buat index gagal: %s", string(b))
	}
	return nil
}
