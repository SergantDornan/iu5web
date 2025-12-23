start:
	docker compose -f minio/docker-compose.yml up -d --build
	docker compose up -d --build
	go run cmd/migrate/main.go
	go run cmd/RIP/main.go

stop:
	@./kill
	@docker compose down
	@docker compose -f minio/docker-compose.yml down

restart:
	@./kill
	@docker compose down
	@docker compose -f minio/docker-compose.yml down
	@docker compose up -d --build
	@docker compose -f minio/docker-compose.yml up -d --build
	@go run cmd/migrate/main.go
	@go run cmd/RIP/main.go

start-docker:
	@docker compose up -d --build

restart-docker:
	@docker compose down -v
	@docker compose up -d --build

stop-docker:
	@docker compose down -v
	

fill-db:
	@go run cmd/migrate/main.go
	@psql -h localhost -p 5433 -U root -d electrolysis -f build/fill_db.sql

clear-db:
	@go run cmd/migrate/main.go
	@psql -h localhost -p 5433 -U root -d electrolysis -f build/clear_db.sql

migrate:
	@go run cmd/migrate/main.go

connect-to-db:
	psql -h localhost -p 5433 -U root -d electrolysis

swagger:
	rm -rf ./docs
	/home/sergantdornan/go/bin/swag init -g cmd/RIP/main.go

kill-port:
	@./kill