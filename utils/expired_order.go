package utils

import (
	"app/config"
	"app/models"
	"log"
	"time"
)

func ExpiredOrder() {
	ticker := time.NewTicker(8 * time.Hour)
	defer ticker.Stop()

	for {
		<-ticker.C
		log.Println("[ExpiredOrder] Memeriksa pesanan yang kedaluwarsa...")

		now := time.Now()

		// === Batalkan otomatis pesanan COD lebih dari 7 hari ===
		var expiredCOD []models.Pesanan
		if err := config.DB.
			Where("metode_pembayaran = ? AND status = ? AND created_at < ?", "cod", "Menunggu Pertemuan Janji", now.AddDate(0, 0, -7)).
			Preload("ItemPesanan.Produk").
			Find(&expiredCOD).Error; err != nil {
			log.Printf("[ExpiredOrder] Gagal mengambil pesanan COD: %v", err)
			continue
		}

		for _, pesanan := range expiredCOD {
			for _, item := range pesanan.ItemPesanan {
				item.Produk.Stok += item.Jumlah
				config.DB.Save(&item.Produk)
			}
			config.DB.Unscoped().Delete(&pesanan)
			log.Printf("[ExpiredOrder] Pesanan COD %d dihapus karena kedaluwarsa", pesanan.ID)
		}

		// === Batalkan otomatis pesanan transfer lebih dari 24 jam ===
		var expiredTransfer []models.Pesanan
		if err := config.DB.
			Where("metode_pembayaran = ? AND status = ? AND created_at < ?", "kirim paket", "Menunggu Pembayaran", now.Add(-24*time.Hour)).
			Preload("ItemPesanan.Produk").
			Find(&expiredTransfer).Error; err != nil {
			log.Printf("[ExpiredOrder] Gagal mengambil pesanan transfer: %v", err)
			continue
		}

		for _, pesanan := range expiredTransfer {
			for _, item := range pesanan.ItemPesanan {
				item.Produk.Stok += item.Jumlah
				config.DB.Save(&item.Produk)
			}
			config.DB.Unscoped().Delete(&pesanan)
			log.Printf("[ExpiredOrder] Pesanan transfer %d dihapus karena kedaluwarsa", pesanan.ID)
		}

		log.Println("[ExpiredOrder] Pemeriksaan selesai, tidur lagi 1 jam...")
	}
}
