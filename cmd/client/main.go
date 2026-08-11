package main

import (
	"context"
	"fmt"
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
	for operation := mathv1.Operation_OPERATION_ADD; operation <= mathv1.Operation_OPERATION_DIVIDE; operation++ {
		response, err := client.Calculate(ctx, &mathv1.CalculateRequest{
			Operation: operation,
			A:         20,
			B:         5,
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s = %d\n", operation, response.GetResult())
	}
}
