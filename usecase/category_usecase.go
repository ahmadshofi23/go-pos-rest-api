package usecase

import (
	"go-pos-api/models"
	"go-pos-api/repository"
)

// CreateCategory membuat kategori baru
func CreateCategory(name string) (*models.Category, error) {
	category := &models.Category{Name: name}
	err := repository.CreateCategory(category)
	return category, err
}

// GetCategories mengambil semua kategori
func GetCategories() ([]models.Category, error) {
	return repository.GetCategories()
}
