package routes

import (
	"evermos-backend/internal/handler"
	"evermos-backend/internal/middleware"

	"github.com/gorilla/mux"
)

func SetupRoutes(
	r *mux.Router,
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	tokoHandler *handler.TokoHandler,
	alamatHandler *handler.AlamatHandler,
	categoryHandler *handler.CategoryHandler,
	productHandler *handler.ProductHandler,
	trxHandler *handler.TrxHandler,
	provinceHandler *handler.ProvinceHandler,
	jwtSecret string,
) {
	// Auth middleware
	authMiddleware := middleware.AuthMiddleware(jwtSecret)
	adminMiddleware := middleware.AdminOnly()

	// Auth routes (no authentication required)
	r.HandleFunc("/auth/register", authHandler.Register).Methods("POST")
	r.HandleFunc("/auth/login", authHandler.Login).Methods("POST")

	// User routes (authentication required)
	userRouter := r.PathPrefix("/user").Subrouter()
	userRouter.Use(authMiddleware)
	userRouter.HandleFunc("", userHandler.GetMyProfile).Methods("GET")
	userRouter.HandleFunc("", userHandler.UpdateProfile).Methods("PUT")

	// Alamat routes (authentication required)
	userRouter.HandleFunc("/alamat", alamatHandler.GetMyAlamats).Methods("GET")
	userRouter.HandleFunc("/alamat", alamatHandler.CreateAlamat).Methods("POST")
	userRouter.HandleFunc("/alamat/{id}", alamatHandler.GetAlamatByID).Methods("GET")
	userRouter.HandleFunc("/alamat/{id}", alamatHandler.UpdateAlamat).Methods("PUT")
	userRouter.HandleFunc("/alamat/{id}", alamatHandler.DeleteAlamat).Methods("DELETE")

	// Toko routes
	tokoRouter := r.PathPrefix("/toko").Subrouter()
	tokoRouter.HandleFunc("", tokoHandler.GetAllToko).Methods("GET")
	tokoRouter.HandleFunc("/{id_toko}", tokoHandler.GetTokoByID).Methods("GET")
	
	// Toko routes with authentication
	tokoAuthRouter := r.PathPrefix("/toko").Subrouter()
	tokoAuthRouter.Use(authMiddleware)
	tokoAuthRouter.HandleFunc("/my", tokoHandler.GetMyToko).Methods("GET")
	tokoAuthRouter.HandleFunc("/{id_toko}", tokoHandler.UpdateToko).Methods("PUT")

	// Category routes
	categoryRouter := r.PathPrefix("/category").Subrouter()
	categoryRouter.HandleFunc("", categoryHandler.GetAllCategories).Methods("GET")
	categoryRouter.HandleFunc("/{id}", categoryHandler.GetCategoryByID).Methods("GET")

	// Category routes with admin authentication
	categoryAdminRouter := r.PathPrefix("/category").Subrouter()
	categoryAdminRouter.Use(authMiddleware, adminMiddleware)
	categoryAdminRouter.HandleFunc("", categoryHandler.CreateCategory).Methods("POST")
	categoryAdminRouter.HandleFunc("/{id}", categoryHandler.UpdateCategory).Methods("PUT")
	categoryAdminRouter.HandleFunc("/{id}", categoryHandler.DeleteCategory).Methods("DELETE")

	// Product routes
	productRouter := r.PathPrefix("/product").Subrouter()
	productRouter.HandleFunc("", productHandler.GetAllProducts).Methods("GET")
	productRouter.HandleFunc("/{id}", productHandler.GetProductByID).Methods("GET")

	// Product routes with authentication
	productAuthRouter := r.PathPrefix("/product").Subrouter()
	productAuthRouter.Use(authMiddleware)
	productAuthRouter.HandleFunc("", productHandler.CreateProduct).Methods("POST")
	productAuthRouter.HandleFunc("/{id}", productHandler.UpdateProduct).Methods("PUT")
	productAuthRouter.HandleFunc("/{id}", productHandler.DeleteProduct).Methods("DELETE")

	// Transaction routes (authentication required)
	trxRouter := r.PathPrefix("/trx").Subrouter()
	trxRouter.Use(authMiddleware)
	trxRouter.HandleFunc("", trxHandler.GetMyTransactions).Methods("GET")
	trxRouter.HandleFunc("", trxHandler.CreateTransaction).Methods("POST")
	trxRouter.HandleFunc("/{id}", trxHandler.GetTransactionByID).Methods("GET")

	// Province & City routes (public)
	provcityRouter := r.PathPrefix("/provcity").Subrouter()
	provcityRouter.HandleFunc("/listprovincies", provinceHandler.GetAllProvinces).Methods("GET")
	provcityRouter.HandleFunc("/listcities/{prov_id}", provinceHandler.GetCitiesByProvinceID).Methods("GET")
	provcityRouter.HandleFunc("/detailprovince/{prov_id}", provinceHandler.GetProvinceByID).Methods("GET")
	provcityRouter.HandleFunc("/detailcity/{city_id}", provinceHandler.GetCityByID).Methods("GET")
}
