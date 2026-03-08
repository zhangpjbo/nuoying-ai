package main

import (
	"log"
	"time"
)

func main() {
	log.Println("nuoying worker started")
	for {
		time.Sleep(30 * time.Second)
		log.Println("nuoying worker heartbeat")
	}
}
