package main

import (
	"clothing-store/internal/handler"
	"clothing-store/internal/repository"
	"clothing-store/internal/service"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	//load .env
	if err := godotenv.Load(); err != nil {
		log.Println("khong co file .env, su dung he thong env")
	}

	//ket noi database
	db := connectDB()
	defer db.Close()

	//dam bao thu muc upload ton tai
	if err := os.MkdirAll("./uploads", 0755); err != nil {
		log.Fatalf("tao thu muc uploads: %v", err)
	}

	// dependency injection
	productRepo := repository.NewPostgresProductRepository(db)
    productSvc  := service.NewProductService(productRepo)
    productHdl  := handler.NewProductHandler(productSvc)
    uploadHdl   := handler.NewUploadHandler(productSvc, "./uploads")

	// router
	mux := http.NewServeMux()

	// api routes
	mux.HandleFunc("/api/products", productHdl.HandleProducts)
    mux.HandleFunc("/api/products/", func(w http.ResponseWriter, r *http.Request) {
        // phan biet /api/products/{id} va /api/products/{id}/image
        if strings.HasSuffix(r.URL.Path, "/image") {
            uploadHdl.HandleUpload(w, r)
        } else {
            productHdl.HandleProductByID(w, r)
        }
    })

	// serve anh tu thu muc /uploads
	mux.Handle("/uploads/",
        http.StripPrefix("/uploads/",
            http.FileServer(http.Dir("./uploads")),
        ),
    )

	// serve static files tu thu muc static/
	mux.Handle("/", http.FileServer(http.Dir("./static")))

    port := ":" + getEnv("SERVER_PORT", "8080")
    fmt.Printf("Server chay tai http://localhost%s\n", port)
    log.Fatal(http.ListenAndServe(port, mux))
}

func connectDB() *sql.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        getEnv("DB_HOST", "localhost"),
        getEnv("DB_PORT", "5432"),
        getEnv("DB_USER", "postgres"),
        getEnv("DB_PASSWORD", ""),
        getEnv("DB_NAME", "clothing_store"),
	)
	db, err := sql.Open("postgres", dsn)
    if err != nil {
        log.Fatalf("open db: %v", err)
    }
    if err := db.Ping(); err != nil {
        log.Fatalf("ping db: %v", err)
    }
    fmt.Println("Ket noi PostgreSQL thanh cong!")
    return db
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}