package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"go-shop/internal/auth"
	"go-shop/internal/cart"
	"go-shop/internal/category"
	"go-shop/internal/config"
	"go-shop/internal/product"
	"go-shop/internal/storage"
	"go-shop/internal/user"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := gorm.Open(postgres.Open(cfg.DSN), &gorm.Config{TranslateError: true})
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

	err = db.AutoMigrate(&category.Category{}, &product.Product{}, &product.ProductImage{}, &user.User{}, &cart.Cart{}, &cart.CartItem{})
	if err != nil {
		log.Fatalf("Migration error: %v\n", err)
	}

	files, err := storage.NewFileStorage(cfg.UploadDir)
	if err != nil {
		log.Fatalf("Failed to init file storage: %v\n", err)
	}

	productRepo := product.NewGormRepository(db)
	productHandler := product.NewProductHandler(productRepo, files)

	categoryRepo := category.NewGormRepository(db)
	categoryHandler := category.NewCategoryHandler(categoryRepo)

	userRepo := user.NewGormRepository(db)
	tokens := auth.NewTokenManager(cfg.JwtSecret, cfg.JwtExpiration)
	authMiddleware := auth.NewMiddleware(tokens, userRepo)
	adminOnly := authMiddleware.RequireRole(user.RoleAdmin)

	userService := user.NewService(userRepo, tokens)
	userHandler := user.NewHandler(userService)

	cartRepo := cart.NewGormRepository(db)
	cartService := cart.NewService(cartRepo, productRepo)
	cartHandler := cart.NewHandler(cartService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /products", productHandler.GetProducts)
	mux.HandleFunc("GET /products/{id}", productHandler.GetProductByID)
	mux.Handle("POST /products", authMiddleware.RequireAuth(adminOnly(http.HandlerFunc(productHandler.CreateProduct))))
	mux.Handle("PUT /products/{id}", authMiddleware.RequireAuth(adminOnly(http.HandlerFunc(productHandler.UpdateProduct))))
	mux.Handle("DELETE /products/{id}", authMiddleware.RequireAuth(adminOnly(http.HandlerFunc(productHandler.DeleteProduct))))

	mux.HandleFunc("GET /products/{id}/images", productHandler.GetImages)
	mux.Handle("POST /products/{id}/images", authMiddleware.RequireAuth(adminOnly(http.HandlerFunc(productHandler.CreateImage))))
	mux.Handle("POST /products/{id}/images/upload", authMiddleware.RequireAuth(adminOnly(http.HandlerFunc(productHandler.UploadImage))))
	mux.Handle("PUT /products/{id}/images/{imageID}", authMiddleware.RequireAuth(adminOnly(http.HandlerFunc(productHandler.UpdateImage))))
	mux.Handle("DELETE /products/{id}/images/{imageID}", authMiddleware.RequireAuth(adminOnly(http.HandlerFunc(productHandler.DeleteImage))))

	mux.HandleFunc("GET /categories", categoryHandler.GetCategories)
	mux.HandleFunc("GET /categories/{id}", categoryHandler.GetCategoryByID)
	mux.Handle("POST /categories", authMiddleware.RequireAuth(adminOnly(http.HandlerFunc(categoryHandler.CreateCategory))))
	mux.Handle("PUT /categories/{id}", authMiddleware.RequireAuth(adminOnly(http.HandlerFunc(categoryHandler.UpdateCategory))))
	mux.Handle("DELETE /categories/{id}", authMiddleware.RequireAuth(adminOnly(http.HandlerFunc(categoryHandler.DeleteCategory))))

	mux.HandleFunc("POST /auth/register", userHandler.Register)
	mux.HandleFunc("POST /auth/login", userHandler.Login)
	mux.Handle("GET /auth/me", authMiddleware.RequireAuth(http.HandlerFunc(userHandler.Me)))

	mux.Handle("GET /cart", authMiddleware.RequireAuth(http.HandlerFunc(cartHandler.GetCart)))
	mux.Handle("POST /cart", authMiddleware.RequireAuth(http.HandlerFunc(cartHandler.CreateCart)))
	mux.Handle("POST /cart/items", authMiddleware.RequireAuth(http.HandlerFunc(cartHandler.AddItem)))
	mux.Handle("PUT /cart/items/{id}", authMiddleware.RequireAuth(http.HandlerFunc(cartHandler.UpdateItem)))
	mux.Handle("DELETE /cart/items/{id}", authMiddleware.RequireAuth(http.HandlerFunc(cartHandler.RemoveItem)))
	mux.Handle("DELETE /cart", authMiddleware.RequireAuth(http.HandlerFunc(cartHandler.DeleteCart)))

	mux.Handle("GET "+storage.URLPrefix+"/", http.StripPrefix(storage.URLPrefix,
		http.FileServer(http.Dir(cfg.UploadDir))))

	serverCtx, cancelServerCtx := context.WithCancel(context.Background())
	defer cancelServerCtx()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		MaxHeaderBytes:    cfg.MaxHeaderBytes,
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
