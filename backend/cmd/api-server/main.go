package main

import (
	"log"

	"nuoying-ai/backend/internal/app"
)

func main() {
	if err := app.RunHTTPServer(); err != nil {
		log.Fatalf("api server start failed: %v", err)
	}
}
