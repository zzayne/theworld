.PHONY: build test vet check
build:
	go build -trimpath -o bin/theworld ./cmd/theworld
test:
	go test -race -count=1 ./...
vet:
	go vet ./...
check: test vet build
