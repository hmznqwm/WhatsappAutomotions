APP_NAME := wa-auto
CMD_PATH := ./cmd/wa-auto

.PHONY: build run bot test vet fmt clean build-all

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/$(APP_NAME) $(CMD_PATH)

run:
	go run $(CMD_PATH)

bot:
	go run $(CMD_PATH) bot

test:
	go test -v ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

clean:
	rm -rf bin dist

build-all:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/$(APP_NAME)-linux-amd64 $(CMD_PATH)
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/$(APP_NAME)-linux-arm64 $(CMD_PATH)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/$(APP_NAME)-windows-amd64.exe $(CMD_PATH)
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/$(APP_NAME)-darwin-arm64 $(CMD_PATH)
