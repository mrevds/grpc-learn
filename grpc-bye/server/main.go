package main

import (
	pb "bye/grpc-bye/proto"
	"context"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
)

type byebyeServer struct {
	pb.UnimplementedByeByeServer
}

func (s *byebyeServer) SayBye(ctx context.Context, req *pb.ByeRequest) (*pb.ByeReply, error) {
	log.Printf("Received bye request:%v", req.GetName())
	return &pb.ByeReply{
		Message: fmt.Sprintf("Bye, %s!", req.GetName()),
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen:%v", err)
	}

	s := grpc.NewServer()
	pb.RegisterByeByeServer(s, &byebyeServer{})
	log.Println("gRPC server is running on :50052")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve:%v", err)
	}
}
