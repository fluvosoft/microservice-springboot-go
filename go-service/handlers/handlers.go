package handlers

import (
	"encoding/json"
	"go-service/models"
	"go-service/store"
	"go-service/utils"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

var (
	logger = utils.GetLogger()
	store  *store.ProductStore
)

func SetStore(s *store.ProductStore) {
	store = s
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	utils.SuccessResponse(w, map[string]string{"status": "Go Service is running"}, "Service is healthy", http.StatusOK)
}

func GetAllProductsHandler(w http.ResponseWriter, r *http.Request) {
	logger.Info("Fetching all products")
	products := store.GetAllProducts()
	utils.SuccessResponse(w, products, "Products retrieved successfully", http.StatusOK)
}

func GetProductByIDHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		logger.Warn("Invalid product ID", zap.String("id", vars["id"]))
		utils.ErrorResponse(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	logger.Info("Fetching product", zap.Int("id", id))
	product := store.GetProductByID(id)
	if product == nil {
		logger.Warn("Product not found", zap.Int("id", id))
		utils.ErrorResponse(w, "Product not found", http.StatusNotFound)
		return
	}

	utils.SuccessResponse(w, product, "Product retrieved successfully", http.StatusOK)
}

func CreateProductHandler(w http.ResponseWriter, r *http.Request) {
	var product models.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		logger.Warn("Invalid request body", zap.Error(err))
		utils.ErrorResponse(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	logger.Info("Creating product", zap.String("name", product.Name))
	createdProduct := store.CreateProduct(product)

	utils.SuccessResponse(w, createdProduct, "Product created successfully", http.StatusCreated)
}

func UpdateProductHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		logger.Warn("Invalid product ID", zap.String("id", vars["id"]))
		utils.ErrorResponse(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	var product models.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		logger.Warn("Invalid request body", zap.Error(err))
		utils.ErrorResponse(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	logger.Info("Updating product", zap.Int("id", id))
	updatedProduct := store.UpdateProduct(id, product)
	if updatedProduct == nil {
		logger.Warn("Product not found", zap.Int("id", id))
		utils.ErrorResponse(w, "Product not found", http.StatusNotFound)
		return
	}

	utils.SuccessResponse(w, updatedProduct, "Product updated successfully", http.StatusOK)
}

func DeleteProductHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		logger.Warn("Invalid product ID", zap.String("id", vars["id"]))
		utils.ErrorResponse(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	logger.Info("Deleting product", zap.Int("id", id))
	if !store.DeleteProduct(id) {
		logger.Warn("Product not found", zap.Int("id", id))
		utils.ErrorResponse(w, "Product not found", http.StatusNotFound)
		return
	}

	utils.SuccessResponse(w, nil, "Product deleted successfully", http.StatusNoContent)
}
