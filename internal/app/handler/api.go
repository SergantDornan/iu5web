package handler

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func (h *Handler) RegisterAPI(router *gin.Engine) {
	api := router.Group("/api")
	{
		// Маршруты из api.go
		api.GET("/electrolysis", h.GetElectrolysisListAPI)
		api.GET("/electrolysis/:id", h.GetElectrolysisByIDAPI)
		api.POST("/electrolysis", h.CreateElectrolysisAPI)
		api.PUT("/electrolysis/:id", h.UpdateElectrolysisAPI)
		api.DELETE("/electrolysis/:id", h.DeleteElectrolysisAPI)
		api.POST("/electrolysis/:id/image", h.UploadElectrolysisImageAPI)
		api.POST("/electrolysis/:id/add-to-draft", h.AddElectrolysisToDraftAPI)

		api.GET("/orders/cart", h.GetOrderCartAPI)
		api.GET("/orders", h.GetOrderListAPI)
		api.GET("/orders/:id", h.GetOrderByIDAPI)
		api.PUT("/orders/:id", h.UpdateOrderAPI)
		api.PUT("/orders/:id/submit", h.SubmitOrderAPI)
		api.PUT("/orders/:id/complete", h.CompleteOrderAPI)
		api.PUT("/orders/:id/reject", h.RejectOrderAPI)
		api.DELETE("/orders/:id", h.DeleteOrderAPI)

		// Маршруты из handler.go, которые были дублированы
		api.PUT("/ordertoelectr/:id", h.UpdateOrderToElectrAPI)
		api.DELETE("/ordertoelectr/:id", h.DeleteOrderToElectrAPI)

		// Маршруты для пользователей и аутентификации
		api.POST("/users/register", h.RegisterUserAPI)
		api.GET("/users/me", h.GetMeAPI)
		api.PUT("/users/me", h.UpdateMeAPI)
		api.POST("/auth/login", h.LoginAPI)
		api.POST("/auth/logout", h.LogoutAPI)
		
		// Маршруты из mmapi.go (PK)
		api.PUT("/mm", h.UpdateMMByPairAPI)
		api.DELETE("/mm", h.DeleteMMByPairAPI)

		// Health Check
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})
	}
}
