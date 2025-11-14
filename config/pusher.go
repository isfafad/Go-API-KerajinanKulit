package config

import (
	"github.com/pusher/pusher-http-go/v5"
)

var PusherClient *pusher.Client

func InitPusher(appID, key, secret, cluster string) {
	PusherClient = &pusher.Client{
		AppID:   appID,
		Key:     key,
		Secret:  secret,
		Cluster: cluster,
		Secure:  true,
		Host:    "api-" + cluster + ".pusher.com",
	}
}
