package main

import (
	"context"
	pb "grpc_basics_go/proto/userpb"
	"log"
	"net"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedUserServiceServer
}

// GET
func (s *server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.UserResponse, error) {
	log.Println("Get User Called")

	return &pb.UserResponse{
		User: &pb.User{
			Id:   req.Id,
			Name: "Kshitiz",
		},
	}, nil
}

// POST
func (s *server) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.UserResponse, error) {
	log.Println("Create User Called")

	return &pb.UserResponse{
		User: &pb.User{
			Id:   1,
			Name: req.Name,
		},
	}, nil
}

// PATCH
func (s *server) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UserResponse, error) {
	log.Println("Update User Called")

	return &pb.UserResponse{
		User: &pb.User{
			Id:   req.Id,
			Name: req.Name,
		},
	}, nil
}

// DELETE
func (s *server) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	log.Println("Delete User Called")

	return &pb.DeleteUserResponse{
		Message: "User deleted successfully",
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterUserServiceServer(grpcServer, &server{})

	log.Println("grpc server running on :50051")
	grpcServer.Serve(lis)
}
