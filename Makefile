estart:
	@./kill
	@docker-compose down
	@docker-compose up -d --build
	@export $(cat .env | xargs) && go run ./main.go

run:
	@docker-compose up -d --build
	@export $(cat .env | xargs) && go run ./main.go

start-docker:
	@docker-compose up -d --build

restart-docker:
	@docker-compose down
	@docker-compose up -d --build

stop:
	@./kill
	@docker-compose down
	
kill-port:
	@./kill
