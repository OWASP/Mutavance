.PHONY: build test vet fmt fmt-check check

build:
	go build -o policy-mutation-test ./cmd/policy-mutation-test

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed:"; gofmt -l .; exit 1)

check: fmt-check vet test
