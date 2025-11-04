package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h Handler) RegisterAPI(router *gin.Engine) {
	api := router.Group("/api")

	// Electrolysis domain (без изменений)
	api.GET("/electrolysis", h.GetElectrolysisListAPI)
	api.GET("/electrolysis/:id", h.GetElectrolysisByIDAPI)
	api.POST("/electrolysis", h.CreateElectrolysisAPI)
	api.PUT("/electrolysis/:id", h.UpdateElectrolysisAPI)
	api.DELETE("/electrolysis/:id", h.DeleteElectrolysisAPI)
	api.POST("/electrolysis/:id/image", h.UploadElectrolysisImageAPI)
	api.POST("/electrolysis/:id/add-to-draft", h.AddElectrolysisToDraftAPI)

	// Orders domain -> ElectrOrders (замена префикса маршрутов)
	api.GET("/ElectrOrders/cart", h.GetOrderCartAPI)
	api.GET("/ElectrOrders", h.GetOrderListAPI)
	api.GET("/ElectrOrders/:id", h.GetOrderByIDAPI)
	api.PUT("/ElectrOrders/:id", h.UpdateOrderAPI)
	api.PUT("/ElectrOrders/:id/submit", h.SubmitOrderAPI)
	api.PUT("/ElectrOrders/:id/complete", h.CompleteOrderAPI)
	api.PUT("/ElectrOrders/:id/reject", h.RejectOrderAPI)
	api.DELETE("/ElectrOrders/:id", h.DeleteOrderAPI)

	// m-m domain (без изменений)
	api.PUT("/mm", h.UpdateMMByPairAPI)
	api.DELETE("/mm", h.DeleteMMByPairAPI)

	// ordertoelectr (без изменений)
	api.PUT("/ordertoelectr/:id", h.UpdateOrderToElectrAPI)
	api.DELETE("/ordertoelectr/:id", h.DeleteOrderToElectrAPI)

	// users/auth (без изменений)
	api.POST("/users/register", h.RegisterUserAPI)
	api.GET("/users/me", h.GetMeAPI)
	api.PUT("/users/me", h.UpdateMeAPI)
	api.POST("/auth/login", h.LoginAPI)
	api.POST("/auth/logout", h.LogoutAPI)

	// Health (без изменений)
	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}
