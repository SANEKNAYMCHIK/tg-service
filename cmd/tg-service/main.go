package main

import (
	"fmt"
	"log"
	"net"

	"github.com/SANEKNAYMCHIK/tg-service/internal/adapter/storagemap"
	"github.com/SANEKNAYMCHIK/tg-service/internal/handler/grpc"
	"github.com/SANEKNAYMCHIK/tg-service/internal/proto"
	"github.com/SANEKNAYMCHIK/tg-service/internal/usecase"
	gRPC "google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}
	grpcServer := gRPC.NewServer()
	reflection.Register(grpcServer)
	storage := storagemap.NewStorage()
	useCase := usecase.NewStorageUseCase(storage)
	srv := grpc.NewServer(useCase)
	proto.RegisterTelegramServiceServer(grpcServer, srv)

	fmt.Println("gRPC started on :50051")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
