package repository

import (
	"go-pos-api/database"
	"go-pos-api/models"
)

// CreateTransaction menambahkan transaksi baru beserta items
func CreateTransaction(transaction *models.Transaction) error {
	return database.DB.Create(transaction).Error
}

// GetTransactions mengambil semua transaksi beserta items
func GetTransactions() ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := database.DB.Preload("Items").Find(&transactions).Error
	return transactions, err
}
