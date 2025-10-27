package config

import (
	"net/http"
	"time"
)

var InternalClient *http.Client

func init() {
	InternalClient = &http.Client{
		Timeout: 5 * time.Second,
	}
}
