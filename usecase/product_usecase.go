package usecase

import (
	"go-pos-api/models"
	"go-pos-api/repository"
)

// CreateProduct menambahkan produk baru
func CreateProduct(name string, price float64, stock int, categoryID uint) (*models.Product, error) {
	product := &models.Product{
		Name:       name,
		Price:      price,
		Stock:      stock,
		CategoryID: categoryID,
	}
	err := repository.CreateProduct(product)
	return product, err
}

// GetProducts mengambil semua produk
func GetProducts() ([]models.Product, error) {
	return repository.GetProducts()
}
