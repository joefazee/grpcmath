package mathserver

import mathv1 "github.com/joefazee/grpcmath/gen/math/v1"

type Service struct {
	mathv1.UnimplementedMathServiceServer
}

var _ mathv1.MathServiceServer = (*Service)(nil)
