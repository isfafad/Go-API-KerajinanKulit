package config

import (
	"context"
	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"fmt"
	"google.golang.org/api/option"
	"log"
	"os"
	"sync"
	"time"
)

var FCMClient *messaging.Client

// Inisialisasi Firebase Cloud Messaging
func InitFCM() error {
	pwd, _ := os.Getwd()
	log.Printf("Current directory: %s", pwd)

	credFile := os.Getenv("FIREBASE_CREDENTIALS_FILE")
	if credFile == "" {
		credFile = "serviceAccountKey.json"
	}

	opt := option.WithCredentialsFile(credFile)
	var fbConfig *firebase.Config
	if projectID := os.Getenv("FIREBASE_PROJECT_ID"); projectID != "" {
		fbConfig = &firebase.Config{
			ProjectID: projectID,
		}
	}

	app, err := firebase.NewApp(context.Background(), fbConfig, opt)
	if err != nil {
		return fmt.Errorf("error initializing app: %v", err)
	}

	client, err := app.Messaging(context.Background())
	if err != nil {
		return fmt.Errorf("error getting Messaging client: %v", err)
	}

	FCMClient = client
	log.Println("✓ FCM Client initialized successfully")
	return nil
}

// SendNotificationToMultipleDevices - Kirim notifikasi ke banyak device
func SendNotificationToMultipleDevices(tokens []string, title, body, productID string) error {
	if len(tokens) == 0 {
		log.Println("⚠ No device tokens available")
		return nil
	}

	if FCMClient == nil {
		return fmt.Errorf("FCM client is not initialized")
	}

	log.Printf("📤 Sending notification to %d devices", len(tokens))

	var wg sync.WaitGroup
	successCount := 0
	failureCount := 0
	var mu sync.Mutex

	// Kirim parallel dengan goroutines (maksimal 10 concurrent)
	semaphore := make(chan struct{}, 10)

	for _, token := range tokens {
		wg.Add(1)
		semaphore <- struct{}{} // Limit concurrent requests

		go func(t string) {
			defer wg.Done()
			defer func() { <-semaphore }()

			message := &messaging.Message{
				Notification: &messaging.Notification{
					Title: title,
					Body:  body,
				},
				Data: map[string]string{
					"product_id":   productID,
					"type":         "new_product",
					"click_action": "OPEN_PRODUCT_DETAIL",
				},
				Token: t,
			}

			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			response, err := FCMClient.Send(ctx, message)

			mu.Lock()
			if err != nil {
				failureCount++
				log.Printf("❌ Failed to send to token %s: %v", t[:20]+"...", err)
			} else {
				successCount++
				log.Printf("✓ Sent to device: %s", response)
			}
			mu.Unlock()
		}(token)
	}

	wg.Wait()

	log.Printf("✅ Notification sent: Success=%d, Failed=%d", successCount, failureCount)
	return nil
}
