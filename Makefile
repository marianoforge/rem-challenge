include .env
export

.PHONY: db server web up down build

db:
	docker compose up db -d

server:
	cd server && go run ./cmd/server

web:
	cd web && npm start

up:
	PUBLIC_BASE_URL=http://localhost docker compose up --build

build:
	PUBLIC_BASE_URL=http://localhost docker compose build

down:
	docker compose down
