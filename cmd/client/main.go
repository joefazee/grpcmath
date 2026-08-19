package main

import (
	"context"
	"fmt"
	"log"
	"time"

	mathv1 "github.com/joefazee/grpcmath/gen/math/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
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
	ctx = metadata.AppendToOutgoingContext(ctx, "request-id", "req-1")
	for _, request := range []*mathv1.CalculateRequest{
		{Operation: mathv1.Operation_OPERATION_ADD, A: 20, B: 5},
		{Operation: mathv1.Operation_OPERATION_UNSPECIFIED},
		{Operation: mathv1.Operation_OPERATION_DIVIDE, A: 20},
		{Operation: mathv1.Operation(99)},
	} {
		response, err := client.Calculate(ctx, request)
		if err != nil {
			problem := status.Convert(err)
			fmt.Printf("%s: %s: %s\n", request.GetOperation(), problem.Code(), problem.Message())
			continue
		}
		fmt.Printf("%s = %d\n", request.GetOperation(), response.GetResult())
	}

	deadline, cancelDeadline := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancelDeadline()
	_, err = client.Calculate(deadline, &mathv1.CalculateRequest{Note: new("wait")})
	fmt.Println("slow call:", status.Code(err))
}
