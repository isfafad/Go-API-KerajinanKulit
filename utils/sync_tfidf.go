package utils

import (
	"fmt"
	"net/http"

	"app/config"
)

func SyncTFIDF() error {
	url := "http://localhost:8000/sync-tfidf"
	resp, err := config.InternalClient.Post(url, "application/json", nil)
	if err != nil {
		return fmt.Errorf("gagal menghubungi FastAPI: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("FastAPI mengembalikan status %d", resp.StatusCode)
	}

	return nil
}
