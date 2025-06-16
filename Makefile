lint:
	golangci-lint run

build:
	go build -o rsk-go-cli bin/main.go

run:
	go run main.go