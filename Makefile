.PHONY: build check

build:
	go build -trimpath -o bin/mack ./app

check:
	@test -z "$$(gofmt -l .)" || { echo "gofmt needed:"; gofmt -l .; exit 1; }
	go vet ./...
	go test ./...
	go run ./app validate
