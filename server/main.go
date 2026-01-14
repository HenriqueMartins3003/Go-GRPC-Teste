package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"

	pb "go_grpc_teste/proto"
)

type server struct {
	pb.UnimplementedTodoServiceServer
}

func (s *server) CreateTask(ctx context.Context, req *pb.CreateTaskRequest) (*pb.TaskResponse, error) {
	log.Printf("Recebido: %v", req.GetTitle())

	return &pb.TaskResponse{
		Task: &pb.Task{
			Id:        "1",
			Title:     req.GetTitle(),
			Completed: false,
		},
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")

	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterTodoServiceServer(s, &server{})

	fmt.Println("Servidor gRPC ouvindo na porta :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}

}
