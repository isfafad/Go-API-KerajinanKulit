package utils

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"app/config"
)

func SyncTFIDF() error {
	fastapiUrl := os.Getenv("FASTAPI_URL")
	if fastapiUrl == "" {
		fastapiUrl = "http://localhost:8000"
	}
	url := fastapiUrl + "/sync-tfidf"

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return fmt.Errorf("gagal membuat request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := config.InternalClient.Do(req)
	if err != nil {
		log.Printf("WARNING: Gagal sync TF-IDF (service mungkin down): %v", err)
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("WARNING: FastAPI error (%d): %s", resp.StatusCode, string(body))
		return nil
	}

	log.Println("TF-IDF berhasil disinkronkan")
	return nil
}
