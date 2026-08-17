package main

import (
	"context"
	"fmt"
	"log"
	"time"

	mathv1 "github.com/joefazee/grpcmath/gen/math/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func main() {
	conn, err := grpc.NewClient("127.0.0.1:9000",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	client := mathv1.NewMathServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	stream, err := client.Average(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, value := range []float64{10, 20, 30} {
		if err := stream.Send(&mathv1.Number{Value: value}); err != nil {
			log.Fatal(err)
		}
	}
	response, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("average:", response.GetResult())

	empty, _ := client.Average(ctx)
	_, err = empty.CloseAndRecv()
	fmt.Println("empty:", status.Code(err))
}
