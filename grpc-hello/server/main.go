package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "grpc-hello/first_proto"

	"google.golang.org/grpc"
)

// 949787885
// реализуем интерфейс GreeterServer (из hello_grpc.pb.go)
type greeterServer struct {
	pb.UnimplementedGreeterServer
}

// метод SayHello
func (s *greeterServer) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	log.Printf("Received request: %v,%v,%d", req.GetName(), req.GetSurname(), req.GetAge())
	return &pb.HelloReply{
		Message: fmt.Sprintf("Hello, %s %s, age %d!", req.GetName(), req.GetSurname(), req.GetAge()),
	}, nil
}

func (s *greeterServer) SayBye(ctx context.Context, req *pb.ByeRequest) (*pb.ByeReply, error) {
	log.Printf("Receive request: %v %v %d", req.GetName(), req.GetSurname(), req.GetAge())
	return &pb.ByeReply{
		Message: fmt.Sprintf("Bye, %s %s, age %d!", req.GetName(), req.GetSurname(), req.GetAge()),
	}, nil
}

func (s *greeterServer) StreamGreetings(req *pb.HelloRequest, stream pb.Greeter_StreamGreetingsServer) error {
	log.Printf("Stream request: %s, %s, age %d", req.GetName(), req.GetSurname(), req.GetAge())
	messages := []string{
		fmt.Sprintf("Hello %s", req.GetName()),
		"How, are you?",
		"Nice to meet you!",
		"goodbye",
	}
	for _, msg := range messages {
		if err := stream.Send(&pb.HelloReply{Message: msg}); err != nil {
			return err
		}
	}
	return nil
}
func main() {
	// слушаем порт 50051
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// создаём gRPC сервер
	s := grpc.NewServer()
	pb.RegisterGreeterServer(s, &greeterServer{})

	log.Println("gRPC server is running on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
