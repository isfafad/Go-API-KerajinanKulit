package main

import (
	"context"
	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"fmt"
	"google.golang.org/api/option"
	"log"
)

func main() {
	opt := option.WithCredentialsFile("serviceAccountKey.json")

	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		log.Fatalf("Error initializing app: %v", err)
	}

	client, err := app.Messaging(context.Background())
	if err != nil {
		log.Fatalf("Error getting Messaging client: %v", err)
	}

	token := "du30JMQkSj6QvIycVdpCwz:APA91bEeBK0E7bNaON43LWmGupC4tBOWP4CWaGbFX4Xaa3Ctu3eAPcm1eGPLUhg-EV-FuUbEqQl5MQVBJiJpwwYll33-_RZCafZRzH_6ns-xPMM3iZ47f7A"

	message := &messaging.Message{
		Notification: &messaging.Notification{
			Title: "Test Notification",
			Body:  "This is a test",
		},
		Token: token,
	}

	response, err := client.Send(context.Background(), message)
	if err != nil {
		log.Fatalf("Error sending message: %v", err)
	}

	fmt.Printf("Successfully sent message: %s\n", response)
}
