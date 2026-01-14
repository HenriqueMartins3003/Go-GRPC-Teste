package main

import (
	"context"
	"log"
	"time"

	pb "go_grpc_teste/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		log.Fatalf("Não foi possível conectar: %v", err)
	}
	defer conn.Close()

	c := pb.NewTodoServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	r, err := c.CreateTask(ctx, &pb.CreateTaskRequest{Title: "Minha primeira tarefa"})

	if err != nil {
		log.Fatalf("Não foi possível criar a tarefa: %v", err)
	}

	log.Printf("Tarefa criada: %v", r.GetTask())

}
