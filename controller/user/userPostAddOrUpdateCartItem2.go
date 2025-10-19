package user

//func UserPostAddOrUpdateCartItem2(c echo.Context) error {
//	userID := c.Get("user_id").(uint)
//	var produkReq DTO.UserAddOrUpdateCartItemRequest
//
//	if err := c.Bind(&produkReq); err != nil {
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid request"))
//	}
//
//	// Cari produk dan lock agar tidak race condition
//	var produk models.Produk
//	if err := config.DB.Clauses(clause.Locking{Strength: "UPDATE"}).
//		Where("id = ?", produkReq.ProductID).First(&produk).Error; err != nil {
//		return c.JSON(http.StatusNotFound, utils.ErrorResponse("Product not found"))
//	}
//
//	// Cek stok tersedia
//	if int32(produkReq.Quantity) > produk.StokAvailable {
//		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Insufficient stock"))
//	}
//
//	// Cari keranjang user
//	var keranjang models.Keranjang
//	if err := config.DB.Where("user_id = ?", userID).First(&keranjang).Error; err != nil {
//		if errors.Is(err, gorm.ErrRecordNotFound) {
//			keranjang = models.Keranjang{
//				UserID:         userID,
//				TotalSementara: 0,
//				JumlahBerat:    0,
//			}
//			if err := config.DB.Create(&keranjang).Error; err != nil {
//				return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to create cart"))
//			}
//		} else {
//			return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Database error"))
//		}
//	}
//
//	// Transaksi DB agar stok & keranjang sinkron
//	err := config.DB.Transaction(func(tx *gorm.DB) error {
//		var item models.ItemKeranjang
//		if err := tx.Where("keranjang_id = ? AND produk_id = ?", keranjang.ID, produkReq.ProductID).First(&item).Error; err != nil {
//			if errors.Is(err, gorm.ErrRecordNotFound) {
//				// Buat item baru
//				item = models.ItemKeranjang{
//					KeranjangID: keranjang.ID,
//					ProdukID:    uint(produkReq.ProductID),
//					JumlahItem:  produkReq.Quantity,
//				}
//				if err := tx.Create(&item).Error; err != nil {
//					return err
//				}
//
//				// Tambah stok_reserved dan kurangi stok_available
//				produk.StokReserved += int32(produkReq.Quantity)
//				produk.StokAvailable = produk.Stok - produk.StokReserved
//				if err := tx.Save(&produk).Error; err != nil {
//					return err
//				}
//			} else {
//				return err
//			}
//		} else {
//			// Update jumlah item lama
//			selisih := produkReq.Quantity - item.JumlahItem
//			item.JumlahItem = produkReq.Quantity
//			if err := tx.Save(&item).Error; err != nil {
//				return err
//			}
//
//			// Update stok reserved sesuai selisih
//			produk.StokReserved += int32(selisih)
//			produk.StokAvailable = produk.Stok - produk.StokReserved
//
//			if produk.StokReserved < 0 {
//				produk.StokReserved = 0
//			}
//			if produk.StokAvailable < 0 {
//				produk.StokAvailable = 0
//			}
//
//			if err := tx.Save(&produk).Error; err != nil {
//				return err
//			}
//		}
//
//		// Hitung ulang total keranjang
//		var items []models.ItemKeranjang
//		tx.Where("keranjang_id = ?", keranjang.ID).Preload("Produk").Find(&items)
//
//		total := int64(0)
//		berat := 0
//		for _, it := range items {
//			total += int64(it.JumlahItem) * it.Produk.Harga
//			berat += int(it.JumlahItem) * it.Produk.BeratGram
//		}
//
//		keranjang.TotalSementara = total
//		keranjang.JumlahBerat = berat
//		if err := tx.Save(&keranjang).Error; err != nil {
//			return err
//		}
//
//		return nil
//	})
//
//	if err != nil {
//		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err.Error()))
//	}
//
//	// Load ulang untuk response
//	var updatedCart models.Keranjang
//	config.DB.Preload("Items.Produk").Where("id = ?", keranjang.ID).First(&updatedCart)
//
//	cartResponse := DTO.UserGetCartResponse{
//		ID:             updatedCart.ID,
//		UserID:         updatedCart.UserID,
//		TotalSementara: updatedCart.TotalSementara,
//		JumlahBerat:    updatedCart.JumlahBerat,
//		Items:          []DTO.CartItemResponse{},
//	}
//
//	for _, item := range updatedCart.Items {
//		cartResponse.Items = append(cartResponse.Items, DTO.CartItemResponse{
//			ID:          item.ID,
//			ProdukID:    item.ProdukID,
//			JumlahItem:  item.JumlahItem,
//			KeranjangID: item.KeranjangID,
//			Produk: DTO.CartProductResponse{
//				ID:        item.Produk.ID,
//				Nama:      item.Produk.Nama,
//				Harga:     item.Produk.Harga,
//				BeratGram: item.Produk.BeratGram,
//				Gambar:    item.Produk.Gambar,
//			},
//		})
//	}
//
//	return c.JSON(http.StatusOK, utils.SuccessResponse("Cart updated", cartResponse))
//}
