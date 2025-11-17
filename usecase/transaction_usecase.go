package usecase

import (
	"errors"
	"fmt"
	"go-pos-api/models"
	"go-pos-api/repository"
)

func CreateTransaction(userID uint, items []models.TransactionItem) (*models.Transaction, error) {
	if len(items) == 0 {
		return nil, errors.New("transaction must have at least one item")
	}

	var total float64
	for i := range items {
		product, err := repository.GetProductByID(items[i].ProductID)
		if err != nil {
			return nil, err
		}
		if product.Stock < items[i].Quantity {
			return nil, fmt.Errorf("not enough stock for product ID %d", items[i].ProductID)
		}
		items[i].Total = float64(items[i].Quantity) * product.Price

		// Update stock
		product.Stock -= items[i].Quantity
		if err := repository.UpdateProduct(product); err != nil {
			return nil, err
		}

		total += items[i].Total
	}

	transaction := &models.Transaction{
		UserID: userID,
		Items:  items,
		Total:  total,
	}

	if err := repository.CreateTransaction(transaction); err != nil {
		return nil, err
	}

	return transaction, nil
}

func GetTransactions() ([]models.Transaction, error) {
	return repository.GetTransactions()
}
