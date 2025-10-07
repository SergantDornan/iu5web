package handler

import (
	"RIP/internal/app/ds"
	"errors"
	"net/http"
	"strconv"
	"time"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const hardcodedUserID = 1

func (h *Handler) AddElectrolysisToOrder(c *gin.Context) {
	electrID, _ := strconv.Atoi(c.Param("electr_id"))

	order, err := h.Repository.GetDraftOrder(hardcodedUserID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		newOrder := ds.Orders{
			CreatorID:    hardcodedUserID,
			Status:       ds.StatusDraft,
			CreationDate: time.Now(),
		}
		if err := h.Repository.CreateOrder(&newOrder); err != nil {
			h.errorHandler(c, http.StatusInternalServerError, err)
			return
		}
		order = &newOrder
	}

	_ = h.Repository.AddElectrolysisToOrder(order.ID, uint(electrID))
	c.Redirect(http.StatusFound, "/EL")
}

func (h *Handler) GetOrder(c *gin.Context) {
	orderID, _ := strconv.Atoi(c.Param("order_id"))
	order, err := h.Repository.GetOrderWithElectrolysis(uint(orderID))
	if err != nil {
		h.errorHandler(c, http.StatusNotFound, err)
		return
	}

	if len(order.ElectrLink) == 0 {
		h.errorHandler(c, http.StatusForbidden, errors.New("empty order"))
		return
	}

	c.HTML(http.StatusOK, "order.html", gin.H{"order": order})
}

func (h *Handler) DeleteOrder(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("order_id"))
	if err := h.Repository.LogicalDeleteOrder(uint(id)); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}
	c.Redirect(http.StatusFound, "/EL")
}
