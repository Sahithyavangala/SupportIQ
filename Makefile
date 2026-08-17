.PHONY: run build test fmt vet ai-service docker-up docker-down

run:
	go run ./cmd/server

build:
	go build -o bin/supportiq ./cmd/server

test:
	go test ./...

fmt:
	gofmt -l -w .

vet:
	go vet ./...

ai-service:
	cd ai-service && uvicorn main:app --port 9000 --reload

docker-up:
	docker compose up --build

docker-down:
	docker compose down
