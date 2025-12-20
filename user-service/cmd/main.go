package main

import (
	"log"
	"net"

	"user-service/internal/db"
	"user-service/internal/handler"
	"user-service/internal/model"
	"user-service/internal/repository"

	pb "user-service/userpb"

	"google.golang.org/grpc"
)

const (
	port = ":50051"
)

func main() {
	log.Println("Starting application...")
	dbConn := db.NewDbConnection()
	log.Println("Database connection established")
	dbConn.AutoMigrate(&model.User{})
	log.Println("Database migration completed")

	repo := repository.NewUserRepository(dbConn)
	handler := handler.NewUserHandler(repo)

	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterUserServiceServer(grpcServer, handler)

	log.Println("Server started, listening on " + port)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
