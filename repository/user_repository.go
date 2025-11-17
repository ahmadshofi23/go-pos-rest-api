package repository

import (
	"go-pos-api/database"
	"go-pos-api/models"
)

// CreateUser menambahkan user baru
func CreateUser(user *models.User) error {
	return database.DB.Create(user).Error
}

// GetUserByUsername mengambil user berdasarkan username
func GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	err := database.DB.Where("username = ?", username).First(&user).Error
	return &user, err
}
