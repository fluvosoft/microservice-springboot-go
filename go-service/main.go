package main

import (
	"go-service/config"
	"go-service/handlers"
	"go-service/utils"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	config.LoadConfig()

	// Initialize logger
	utils.InitLogger(config.AppConfig.LogLevel)
	logger := utils.GetLogger()
	defer logger.Sync()

	// Initialize database connection (Neon DB)
	initDatabase()
	defer closeDatabase()

	// Set store in handlers
	handlers.SetStore(store)

	// Setup router
	r := mux.NewRouter()

	// CORS middleware
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})
	handler := c.Handler(r)

	// Routes
	setupRoutes(r)

	// Server configuration
	server := &http.Server{
		Addr:    ":" + config.AppConfig.ServerPort,
		Handler: handler,
	}

	// Graceful shutdown
	go func() {
		logger.Info("Go microservice starting",
			zap.String("port", config.AppConfig.ServerPort),
			zap.String("log_level", config.AppConfig.LogLevel))
		logger.Info("Available endpoints:")
		logger.Info("  GET    /health")
		logger.Info("  GET    /api/products")
		logger.Info("  GET    /api/products/{id}")
		logger.Info("  POST   /api/products")
		logger.Info("  PUT    /api/products/{id}")
		logger.Info("  DELETE /api/products/{id}")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")
	closeDatabase()
	logger.Info("Server stopped")
}

func setupRoutes(r *mux.Router) {
	// Health check endpoint
	r.HandleFunc("/health", handlers.HealthHandler).Methods("GET")

	// Product endpoints
	r.HandleFunc("/api/products", handlers.GetAllProductsHandler).Methods("GET")
	r.HandleFunc("/api/products/{id}", handlers.GetProductByIDHandler).Methods("GET")
	r.HandleFunc("/api/products", handlers.CreateProductHandler).Methods("POST")
	r.HandleFunc("/api/products/{id}", handlers.UpdateProductHandler).Methods("PUT")
	r.HandleFunc("/api/products/{id}", handlers.DeleteProductHandler).Methods("DELETE")
}
