package config

import (
	"context"
	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"fmt"
	"google.golang.org/api/option"
	"log"
	"os"
)

var FCMClient *messaging.Client

// Inisialisasi Firebase Cloud Messaging
func InitFCM() error {
	pwd, _ := os.Getwd()
	log.Printf("Current directory: %s", pwd)

	opt := option.WithCredentialsFile("serviceAccountKey.json")
	// Tambahkan config dengan Project ID
	config := &firebase.Config{
		ProjectID: "go-kerajinan-kulit", // Sesuaikan dengan Project ID dari Firebase Console
	}

	app, err := firebase.NewApp(context.Background(), config, opt)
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

	log.Printf("Sending notification to %d devices", len(tokens))
	log.Printf("Title: %s, Body: %s, ProductID: %s", title, body, productID)

	message := &messaging.MulticastMessage{
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data: map[string]string{
			"product_id":   productID,
			"type":         "new_product",
			"click_action": "OPEN_PRODUCT_DETAIL",
		},
		Tokens: tokens,
	}

	ctx := context.Background()
	br, err := FCMClient.SendMulticast(ctx, message)
	if err != nil {
		log.Printf("Error sending FCM: %v", err)

		// Log lebih detail
		if br != nil {
			log.Printf("Success count: %d, Failure count: %d", br.SuccessCount, br.FailureCount)
			for idx, resp := range br.Responses {
				if !resp.Success {
					log.Printf("Token %d failed: %v", idx, resp.Error)
				}
			}
		}

		return err
	}

	log.Printf("Successfully sent %d messages, Failed: %d", br.SuccessCount, br.FailureCount)

	if br.FailureCount > 0 {
		for idx, resp := range br.Responses {
			if !resp.Success {
				log.Printf("Failed token [%d]: %s, Error: %v", idx, tokens[idx], resp.Error)
			}
		}
	}

	return nil
}
