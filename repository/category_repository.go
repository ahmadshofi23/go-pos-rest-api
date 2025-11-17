package repository

import (
	"go-pos-api/database"
	"go-pos-api/models"
)

// CreateCategory menambahkan kategori baru
func CreateCategory(category *models.Category) error {
	return database.DB.Create(category).Error
}

// GetCategories mengambil semua kategori
func GetCategories() ([]models.Category, error) {
	var categories []models.Category
	err := database.DB.Find(&categories).Error
	return categories, err
}
