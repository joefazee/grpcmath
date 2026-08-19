package main

import (
	"context"
	"log"
	"net"

	mathv1 "github.com/joefazee/grpcmath/gen/math/v1"
	"github.com/joefazee/grpcmath/internal/mathserver"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
)

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:9000")
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer(grpc.UnaryInterceptor(logCall))
	mathv1.RegisterMathServiceServer(server, &mathserver.Service{})
	reflection.Register(server)
	log.Println("listening on", listener.Addr())
	log.Fatal(server.Serve(listener))
}

func logCall(ctx context.Context, request any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	log.Printf("request-id=%s method=%s", first(md.Get("request-id")), info.FullMethod)
	return handler(ctx, request)
}

func first(values []string) string {
	if len(values) == 0 {
		return "unknown"
	}
	return values[0]
}
