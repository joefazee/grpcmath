package mathserver

import (
	"context"
	"fmt"

	mathv1 "github.com/joefazee/grpcmath/gen/math/v1"
)

type Service struct {
	mathv1.UnimplementedMathServiceServer
}

var _ mathv1.MathServiceServer = (*Service)(nil)

func (s *Service) Calculate(_ context.Context, request *mathv1.CalculateRequest) (*mathv1.CalculateResponse, error) {
	var result int64
	switch request.GetOperation() {
	case mathv1.Operation_OPERATION_ADD:
		result = request.GetA() + request.GetB()
	case mathv1.Operation_OPERATION_SUBTRACT:
		result = request.GetA() - request.GetB()
	case mathv1.Operation_OPERATION_MULTIPLY:
		result = request.GetA() * request.GetB()
	case mathv1.Operation_OPERATION_DIVIDE:
		if request.GetB() == 0 {
			return nil, fmt.Errorf("division by zero")
		}
		result = request.GetA() / request.GetB()
	default:
		return nil, fmt.Errorf("unsupported operation %s", request.GetOperation())
	}
	return &mathv1.CalculateResponse{Result: result}, nil
}
