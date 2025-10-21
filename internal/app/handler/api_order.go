package handler

import (
    "net/http"
    "strconv"


    "github.com/gin-gonic/gin"
)

func (h *Handler) GetOrderCartAPI(c *gin.Context) {
    ord, err := h.Repository.GetDraftOrder(currentCreatorID())
    if err != nil || ord == nil {
        c.JSON(http.StatusOK, gin.H{"order_id": nil, "count": 0})
        return
    }
    cnt, _ := h.Repository.CountDraftItems(ord.ID)
    c.JSON(http.StatusOK, gin.H{"order_id": ord.ID, "count": cnt})
}

func (h *Handler) GetOrderListAPI(c *gin.Context) {
    status := c.Query("status")
    dateFrom := c.Query("date_from")
    dateTo := c.Query("date_to")
    orders, err := h.Repository.GetOrdersFiltered(status, dateFrom, dateTo)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }
    c.JSON(http.StatusOK, orders)
}

func (h *Handler) GetOrderByIDAPI(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    order, err := h.Repository.GetOrderWithElectrolysis(uint(id))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"status": "error", "description": err.Error()})
        return
    }
    c.JSON(http.StatusOK, order)
}

func (h *Handler) UpdateOrderAPI(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    var patch map[string]interface{}
    if err := c.ShouldBindJSON(&patch); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
        return
    }
    if err := h.Repository.UpdateOrderDomainFields(uint(id), patch); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) SubmitOrderAPI(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    if err := h.Repository.SubmitOrder(uint(id)); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) CompleteOrderAPI(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    if err := h.Repository.CompleteOrder(uint(id), currentModeratorID()); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) RejectOrderAPI(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    if err := h.Repository.RejectOrder(uint(id), currentModeratorID()); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) DeleteOrderAPI(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    if err := h.Repository.LogicalDeleteOrder(uint(id)); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "description": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
