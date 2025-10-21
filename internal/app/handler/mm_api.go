package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type mmUpdateInput struct {
	OrderID        uint   `json:"order_id" binding:"required"`
	ElectrolysisID uint   `json:"electrolysis_id" binding:"required"`
	Description    *string `json:"description"`
	Quantity       *int    `json:"quantity"`
	SortOrder      *int    `json:"sort_order"`
	IsPrimary      *bool   `json:"is_primary"`
}

func (h *Handler) UpdateMMByPairAPI(c *gin.Context) {
	var in mmUpdateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
		return
	}
	patch := map[string]interface{}{
		"description": in.Description,
		"quantity":    in.Quantity,
		"sort_order":  in.SortOrder,
		"is_primary":  in.IsPrimary,
	}
	if err := h.Repository.UpdateOrderToElectrByPair(in.OrderID, in.ElectrolysisID, patch); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) DeleteMMByPairAPI(c *gin.Context) {
	var in mmUpdateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
		return
	}
	if err := h.Repository.DeleteOrderToElectrByPair(in.OrderID, in.ElectrolysisID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
