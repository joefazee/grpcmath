package main

import (
	"fmt"

	mathv1 "github.com/joefazee/grpcmath/gen/math/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func main() {
	request := &mathv1.CalculateRequest{
		Operation: mathv1.Operation_OPERATION_ADD,
		A:         10,
		B:         20,
	}

	wire, err := proto.Marshal(request)
	if err != nil {
		panic(err)
	}
	var decoded mathv1.CalculateRequest
	if err := proto.Unmarshal(wire, &decoded); err != nil {
		panic(err)
	}

	jsonData, err := protojson.Marshal(request)
	if err != nil {
		panic(err)
	}
	fmt.Printf("protobuf (%d bytes): %x\n", len(wire), wire)
	fmt.Printf("JSON (%d bytes): %s\n", len(jsonData), jsonData)
	fmt.Println("decoded:", decoded.GetOperation(), decoded.GetA(), decoded.GetB())
}
