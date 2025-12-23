package handler

import (
	"RIP/internal/app/ds"
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// GET /api/order/cart
func (h *Handler) GetCartBadge(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		h.errorHandler(c, http.StatusUnauthorized, err)
		return
	}

	draft, err := h.Repository.GetDraftOrder(userID)
	if err != nil {
		c.JSON(http.StatusOK, ds.CartBadgeDTO{OrderID: nil, Count: 0})
		return
	}

	fullOrder, err := h.Repository.GetOrderWithElectrolysis(draft.ID)
	if err != nil {
		logrus.Error("Error getting order with electrolysis:", err)
		c.JSON(http.StatusOK, ds.CartBadgeDTO{OrderID: nil, Count: 0})
		return
	}

	c.JSON(http.StatusOK, ds.CartBadgeDTO{
		OrderID: &fullOrder.ID,
		Count:   len(fullOrder.ElectrLink),
	})
}

// GET /api/order
func (h *Handler) ListOrder(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		h.errorHandler(c, http.StatusUnauthorized, err)
		return
	}
	isModerator := isUserModerator(c)

	status := c.Query("status")
	from := c.Query("from")
	to := c.Query("to")

	orderList, err := h.Repository.OrderListFiltered(userID, isModerator, status, from, to)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, orderList)
}

// GET /api/order/:id
func (h *Handler) GetOrder(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	order, err := h.Repository.GetOrderWithElectrolysis(uint(id))
	if err != nil {
		h.errorHandler(c, http.StatusNotFound, err)
		return
	}

	var electrolysis []ds.ElectrolysisInOrderDTO
	for _, link := range order.ElectrLink {
		electrolysis = append(electrolysis, ds.ElectrolysisInOrderDTO{
			ElectrolysisID:      link.ElectrolysisID,
			Title:               link.Electrolysis.Title,
			Text:                link.Electrolysis.Text,
			ImageURL:            link.Electrolysis.ImageURL,
			BaseTime:            link.Electrolysis.BaseTime,
			BaseVoltage:         link.Electrolysis.BaseVoltage,
			MaterialCoefficient: link.Electrolysis.MaterialCoefficient,
			Description:         link.Description,
			Quantity:            link.Quantity,
			SortOrder:           link.SortOrder,
			IsPrimary:           link.IsPrimary,
		})
	}

	orderDTO := ds.ElectrOrderDTO{
		ID:                order.ID,
		Status:            order.Status,
		CreationDate:      order.CreationDate,
		FormationDate:     order.FormationDate,
		CompletionDate:    order.CompletionDate,
		CreatorID:         order.CreatorID,
		ModeratorID:       order.ModeratorID,
		Email:             order.Email,
		Charge:            order.Charge,
		Temperature:       order.Temperature,
		ElectrolysisTime:  order.ElectrolysisTime,
		Voltage:           order.Voltage,
		AcidicSolution:    order.AcidicSolution,
		Stirring:          order.Stirring,
		ElectrodeDistance: order.ElectrodeDistance,
		CalculatedValue:   order.CalculatedValue,
		ElectrLinks:       electrolysis,
	}

	c.JSON(http.StatusOK, orderDTO)
}

// PUT /api/order/:id
func (h *Handler) UpdateOrder(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	var req ds.ElectrOrderUpdateRequest
	if err := c.BindJSON(&req); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	if err := h.Repository.UpdateOrderUserFields(uint(id), req); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusNoContent, gin.H{"message": "updated"})
}

// PUT /api/order/:id/form
func (h *Handler) FormOrder(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		h.errorHandler(c, http.StatusUnauthorized, err)
		return
	}

	if err := h.Repository.FormOrder(uint(id), userID); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	c.JSON(http.StatusNoContent, gin.H{"message": "formed"})
}

// PUT /api/order/:id/resolve
func (h *Handler) ResolveOrder(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	var req ds.ElectrOrderResolveRequest
	if err := c.BindJSON(&req); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		h.errorHandler(c, http.StatusUnauthorized, err)
		return
	}
	moderatorID := uint(userID)

	if err := h.Repository.ResolveOrder(uint(id), moderatorID, req.Action); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	// !!! АСИНХРОННЫЙ ВЫЗОВ DJANGO !!!
	if req.Action == "complete" {
		go func(orderID int) {
			// URL вашего запущенного Django сервиса
			djangoUrl := "http://localhost:8000/api/calculate/"
			
			requestBody, _ := json.Marshal(map[string]interface{}{
				"order_id": orderID,
			})

			// Отправляем POST запрос без ожидания (fire and forget)
			resp, err := http.Post(djangoUrl, "application/json", bytes.NewBuffer(requestBody))
			if err != nil {
				logrus.Errorf("Django service call failed: %v", err)
				return
			}
			defer resp.Body.Close()
			logrus.Infof("Called Django service for order %d. Response: %s", orderID, resp.Status)
		}(id)
	}

	c.JSON(http.StatusNoContent, gin.H{"message": "resolved"})
}

// !!! НОВЫЙ МЕТОД: CALLBACK ОТ DJANGO !!!
// PUT /api/order/:id/result
func (h *Handler) UpdateOrderResult(c *gin.Context) {
	// Простая защита токеном
	token := c.GetHeader("Internal-Auth")
	if token != "secret_token_12345678" {
		h.errorHandler(c, http.StatusForbidden, errors.New("invalid internal token"))
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	var req ds.AsyncResultDTO
	if err := c.BindJSON(&req); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	if err := h.Repository.UpdateCalculatedValue(uint(id), req.CalculatedValue); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	logrus.Infof("Successfully updated order %d with calculated value: %f", id, req.CalculatedValue)
	c.Status(http.StatusOK)
}

// DELETE /api/order/:id
func (h *Handler) DeleteOrder(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	if err := h.Repository.LogicallyDeleteOrder(uint(id)); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusNoContent, gin.H{"message": "deleted"})
}

// DELETE /api/order/:id/electrolysis/:electrolysis_id
func (h *Handler) RemoveElectrolysisFromOrder(c *gin.Context) {
	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	electrolysisID, err := strconv.Atoi(c.Param("electrolysis_id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	if err := h.Repository.RemoveElectrolysisFromOrder(uint(orderID), uint(electrolysisID)); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	c.JSON(http.StatusNoContent, gin.H{"message": "removed"})
}

// PUT /api/order/:id/electrolysis/:electrolysis_id
func (h *Handler) UpdateMM(c *gin.Context) {
	orderID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}
	electrolysisID, err := strconv.Atoi(c.Param("electrolysis_id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	var req ds.OrderToElectrUpdateRequest
	if err := c.BindJSON(&req); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	updateData := ds.OrderToElectr{
		Description: req.Description,
		Quantity:    req.Quantity,
		SortOrder:   req.SortOrder,
		IsPrimary:   req.IsPrimary,
	}

	if err := h.Repository.UpdateMM(uint(orderID), uint(electrolysisID), updateData); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	c.JSON(http.StatusNoContent, gin.H{"message": "updated"})
}
