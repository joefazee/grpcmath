.PHONY: generate test

generate:
	protoc -I proto \
		--go_out=. --go_opt=module=github.com/joefazee/grpcmath \
		--go-grpc_out=. --go-grpc_opt=module=github.com/joefazee/grpcmath \
		proto/math/v1/math.proto

test:
	go test ./...
