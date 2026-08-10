package main

import (
	"fmt"

	mathv1 "github.com/joefazee/grpcmath/gen/math/v1"
)

func main() {
	request := &mathv1.CalculateRequest{
		Operation: mathv1.Operation_OPERATION_ADD,
		A:         10,
		B:         20,
	}

	fmt.Println(request.GetOperation(), request.GetA(), request.GetB())
}
