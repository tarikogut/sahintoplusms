.PHONY: dev-backend dev-frontend build-backend build-frontend docker-up docker-down migrate seed test

dev-backend:
	cd backend && go run cmd/server/main.go

dev-frontend:
	cd frontend && npm run dev

build-backend:
	cd backend && go build -o bin/server cmd/server/main.go

build-frontend:
	cd frontend && npm run build

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

migrate:
	cd backend && go run cmd/server/main.go -migrate

seed:
	cd backend && go run cmd/server/main.go -seed

test:
	cd backend && go test ./...
