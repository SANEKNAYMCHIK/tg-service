package main

import (
	"fmt"
	"log"

	"github.com/SANEKNAYMCHIK/tg-service/internal/usecase"
)

func main() {
	storage := usecase.NewStorage()
	session, qr, err := storage.CreateSession()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("session: %v\n", session)
	fmt.Printf("qr: %s\n", qr)
}
