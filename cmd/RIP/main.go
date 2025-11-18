package main

import (
	"RIP/internal/app/config"
	"RIP/internal/app/dsn"
	"RIP/internal/app/handler"
	"RIP/internal/app/redis"
	"RIP/internal/app/repository"
	"RIP/internal/pkg"
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func main() {
	router := gin.Default()
	
	// Загружаем конфиг
	conf, err := config.NewConfig()
	if err != nil {
		logrus.Fatalf("error loading config: %v", err)
	}
	
	// Инициализируем базу данных
	postgresString := dsn.FromEnv()
	fmt.Println(postgresString)

	rep, errRep := repository.New(postgresString)
	if errRep != nil {
		logrus.Fatalf("error initializing repository: %v", errRep)
	}
	
	// Инициализируем Redis
	ctx := context.Background()
	redisClient, errRedis := redis.New(ctx, conf.Redis)
	if errRedis != nil {
		logrus.Fatalf("error initializing redis: %v", errRedis)
	}
	defer redisClient.Close()
	
	// Создаем handler с Redis и JWT конфигом
	hand := handler.NewHandler(rep, redisClient, &conf.JWT)

	// Создаем приложение
	application := pkg.NewApp(conf, router, hand, rep, redisClient)
	
	// Запускаем приложение (маршруты регистрируются внутри RunApp)
	application.RunApp()
}