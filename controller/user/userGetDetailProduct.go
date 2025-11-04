package user

import (
	"app/config"
	"app/models"
	"app/models/DTO"
	"app/utils"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"net/http"
	"os"
	"strconv"
)

func UserGetDetailProduct(c echo.Context) error {
	idStr := c.Param("id")
	if idStr == "" {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Product ID is required"))
	}

	productID, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, utils.ErrorResponse("Invalid product ID, Product ID must be a number"))
	}

	// 1. Ambil detail produk dari DB
	var produkDB models.Produk
	if err := config.DB.First(&produkDB, "id = ?", productID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, utils.ErrorResponse("Product not found"))
		}
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to retrieve product"))
	}

	// 2. Panggil FastAPI untuk rekomendasi
	fastapiUrl := os.Getenv("FASTAPI_URL")
	if fastapiUrl == "" {
		fastapiUrl = "http://localhost:8000"
	}
	url := fmt.Sprintf("%s/recommend/%d?top_k=4", fastapiUrl, productID)
	resp, err := config.InternalClient.Get(url)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to fetch recommendations"))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Misal: TF-IDF belum di-sync → beri respons default kosong
		recommendations := DTO.RecommendationResponse{
			TargetProductID: productID,
			Recommendations: []DTO.RecommendationItem{},
		}
		// Gabungkan
		result := map[string]interface{}{
			"product":         produkDB,
			"recommendations": recommendations.Recommendations,
		}
		return c.JSON(http.StatusOK, utils.SuccessResponse("Product retrieved (no recommendations available)", result))
	}

	// Parse respons FastAPI
	var recResp DTO.RecommendationResponse
	if err := json.NewDecoder(resp.Body).Decode(&recResp); err != nil {
		return c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Invalid recommendation response format"))
	}

	// 3. Gabungkan produk + rekomendasi
	result := map[string]interface{}{
		"product":         produkDB,
		"recommendations": recResp.Recommendations,
	}

	return c.JSON(http.StatusOK, utils.SuccessResponse("Successfully retrieved product with recommendations", result))
}
