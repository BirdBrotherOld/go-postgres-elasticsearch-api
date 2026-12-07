package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"belajar-go-pg-es/handler"
	"belajar-go-pg-es/repository"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

// adminAuth melindungi endpoint /admin dengan header X-Admin-Token
func adminAuth() gin.HandlerFunc {
	token := os.Getenv("ADMIN_TOKEN")
	return func(c *gin.Context) {
		if token == "" || c.GetHeader("X-Admin-Token") != token {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		c.Next()
	}
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("File .env tidak ditemukan, menggunakan environment sistem")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// PostgreSQL
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN belum diset")
	}
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal("Gagal membuat pool PostgreSQL: ", err)
	}
	defer db.Close()
	if err := db.Ping(ctx); err != nil {
		log.Fatal("Gagal ping PostgreSQL: ", err)
	}

	// Elasticsearch
	es, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{os.Getenv("ELASTIC_URL")},
	})
	if err != nil {
		log.Fatal("Gagal membuat client Elasticsearch: ", err)
	}
	if res, err := es.Info(); err != nil {
		log.Fatal("Gagal konek Elasticsearch: ", err)
	} else {
		res.Body.Close()
	}

	// Dependency
	pgRepo := repository.NewPostgresRepo(db)
	esRepo := repository.NewElasticRepo(es)

	if err := esRepo.EnsureIndex(ctx); err != nil {
		log.Fatal("Gagal menyiapkan index Elasticsearch: ", err)
	}

	productHandler := handler.NewProductHandler(pgRepo, esRepo)

	// Router
	r := gin.Default()
	_ = r.SetTrustedProxies(nil)

	origin := os.Getenv("CORS_ORIGIN")
	if origin == "" {
		origin = "http://localhost:5173"
	}
	r.Use(cors.New(cors.Config{ // satu kali, SEBELUM route
		AllowOrigins: []string{origin},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization", "X-Admin-Token"},
		MaxAge:       12 * time.Hour,
	}))

	r.POST("/products", productHandler.Create)
	r.GET("/products", productHandler.List)
	r.GET("/search", productHandler.Search)
	r.GET("/stats", productHandler.Stats)
	r.PUT("/products/:id", productHandler.Update)
	r.DELETE("/products/:id", productHandler.Delete)

	admin := r.Group("/admin", adminAuth())
	admin.POST("/reindex", productHandler.Reindex)

	// Port
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
	if !strings.HasPrefix(port, ":") {
		port = ":" + port
	}

	// Server + graceful shutdown
	srv := &http.Server{Addr: port, Handler: r}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server error: ", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Mematikan server...")

	shutdownCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Println("Shutdown paksa: ", err)
	}
}
