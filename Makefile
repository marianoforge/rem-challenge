include .env
export

.PHONY: db server web down

db:
	docker compose up db -d

server:
	cd server && go run ./cmd/server

web:
	cd web && npm start

down:
	docker compose down
