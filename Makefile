restart:
	@./kill
	@sudo docker-compose -f ./minio/docker-compose.yml down
	@sudo docker-compose -f ./minio/docker-compose.yml up -d --build
	@go run ./main.go

run:
	@sudo docker-compose -f ./minio/docker-compose.yml up -d --build
	@go run ./main.go

start-docker:
	@sudo docker-compose -f ./minio/docker-compose.yml up -d --build

restart-docker:
	@sudo docker-compose -f ./minio/docker-compose.yml down
	@sudo docker-compose -f ./minio/docker-compose.yml up -d --build

kill-port:
	@./kill

stop:
	@./kill
	@sudo docker-compose -f ./minio/docker-compose.yml down