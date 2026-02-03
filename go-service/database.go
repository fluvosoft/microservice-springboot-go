package main

import (
	"database/sql"
	"go-service/config"
	"go-service/models"
	"go-service/store"
	"go-service/utils"

	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

var (
	db    *sql.DB
	store *store.ProductStore
)

func initDatabase() {
	logger := utils.GetLogger()
	store = store.NewProductStore()

	connStr := config.AppConfig.DBConnectionString
	if connStr == "" {
		logger.Warn("DB_CONNECTION_STRING not set, using in-memory storage")
		return
	}

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}

	if err = db.Ping(); err != nil {
		logger.Fatal("Failed to ping database", zap.Error(err))
	}

	logger.Info("Successfully connected to Neon DB")

	createTableQuery := `
	CREATE TABLE IF NOT EXISTS products (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		price DECIMAL(10, 2) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`

	if _, err = db.Exec(createTableQuery); err != nil {
		logger.Fatal("Failed to create table", zap.Error(err))
	}

	loadProductsFromDB()
}

func loadProductsFromDB() {
	if db == nil {
		return
	}

	logger := utils.GetLogger()
	rows, err := db.Query("SELECT id, name, price FROM products ORDER BY id")
	if err != nil {
		logger.Error("Error loading products from DB", zap.Error(err))
		return
	}
	defer rows.Close()

	maxID := 0
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price); err != nil {
			logger.Error("Error scanning product", zap.Error(err))
			continue
		}
		store.CreateProduct(p)
		if p.ID > maxID {
			maxID = p.ID
		}
	}
	store.nextID = maxID + 1

	if maxID > 0 {
		store.SetNextID(maxID + 1)
	}
	logger.Info("Loaded products from database", zap.Int("count", len(store.GetAllProducts())))
}

func saveProductToDB(product models.Product) error {
	if db == nil {
		return nil
	}
	query := "INSERT INTO products (name, price) VALUES ($1, $2) RETURNING id"
	return db.QueryRow(query, product.Name, product.Price).Scan(&product.ID)
}

func updateProductInDB(product models.Product) error {
	if db == nil {
		return nil
	}
	query := "UPDATE products SET name = $1, price = $2 WHERE id = $3"
	_, err := db.Exec(query, product.Name, product.Price, product.ID)
	return err
}

func deleteProductFromDB(id int) error {
	if db == nil {
		return nil
	}
	query := "DELETE FROM products WHERE id = $1"
	_, err := db.Exec(query, id)
	return err
}

func closeDatabase() {
	if db != nil {
		db.Close()
		logger := utils.GetLogger()
		logger.Info("Database connection closed")
	}
}
