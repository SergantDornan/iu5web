package handler

import (
	"RIP/internal/app/config"
	"RIP/internal/app/redis"
	"RIP/internal/app/repository"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	Repository *repository.Repository
	Redis      *redis.Client
	JWTConfig  *config.JWTConfig
}

func NewHandler(r *repository.Repository, redisClient *redis.Client, jwtConfig *config.JWTConfig) *Handler {
	return &Handler{
		Repository: r,
		Redis:      redisClient,
		JWTConfig:  jwtConfig,
	}
}

func (h *Handler) RegisterAPI(r *gin.RouterGroup) {

	// Доступны всем (без авторизации)
	r.POST("/users", h.Register)
	r.POST("/auth/login", h.Login)
	r.GET("/electrolysis", h.GetElectrolysis)
	r.GET("/electrolysis/:id", h.GetElectrolysisByID)

	// !!! НОВЫЙ МАРШРУТ ДЛЯ DJANGO !!!
	r.PUT("/order/:id/result", h.UpdateOrderResult)

	// Эндпоинты, доступные только авторизованным пользователям
	auth := r.Group("/")
	auth.Use(h.AuthMiddleware)
	{
		// Пользователи
		auth.POST("/auth/logout", h.Logout)
		auth.GET("/users/:id", h.GetUserData)
		auth.PUT("/users/:id", h.UpdateUserData)

		// Заявки
		auth.POST("/order/draft/electrolysis/:electrolysis_id", h.AddElectrolysisToDraft)
		auth.GET("/order/cart", h.GetCartBadge)
		auth.GET("/order", h.ListOrder)
		auth.GET("/order/:id", h.GetOrder)
		auth.PUT("/order/:id", h.UpdateOrder)
		auth.PUT("/order/:id/form", h.FormOrder)
		auth.DELETE("/order/:id", h.DeleteOrder)
		auth.DELETE("/order/:id/electrolysis/:electrolysis_id", h.RemoveElectrolysisFromOrder)
		auth.PUT("/order/:id/electrolysis/:electrolysis_id", h.UpdateMM)
	}

	// Эндпоинты, доступные только модераторам
	moderator := r.Group("/")
	moderator.Use(h.AuthMiddleware, h.ModeratorMiddleware)
	{
		// Управление электролизами (создание, изменение, удаление)
		moderator.POST("/electrolysis", h.CreateElectrolysis)
		moderator.PUT("/electrolysis/:id", h.UpdateElectrolysis)
		moderator.DELETE("/electrolysis/:id", h.DeleteElectrolysis)
		moderator.POST("/electrolysis/:id/image", h.UploadElectrolysisImage)

		// Управление заявками (завершение/отклонение)
		moderator.PUT("/order/:id/resolve", h.ResolveOrder)
	}
}

func (h *Handler) errorHandler(ctx *gin.Context, errorStatusCode int, err error) {
	logrus.Error(err.Error())
	ctx.JSON(errorStatusCode, gin.H{
		"status":      "error",
		"description": err.Error(),
	})
}
