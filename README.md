# grpcmath

Code for the Introduction to gRPC section of the Go course.

## Requirements

- Go 1.27+
- `protoc`, only to regenerate `gen/`

## Run

```bash
make run-server
```

In another terminal:

```bash
make run-client
```

On `main`, run `make` to see all targets.

## Branches

`main` has the finished code.
Each lecture has its own branch, for example `13-server-streaming`.
