package main

import (
	"log"
	"net"

	"order-service/internal/client"
	"order-service/internal/db"
	"order-service/internal/handler"
	"order-service/internal/model"
	"order-service/internal/repository"
	"order-service/orderpb"

	"google.golang.org/grpc"
)

const (
	port        = ":50052"
	userSvcAddr = "localhost:50051"
)

func main() {
	log.Println("Starting application...")
	dbConn := db.NewDbConnection()
	log.Println("Database connection established")
	dbConn.AutoMigrate(&model.Order{})
	log.Println("Database migration completed")

	orderRepo := repository.NewOrderRepository(dbConn)

	userClient, err := client.NewUserClient(userSvcAddr)
	if err != nil {
		log.Fatal(err)
	}

	orderHandler := handler.NewOrderHandler(orderRepo, userClient)

	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatal(err)
	}
	s := grpc.NewServer()
	orderpb.RegisterOrderServiceServer(s, orderHandler)
	log.Println("server listening at", port)
	if err := s.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
