package main

import (
	"context"
	"errors"
	"fmt"
	"go-shop/internal/product"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := "postgres://shop:shop@localhost:5432/shop?sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v\n", err)
	}
	fmt.Println("Connected to PostgreSQL")

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get sql.DB: %v\n", err)
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			log.Printf("Error closing database: %v\n", err)
		} else {
			fmt.Println("Database connection closed")
		}
	}()

	err = db.AutoMigrate(&product.Product{})
	if err != nil {
		log.Fatalf("Migration error: %v\n", err)
	}

	productRepo := product.NewGormRepository(db)
	productHandler := product.NewProductHandler(productRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /products", productHandler.GetProducts)
	mux.HandleFunc("GET /products/{id}", productHandler.GetProductByID)
	mux.HandleFunc("POST /products", productHandler.CreateProduct)
	mux.HandleFunc("PUT /products/{id}", productHandler.UpdateProduct)
	mux.HandleFunc("DELETE /products/{id}", productHandler.DeleteProduct)

	serverCtx, cancelServerCtx := context.WithCancel(context.Background())
	defer cancelServerCtx()

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
		BaseContext: func(_ net.Listener) context.Context {
			return serverCtx
		},
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		fmt.Printf("Server started on %s...\n", ":8080")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server listen error: %v\n", err)
		}
	}()

	<-ctx.Done()
	fmt.Println("\nShutting down server gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v\n", err)
		cancelServerCtx()
	}

	fmt.Println("Server exited properly")
}
