package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	mathv1 "github.com/joefazee/grpcmath/gen/math/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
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
	stream, err := client.CalculateMany(ctx)
	if err != nil {
		log.Fatal(err)
	}

	sent := make(chan error, 1)
	go func() {
		for _, operation := range []mathv1.Operation{
			mathv1.Operation_OPERATION_ADD,
			mathv1.Operation_OPERATION_MULTIPLY,
			mathv1.Operation_OPERATION_SUBTRACT,
		} {
			if err := stream.Send(&mathv1.CalculateRequest{Operation: operation, A: 10, B: 2}); err != nil {
				sent <- err
				return
			}
		}
		sent <- stream.CloseSend()
	}()

	for {
		response, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(response.GetResult())
	}
	if err := <-sent; err != nil {
		log.Fatal(err)
	}
}
