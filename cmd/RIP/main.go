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

	// --- ДОБАВЛЕНО: CORS Middleware ---
	// Разрешаем запросы с фронтенда
	router.Use(func(c *gin.Context) {
    origin := c.Request.Header.Get("Origin")
    
    // Разрешаем ваш GitHub Pages и локальный фронт
    // Замените YOUR_GITHUB_USERNAME на ваш никнейм
    allowedOrigins := map[string]bool{
        "http://localhost:3000": true,
        "https://sergantdornan.github.io": true, 
    }

    if allowedOrigins[origin] {
        c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
    }

    c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
    c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
    c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")
    
    // !!! КРИТИЧНО ВАЖНО ДЛЯ GITHUB PAGES -> LOCALHOST !!!
    // Разрешает публичному сайту (https) стучаться в локальную сеть
    c.Writer.Header().Set("Access-Control-Allow-Private-Network", "true")

    if c.Request.Method == "OPTIONS" {
        c.AbortWithStatus(204)
        return
    }
    c.Next()
})
	// ----------------------------------

	// Загружаем конфиг
	conf, err := config.NewConfig()
	if err != nil {
		logrus.Fatalf("error loading config: %v", err)
	}

	// Инициализируем базу данных
	postgresString := dsn.FromEnv()
	fmt.Println("DSN:", postgresString) // Чуть улучшил лог для отладки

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
