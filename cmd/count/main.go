package main

import (
	"context"
	"fmt"
	"io"
	"log"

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

	count(client, 3, 0)
	count(client, 10, 3)
}

func count(client mathv1.MathServiceClient, end, stopAt int32) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stream, err := client.Count(ctx, &mathv1.CountRequest{End: end})
	if err != nil {
		log.Fatal(err)
	}

	for {
		response, err := stream.Recv()
		if err == io.EOF {
			fmt.Println("done")
			return
		}
		if err != nil {
			fmt.Println(status.Code(err))
			return
		}
		fmt.Println(response.GetNumber())
		if response.GetNumber() == stopAt {
			cancel()
			fmt.Println("canceled")
			return
		}
	}
}
