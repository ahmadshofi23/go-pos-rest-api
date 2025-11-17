package database

import (
	"fmt"
	"go-pos-api/models"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	// Ganti username, password, host, port, dbname sesuai MySQL kamu
	username := "root"
	password := ""
	host := "127.0.0.1"
	port := "3306"
	dbname := "pos_db"

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		username, password, host, port, dbname)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database!", err)
	}

	// Auto migrate models
	DB.AutoMigrate(&models.User{}, &models.Category{}, &models.Product{}, &models.Transaction{}, &models.TransactionItem{})
}
