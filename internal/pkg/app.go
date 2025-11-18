package pkg

import (
   "RIP/internal/app/config"
   "RIP/internal/app/handler"
   "RIP/internal/app/redis"
   "RIP/internal/app/repository"
   "fmt"

   "github.com/gin-gonic/gin"
   "github.com/sirupsen/logrus"

   "RIP/docs"

   swaggerFiles "github.com/swaggo/files"
   ginSwagger "github.com/swaggo/gin-swagger"
)

type Application struct {
   Config     *config.Config
   Router     *gin.Engine
   Handler    *handler.Handler
   Repository *repository.Repository
   Redis      *redis.Client
}

func NewApp(c *config.Config, r *gin.Engine, h *handler.Handler, repo *repository.Repository, redisClient *redis.Client) *Application {
   return &Application{
      Config:     c,
      Router:     r,
      Handler:    h,
      Repository: repo,
      Redis:      redisClient,
   }
}

func (a *Application) RunApp() {
   logrus.Info("Server start up")


   docs.SwaggerInfo.BasePath = "/api"
   // Регистрируем Swagger
   a.Router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

   // Регистрируем API маршруты ОДИН РАЗ
   api := a.Router.Group("/api")
   a.Handler.RegisterAPI(api)

   serverAddress := fmt.Sprintf("%s:%d", a.Config.ServiceHost, a.Config.ServicePort)
   if err := a.Router.Run(serverAddress); err != nil {
      logrus.Fatal(err)
   }
   logrus.Info("Server down")
}