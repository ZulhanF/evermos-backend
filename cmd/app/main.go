package main

import (
	"evermos-backend/config"
	"evermos-backend/internal/handler"
	"evermos-backend/internal/models"
	"evermos-backend/internal/repository"
	"evermos-backend/internal/routes"
	"evermos-backend/internal/service"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	db := config.InitDB(cfg)

	// Auto migrate database tables
	if err := db.AutoMigrate(
		&models.User{},
		&models.Toko{},
		&models.Category{},
		&models.Product{},
		&models.FotoProduct{},
		&models.Alamat{},
		&models.Trx{},
		&models.DetailTrx{},
		&models.LogProduct{},
	); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database migration completed successfully!")

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	tokoRepo := repository.NewTokoRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	alamatRepo := repository.NewAlamatRepository(db)
	productRepo := repository.NewProductRepository(db)
	trxRepo := repository.NewTrxRepository(db)

	// Initialize services
	authService := service.NewAuthService(userRepo, tokoRepo, cfg.JWTSecret)
	userService := service.NewUserService(userRepo)
	tokoService := service.NewTokoService(tokoRepo)
	alamatService := service.NewAlamatService(alamatRepo)
	categoryService := service.NewCategoryService(categoryRepo)
	productService := service.NewProductService(productRepo, tokoRepo)
	trxService := service.NewTrxService(trxRepo, productRepo, alamatRepo)
	provinceService := service.NewProvinceService()

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	tokoHandler := handler.NewTokoHandler(tokoService, cfg.UploadPath)
	alamatHandler := handler.NewAlamatHandler(alamatService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	productHandler := handler.NewProductHandler(productService, tokoService, cfg.UploadPath)
	trxHandler := handler.NewTrxHandler(trxService)
	provinceHandler := handler.NewProvinceHandler(provinceService)

	// Setup router
	r := mux.NewRouter()

	// Setup routes
	routes.SetupRoutes(
		r,
		authHandler,
		userHandler,
		tokoHandler,
		alamatHandler,
		categoryHandler,
		productHandler,
		trxHandler,
		provinceHandler,
		cfg.JWTSecret,
	)

	// Serve static files (uploaded files)
	r.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir(cfg.UploadPath))))

	// Start server
	serverAddr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Server is running on http://localhost%s 🚀", serverAddr)
	log.Fatal(http.ListenAndServe(serverAddr, r))
}
