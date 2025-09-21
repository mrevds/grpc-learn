package main

import (
	"context"
	"io"
	"log"
	"time"

	pb "grpc-hello/first_proto"

	"google.golang.org/grpc"
)

func main() {
	// подключаемся к серверу
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	c := pb.NewGreeterClient(conn)

	// таймаут контекста
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// вызываем метод SayHello
	r, err := c.SayHello(ctx, &pb.HelloRequest{Name: "Asem", Surname: "Umarova", Age: 20})
	if err != nil {

		log.Fatalf("could not greet: %v", err)
	}
	log.Printf("Greeting: %s", r.GetMessage())

	r2, err := c.SayBye(ctx, &pb.ByeRequest{Name: "Asem", Surname: "Umarova", Age: 20})
	if err != nil {
		log.Fatalf("could not say bye: %v", err)
	}
	log.Printf("Bye: %s", r2.GetMessage())

	stream, err := c.StreamGreetings(ctx, &pb.HelloRequest{Name: "Denis", Surname: "Muratbayev", Age: 22})
	if err != nil {
		log.Fatalf("error while calling StreamGreetings: %v", err)
	}
	for {
		res, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("error while receiving: %v", err)
		}
		log.Printf("Stream recv : %v", res.GetMessage())
	}
}
