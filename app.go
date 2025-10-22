package main

import (
	"app/config"
	"app/routes"
	"github.com/joho/godotenv"
	"log"
	"os"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Println("Perhatian: Tidak bisa memuat file .env")
	}

	config.ConnectDB()

	config.AutoMigrate()

	e := routes.Init()

	os.Getenv("PORT")

	e.Logger.Fatal(e.Start(":8080"))
}
