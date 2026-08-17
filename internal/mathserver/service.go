package mathserver

import (
	"context"
	"io"

	mathv1 "github.com/joefazee/grpcmath/gen/math/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	mathv1.UnimplementedMathServiceServer
}

var _ mathv1.MathServiceServer = (*Service)(nil)

func (s *Service) Calculate(ctx context.Context, request *mathv1.CalculateRequest) (*mathv1.CalculateResponse, error) {
	if request.GetNote() == "wait" {
		<-ctx.Done()
		return nil, status.FromContextError(ctx.Err()).Err()
	}

	var result int64
	switch request.GetOperation() {
	case mathv1.Operation_OPERATION_UNSPECIFIED:
		return nil, status.Error(codes.InvalidArgument, "operation is required")
	case mathv1.Operation_OPERATION_ADD:
		result = request.GetA() + request.GetB()
	case mathv1.Operation_OPERATION_SUBTRACT:
		result = request.GetA() - request.GetB()
	case mathv1.Operation_OPERATION_MULTIPLY:
		result = request.GetA() * request.GetB()
	case mathv1.Operation_OPERATION_DIVIDE:
		if request.GetB() == 0 {
			return nil, status.Error(codes.InvalidArgument, "cannot divide by zero")
		}
		result = request.GetA() / request.GetB()
	default:
		return nil, status.Errorf(codes.Unimplemented, "unsupported operation %d", request.GetOperation())
	}
	return &mathv1.CalculateResponse{Result: result}, nil
}

func (s *Service) Count(request *mathv1.CountRequest, stream grpc.ServerStreamingServer[mathv1.CountResponse]) error {
	if request.GetEnd() < 1 {
		return status.Error(codes.InvalidArgument, "end must be positive")
	}
	for number := int32(1); number <= request.GetEnd(); number++ {
		if err := stream.Context().Err(); err != nil {
			return status.FromContextError(err).Err()
		}
		if err := stream.Send(&mathv1.CountResponse{Number: number}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Average(stream grpc.ClientStreamingServer[mathv1.Number, mathv1.AverageResponse]) error {
	var total float64
	var count int
	for {
		number, err := stream.Recv()
		if err == io.EOF {
			if count == 0 {
				return status.Error(codes.InvalidArgument, "send at least one number")
			}
			return stream.SendAndClose(&mathv1.AverageResponse{Result: total / float64(count)})
		}
		if err != nil {
			return err
		}
		total += number.GetValue()
		count++
	}
}

func (s *Service) CalculateMany(stream grpc.BidiStreamingServer[mathv1.CalculateRequest, mathv1.CalculateResponse]) error {
	for {
		request, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		response, err := s.Calculate(stream.Context(), request)
		if err != nil {
			return err
		}
		if err := stream.Send(response); err != nil {
			return err
		}
	}
}
