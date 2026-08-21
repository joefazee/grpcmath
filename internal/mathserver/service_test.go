package mathserver_test

import (
	"context"
	"io"
	"net"
	"testing"

	mathv1 "github.com/joefazee/grpcmath/gen/math/v1"
	"github.com/joefazee/grpcmath/internal/mathserver"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func newClient(t *testing.T) mathv1.MathServiceClient {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	mathv1.RegisterMathServiceServer(server, &mathserver.Service{})
	go server.Serve(listener)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		conn.Close()
		server.Stop()
		listener.Close()
	})
	return mathv1.NewMathServiceClient(conn)
}

func TestCalculate(t *testing.T) {
	client := newClient(t)
	response, err := client.Calculate(context.Background(), &mathv1.CalculateRequest{
		Operation: mathv1.Operation_OPERATION_ADD,
		A:         10,
		B:         20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.GetResult() != 30 {
		t.Fatalf("got %d, want 30", response.GetResult())
	}
}

func TestCalculateError(t *testing.T) {
	client := newClient(t)
	_, err := client.Calculate(context.Background(), &mathv1.CalculateRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("got %v, want InvalidArgument", err)
	}
}

func TestCount(t *testing.T) {
	client := newClient(t)
	stream, err := client.Count(context.Background(), &mathv1.CountRequest{End: 3})
	if err != nil {
		t.Fatal(err)
	}
	for want := int32(1); want <= 3; want++ {
		response, err := stream.Recv()
		if err != nil || response.GetNumber() != want {
			t.Fatalf("got (%v, %v), want (%d, nil)", response, err, want)
		}
	}
	if _, err := stream.Recv(); err != io.EOF {
		t.Fatalf("got %v, want EOF", err)
	}
}

func TestCountCancellation(t *testing.T) {
	client := newClient(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	stream, err := client.Count(ctx, &mathv1.CountRequest{End: 100})
	if err == nil {
		_, err = stream.Recv()
	}
	if status.Code(err) != codes.Canceled {
		t.Fatalf("got %v, want Canceled", err)
	}
}
