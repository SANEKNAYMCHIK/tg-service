package main

import (
	"fmt"
	"log"

	"github.com/SANEKNAYMCHIK/tg-service/internal/adapter/storagemap"
	"github.com/SANEKNAYMCHIK/tg-service/internal/usecase"
)

func main() {
	storage := storagemap.NewStorage()
	useCase := usecase.NewStorageUseCase(storage)
	session, qr, err := useCase.CreateSession()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("session: %v\n", session)
	fmt.Printf("qr: %s\n", qr)
}
