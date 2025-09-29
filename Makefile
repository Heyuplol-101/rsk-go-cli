lint:
	golangci-lint run

build:
	go build -o bin/rsk-go-cli main.go

run:
	go run main.go