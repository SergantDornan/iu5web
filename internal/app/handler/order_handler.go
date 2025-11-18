package handler

import (
	"RIP/internal/app/ds"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// GET /api/order/cart - иконка корзины

// GetCartBadge godoc
// @Summary      Получить информацию для иконки корзины (авторизованный пользователь)
// @Description  Возвращает ID черновика текущего пользователя и количество электролизов в нем.
// @Tags         order
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200 {object} ds.CartBadgeDTO
// @Failure      401 {object} map[string]string "Необходима авторизация"
// @Router       /order/cart [get]
func (h *Handler) GetCartBadge(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		h.errorHandler(c, http.StatusUnauthorized, err)
		return
	}

	draft, err := h.Repository.GetDraftOrder(userID)
	if err != nil {
		c.JSON(http.StatusOK, ds.CartBadgeDTO{
			OrderID: nil,
			Count:   0,
		})
		return
	}

	fullOrder, err := h.Repository.GetOrderWithElectrolysis(draft.ID)
	if err != nil {
		logrus.Error("Error getting order with electrolysis:", err)
		c.JSON(http.StatusOK, ds.CartBadgeDTO{
			OrderID: nil,
			Count:   0,
		})
		return
	}

	c.JSON(http.StatusOK, ds.CartBadgeDTO{
		OrderID: &fullOrder.ID,
		Count:   len(fullOrder.ElectrLink),
	})
}

// GET /api/order - список заявок с фильтрацией

// ListOrder godoc
// @Summary      Получить список заявок (авторизованный пользователь)
// @Description  Возвращает отфильтрованный список всех сформированных заявок (кроме черновиков и удаленных).
// @Tags         order
// @Produce      json
// @Security     ApiKeyAuth
// @Param        status query int false "Фильтр по статусу заявки"
// @Param        from query string false "Фильтр по дате 'от' (формат YYYY-MM-DD)"
// @Param        to query string false "Фильтр по дате 'до' (формат YYYY-MM-DD)"
// @Success      200 {array} ds.ElectrOrderDTO
// @Failure      401 {object} map[string]string "Необходима авторизация"
// @Router       /order [get]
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

// GET /api/order/:id - одна заявка с электролизами

// GetOrder godoc
// @Summary      Получить одну заявку по ID (авторизованный пользователь)
// @Description  Возвращает полную информацию о заявке, включая привязанные электролизы.
// @Tags         order
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id path int true "ID заявки"
// @Success      200 {object} ds.ElectrOrderDTO
// @Failure      401 {object} map[string]string "Необходима авторизация"
// @Failure      404 {object} map[string]string "Заявка не найдена"
// @Router       /order/{id} [get]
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

// PUT /api/order/:id - изменение полей заявки

// UpdateOrder godoc
// @Summary      Обновить данные заявки (авторизованный пользователь)
// @Description  Позволяет пользователю обновить поля своей заявки.
// @Tags         order
// @Accept       json
// @Security     ApiKeyAuth
// @Param        id path int true "ID заявки"
// @Param        updateData body ds.ElectrOrderUpdateRequest true "Данные для обновления"
// @Success      204 "No Content"
// @Failure      401 {object} map[string]string "Необходима авторизация"
// @Router       /order/{id} [put]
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

	c.JSON(http.StatusNoContent, gin.H{
		"message": "Данные заявки обновлены",
	})
}

// PUT /api/order/:id/form - сформировать заявку

// FormOrder godoc
// @Summary      Сформировать заявку (авторизованный пользователь)
// @Description  Переводит заявку из статуса "черновик" в "сформирована".
// @Tags         order
// @Security     ApiKeyAuth
// @Param        id path int true "ID заявки (черновика)"
// @Success      204 "No Content"
// @Failure      400 {object} map[string]string "Не все поля заполнены"
// @Failure      401 {object} map[string]string "Необходима авторизация"
// @Router       /order/{id}/form [put]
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

	c.JSON(http.StatusNoContent, gin.H{
		"message": "Заявка сформирована",
	})
}

// PUT /api/order/:id/resolve - завершить/отклонить заявку

// ResolveOrder godoc
// @Summary      Завершить или отклонить заявку (только модератор)
// @Description  Модератор завершает (с расчетом) или отклоняет заявку.
// @Tags         order
// @Accept       json
// @Security     ApiKeyAuth
// @Param        id path int true "ID заявки"
// @Param        action body ds.ElectrOrderResolveRequest true "Действие: 'complete' или 'reject'"
// @Success      204 "No Content"
// @Failure      401 {object} map[string]string "Необходима авторизация"
// @Failure      403 {object} map[string]string "Доступ запрещен"
// @Router       /order/{id}/resolve [put]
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

	c.JSON(http.StatusNoContent, gin.H{
		"message": "Заявка обработана модератором",
	})
}

// DELETE /api/order/:id - удаление заявки

// DeleteOrder godoc
// @Summary      Удалить заявку (авторизованный пользователь)
// @Description  Логически удаляет заявку, переводя ее в статус "удалена".
// @Tags         order
// @Security     ApiKeyAuth
// @Param        id path int true "ID заявки"
// @Success      204 "No Content"
// @Failure      401 {object} map[string]string "Необходима авторизация"
// @Router       /order/{id} [delete]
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

	c.JSON(http.StatusNoContent, gin.H{
		"message": "Заявка удалена",
	})
}

// DELETE /api/order/:id/electrolysis/:electrolysis_id - удаление электролиза из заявки

// RemoveElectrolysisFromOrder godoc
// @Summary      Удалить электролиз из заявки (авторизованный пользователь)
// @Description  Удаляет связь между заявкой и электролизом.
// @Tags         m-m
// @Security     ApiKeyAuth
// @Param        id path int true "ID заявки"
// @Param        electrolysis_id path int true "ID электролиза"
// @Success      204 "No Content"
// @Failure      401 {object} map[string]string "Необходима авторизация"
// @Router       /order/{id}/electrolysis/{electrolysis_id} [delete]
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

	c.JSON(http.StatusNoContent, gin.H{
		"message": "Электролиз удален из заявки",
	})
}

// PUT /api/order/:id/electrolysis/:electrolysis_id - изменение м-м связи

// UpdateMM godoc
// @Summary      Обновить описание электролиза в заявке (авторизованный пользователь)
// @Description  Изменяет дополнительное описание для конкретного электролиза в рамках одной заявки.
// @Tags         m-m
// @Accept       json
// @Security     ApiKeyAuth
// @Param        id path int true "ID заявки"
// @Param        electrolysis_id path int true "ID электролиза"
// @Param        updateData body ds.OrderToElectrUpdateRequest true "Новое описание"
// @Success      204 "No Content"
// @Failure      401 {object} map[string]string "Необходима авторизация"
// @Router       /order/{id}/electrolysis/{electrolysis_id} [put]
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

	c.JSON(http.StatusNoContent, gin.H{
		"message": "Дополнительная информация к электролизу обновлена",
	})
}