package main

import (
	"fmt"
	"go-shop/internal/product"
	"log"
	"net/http"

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

	err = db.AutoMigrate(&product.Product{})
	if err != nil {
		log.Fatalf("Migration error: %v\n", err)
	}

	productRepo := product.NewGormRepository(db)
	productHandler := product.NewProductHandler(productRepo)

	http.HandleFunc("GET /products", productHandler.GetProducts)
	http.HandleFunc("GET /products/{id}", productHandler.GetProductByID)
	http.HandleFunc("POST /products", productHandler.CreateProduct)
	http.HandleFunc("PUT /products/{id}", productHandler.UpdateProduct)
	http.HandleFunc("DELETE /products/{id}", productHandler.DeleteProduct)

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}
