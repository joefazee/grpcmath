package main

import (
	"log"
	"net"

	mathv1 "github.com/joefazee/grpcmath/gen/math/v1"
	"github.com/joefazee/grpcmath/internal/mathserver"
	"google.golang.org/grpc"
)

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:9000")
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()
	mathv1.RegisterMathServiceServer(server, &mathserver.Service{})
	log.Println("listening on", listener.Addr())
	log.Fatal(server.Serve(listener))
}
