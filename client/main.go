package main

import (
	"context"
	"log"
	"time"

	pb "grpc_basics_go/proto/userpb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := pb.NewUserServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// CREATE
	createRes, _ := client.CreateUser(ctx, &pb.CreateUserRequest{Name: "Kshitiz"})
	log.Println("Create:", createRes)

	// GET
	getRes, _ := client.GetUser(ctx, &pb.GetUserRequest{Id: 1})
	log.Println("Get:", getRes)

	// UPDATE
	updateRes, _ := client.UpdateUser(ctx, &pb.UpdateUserRequest{Id: 1, Name: "Roshan"})
	log.Println("Update:", updateRes)

	// DELETE
	deleteRes, _ := client.DeleteUser(ctx, &pb.DeleteUserRequest{Id: 1})
	log.Println("Delete:", deleteRes)
}
