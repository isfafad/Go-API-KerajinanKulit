package main

import (
	"app/config"
	"app/routes"
	"app/utils"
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

	log.Println("Menjalankan sync-tfidf")
	if err := utils.SyncTFIDF(); err != nil {
		log.Printf("Gagal sync TF-IDF saat startup: %v", err)
	} else {
		log.Println("TF-IDF berhasil disinkronkan saat startup")
	}

	e := routes.Init()

	e.Static("/images", "uploads")

	os.Getenv("PORT")

	go func() {
		log.Println("Menjalankan expired order (background job)")
		utils.ExpiredOrder()
	}()

	appID := os.Getenv("PUSHER_APP_ID")
	key := os.Getenv("PUSHER_KEY")
	secret := os.Getenv("PUSHER_SECRET")
	cluster := os.Getenv("PUSHER_CLUSTER")

	config.InitPusher(appID, key, secret, cluster)
	
	e.Logger.Fatal(e.Start(":8080"))
}
