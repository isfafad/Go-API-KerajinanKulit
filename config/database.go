package config

import (
	"app/models"
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	username := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	database := os.Getenv("DB_NAME")
	sslmode := "disable"

	connectionString := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host,
		port,
		username,
		password,
		database,
		sslmode,
	)

	// buka koneksi ke local variable dulu
	db, err := gorm.Open(postgres.Open(connectionString), &gorm.Config{
		PrepareStmt: true,
	})
	if err != nil {
		log.Fatalf("Failed to connect DB: %v", err)
	}

	DB = db

	fmt.Println("Connected to Database")
}

func AutoMigrate() {
	DB.AutoMigrate(&models.User{}, &models.Kategori{}, &models.Produk{}, &models.ItemKeranjang{},
		&models.Keranjang{}, &models.DeviceToken{}, &models.Chat{}, &models.RiwayatPesanan{},
		&models.OngkosKirim{}, &models.Livechat{}, &models.LivechatRooms{}, &models.Pesanan{},
		&models.ItemPesanan{}, &models.ItemPesananSelesai{})
}
