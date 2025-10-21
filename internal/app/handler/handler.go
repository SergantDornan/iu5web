package handler

import (
	"RIP/internal/app/repository"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

const hardcodedUserID = 1

type Handler struct {
	Repository *repository.Repository
}

func NewHandler(r *repository.Repository) *Handler {
	return &Handler{
		Repository: r,
	}
}

func (h *Handler) RegisterHandler(router *gin.Engine) {
	// Страница со всеми услугами
	router.GET("/EL", h.GetAllElectrolysis)
	
	// Страница отдельной услуги
	router.GET("/electrCard/:id",h.GetElectrolysisByID)

	// Добавление услуги в текущую заявку (черновик)
	router.POST("/order/add/:electr_id",h.AddElectrolysisToOrder)

	// Просмотр текущей заявки
	router.GET("/ElectrolisysOrder/:order_id",h.GetOrder)

	// Логическое удаление заявки
	router.POST("/ElectrolisysOrder/:order_id/delete", h.DeleteOrder)
}

func (h *Handler) RegisterStatic(router *gin.Engine) {
	router.LoadHTMLGlob("templates/*")
	router.Static("/resources","./resources")
}

func (h *Handler) errorHandler(ctx *gin.Context, errorStatusCode int, err error) {
	logrus.Error(err.Error())
	ctx.JSON(errorStatusCode, gin.H{
		// Replace the non-breaking space with a regular space
		"status": "error", 
		"description": err.Error(),
	})
}
