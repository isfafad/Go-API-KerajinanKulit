package admin

import (
	"bytes"
	"fmt"
	"net/http"
	"time"

	"app/config"
	"app/models"
	"app/utils"
	"github.com/jung-kurt/gofpdf"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

// Helper function untuk word wrap
func wrapText(text string, wordsPerLine int) []string {
	if text == "" || text == "-" {
		return []string{text}
	}

	words := []string{}
	currentWord := ""
	for _, char := range text {
		if char == ' ' {
			if currentWord != "" {
				words = append(words, currentWord)
				currentWord = ""
			}
		} else {
			currentWord += string(char)
		}
	}
	if currentWord != "" {
		words = append(words, currentWord)
	}

	var lines []string
	var currentLine []string

	for _, word := range words {
		currentLine = append(currentLine, word)
		if len(currentLine) >= wordsPerLine {
			lines = append(lines, joinWords(currentLine))
			currentLine = []string{}
		}
	}

	if len(currentLine) > 0 {
		lines = append(lines, joinWords(currentLine))
	}

	if len(lines) == 0 {
		lines = []string{text}
	}

	return lines
}

func joinWords(words []string) string {
	result := ""
	for i, word := range words {
		if i > 0 {
			result += " "
		}
		result += word
	}
	return result
}

func AdminGenerateHistoryPDF(c echo.Context) error {
	var allRiwayat []models.RiwayatPesanan
	if err := config.DB.
		Preload("UserCustomer").
		Preload("ItemPesananSelesai.Produk").
		Preload("OngkosKirim").
		Order("created_at DESC").
		Find(&allRiwayat).Error; err != nil {

		if err == gorm.ErrRecordNotFound {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Tidak ada riwayat pesanan"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Gagal memuat data"))
	}

	if len(allRiwayat) == 0 {
		return c.JSON(http.StatusNotFound, utils.ErrorResponse("Tidak ada riwayat pesanan"))
	}

	// Inisialisasi PDF - Landscape untuk tabel lebar
	pdf := gofpdf.New("L", "mm", "A4", "")
	pdf.SetTitle("Laporan Riwayat Pesanan", false)
	pdf.SetAutoPageBreak(true, 10)
	pdf.SetMargins(5, 10, 5) // Left, Top, Right - margin lebih kecil
	pdf.AddPage()

	// Header Laporan
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(0, 8, "Laporan Riwayat Pesanan CV Prima Semesta Alam", "", 1, "C", false, 0, "")
	pdf.Ln(3)

	// Definisi lebar kolom - lebih ringkas, hapus No.HP
	wNo := 8.0
	wTanggal := 18.0
	wPelanggan := 32.0 // Lebih lebar karena include No.HP
	wAlamat := 38.0
	wMetode := 16.0
	wStatus := 16.0
	wNamaProduk := 40.0
	wJumlah := 12.0
	wHarga := 22.0
	wSubtotal := 24.0
	wTotalBarang := 16.0
	wOngkir := 20.0
	wTotalBayar := 24.0

	// Header Tabel - tinggi disesuaikan dengan font besar
	headerHeight := 10.0
	subHeaderHeight := 7.0

	pdf.SetFont("Arial", "B", 10) // Font header 10pt
	pdf.SetFillColor(200, 220, 255)

	// Simpan posisi Y awal header
	startHeaderY := pdf.GetY()

	// Kolom yang rowspan 2 (tinggi penuh)
	pdf.CellFormat(wNo, headerHeight+subHeaderHeight, "No", "1", 0, "C", true, 0, "")
	pdf.CellFormat(wTanggal, headerHeight+subHeaderHeight, "Tanggal", "1", 0, "C", true, 0, "")
	pdf.CellFormat(wPelanggan, headerHeight+subHeaderHeight, "Pelanggan", "1", 0, "C", true, 0, "")
	pdf.CellFormat(wAlamat, headerHeight+subHeaderHeight, "Alamat", "1", 0, "C", true, 0, "")
	pdf.CellFormat(wMetode, headerHeight+subHeaderHeight, "Metode", "1", 0, "C", true, 0, "")
	pdf.CellFormat(wStatus, headerHeight+subHeaderHeight, "Status", "1", 0, "C", true, 0, "")

	// Header Produk (colspan, baris pertama)
	pdf.CellFormat(wNamaProduk+wJumlah+wHarga+wSubtotal, headerHeight, "Produk", "1", 0, "C", true, 0, "")

	// Kolom yang rowspan 2 (sisi kanan) - dengan multi-line dan background biru
	// Total Barang
	totalBarangX := pdf.GetX()
	totalBarangY := pdf.GetY()
	pdf.Rect(totalBarangX, totalBarangY, wTotalBarang, headerHeight+subHeaderHeight, "FD")
	pdf.SetFillColor(200, 220, 255) // Set ulang fill color
	pdf.Rect(totalBarangX, totalBarangY, wTotalBarang, headerHeight+subHeaderHeight, "F")
	pdf.Rect(totalBarangX, totalBarangY, wTotalBarang, headerHeight+subHeaderHeight, "D")
	pdf.SetXY(totalBarangX, totalBarangY+2)
	pdf.MultiCell(wTotalBarang, 4, "Total\nBarang", "", "C", false)

	// Ongkos Kirim
	ongkirX := totalBarangX + wTotalBarang
	pdf.Rect(ongkirX, totalBarangY, wOngkir, headerHeight+subHeaderHeight, "F")
	pdf.Rect(ongkirX, totalBarangY, wOngkir, headerHeight+subHeaderHeight, "D")
	pdf.SetXY(ongkirX, totalBarangY+2)
	pdf.MultiCell(wOngkir, 4, "Ongkos\nKirim", "", "C", false)

	// Total Bayar
	totalBayarX := ongkirX + wOngkir
	pdf.Rect(totalBayarX, totalBarangY, wTotalBayar, headerHeight+subHeaderHeight, "F")
	pdf.Rect(totalBayarX, totalBarangY, wTotalBayar, headerHeight+subHeaderHeight, "D")
	pdf.SetXY(totalBayarX, totalBarangY+3.5)
	pdf.CellFormat(wTotalBayar, 4, "Total Bayar", "", 1, "C", false, 0, "")

	// Sub-header produk (baris kedua header) - naik ke atas
	leftMargin, _, _, _ := pdf.GetMargins()
	currentX := wNo + wTanggal + wPelanggan + wAlamat + wMetode + wStatus
	pdf.SetXY(leftMargin+currentX, startHeaderY+headerHeight)
	pdf.CellFormat(wNamaProduk, subHeaderHeight, "Nama", "1", 0, "C", true, 0, "")
	pdf.CellFormat(wJumlah, subHeaderHeight, "Jml", "1", 0, "C", true, 0, "")
	pdf.CellFormat(wHarga, subHeaderHeight, "Harga", "1", 0, "C", true, 0, "")
	pdf.CellFormat(wSubtotal, subHeaderHeight, "Subtotal", "1", 0, "C", true, 0, "")

	// Pindah ke posisi setelah header selesai
	pdf.SetXY(leftMargin, startHeaderY+headerHeight+subHeaderHeight)

	// Isi Tabel
	pdf.SetFont("Arial", "", 9) // Font sedikit lebih kecil agar muat
	for idx, riwayat := range allRiwayat {
		// Hitung jumlah item untuk menentukan rowspan
		jumlahItem := len(riwayat.ItemPesananSelesai)
		if jumlahItem == 0 {
			jumlahItem = 1
		}

		rowHeight := 10.0 // Tinggi baris base
		totalHeight := rowHeight * float64(jumlahItem)

		// Simpan posisi Y awal
		startY := pdf.GetY()

		// Kolom yang di-merge (No Pesanan, Tanggal, Pelanggan, dll)
		nama := utils.StringValue(riwayat.UserCustomer.FullName)
		if nama == "" {
			nama = "-"
		}
		noHp := utils.StringValue(riwayat.UserCustomer.NoHP)

		// Wrap nama terlebih dahulu (2 kata per baris)
		pelangganLines := wrapText(nama, 2)

		// Tambahkan nomor HP di baris terpisah jika ada
		if noHp != "" {
			pelangganLines = append(pelangganLines, "("+noHp+")")
		}

		alamat := riwayat.OngkosKirim.AlamatLengkap
		if alamat == "" {
			alamat = "-"
		}

		// Word wrap alamat (3 kata per baris)
		alamatLines := wrapText(alamat, 3)

		// Hitung tinggi maksimal - bandingkan pelanggan, alamat, dan produk
		maxLines := jumlahItem
		if len(pelangganLines) > maxLines {
			maxLines = len(pelangganLines)
		}
		if len(alamatLines) > maxLines {
			maxLines = len(alamatLines)
		}

		// Hitung tinggi maksimal dari nama produk
		maxProdukLines := 1
		if len(riwayat.ItemPesananSelesai) > 0 {
			for _, item := range riwayat.ItemPesananSelesai {
				namaProduk := item.Produk.Nama
				if namaProduk == "" {
					namaProduk = "-"
				}
				produkLines := wrapText(namaProduk, 2)
				if len(produkLines) > maxProdukLines {
					maxProdukLines = len(produkLines)
				}
			}
		}

		// Sesuaikan row height jika ada produk multi-line
		if maxProdukLines > 1 {
			rowHeight = float64(maxProdukLines)*5.0 + 2.0 // 5mm per line + padding
		}

		// Recalculate total height dengan row height baru
		totalHeight = rowHeight * float64(jumlahItem)

		// Pastikan tinggi cukup untuk pelanggan dan alamat
		minHeight := float64(maxLines) * 5.0
		if totalHeight < minHeight {
			totalHeight = minHeight
		}

		// Gambar border untuk kolom yang di-merge
		leftMargin, _, _, _ := pdf.GetMargins()
		pdf.Rect(leftMargin, startY, wNo, totalHeight, "D")
		pdf.Rect(leftMargin+wNo, startY, wTanggal, totalHeight, "D")
		pdf.Rect(leftMargin+wNo+wTanggal, startY, wPelanggan, totalHeight, "D")
		pdf.Rect(leftMargin+wNo+wTanggal+wPelanggan, startY, wAlamat, totalHeight, "D")
		pdf.Rect(leftMargin+wNo+wTanggal+wPelanggan+wAlamat, startY, wMetode, totalHeight, "D")
		pdf.Rect(leftMargin+wNo+wTanggal+wPelanggan+wAlamat+wMetode, startY, wStatus, totalHeight, "D")
		pdf.Rect(leftMargin+wNo+wTanggal+wPelanggan+wAlamat+wMetode+wStatus+wNamaProduk+wJumlah+wHarga+wSubtotal, startY, wTotalBarang, totalHeight, "D")
		pdf.Rect(leftMargin+wNo+wTanggal+wPelanggan+wAlamat+wMetode+wStatus+wNamaProduk+wJumlah+wHarga+wSubtotal+wTotalBarang, startY, wOngkir, totalHeight, "D")
		pdf.Rect(leftMargin+wNo+wTanggal+wPelanggan+wAlamat+wMetode+wStatus+wNamaProduk+wJumlah+wHarga+wSubtotal+wTotalBarang+wOngkir, startY, wTotalBayar, totalHeight, "D")

		// Render kolom yang di-merge (top aligned untuk multi-line)
		lineHeight := 4.5

		// No
		pdf.SetXY(leftMargin, startY+2)
		pdf.CellFormat(wNo, lineHeight, fmt.Sprintf("%d", idx+1), "", 0, "C", false, 0, "")

		// Tanggal
		pdf.SetXY(leftMargin+wNo, startY+2)
		pdf.CellFormat(wTanggal, lineHeight, riwayat.CreatedAt.Format("02/01/2006"), "", 0, "C", false, 0, "")

		// Pelanggan (multi-line - nama + no HP)
		currentY := startY + 1
		for _, line := range pelangganLines {
			pdf.SetXY(leftMargin+wNo+wTanggal, currentY)
			pdf.CellFormat(wPelanggan, lineHeight, line, "", 0, "L", false, 0, "")
			currentY += lineHeight
		}

		// Alamat (multi-line)
		currentY = startY + 1
		for _, line := range alamatLines {
			pdf.SetXY(leftMargin+wNo+wTanggal+wPelanggan, currentY)
			pdf.CellFormat(wAlamat, lineHeight, line, "", 0, "L", false, 0, "")
			currentY += lineHeight
		}

		// Metode
		pdf.SetXY(leftMargin+wNo+wTanggal+wPelanggan+wAlamat, startY+2)
		pdf.CellFormat(wMetode, lineHeight, riwayat.MetodePembayaran, "", 0, "L", false, 0, "")

		// Status
		pdf.SetXY(leftMargin+wNo+wTanggal+wPelanggan+wAlamat+wMetode, startY+2)
		pdf.CellFormat(wStatus, lineHeight, riwayat.Status, "", 0, "L", false, 0, "")

		// Reset posisi untuk produk
		currentX := leftMargin + wNo + wTanggal + wPelanggan + wAlamat + wMetode + wStatus
		pdf.SetXY(currentX, startY)

		// Loop produk (tidak di-merge) - dengan multi-line untuk nama produk
		if len(riwayat.ItemPesananSelesai) > 0 {
			for _, item := range riwayat.ItemPesananSelesai {
				namaProduk := item.Produk.Nama
				if namaProduk == "" {
					namaProduk = "-"
				}

				// Word wrap nama produk (2 kata per baris)
				produkLines := wrapText(namaProduk, 2)

				// Gambar border untuk item ini
				itemStartY := pdf.GetY()
				pdf.Rect(currentX, itemStartY, wNamaProduk, rowHeight, "D")
				pdf.Rect(currentX+wNamaProduk, itemStartY, wJumlah, rowHeight, "D")
				pdf.Rect(currentX+wNamaProduk+wJumlah, itemStartY, wHarga, rowHeight, "D")
				pdf.Rect(currentX+wNamaProduk+wJumlah+wHarga, itemStartY, wSubtotal, rowHeight, "D")

				// Render nama produk multi-line
				produkY := itemStartY + 1.5
				for _, line := range produkLines {
					pdf.SetXY(currentX+0.5, produkY)
					pdf.CellFormat(wNamaProduk-1, lineHeight, line, "", 0, "L", false, 0, "")
					produkY += lineHeight
				}

				// Render jumlah, harga, subtotal (centered vertically)
				offsetY := (rowHeight - lineHeight) / 2
				pdf.SetXY(currentX+wNamaProduk, itemStartY+offsetY)
				pdf.CellFormat(wJumlah, lineHeight, fmt.Sprintf("%d", item.Jumlah), "", 0, "C", false, 0, "")

				pdf.SetXY(currentX+wNamaProduk+wJumlah, itemStartY+offsetY)
				pdf.CellFormat(wHarga, lineHeight, fmt.Sprintf("Rp %s", utils.FormatRupiah(int(item.HargaSatuan))), "", 0, "R", false, 0, "")

				pdf.SetXY(currentX+wNamaProduk+wJumlah+wHarga, itemStartY+offsetY)
				pdf.CellFormat(wSubtotal, lineHeight, fmt.Sprintf("Rp %s", utils.FormatRupiah(int(item.Subtotal))), "", 0, "R", false, 0, "")

				// Pindah ke baris berikutnya
				pdf.SetXY(currentX, itemStartY+rowHeight)
			}
		} else {
			pdf.CellFormat(wNamaProduk+wJumlah+wHarga+wSubtotal, rowHeight, "-", "1", 1, "C", false, 0, "")
			pdf.SetX(currentX)
		}

		// Isi kolom total (centered vertically)
		offsetY := (totalHeight - lineHeight) / 2
		totalX := currentX + wNamaProduk + wJumlah + wHarga + wSubtotal

		pdf.SetXY(totalX, startY+offsetY)
		pdf.CellFormat(wTotalBarang, lineHeight, fmt.Sprintf("%d", riwayat.TotalBarang), "", 0, "C", false, 0, "")

		pdf.SetXY(totalX+wTotalBarang, startY+offsetY)
		pdf.CellFormat(wOngkir, lineHeight, fmt.Sprintf("Rp %s", utils.FormatRupiah(int(riwayat.TotalOngkir))), "", 0, "R", false, 0, "")

		pdf.SetXY(totalX+wTotalBarang+wOngkir, startY+offsetY)
		pdf.CellFormat(wTotalBayar, lineHeight, fmt.Sprintf("Rp %s", utils.FormatRupiah(int(riwayat.TotalBayar))), "", 0, "R", false, 0, "")

		// Pindah ke posisi setelah row selesai
		leftMargin, _, _, _ = pdf.GetMargins()
		pdf.SetXY(leftMargin, startY+totalHeight)
	}

	// Footer
	pdf.Ln(5)
	pdf.SetFont("Arial", "I", 8)
	tanggalCetak := time.Now().Format("02/01/2006 15:04")
	pdf.CellFormat(0, 5, fmt.Sprintf("Total Riwayat Pesanan: %d | Dicetak pada: %s", len(allRiwayat), tanggalCetak), "", 1, "C", false, 0, "")

	// Output PDF ke buffer
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Gagal generate PDF"))
	}

	// Set header dan return PDF
	c.Response().Header().Set("Content-Type", "application/pdf")
	c.Response().Header().Set("Content-Disposition", "attachment; filename=laporan-riwayat-pesanan.pdf")
	return c.Stream(http.StatusOK, "application/pdf", bytes.NewReader(buf.Bytes()))
}
