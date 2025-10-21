package handler

import (
    "net/http"
    "strconv"
    "github.com/gin-gonic/gin"
    "RIP/internal/app/ds"
)

func (h *Handler) UpdateOrderToElectrAPI(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    var input ds.OrderToElectr
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
        return
    }
    input.ID = uint(id)
    if err := h.Repository.UpdateOrderToElectr(&input); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }
    c.JSON(http.StatusOK, input)
}

func (h *Handler) DeleteOrderToElectrAPI(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    if err := h.Repository.DeleteOrderToElectr(uint(id)); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
