package main

import (
	pb "bye/grpc-bye/proto"
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.Dial("localhost:50052", grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect:%v", err)
	}
	defer conn.Close()

	c := pb.NewByeByeClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	r, err := c.SayBye(ctx, &pb.ByeRequest{Name: "Asem"})
	if err != nil {
		log.Fatalf("could not bye: %v", err)
	}
	log.Printf("Bye: %s", r.GetMessage())
}
