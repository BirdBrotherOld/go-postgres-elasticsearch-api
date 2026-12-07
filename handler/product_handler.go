package handler

import (
	"log"
	"net/http"
	"strconv"

	"belajar-go-pg-es/models"
	"belajar-go-pg-es/repository"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	pgRepo *repository.PostgresRepo
	esRepo *repository.ElasticRepo
}

func NewProductHandler(pg *repository.PostgresRepo, es *repository.ElasticRepo) *ProductHandler {
	return &ProductHandler{pgRepo: pg, esRepo: es}
}

func (h *ProductHandler) Create(c *gin.Context) {
	var p models.Product
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	if err := h.pgRepo.Create(ctx, &p); err != nil {
		log.Printf("create pg: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan produk"})
		return
	}

	if err := h.esRepo.Upsert(ctx, p); err != nil {
		log.Printf("WARN index es id=%d: %v (perlu reindex)", p.ID, err)
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Produk dibuat", "data": p})
}

func (h *ProductHandler) Search(c *gin.Context) {
	keyword := c.Query("q")
	if keyword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter ?q= wajib diisi"})
		return
	}

	minPrice, err1 := strconv.Atoi(c.DefaultQuery("min_price", "0"))
	maxPrice, err2 := strconv.Atoi(c.DefaultQuery("max_price", "0"))
	if err1 != nil || err2 != nil || minPrice < 0 || maxPrice < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "min_price/max_price harus angka >= 0"})
		return
	}
	if maxPrice > 0 && minPrice > maxPrice {
		c.JSON(http.StatusBadRequest, gin.H{"error": "min_price tidak boleh lebih besar dari max_price"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// BERUBAH: tambah page & limit, dan sekarang mengembalikan total
	products, total, err := h.esRepo.Search(c.Request.Context(), keyword, minPrice, maxPrice, page, limit)
	if err != nil {
		log.Printf("search es: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Pencarian gagal"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"keyword":     keyword,
		"min_price":   minPrice,
		"max_price":   maxPrice,
		"page":        page,
		"limit":       limit,
		"total":       total, // jumlah SEMUA hasil cocok, bukan len(products)
		"total_pages": (int(total) + limit - 1) / limit,
		"results":     products,
	})
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID harus angka"})
		return
	}

	var p models.Product
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	p.ID = id

	ctx := c.Request.Context()
	rows, err := h.pgRepo.Update(ctx, p)
	if err != nil {
		log.Printf("update pg id=%d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui produk"})
		return
	}
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
		return
	}

	if err := h.esRepo.Upsert(ctx, p); err != nil {
		log.Printf("WARN index es id=%d: %v (perlu reindex)", id, err)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Produk diperbarui", "data": p})
}

func (h *ProductHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID harus angka"})
		return
	}

	ctx := c.Request.Context()
	rows, err := h.pgRepo.Delete(ctx, id)
	if err != nil {
		log.Printf("delete pg id=%d: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus produk"})
		return
	}
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
		return
	}

	if err := h.esRepo.Delete(ctx, id); err != nil {
		log.Printf("WARN delete es id=%d: %v (perlu reindex)", id, err)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Produk dihapus"})
}

func (h *ProductHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	products, total, err := h.pgRepo.List(c.Request.Context(), limit, (page-1)*limit)
	if err != nil {
		log.Printf("list pg: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil produk"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"page":        page,
		"limit":       limit,
		"total":       total,
		"total_pages": (total + limit - 1) / limit,
		"results":     products,
	})
}

// POST /admin/reindex            -> upsert ulang semua produk dari PG
// POST /admin/reindex?purge=true -> kosongkan index dulu (membersihkan dokumen yatim)
func (h *ProductHandler) Reindex(c *gin.Context) {
	ctx := c.Request.Context()

	if c.Query("purge") == "true" {
		if err := h.esRepo.Purge(ctx); err != nil {
			log.Printf("reindex purge: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengosongkan index"})
			return
		}
	}

	const batch = 500
	indexed := 0
	for offset := 0; ; offset += batch {
		products, total, err := h.pgRepo.List(ctx, batch, offset)
		if err != nil {
			log.Printf("reindex list pg: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca produk", "indexed": indexed})
			return
		}
		if len(products) > 0 {
			if err := h.esRepo.BulkUpsert(ctx, products); err != nil {
				log.Printf("reindex bulk: %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal meng-index produk", "indexed": indexed})
				return
			}
			indexed += len(products)
		}
		if offset+batch >= total {
			break
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Reindex selesai", "indexed": indexed})
}

// GET /stats -> ringkasan katalog untuk dashboard
func (h *ProductHandler) Stats(c *gin.Context) {
	stats, err := h.pgRepo.Stats(c.Request.Context())
	if err != nil {
		log.Printf("stats pg: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil statistik"})
		return
	}
	c.JSON(http.StatusOK, stats)
}
