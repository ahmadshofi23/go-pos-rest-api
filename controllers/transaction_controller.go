package controllers

import (
	"go-pos-api/models"
	"go-pos-api/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateTransaction(c *gin.Context) {
	var req struct {
		UserID uint `json:"user_id"`
		Items  []struct {
			ProductID uint `json:"product_id"`
			Quantity  int  `json:"quantity"`
		} `json:"items"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var items []models.TransactionItem
	for _, i := range req.Items {
		items = append(items, models.TransactionItem{
			ProductID: i.ProductID,
			Quantity:  i.Quantity,
		})
	}

	transaction, err := usecase.CreateTransaction(req.UserID, items)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, transaction)
}

func GetTransactions(c *gin.Context) {
	transactions, err := usecase.GetTransactions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, transactions)
}
