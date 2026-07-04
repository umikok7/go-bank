build:
	@go build -o bin/goBank

run: build
	@./bin/goBank

test:
	@go test -v ./...

docker-up:
	docker compose up -d

docker-down:
	docker compose down