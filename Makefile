APP_NAME := dst-api

.PHONY: all swagger build run clean

all: swagger build

swagger:
	swag init

build:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o $(APP_NAME)

run:
	go run main.go

clean:
	rm -rf $(APP_NAME) docs
