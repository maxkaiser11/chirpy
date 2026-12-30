include .env
export

.PHONY: run dev build test fmt vet check tidy generate psql migrate-up migrate-down migrate-status

run:
	go run ./cmd/api/
dev:
	air
build:
	go build -o bin/chirpy ./cmd/api/
test:
	go test ./... -v
fmt:
	gofmt -l -w .
vet:
	go vet ./...
check: fmt vet test
tidy:
	go mod tidy
generate:
	sqlc generate
psql:
	docker exec -it postgres18 psql "postgres://postgres:postgres@localhost:5432/chirpy"
migrate-up:
	goose -dir sql/schema postgres "$(DB_URL)" up
migrate-down:
	goose -dir sql/schema postgres "$(DB_URL)" down
migrate-status:
	goose -dir sql/schema postgres "$(DB_URL)" status
