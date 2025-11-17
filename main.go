package main

import (
	"go-pos-api/database"
	"go-pos-api/routes"
)

func main() {
	database.ConnectDatabase()
	r := routes.SetupRouter()
	r.Run(":8080") // Jalankan server
}
