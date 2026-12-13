PROTOC_GEN_GO_VERSION ?= v1.36.12
PROTOC_GEN_GO_GRPC_VERSION ?= v1.6.2
GRPCURL_VERSION ?= v1.9.4-0.20260526190126-2922de784bd0

.DEFAULT_GOAL := help

.PHONY: help tools generate build test vet fmt check \
	run-server run-client run-count run-average run-calculate-many run-messages \
	grpcurl-list grpcurl-describe grpcurl-call clean

help: ## Show the available targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

tools: ## Install protoc-gen-go, protoc-gen-go-grpc and grpcurl (install protoc itself with your package manager)
	go install google.golang.org/protobuf/cmd/protoc-gen-go@$(PROTOC_GEN_GO_VERSION)
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@$(PROTOC_GEN_GO_GRPC_VERSION)
	go install github.com/fullstorydev/grpcurl/cmd/grpcurl@$(GRPCURL_VERSION)

generate: ## Regenerate the Go code in gen/ from proto/math/v1/math.proto
	protoc -I proto \
		--go_out=. --go_opt=module=github.com/joefazee/grpcmath \
		--go-grpc_out=. --go-grpc_opt=module=github.com/joefazee/grpcmath \
		proto/math/v1/math.proto

build: ## Build every program into bin/
	go build -o bin/ ./cmd/...

test: ## Run the tests
	go test ./...

vet: ## Run go vet
	go vet ./...

fmt: ## Format the hand-written Go code (gen/ is left to protoc)
	gofmt -w cmd internal

check: vet test ## Run go vet and the tests

run-server: ## Start the gRPC server on 127.0.0.1:9000 (Ctrl+C stops it gracefully)
	go run ./cmd/server

run-client: ## Call Calculate, including the error cases and a deadline
	go run ./cmd/client

run-count: ## Call Count (server streaming)
	go run ./cmd/count

run-average: ## Call Average (client streaming)
	go run ./cmd/average

run-calculate-many: ## Call CalculateMany (bidirectional streaming)
	go run ./cmd/calculate-many

run-messages: ## Encode a message as protobuf and JSON (no server needed)
	go run ./cmd/messages

grpcurl-list: ## List the services on the running server
	grpcurl -plaintext 127.0.0.1:9000 list

grpcurl-describe: ## Describe MathService on the running server
	grpcurl -plaintext 127.0.0.1:9000 describe math.v1.MathService

grpcurl-call: ## Call Calculate on the running server with grpcurl
	grpcurl -plaintext -d '{"operation": "OPERATION_ADD", "a": 10, "b": 20}' 127.0.0.1:9000 math.v1.MathService/Calculate

clean: ## Remove built programs
	rm -rf bin
