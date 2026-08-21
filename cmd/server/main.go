package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"

	mathv1 "github.com/joefazee/grpcmath/gen/math/v1"
	"github.com/joefazee/grpcmath/internal/mathserver"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthv1 "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	listener, err := net.Listen("tcp", "127.0.0.1:9000")
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer(grpc.UnaryInterceptor(logCall))
	mathv1.RegisterMathServiceServer(server, &mathserver.Service{})
	healthServer := health.NewServer()
	healthv1.RegisterHealthServer(server, healthServer)
	healthServer.SetServingStatus("", healthv1.HealthCheckResponse_SERVING)
	reflection.Register(server)
	go func() {
		<-ctx.Done()
		healthServer.SetServingStatus("", healthv1.HealthCheckResponse_NOT_SERVING)
		server.GracefulStop()
	}()

	log.Println("listening on", listener.Addr())
	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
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
