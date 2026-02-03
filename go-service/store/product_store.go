package store

import (
	"go-service/models"
	"sync"
)

type ProductStore struct {
	mu       sync.RWMutex
	products []models.Product
	nextID   int
}

// NextID returns the next ID (for database integration)
func (ps *ProductStore) GetNextID() int {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	return ps.nextID
}

// SetNextID sets the next ID (for database integration)
func (ps *ProductStore) SetNextID(id int) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	ps.nextID = id
}

func NewProductStore() *ProductStore {
	store := &ProductStore{
		products: make([]models.Product, 0),
		nextID:   1,
	}
	return store
}

func (ps *ProductStore) GetAllProducts() []models.Product {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	result := make([]models.Product, len(ps.products))
	copy(result, ps.products)
	return result
}

func (ps *ProductStore) GetProductByID(id int) *models.Product {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	for i := range ps.products {
		if ps.products[i].ID == id {
			product := ps.products[i]
			return &product
		}
	}
	return nil
}

func (ps *ProductStore) CreateProduct(product models.Product) models.Product {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	product.ID = ps.nextID
	ps.nextID++
	ps.products = append(ps.products, product)
	return product
}

func (ps *ProductStore) UpdateProduct(id int, product models.Product) *models.Product {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	for i := range ps.products {
		if ps.products[i].ID == id {
			product.ID = id
			ps.products[i] = product
			return &ps.products[i]
		}
	}
	return nil
}

func (ps *ProductStore) DeleteProduct(id int) bool {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	for i := range ps.products {
		if ps.products[i].ID == id {
			ps.products = append(ps.products[:i], ps.products[i+1:]...)
			return true
		}
	}
	return false
}
